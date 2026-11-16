package wireguard

import (
	"crypto/ecdh"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"net"
	"net/netip"
	"strconv"
	"strings"
)

// ValidKey accepts a canonical, nonzero 32-byte WireGuard key.
func ValidKey(s string) bool {
	b, err := base64.StdEncoding.DecodeString(s)
	if err != nil || len(b) != 32 || base64.StdEncoding.EncodeToString(b) != s {
		return false
	}
	for _, v := range b {
		if v != 0 {
			return true
		}
	}
	return false
}

// Generate returns a client configuration and its public key. The configuration contains
// the private key; callers must protect it and keep it out of logs.
func Generate(endpoint, serverKey, address string, full bool) (config, public string, err error) {
	if !ValidKey(serverKey) {
		return "", "", fmt.Errorf("invalid server public key")
	}
	host, port, err := net.SplitHostPort(endpoint)
	portNumber, portErr := strconv.Atoi(port)
	if err != nil || portErr != nil || portNumber < 1 || portNumber > 65535 || host == "" {
		return "", "", fmt.Errorf("endpoint must be host:port")
	}
	for _, c := range host {
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || strings.ContainsRune(".-:", c)) {
			return "", "", fmt.Errorf("invalid endpoint host")
		}
	}
	ip, err := netip.ParseAddr(address)
	if err != nil || !netip.MustParsePrefix("10.8.1.0/24").Contains(ip) || address == "10.8.1.0" || address == "10.8.1.1" || address == "10.8.1.255" {
		return "", "", fmt.Errorf("client IP must be 10.8.1.2 through 10.8.1.254")
	}
	privateBytes := make([]byte, 32)
	if _, err = rand.Read(privateBytes); err != nil {
		return "", "", err
	}
	// Store the clamped scalar expected by WireGuard, not just an arbitrary X25519 input.
	privateBytes[0] &= 248
	privateBytes[31] &= 127
	privateBytes[31] |= 64
	key, err := ecdh.X25519().NewPrivateKey(privateBytes)
	if err != nil {
		return "", "", err
	}
	routes, dns := "10.8.1.0/24", ""
	if full {
		routes = "0.0.0.0/0"
		dns = "DNS = 1.1.1.1\n"
	}
	config = fmt.Sprintf("[Interface]\nPrivateKey = %s\nAddress = %s/32\n%sMTU = 1380\n\n[Peer]\nPublicKey = %s\nEndpoint = %s\nAllowedIPs = %s\nPersistentKeepalive = 25\n", base64.StdEncoding.EncodeToString(privateBytes), address, dns, serverKey, endpoint, routes)
	return config, base64.StdEncoding.EncodeToString(key.PublicKey().Bytes()), nil
}
