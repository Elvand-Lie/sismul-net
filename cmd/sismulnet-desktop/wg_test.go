//go:build windows

package main

import (
	"testing"
	"time"
)

func TestParseDump(t *testing.T) {
	dump := "privkey\tpubkey\t51820\toff\n" +
		"peerA\t(none)\t130.33.99.47:51820\t0.0.0.0/0,::/0\t1766220000\t2048\t1024\t25\n"
	hs, rx, tx, err := parseDump([]byte(dump))
	if err != nil || !hs.Equal(time.Unix(1766220000, 0)) || rx != 2048 || tx != 1024 {
		t.Fatalf("got %v %d %d %v", hs, rx, tx, err)
	}
	hs, _, _, _ = parseDump([]byte("privkey\tpubkey\t51820\toff\npeerA\t(none)\t(none)\t0.0.0.0/0\t0\t0\t0\t25\n"))
	if !hs.IsZero() {
		t.Fatalf("no handshake must give the zero time, got %v", hs)
	}
}

func TestGatewayOf(t *testing.T) {
	config := "[Interface]\nPrivateKey = x\nAddress = 10.8.2.3/32\nDNS = 1.1.1.1\n"
	if got := gatewayOf(config); got != "10.8.2.1" {
		t.Fatalf("gateway = %q", got)
	}
	if got := gatewayOf("[Interface]\n"); got != "" {
		t.Fatalf("no address must give no gateway, got %q", got)
	}
}
