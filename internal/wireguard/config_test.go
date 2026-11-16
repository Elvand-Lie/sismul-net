package wireguard

import (
	"crypto/ecdh"
	"encoding/base64"
	"strings"
	"testing"
)

func TestGenerate(t *testing.T) {
	server := base64.StdEncoding.EncodeToString([]byte(strings.Repeat("x", 32)))
	seen := map[string]bool{}
	for _, full := range []bool{false, true} {
		config, pub, err := Generate("203.0.113.1:51820", server, "10.8.1.2", full)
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
		if strings.Contains(config, "AllowedIPs = 0.0.0.0/0") != full {
			t.Fatal("wrong routes")
		}
	}
	for _, address := range []string{"10.8.1.0", "10.8.1.1", "10.8.1.255", "10.8.2.2", "::1", "10.8.1.2\nPostUp=bad"} {
		if _, _, err := Generate("vpn.example:51820", server, address, false); err == nil {
			t.Fatalf("accepted %q", address)
		}
	}
	for _, endpoint := range []string{"vpn.example", "vpn.example:0", "vpn.example:65536", "vpn.example\n:51820", "x;bad:51820"} {
		if _, _, err := Generate(endpoint, server, "10.8.1.2", false); err == nil {
			t.Fatalf("accepted %q", endpoint)
		}
	}
	if _, _, err := Generate("vpn.example:51820", "bad", "10.8.1.2", false); err == nil {
		t.Fatal("accepted bad key")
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
