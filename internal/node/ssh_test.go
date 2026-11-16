package node

import (
	"context"
	"encoding/base64"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"
)

func TestStatus(t *testing.T) {
	if s := (SSHDriver{}).Status(context.Background()); s.State != "unconfigured" {
		t.Fatal(s)
	}
	if s := (SSHDriver{Target: "-oProxyCommand=bad"}).Status(context.Background()); s.State != "error" {
		t.Fatal(s)
	}
	now := time.Now().UTC()
	base := Status{CheckedAt: now}
	key := base64.StdEncoding.EncodeToString([]byte(strings.Repeat("x", 32)))
	raw := fmt.Sprintf(`{"interface_up":true,"service_active":true,"public_key":%q,"listen_port":51820,"peers":[{"public_key":%q,"latest_handshake":0},{"public_key":%q,"latest_handshake":%d},{"public_key":%q,"latest_handshake":%d},{"public_key":%q,"latest_handshake":%d}]}`, key, key, key, now.Unix()-30, key, now.Unix()-300, key, now.Unix()+300)
	s := parseStatus([]byte(raw), base)
	if s.State != "operational" || !s.Observed || s.PeerCount != 4 || s.LatestHandshake != now.Unix()+300 {
		t.Fatal(s)
	}
	for i, want := range []string{"never seen", "active recently", "inactive", "inactive"} {
		if s.Peers[i].Activity != want {
			t.Fatal(s.Peers)
		}
	}
	for _, raw := range []string{"bad", `{} {}`, `{"interface_up":true}`} {
		s := parseStatus([]byte(raw), base)
		if s.State == "operational" {
			t.Fatal("false operational", s)
		}
	}
	s = parseStatus([]byte(`{"interface_up":false,"service_active":false,"peers":[]}`), base)
	if s.State != "degraded" {
		t.Fatal(s)
	}
}

// This opt-in check validates actual public wg-peerctl output, without claiming SSH works.
func TestLiveStatusSnapshot(t *testing.T) {
	path := os.Getenv("SISMULNET_TEST_STATUS_FILE")
	if path == "" {
		t.Skip("no live node snapshot supplied")
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	observed := parseStatus(raw, Status{CheckedAt: time.Now().UTC()})
	if observed.State != "operational" || !observed.Observed || observed.PeerCount == 0 || observed.LatestHandshake == 0 {
		t.Fatalf("live observation not ready: %+v", observed)
	}
	t.Logf("Actual WireGuard snapshot: interface up=%v, peers=%d, latest handshake=%d", observed.InterfaceUp, observed.PeerCount, observed.LatestHandshake)
}

func TestInvalidStatusIsNotAnObservation(t *testing.T) {
	for _, raw := range []string{
		`{}`, `null`,
		`{"interface_up":false,"service_active":false,"peers":null}`,
		`{"interface_up":true,"service_active":true,"public_key":"bad","listen_port":51820,"peers":[]}`,
		`{"interface_up":false,"service_active":false,"listen_port":65536,"peers":[]}`,
		`{"interface_up":false,"service_active":false,"peers":[{"public_key":"bad"}]}`,
	} {
		status := parseStatus([]byte(raw), Status{})
		if status.State != "error" || status.Observed {
			t.Fatalf("accepted malformed response: %s", raw)
		}
	}
}
