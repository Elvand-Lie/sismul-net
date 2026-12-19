package main

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestEndpointRecoveryGuards(t *testing.T) {
	for _, endpoint := range []string{"", "localhost:51820", "127.0.0.1:51820", "10.8.1.1:22", "[::1]:51820", "0.0.0.0:51820"} {
		if refreshEndpoint("missing", "local-1", endpoint, false) == nil {
			t.Fatalf("accepted invalid recovery endpoint %q", endpoint)
		}
	}
	path := filepath.Join(t.TempDir(), "application.json")
	if err := os.WriteFile(path, []byte("original"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := replaceConfig(path, []byte("updated")); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(path)
	if err != nil || string(got) != "updated" {
		t.Fatal("configuration replacement failed")
	}
}

func TestEndpointMetadataRecovery(t *testing.T) {
	f := testDatabase(t)
	ctx := context.Background()
	n := f.Node
	next := "192.0.2.50:51820"
	if err := f.Store.UpdateEndpoint(ctx, n.ID, "wrong key", n.Endpoint, next); err == nil {
		t.Fatal("changed endpoint with wrong server identity")
	}
	if err := f.Store.UpdateEndpoint(ctx, n.ID, n.PublicKey, "wrong previous", next); err == nil {
		t.Fatal("changed unexpected endpoint")
	}
	for range 2 {
		if err := f.Store.UpdateEndpoint(ctx, n.ID, n.PublicKey, n.Endpoint, next); err != nil {
			t.Fatal(err)
		}
	}
	nodes, err := f.Store.Nodes(ctx)
	if err != nil || len(nodes) != 1 || nodes[0].Endpoint != next || nodes[0].PublicKey != n.PublicKey {
		t.Fatal("endpoint recovery changed identity or failed to persist")
	}
}

func TestDisplayTimeUsesWIB(t *testing.T) {
	if got := displayTime(time.Date(2026, 12, 19, 17, 21, 23, 0, time.UTC)); got != "2026-12-20 00:21:23 WIB" {
		t.Fatalf("displayTime = %q, want WIB (UTC+7)", got)
	}
	if got := formatHandshake(0); got != "never seen" {
		t.Fatalf("zero handshake = %q", got)
	}
}
