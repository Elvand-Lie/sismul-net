package node

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/netip"
	"os/exec"
	"strings"
	"time"

	"github.com/Elvand-Lie/sismul-net/internal/wireguard"
)

// Peer describes observed traffic, not a guaranteed live session.
type Peer struct {
	PublicKey       string `json:"public_key"`
	LatestHandshake int64  `json:"latest_handshake"`
	ReceiveBytes    uint64 `json:"receive_bytes"`
	TransmitBytes   uint64 `json:"transmit_bytes"`
	Activity        string `json:"activity"`
	AllowedIPs      string `json:"allowed_ips"`
}

// Status keeps node health separate from peer handshake activity.
type Status struct {
	Name            string    `json:"name"`
	Region          string    `json:"region"`
	State           string    `json:"state"`
	Detail          string    `json:"detail"`
	CheckedAt       time.Time `json:"checked_at"`
	Observed        bool      `json:"observed"`
	InterfaceUp     bool      `json:"interface_up"`
	ServiceActive   bool      `json:"service_active"`
	PublicKey       string    `json:"public_key,omitempty"`
	ListenPort      int       `json:"listen_port"`
	Peers           []Peer    `json:"peers"`
	PeerCount       int       `json:"peer_count"`
	LatestHandshake int64     `json:"latest_handshake"`
}

// NodeDriver separates observations and narrowly scoped peer operations from HTTP.
// Only the reconciler calls ApplyPeer and RemovePeer.
type NodeDriver interface {
	Status(context.Context) Status
	ApplyPeer(context.Context, PeerConfig) error
	RemovePeer(context.Context, PeerConfig) error
}

type PeerConfig struct {
	PublicKey string `json:"public_key"`
	Address   string `json:"address"`
}

// SSHDriver keeps observation and peer management on separate restricted identities.
type SSHDriver struct {
	Target               string
	ConfigFile           string
	Name                 string
	Region               string
	ManagementTarget     string
	ManagementConfigFile string
}

func (d SSHDriver) ApplyPeer(ctx context.Context, p PeerConfig) error { return d.manage(ctx, "add", p) }
func (d SSHDriver) RemovePeer(ctx context.Context, p PeerConfig) error {
	return d.manage(ctx, "remove", p)
}

// manage sends validated JSON on stdin to a fixed forced command, never a shell string.
func (d SSHDriver) manage(ctx context.Context, operation string, p PeerConfig) error {
	ip, err := netip.ParseAddr(p.Address)
	if !wireguard.ValidKey(p.PublicKey) || err != nil || !netip.MustParsePrefix("10.8.1.0/24").Contains(ip) || ip.Compare(netip.MustParseAddr("10.8.1.3")) < 0 || ip.Compare(netip.MustParseAddr("10.8.1.254")) > 0 {
		return errors.New("invalid managed peer")
	}
	if d.ManagementTarget == "" || d.ManagementConfigFile == "" {
		return errors.New("management SSH is not configured")
	}
	for _, c := range d.ManagementTarget {
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '-' || c == '_' || c == '.') {
			return errors.New("invalid management SSH alias")
		}
	}
	if strings.HasPrefix(d.ManagementTarget, "-") {
		return errors.New("invalid management SSH alias")
	}
	request := struct {
		Operation string `json:"operation"`
		PeerConfig
	}{operation, p}
	payload, err := json.Marshal(request)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "ssh", "-F", d.ManagementConfigFile, "-T", "-o", "BatchMode=yes", "-o", "StrictHostKeyChecking=yes", "-o", "ClearAllForwardings=yes", "-o", "PermitLocalCommand=no", "-o", "ConnectTimeout=5", d.ManagementTarget, "manage")
	cmd.Stdin = bytes.NewReader(payload)
	out, err := cmd.Output()
	var reply struct {
		OK    bool   `json:"ok"`
		Error string `json:"error"`
	}
	decoded := json.Unmarshal(out, &reply) == nil
	if decoded && !reply.OK {
		switch reply.Error {
		case "invalid_request", "protected_address", "protected_key", "unmanaged_peer", "ownership_mismatch", "address_conflict", "invalid_configuration", "unmanaged_configuration", "invalid_manifest", "verification_failed", "node_operation_failed":
			return errors.New("node rejected peer operation: " + reply.Error)
		}
	}
	if err != nil {
		return errors.New("management SSH operation failed; retry retained")
	}
	if !decoded || !reply.OK {
		return errors.New("management operation was not acknowledged")
	}
	return nil
}

// Status observes the node; an SSH failure never reuses an earlier healthy result.
func (d SSHDriver) Status(ctx context.Context) Status {
	name, region := d.Name, d.Region
	if name == "" {
		name = "local-1"
	}
	if region == "" {
		region = "Self-hosted Ubuntu (location unverified)"
	}
	s := Status{
		Name:      name,
		Region:    region,
		State:     "unconfigured",
		Detail:    "Set SISMULNET_SSH_TARGET to a restricted SSH config alias",
		CheckedAt: time.Now().UTC(),
		Peers:     []Peer{},
	}
	if d.Target == "" {
		return s
	}
	// Restrict this to a config alias so it cannot become an SSH option or shell command.
	for _, c := range d.Target {
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '-' || c == '_' || c == '.') {
			s.State = "error"
			s.Detail = "Invalid SSH alias"
			return s
		}
	}
	if strings.HasPrefix(d.Target, "-") {
		s.State = "error"
		s.Detail = "Invalid SSH alias"
		return s
	}
	ctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	args := []string{
		"-T",
		"-o", "BatchMode=yes",
		"-o", "StrictHostKeyChecking=yes",
		"-o", "ConnectTimeout=5",
		"-o", "ConnectionAttempts=1",
		"-o", "ClearAllForwardings=yes",
		"-o", "PermitLocalCommand=no",
		d.Target, "status",
	}
	// A dedicated config keeps the monitoring identity out of the user's admin setup.
	if d.ConfigFile != "" {
		args = append([]string{"-F", d.ConfigFile}, args...)
	}
	cmd := exec.CommandContext(ctx, "ssh", args...)
	out, err := cmd.Output()
	if err != nil {
		s.State = "unreachable"
		s.Detail = "SSH status failed; check host trust, restricted account and connectivity"
		return s
	}
	if len(out) > 1024*1024 {
		s.State = "error"
		s.Detail = "Oversized node response"
		return s
	}
	s.CheckedAt = time.Now().UTC()
	return parseStatus(out, s)
}

// parseStatus rejects malformed responses and derives activity from handshake age.
// A recent handshake is evidence of activity, not proof of working Internet egress.
func parseStatus(out []byte, s Status) Status {
	var observed struct {
		InterfaceUp   *bool  `json:"interface_up"`
		ServiceActive *bool  `json:"service_active"`
		PublicKey     string `json:"public_key"`
		ListenPort    int    `json:"listen_port"`
		Peers         []Peer `json:"peers"`
	}
	dec := json.NewDecoder(strings.NewReader(string(out)))
	if err := dec.Decode(&observed); err != nil {
		s.State = "error"
		s.Detail = "Invalid node status response"
		return s
	}
	var extra any
	if dec.Decode(&extra) != io.EOF {
		s.State = "error"
		s.Detail = "Invalid trailing node response"
		return s
	}
	if observed.InterfaceUp == nil || observed.ServiceActive == nil || observed.Peers == nil ||
		observed.ListenPort < 0 || observed.ListenPort > 65535 ||
		(*observed.InterfaceUp && (!wireguard.ValidKey(observed.PublicKey) || observed.ListenPort == 0)) {
		s.State = "error"
		s.Detail = "Incomplete or invalid node status response"
		return s
	}
	for _, peer := range observed.Peers {
		if !wireguard.ValidKey(peer.PublicKey) || peer.LatestHandshake < 0 {
			s.State = "error"
			s.Detail = "Invalid peer status response"
			return s
		}
	}
	s.Observed = true
	s.InterfaceUp = *observed.InterfaceUp
	s.ServiceActive = *observed.ServiceActive
	s.PublicKey = observed.PublicKey
	s.ListenPort = observed.ListenPort
	s.Peers = observed.Peers
	s.PeerCount = len(s.Peers)
	s.State = "degraded"
	s.Detail = "SSH reachable; WireGuard interface or service is down"
	if s.InterfaceUp && s.ServiceActive && s.PublicKey != "" && s.ListenPort > 0 {
		s.State = "operational"
		s.Detail = "WireGuard interface and service running; verify peer traffic separately"
	}
	for i := range s.Peers {
		p := &s.Peers[i]
		if p.LatestHandshake > s.LatestHandshake {
			s.LatestHandshake = p.LatestHandshake
		}
		p.Activity = "never seen"
		if p.LatestHandshake > 0 {
			p.Activity = "inactive"
			age := s.CheckedAt.Unix() - p.LatestHandshake
			if age >= 0 && age <= 180 {
				p.Activity = "active recently"
			}
		}
	}
	return s
}
