package wireguard

import (
	"crypto/ecdh"
	"encoding/base64"
	"net/netip"
	"strings"
	"testing"
)

func TestGenerate(t *testing.T) {
	server := base64.StdEncoding.EncodeToString([]byte(strings.Repeat("x", 32)))
	seen := map[string]bool{}
	for _, full := range []bool{false, true} {
		config, pub, err := Generate("203.0.113.1:51820", server, DefaultSubnet, "10.8.1.2", Tunnel{Full: full})
		if err != nil {
			t.Fatal(err)
		}
		line := strings.Split(config, "\n")[1]
		raw, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(line, "PrivateKey = "))
		if err != nil {
			t.Fatal(err)
		}
		key, err := ecdh.X25519().NewPrivateKey(raw)
		if err != nil || base64.StdEncoding.EncodeToString(key.PublicKey().Bytes()) != pub {
			t.Fatal("key pair mismatch")
		}
		if raw[0]&7 != 0 || raw[31]&128 != 0 || raw[31]&64 == 0 {
			t.Fatal("key not clamped")
		}
		if seen[pub] {
			t.Fatal("reused key")
		}
		seen[pub] = true
		if !strings.Contains(config, "Address = 10.8.1.2/32") || !strings.Contains(config, "PersistentKeepalive = 25") {
			t.Fatal("missing tunnel settings")
		}
		if strings.Contains(config, "AllowedIPs = 0.0.0.0/0, ::/0") != full || strings.Contains(config, "AllowedIPs = 10.8.1.0/24") == full {
			t.Fatal("wrong routes")
		}
	}
	for _, address := range []string{"10.8.1.0", "10.8.1.1", "10.8.1.255", "10.8.2.2", "::1", "10.8.1.2\nPostUp=bad"} {
		if _, _, err := Generate("vpn.example:51820", server, DefaultSubnet, address, Tunnel{}); err == nil {
			t.Fatalf("accepted %q", address)
		}
	}
	for _, endpoint := range []string{"vpn.example", "vpn.example:0", "vpn.example:65536", "vpn.example\n:51820", "x;bad:51820"} {
		if _, _, err := Generate(endpoint, server, DefaultSubnet, "10.8.1.2", Tunnel{}); err == nil {
			t.Fatalf("accepted %q", endpoint)
		}
	}
	if _, _, err := Generate("vpn.example:51820", "bad", DefaultSubnet, "10.8.1.2", Tunnel{}); err == nil {
		t.Fatal("accepted bad key")
	}
}

func TestRegionalSubnets(t *testing.T) {
	server := base64.StdEncoding.EncodeToString([]byte(strings.Repeat("x", 32)))
	frankfurt := netip.MustParsePrefix("10.8.2.0/24")
	config, _, err := Generate("vpn.example:51820", server, frankfurt, "10.8.2.7", Tunnel{})
	if err != nil || !strings.Contains(config, "AllowedIPs = 10.8.2.0/24") || !strings.Contains(config, "Address = 10.8.2.7/32") {
		t.Fatal("regional subnet not used", err)
	}
	for _, bad := range []string{"10.9.1.0/24", "10.8.1.0/16", "10.8.1.5/24", "192.168.1.0/24"} {
		if ValidSubnet(netip.MustParsePrefix(bad)) {
			t.Fatalf("accepted subnet %s", bad)
		}
	}
	for address, want := range map[string]bool{"10.8.2.3": true, "10.8.2.254": true, "10.8.2.2": false, "10.8.2.1": false, "10.8.1.3": false, "x": false} {
		if ManagedAddress(frankfurt, address) != want {
			t.Fatalf("ManagedAddress(%s) != %v", address, want)
		}
	}
}

func TestTunnelOptions(t *testing.T) {
	server := base64.StdEncoding.EncodeToString([]byte(strings.Repeat("x", 32)))
	config, _, err := Generate("vpn.example:51820", server, DefaultSubnet, "10.8.1.9", Tunnel{Full: true, DNS: []string{"9.9.9.9"}, MTU: 1280})
	if err != nil || !strings.Contains(config, "DNS = 9.9.9.9\n") || !strings.Contains(config, "MTU = 1280\n") {
		t.Fatal("tunnel options ignored", err)
	}
	split, _, _ := Generate("vpn.example:51820", server, DefaultSubnet, "10.8.1.9", Tunnel{DNS: []string{"9.9.9.9"}})
	if strings.Contains(split, "DNS") {
		t.Fatal("split tunnel must not override the device's DNS")
	}
	for _, bad := range []Tunnel{{Full: true, DNS: []string{"10.0.0.1"}}, {Full: true, DNS: []string{"1.1.1.1\nPostUp=x"}}, {MTU: 9000}} {
		if _, _, err := Generate("vpn.example:51820", server, DefaultSubnet, "10.8.1.9", bad); err == nil {
			t.Fatalf("accepted %+v", bad)
		}
	}
}

func TestValidKeyRejectsLineBreaks(t *testing.T) {
	key := base64.StdEncoding.EncodeToString([]byte(strings.Repeat("x", 32)))
	for _, value := range []string{key + "\n", key[:10] + "\r\n" + key[10:]} {
		if ValidKey(value) {
			t.Fatal("accepted a key that would break the configuration line")
		}
	}
}
