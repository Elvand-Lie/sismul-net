package main

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Elvand-Lie/sismul-net/internal/node"
)

type testDriver struct{ observed *node.Status }

func (d testDriver) Status(context.Context) node.Status {
	if d.observed != nil {
		return *d.observed
	}
	return node.Status{Name: "local-1", Region: "Self-hosted Ubuntu", State: "unconfigured"}
}
func TestRoutes(t *testing.T) {
	h := handler(testDriver{})
	for _, path := range []string{"/", "/api/node", "/devices/new"} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != 200 {
			t.Fatal(path, w.Code)
		}
		if path == "/" && !strings.Contains(w.Body.String(), "unconfigured") {
			t.Fatal("invented status")
		}
	}
	r := httptest.NewRequest("POST", "/devices/new", strings.NewReader("name=Laptop&region=local-1"))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 200 || !strings.Contains(w.Body.String(), "no peer has been provisioned") {
		t.Fatal(w.Body.String())
	}
}

func TestPreviewRejectsInvalidDevice(t *testing.T) {
	for _, body := range []string{"name=&region=local-1", "name=Laptop&region=missing", "name=" + strings.Repeat("x", 101) + "&region=local-1"} {
		request := httptest.NewRequest("POST", "/devices/new", strings.NewReader(body))
		request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		response := httptest.NewRecorder()
		handler(testDriver{}).ServeHTTP(response, request)
		if response.Code != 400 {
			t.Fatalf("expected bad request, got %d", response.Code)
		}
	}
}

func TestDashboardShowsObservedSummary(t *testing.T) {
	observation := node.Status{
		Name: "local-1", State: "operational", Observed: true, InterfaceUp: true,
		ServiceActive: true, PeerCount: 1, LatestHandshake: 1700000000,
		Peers: []node.Peer{{PublicKey: "public", LatestHandshake: 1700000000}},
	}
	response := httptest.NewRecorder()
	handler(testDriver{observed: &observation}).ServeHTTP(response, httptest.NewRequest("GET", "/", nil))
	for _, text := range []string{"interface wg0 up: true", "Peer count: 1", time.Unix(1700000000, 0).UTC().Format(time.RFC3339)} {
		if !strings.Contains(response.Body.String(), text) {
			t.Fatalf("missing dashboard value: %s", text)
		}
	}
	response = httptest.NewRecorder()
	handler(testDriver{}).ServeHTTP(response, httptest.NewRequest("GET", "/", nil))
	if !strings.Contains(response.Body.String(), "not observed") || strings.Contains(response.Body.String(), "Peer count: 0") {
		t.Fatal("unknown node was displayed as an observed empty node")
	}
}

func (testDriver) ApplyPeer(context.Context, node.PeerConfig) error  { return nil }
func (testDriver) RemovePeer(context.Context, node.PeerConfig) error { return nil }
