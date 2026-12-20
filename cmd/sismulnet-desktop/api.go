//go:build windows

package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// region is one entry of /api/app/session.
type region struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	State     string `json:"state"`
	Accepting bool   `json:"accepting"`
}

type session struct {
	Email   string   `json:"email"`
	CSRF    string   `json:"csrf"`
	Regions []region `json:"regions"`
}

var (
	errSignedOut   = errors.New("signed out")
	errCredentials = errors.New("credentials")
	errRateLimited = errors.New("rate limited")
)

// api talks to the SismulNet control plane exactly like the Android app: the normal
// login form, then two JSON endpoints under /api/app.
type api struct {
	server string
	client *http.Client
}

func newAPI(server string) *api {
	return &api{server: strings.TrimRight(server, "/"), client: &http.Client{
		Timeout: 20 * time.Second,
		// The login answer is a redirect carrying the cookie; it must not be followed.
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}}
}

// login returns the session cookie value.
func (a *api) login(email, password string) (string, error) {
	form := url.Values{"email": {email}, "password": {password}}
	resp, err := a.client.PostForm(a.server+"/login", form)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	io.Copy(io.Discard, resp.Body)
	switch resp.StatusCode {
	case http.StatusSeeOther:
		for _, c := range resp.Cookies() {
			if c.Name == "sismulnet_session" && c.Value != "" {
				return c.Value, nil
			}
		}
		return "", fmt.Errorf("login gave no session")
	case http.StatusUnauthorized:
		return "", errCredentials
	case http.StatusTooManyRequests:
		return "", errRateLimited
	default:
		return "", fmt.Errorf("login: HTTP %d", resp.StatusCode)
	}
}

func (a *api) session(cookie string) (session, error) {
	var s session
	req, _ := http.NewRequest("GET", a.server+"/api/app/session", nil)
	req.AddCookie(&http.Cookie{Name: "sismulnet_session", Value: cookie})
	err := a.do(req, http.StatusOK, &s)
	return s, err
}

// createDevice registers a computer in the region and returns its one-time WireGuard config.
func (a *api) createDevice(cookie, csrf, regionID, name string) (string, error) {
	body, _ := json.Marshal(map[string]string{"region": regionID, "name": name, "kind": "desktop"})
	req, _ := http.NewRequest("POST", a.server+"/api/app/devices", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-CSRF-Token", csrf)
	req.AddCookie(&http.Cookie{Name: "sismulnet_session", Value: cookie})
	var out struct {
		Config string `json:"config"`
	}
	if err := a.do(req, http.StatusCreated, &out); err != nil {
		return "", err
	}
	if out.Config == "" {
		return "", fmt.Errorf("server returned no configuration")
	}
	return out.Config, nil
}

func (a *api) do(req *http.Request, want int, out any) error {
	resp, err := a.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusSeeOther {
		return errSignedOut
	}
	if resp.StatusCode != want {
		var e struct {
			Error string `json:"error"`
		}
		json.NewDecoder(resp.Body).Decode(&e)
		if e.Error != "" {
			return fmt.Errorf("%s", e.Error)
		}
		return fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	return json.NewDecoder(resp.Body).Decode(out)
}
