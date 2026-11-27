package main

import (
	"encoding/base64"
	"errors"
	"net"
	"net/netip"
	"path/filepath"
	"strings"
	"testing"

	"golang.zx2c4.com/wireguard/wgctrl/wgtypes"
)

// fakeWG is an in-memory WireGuard interface.
type fakeWG struct {
	device  wgtypes.Device
	failSet bool
}

func (f *fakeWG) Device(string) (*wgtypes.Device, error) {
	copied := f.device
	copied.Peers = append([]wgtypes.Peer(nil), f.device.Peers...)
	return &copied, nil
}

func (f *fakeWG) ConfigureDevice(_ string, cfg wgtypes.Config) error {
	if f.failSet {
		return errors.New("netlink failure")
	}
	for _, pc := range cfg.Peers {
		index := -1
		for i, p := range f.device.Peers {
			if p.PublicKey == pc.PublicKey {
				index = i
			}
		}
		if pc.Remove {
			if index >= 0 {
				f.device.Peers = append(f.device.Peers[:index], f.device.Peers[index+1:]...)
			}
			continue
		}
		if index < 0 {
			f.device.Peers = append(f.device.Peers, wgtypes.Peer{PublicKey: pc.PublicKey})
			index = len(f.device.Peers) - 1
		}
		f.device.Peers[index].AllowedIPs = pc.AllowedIPs
	}
	return nil
}

func key(b byte) string {
	return base64.StdEncoding.EncodeToString([]byte(strings.Repeat(string(rune(b)), 32)))
}

func peer(k, cidr string) wgtypes.Peer {
	_, n, _ := net.ParseCIDR(cidr)
	parsed, _ := wgtypes.ParseKey(k)
	return wgtypes.Peer{PublicKey: parsed, AllowedIPs: []net.IPNet{*n}}
}

// newTestHelper mirrors the live node: node key, the protected .2 management peer
// and one runtime-only drift peer.
func newTestHelper(t *testing.T) (*helper, *fakeWG) {
	nodeKey, _ := wgtypes.ParseKey(key('n'))
	wg := &fakeWG{device: wgtypes.Device{PublicKey: nodeKey, Peers: []wgtypes.Peer{peer(key('m'), "10.8.1.2/32"), peer(key('d'), "10.8.1.90/32")}}}
	h := &helper{client: wg, subnet: netip.MustParsePrefix("10.8.1.0/24"), protected: map[string]bool{key('m'): true}, statePath: filepath.Join(t.TempDir(), "peers.json")}
	return h, wg
}

func expect(t *testing.T, err error, want error) {
	t.Helper()
	if !errors.Is(err, want) {
		t.Fatalf("got %v, want %v", err, want)
	}
}

func TestAddRemoveAndRestore(t *testing.T) {
	h, wg := newTestHelper(t)
	if err := h.manage(request{"add", key('a'), "10.8.1.3"}); err != nil {
		t.Fatal(err)
	}
	if err := h.manage(request{"add", key('a'), "10.8.1.3"}); err != nil {
		t.Fatal("repeated add must be idempotent", err)
	}
	// Simulate wg0 being recreated at boot with only its static peers.
	wg.device.Peers = wg.device.Peers[:1]
	if n, err := h.restore(); err != nil || n != 1 || len(runtimePeers(&wg.device)[key('a')]) != 1 {
		t.Fatal("owned peer not restored", n, err)
	}
	if err := h.manage(request{"remove", key('a'), "10.8.1.3"}); err != nil {
		t.Fatal(err)
	}
	if err := h.manage(request{"remove", key('a'), "10.8.1.3"}); err != nil {
		t.Fatal("repeated remove must be idempotent", err)
	}
	if _, ok := runtimePeers(&wg.device)[key('a')]; ok {
		t.Fatal("peer still present")
	}
	if n, _ := h.restore(); n != 0 {
		t.Fatal("removed peer was restored")
	}
	if err := h.manage(request{"remove", key('z'), "10.8.1.9"}); err != nil {
		t.Fatal("removing a never-applied pending peer must succeed", err)
	}
}

func TestProtections(t *testing.T) {
	h, wg := newTestHelper(t)
	expect(t, h.manage(request{"add", key('n'), "10.8.1.3"}), errNodeKey)
	expect(t, h.manage(request{"remove", key('m'), "10.8.1.3"}), errProtected)
	expect(t, h.manage(request{"add", key('a'), "10.8.1.2"}), errAddress)
	expect(t, h.manage(request{"add", key('a'), "10.8.1.1"}), errAddress)
	expect(t, h.manage(request{"add", key('a'), "10.8.2.3"}), errAddress)
	expect(t, h.manage(request{"add", key('d'), "10.8.1.90"}), errUnmanaged)
	expect(t, h.manage(request{"remove", key('d'), "10.8.1.90"}), errUnmanaged)
	expect(t, h.manage(request{"add", key('a'), "10.8.1.90"}), errConflict)
	if err := h.manage(request{"add", key('a'), "10.8.1.3"}); err != nil {
		t.Fatal(err)
	}
	expect(t, h.manage(request{"add", key('b'), "10.8.1.3"}), errConflict)
	expect(t, h.manage(request{"add", key('a'), "10.8.1.4"}), errOwnership)
	wg.failSet = true
	expect(t, h.manage(request{"add", key('c'), "10.8.1.5"}), errNode)
}

func TestDriftRemoval(t *testing.T) {
	h, wg := newTestHelper(t)
	if err := h.manage(request{"add", key('a'), "10.8.1.3"}); err != nil {
		t.Fatal(err)
	}
	expect(t, h.manage(request{"remove-drift", key('a'), ""}), errManaged)
	expect(t, h.manage(request{"remove-drift", key('m'), ""}), errProtected)
	expect(t, h.manage(request{"remove-drift", key('n'), ""}), errNodeKey)
	// An unlisted peer on the reserved management address is still refused.
	wg.device.Peers = append(wg.device.Peers, peer(key('x'), "10.8.1.0/30"))
	expect(t, h.manage(request{"remove-drift", key('x'), ""}), errAddress)
	if err := h.manage(request{"remove-drift", key('d'), ""}); err != nil {
		t.Fatal(err)
	}
	if _, ok := runtimePeers(&wg.device)[key('d')]; ok {
		t.Fatal("drift peer not removed")
	}
	if err := h.manage(request{"remove-drift", key('d'), ""}); err != nil {
		t.Fatal("repeated drift removal must be idempotent", err)
	}
	if len(runtimePeers(&wg.device)) != 3 {
		t.Fatal("drift removal touched other peers")
	}
}

func TestParseRequest(t *testing.T) {
	valid := `{"operation":"add","public_key":"` + key('a') + `","address":"10.8.1.3"}`
	if _, err := parseRequest([]byte(valid)); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{
		`{"operation":"add","public_key":"` + key('a') + `","address":"10.8.1.3","extra":1}`,
		`{"operation":"flush","public_key":"` + key('a') + `","address":"10.8.1.3"}`,
		`{"operation":"add","public_key":"short","address":"10.8.1.3"}`,
		`{"operation":"add","public_key":"` + key('a') + `","address":"10.8.1.3; reboot"}`,
		`{"operation":"remove-drift","public_key":"` + key('a') + `","address":"10.8.1.3"}`,
		valid + valid,
	} {
		if _, err := parseRequest([]byte(bad)); !errors.Is(err, errInvalid) {
			t.Fatalf("accepted %s", bad)
		}
	}
}

func TestProtectedFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "protected")
	if keys, err := readProtected(path); err != nil || len(keys) != 0 {
		t.Fatal("missing file must mean no extra protected keys")
	}
}
