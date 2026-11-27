package node

import (
	"context"
	"errors"
	"net/netip"
	"strings"
	"sync"
	"time"
)

// FakeDriver simulates a WireGuard node in memory. It backs the automated tests and
// the optional "driver": "fake" development mode, where the UI labels it simulated.
// It never touches a real interface, so no handshake or traffic is ever reported.
type FakeDriver struct {
	mu                                                      sync.Mutex
	Name, Region, ServerKey                                 string
	Peers                                                   map[string]Peer
	FailStatus, FailApply, FailRemove, FalseAcknowledgement bool
	ApplyCalls, RemoveCalls                                 int
	BeforeApply                                             func()
	ApplyFailureKey                                         string
}

func NewFakeDriver(name, region, serverKey string) *FakeDriver {
	return &FakeDriver{Name: name, Region: region, ServerKey: serverKey, Peers: map[string]Peer{}}
}

func (f *FakeDriver) Status(context.Context) Status {
	f.mu.Lock()
	defer f.mu.Unlock()
	s := Status{Name: f.Name, Region: f.Region, CheckedAt: time.Now().UTC(), Peers: []Peer{}}
	if f.FailStatus {
		s.State = "unreachable"
		s.Detail = "Simulated node failure"
		return s
	}
	s.State, s.Detail = "operational", "Simulated node (FakeDriver); no real WireGuard traffic"
	s.Observed, s.InterfaceUp, s.ServiceActive = true, true, true
	s.PublicKey, s.ListenPort = f.ServerKey, 51820
	for _, peer := range f.Peers {
		peer.Activity = "never seen"
		s.Peers = append(s.Peers, peer)
	}
	s.PeerCount = len(s.Peers)
	return s
}

func (f *FakeDriver) ApplyPeer(_ context.Context, p PeerConfig) error {
	f.mu.Lock()
	f.ApplyCalls++
	hook := f.BeforeApply
	f.BeforeApply = nil
	f.mu.Unlock()
	// The hook runs unlocked so a test can change desired state mid-operation.
	if hook != nil {
		hook()
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.FailApply || p.PublicKey == f.ApplyFailureKey {
		return errors.New("simulated node apply failure")
	}
	if !f.FalseAcknowledgement {
		f.Peers[p.PublicKey] = Peer{PublicKey: p.PublicKey, AllowedIPs: p.Address + "/32"}
	}
	return nil
}

func (f *FakeDriver) RemovePeer(_ context.Context, p PeerConfig) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.RemoveCalls++
	if f.FailRemove {
		return errors.New("simulated node remove failure")
	}
	if !f.FalseAcknowledgement {
		delete(f.Peers, p.PublicKey)
	}
	return nil
}

// RemoveDrift mirrors the node helper's protection of the gateway (.1) and the
// reserved management address (.2).
func (f *FakeDriver) RemoveDrift(_ context.Context, key string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.RemoveCalls++
	if f.FailRemove {
		return errors.New("simulated node remove failure")
	}
	p, ok := f.Peers[key]
	if !ok {
		return nil
	}
	for _, field := range strings.Fields(p.AllowedIPs) {
		if prefix, err := netip.ParsePrefix(field); err == nil {
			if host := prefix.Addr().As4()[3]; prefix.Bits() < 32 || host <= 2 {
				return &RejectedError{"protected_address"}
			}
		}
	}
	delete(f.Peers, key)
	return nil
}
