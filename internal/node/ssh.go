package node

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/netip"
	"os/exec"
	"slices"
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
// Only the reconciler calls the mutating methods (single-writer per node).
type NodeDriver interface {
	Status(context.Context) Status
	ApplyPeer(context.Context, PeerConfig) error
	RemovePeer(context.Context, PeerConfig) error
	// RemoveDrift deletes an unmanaged peer after an explicit administrator request.
	RemoveDrift(ctx context.Context, publicKey string) error
}

// RejectedError is a deliberate refusal by the node's helper (for example a
// protected peer). Retrying the same request cannot succeed.
type RejectedError struct{ Code string }

func (e *RejectedError) Error() string { return "node rejected peer operation: " + e.Code }

// Refusals that describe the request, not a transient failure.
var permanentRejections = []string{"invalid_request", "protected_address", "protected_key", "protected_peer", "unmanaged_peer", "ownership_mismatch", "address_conflict", "managed_peer"}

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
	// Subnet is this node's tunnel /24; peers outside .3-.254 are never sent.
	Subnet netip.Prefix
}

func (d SSHDriver) ApplyPeer(ctx context.Context, p PeerConfig) error {
	if !wireguard.ValidKey(p.PublicKey) || !wireguard.ManagedAddress(d.Subnet, p.Address) {
		return errors.New("invalid managed peer")
	}
	return d.manage(ctx, managementRequest{"add", p.PublicKey, p.Address})
}

func (d SSHDriver) RemovePeer(ctx context.Context, p PeerConfig) error {
	if !wireguard.ValidKey(p.PublicKey) || !wireguard.ManagedAddress(d.Subnet, p.Address) {
		return errors.New("invalid managed peer")
	}
	return d.manage(ctx, managementRequest{"remove", p.PublicKey, p.Address})
}

func (d SSHDriver) RemoveDrift(ctx context.Context, publicKey string) error {
	if !wireguard.ValidKey(publicKey) {
		return errors.New("invalid drift peer")
	}
	return d.manage(ctx, managementRequest{Operation: "remove-drift", PublicKey: publicKey})
}

type managementRequest struct {
	Operation string `json:"operation"`
	PublicKey string `json:"public_key"`
	Address   string `json:"address"`
}

// manage sends validated JSON on stdin to a fixed forced command, never a shell string.
func (d SSHDriver) manage(ctx context.Context, request managementRequest) error {
	if d.ManagementTarget == "" || d.ManagementConfigFile == "" {
		return errors.New("management SSH is not configured")
	}
	if !validAlias(d.ManagementTarget) {
		return errors.New("invalid management SSH alias")
	}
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
		if slices.Contains(permanentRejections, reply.Error) {
			return &RejectedError{reply.Error}
		}
		if reply.Error == "verification_failed" || reply.Error == "node_operation_failed" {
			return errors.New("node could not complete the operation: " + reply.Error)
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

// validAlias restricts SSH targets to config aliases, so a target can never be
// parsed as an ssh option or carry shell syntax.
func validAlias(alias string) bool {
	if alias == "" || strings.HasPrefix(alias, "-") {
		return false
	}
	for _, c := range alias {
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '-' || c == '_' || c == '.') {
			return false
		}
	}
	return true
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
	if !validAlias(d.Target) {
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
