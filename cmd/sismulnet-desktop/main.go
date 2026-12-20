//go:build windows

// sismulnet-desktop is the Windows counterpart of the Android app: sign in once, pick a
// region, and one button connects. It drives the official WireGuard for Windows (tunnel
// service "WireGuardTunnel$sismulnet") and shows its window through Microsoft Edge in app
// mode, served from 127.0.0.1 only.
package main

import (
	"crypto/rand"
	"crypto/subtle"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"syscall"
	"time"

	"golang.org/x/sys/windows"
)

//go:embed ui.html
var page []byte

const defaultServer = "https://sismul-net.vercel.app"

func main() {
	server := flag.String("server", defaultServer, "SismulNet control plane")
	dry := flag.Bool("dry-run", false, "testing: simulate WireGuard and do not ask for administrator rights")
	noWindow := flag.Bool("no-window", false, "testing: print the address instead of opening a window")
	flag.Parse()

	dir := filepath.Join(os.Getenv("LOCALAPPDATA"), "SismulNet", "desktop")
	if *dry {
		dir = filepath.Join(dir, "dry-run")
	}
	os.MkdirAll(dir, 0o700)
	if f, err := os.OpenFile(filepath.Join(dir, "app.log"), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600); err == nil {
		log.SetOutput(f)
	}

	// Installing a WireGuard tunnel service needs administrator rights: ask once (UAC).
	if !*dry && !windows.GetCurrentProcessToken().IsElevated() {
		relaunchElevated()
		return
	}
	// A second start only brings up the window of the running instance.
	if addr, ok := runningInstance(dir); ok {
		openWindow(addr, dir, *noWindow)
		return
	}

	var wg wireguard = newWireGuard()
	if *dry {
		wg = &fakeWG{}
	}
	ctl := newController(dir, newAPI(*server), wg)

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		log.Fatal(err)
	}
	token := randomToken()
	addr := fmt.Sprintf("http://%s/?t=%s", ln.Addr(), token)
	os.WriteFile(filepath.Join(dir, "ui.txt"), []byte(addr), 0o600)
	defer os.Remove(filepath.Join(dir, "ui.txt"))

	var lastSeen atomic.Int64
	lastSeen.Store(time.Now().Unix())
	srv := &http.Server{Handler: handler(ctl, ln.Addr().String(), token, &lastSeen)}
	go srv.Serve(ln)
	openWindow(addr, dir, *noWindow)

	// The window polls every second. While the VPN is on, the app keeps running without its
	// window so failover keeps working; starting the app again reopens the window. Once the
	// window has been closed for a while and the VPN is off, the app exits.
	for {
		time.Sleep(5 * time.Second)
		if time.Since(time.Unix(lastSeen.Load(), 0)) > 20*time.Second {
			if phase := ctl.View().Phase; phase == "on" || phase == "connecting" {
				continue
			}
			return
		}
	}
}

func handler(ctl *controller, host, token string, lastSeen *atomic.Int64) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'unsafe-inline'; style-src 'unsafe-inline'")
		w.Write(page)
	})
	mux.HandleFunc("GET /api/state", func(w http.ResponseWriter, r *http.Request) {
		lastSeen.Store(time.Now().Unix())
		writeJSON(w, ctl.View())
	})
	mux.HandleFunc("POST /api/login", func(w http.ResponseWriter, r *http.Request) {
		var body struct{ Email, Password string }
		json.NewDecoder(r.Body).Decode(&body)
		if err := ctl.Login(strings.TrimSpace(body.Email), body.Password); err != nil {
			writeJSON(w, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, map[string]string{})
	})
	mux.HandleFunc("POST /api/select", func(w http.ResponseWriter, r *http.Request) {
		var body struct{ Region string }
		json.NewDecoder(r.Body).Decode(&body)
		ctl.Select(body.Region)
		writeJSON(w, map[string]string{})
	})
	for path, fn := range map[string]func(){"/api/toggle": ctl.Toggle, "/api/reset": ctl.Reset, "/api/logout": ctl.Logout} {
		fn := fn
		mux.HandleFunc("POST "+path, func(w http.ResponseWriter, r *http.Request) {
			go fn()
			writeJSON(w, map[string]string{})
		})
	}
	mux.HandleFunc("GET /ping", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("sismulnet")) })
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Only this app's own window: the exact local host (no DNS rebinding) and, for the
		// API, the random token the window got in its address.
		if r.Host != host {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		if strings.HasPrefix(r.URL.Path, "/api/") && subtle.ConstantTimeCompare([]byte(r.Header.Get("X-Token")), []byte(token)) != 1 {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		if r.URL.Path == "/" && subtle.ConstantTimeCompare([]byte(r.URL.Query().Get("t")), []byte(token)) != 1 {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		mux.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	json.NewEncoder(w).Encode(v)
}

func randomToken() string {
	b := make([]byte, 16)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func runningInstance(dir string) (string, bool) {
	b, err := os.ReadFile(filepath.Join(dir, "ui.txt"))
	if err != nil {
		return "", false
	}
	addr := string(b)
	host := strings.TrimPrefix(strings.SplitN(addr, "/?", 2)[0], "http://")
	c := http.Client{Timeout: time.Second}
	resp, err := c.Get("http://" + host + "/ping")
	if err != nil {
		return "", false
	}
	resp.Body.Close()
	return addr, resp.StatusCode == http.StatusOK
}

// openWindow shows the page in an Edge app window (no tabs or address bar) with its own
// profile, so it does not mix with the user's browsing.
func openWindow(addr, dir string, noWindow bool) {
	if noWindow {
		fmt.Println(addr)
		return
	}
	edge := filepath.Join(os.Getenv("ProgramFiles(x86)"), "Microsoft", "Edge", "Application", "msedge.exe")
	if _, err := os.Stat(edge); err != nil {
		edge = filepath.Join(os.Getenv("ProgramFiles"), "Microsoft", "Edge", "Application", "msedge.exe")
	}
	cmd := exec.Command(edge, "--app="+addr, "--user-data-dir="+filepath.Join(dir, "window"),
		"--window-size=440,760", "--no-first-run", "--no-default-browser-check")
	if err := cmd.Start(); err != nil {
		log.Printf("window: %v", err)
	}
}

func relaunchElevated() {
	exe, _ := os.Executable()
	args := strings.Join(os.Args[1:], " ")
	verb, _ := syscall.UTF16PtrFromString("runas")
	file, _ := syscall.UTF16PtrFromString(exe)
	params, _ := syscall.UTF16PtrFromString(args)
	if err := windows.ShellExecute(0, verb, file, params, nil, windows.SW_SHOWNORMAL); err != nil {
		log.Printf("elevation refused: %v", err)
	}
}

// fakeWG simulates WireGuard for -dry-run: the tunnel "handshakes" every 20 s.
type fakeWG struct{ up atomic.Bool }

func (f *fakeWG) Installed() bool { return true }
func (f *fakeWG) Up(string) error { f.up.Store(true); return nil }
func (f *fakeWG) Down() error     { f.up.Store(false); return nil }
func (f *fakeWG) Running() bool   { return f.up.Load() }
func (f *fakeWG) Stats() (time.Time, int64, int64, error) {
	now := time.Now()
	return now.Truncate(20 * time.Second), 123456, 65432, nil
}
