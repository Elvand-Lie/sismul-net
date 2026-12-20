package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// appRequest sends a JSON request the way the Android app does: session cookie,
// X-CSRF-Token header, no browser Origin.
func appRequest(b *browser, method, path, body, csrf string) *httptest.ResponseRecorder {
	b.t.Helper()
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	r.Host = "127.0.0.1:8081"
	r.RemoteAddr = "127.0.0.1:50000"
	r.Header.Set("Content-Type", "application/json")
	if csrf != "" {
		r.Header.Set("X-CSRF-Token", csrf)
	}
	if b.cookie != "" {
		r.AddCookie(&http.Cookie{Name: sessionCookie, Value: b.cookie})
	}
	w := httptest.NewRecorder()
	b.app.ServeHTTP(w, r)
	return w
}

func TestAppAPI(t *testing.T) {
	w := newWebFixture(t)
	ctx := context.Background()
	user := &browser{t: t, app: w.app}

	if r := appRequest(user, "GET", "/api/app/session", "", ""); r.Code != http.StatusUnauthorized {
		t.Fatalf("signed-out API call: %d, want 401 rather than a redirect", r.Code)
	}
	user.login("user@sismulnet.test", "user-password-1")
	r := appRequest(user, "GET", "/api/app/session", "", "")
	var session struct {
		Email   string `json:"email"`
		CSRF    string `json:"csrf"`
		Regions []struct {
			ID        string `json:"id"`
			Accepting bool   `json:"accepting"`
		} `json:"regions"`
	}
	if r.Code != http.StatusOK || json.Unmarshal(r.Body.Bytes(), &session) != nil || session.CSRF == "" || len(session.Regions) == 0 || session.Regions[0].ID != w.Node.ID || !session.Regions[0].Accepting {
		t.Fatalf("session: %d %s", r.Code, r.Body.String())
	}

	if r := appRequest(user, "POST", "/api/app/devices", `{"region":"`+w.Node.ID+`","name":"Android"}`, ""); r.Code != http.StatusForbidden {
		t.Fatalf("create without the CSRF token: %d", r.Code)
	}
	if r := appRequest(user, "POST", "/api/app/devices", `{"region":"nowhere","name":"Android"}`, session.CSRF); r.Code != http.StatusBadRequest {
		t.Fatalf("unknown region: %d", r.Code)
	}
	r = appRequest(user, "POST", "/api/app/devices", `{"region":"`+w.Node.ID+`","name":"Android"}`, session.CSRF)
	var created struct {
		ID     int64  `json:"id"`
		Config string `json:"config"`
	}
	if r.Code != http.StatusCreated || json.Unmarshal(r.Body.Bytes(), &created) != nil || !configKey.MatchString(created.Config) {
		t.Fatalf("create: %d %q", r.Code, configKey.ReplaceAllString(created.Config, "PrivateKey = x"))
	}
	d, err := w.Store.Device(ctx, created.ID)
	if err != nil || d.Kind != "phone" || d.Name != "Android" {
		t.Fatal("the app's device must be a phone owned by the user")
	}
	w.worker.Once(ctx)
	if _, ok := w.driver.Peers[d.PublicKey]; !ok {
		t.Fatal("the app's device was not applied to the node")
	}

	// The Windows app asks for a computer; an unknown kind is refused.
	r = appRequest(user, "POST", "/api/app/devices", `{"region":"`+w.Node.ID+`","name":"PC","kind":"desktop"}`, session.CSRF)
	if r.Code != http.StatusCreated || json.Unmarshal(r.Body.Bytes(), &created) != nil {
		t.Fatalf("create desktop: %d", r.Code)
	}
	if d, err := w.Store.Device(ctx, created.ID); err != nil || d.Kind != "desktop" {
		t.Fatal("the Windows app's device must be a computer")
	}
	if r := appRequest(user, "POST", "/api/app/devices", `{"region":"`+w.Node.ID+`","name":"PC","kind":"toaster"}`, session.CSRF); r.Code != http.StatusBadRequest {
		t.Fatalf("unknown kind: %d", r.Code)
	}
}
