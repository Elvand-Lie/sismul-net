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

// DefaultSubnet is the first node's tunnel network; later regions use 10.8.2.0/24 etc.
var DefaultSubnet = netip.MustParsePrefix("10.8.1.0/24")

// ValidSubnet accepts a canonical /24 inside 10.8.0.0/16.
func ValidSubnet(p netip.Prefix) bool {
	return p.IsValid() && p.Bits() == 24 && p.Masked() == p && netip.MustParsePrefix("10.8.0.0/16").Contains(p.Addr())
}

// ManagedAddress reports whether address is a client host (.3-.254) in subnet.
// .1 is the node gateway and .2 is reserved for the original unmanaged demo peer.
func ManagedAddress(subnet netip.Prefix, address string) bool {
	ip, err := netip.ParseAddr(address)
	if err != nil || !ValidSubnet(subnet) || !subnet.Contains(ip) {
		return false
	}
	host := ip.As4()[3]
	return host >= 3 && host <= 254
}

// DefaultDNS are public resolvers reached through the tunnel in full mode.
var DefaultDNS = []string{"1.1.1.1", "1.0.0.1"}

// Tunnel selects what a client sends through the node.
type Tunnel struct {
	// Full routes all IPv4 through the node (it needs node forwarding and NAT) and
	// IPv6 into the tunnel, where the IPv4-only node drops it instead of leaking it.
	// Split routes only the node's own VPN subnet.
	Full bool
	DNS  []string // full mode only; DefaultDNS when empty
	MTU  int      // 1380 when zero
}

// Validate checks the MTU range and that resolvers are public IPv4 addresses
// (private resolvers are unreachable because the node blocks private destinations).
func (t Tunnel) Validate() error {
	if t.MTU != 0 && (t.MTU < 1280 || t.MTU > 1420) {
		return fmt.Errorf("MTU must be 1280 through 1420")
	}
	for _, r := range t.DNS {
		if a, err := netip.ParseAddr(r); err != nil || !a.Is4() || !a.IsGlobalUnicast() || a.IsPrivate() {
			return fmt.Errorf("DNS resolvers must be public IPv4 addresses")
		}
	}
	return nil
}

// Generate returns a client configuration and its public key. The configuration contains
// the private key; callers must protect it and keep it out of logs.
func Generate(endpoint, serverKey string, subnet netip.Prefix, address string, tunnel Tunnel) (config, public string, err error) {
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
	hostByte := byte(0)
	if err == nil && ip.Is4() {
		hostByte = ip.As4()[3]
	}
	if !ValidSubnet(subnet) || !subnet.Contains(ip) || hostByte < 2 || hostByte > 254 {
		return "", "", fmt.Errorf("client IP must be .2 through .254 of the node subnet")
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
	if err = tunnel.Validate(); err != nil {
		return "", "", err
	}
	mtu, routes, dns := tunnel.MTU, subnet.String(), ""
	if mtu == 0 {
		mtu = 1380
	}
	if tunnel.Full {
		resolvers := tunnel.DNS
		if len(resolvers) == 0 {
			resolvers = DefaultDNS
		}
		routes = "0.0.0.0/0, ::/0"
		dns = "DNS = " + strings.Join(resolvers, ", ") + "\n"
	}
	config = fmt.Sprintf("[Interface]\nPrivateKey = %s\nAddress = %s/32\n%sMTU = %d\n\n[Peer]\nPublicKey = %s\nEndpoint = %s\nAllowedIPs = %s\nPersistentKeepalive = 25\n", base64.StdEncoding.EncodeToString(privateBytes), address, dns, mtu, serverKey, endpoint, routes)
	return config, base64.StdEncoding.EncodeToString(key.PublicKey().Bytes()), nil
}
