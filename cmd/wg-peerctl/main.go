// Command wg-peerctl is the node-side helper behind SismulNet's restricted SSH
// accounts. It talks to the kernel WireGuard interface through wgctrl (netlink),
// so no shell command is ever built from request data, and it never prints private
// keys.
//
// The binary is installed with only the CAP_NET_ADMIN file capability and is
// executable only by the SismulNet accounts. It is not run through sudo.
//
//	wg-peerctl status    public interface and peer observations as JSON
//	wg-peerctl manage    one JSON request on stdin: add, remove or remove-drift
//	wg-peerctl restore   re-apply owned peers after the interface is recreated
//
// Trust boundary: requests come from the control plane over SSH. The helper still
// enforces its own rules: it only changes peers it owns, never the node key, the
// gateway (.1), the reserved management address (.2) or keys listed as protected.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/netip"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"golang.zx2c4.com/wireguard/wgctrl"
	"golang.zx2c4.com/wireguard/wgctrl/wgtypes"

	"github.com/Elvand-Lie/sismul-net/internal/wireguard"
)

const (
	interfaceName = "wg0"
	stateDir      = "/var/lib/sismulnet-peers"
	protectedPath = "/etc/sismulnet/protected-peers"
	manageUser    = "sismul-manage"
	statusUser    = "sismul-status"
	maxRequest    = 4096
)

// rejection is a stable error code returned to the control plane as JSON.
type rejection string

func (r rejection) Error() string { return string(r) }

const (
	errInvalid      rejection = "invalid_request"
	errAddress      rejection = "protected_address"
	errNodeKey      rejection = "protected_key"
	errProtected    rejection = "protected_peer"
	errUnmanaged    rejection = "unmanaged_peer"
	errOwnership    rejection = "ownership_mismatch"
	errConflict     rejection = "address_conflict"
	errManaged      rejection = "managed_peer"
	errVerification rejection = "verification_failed"
	errNode         rejection = "node_operation_failed"
)

type request struct {
	Operation string `json:"operation"`
	PublicKey string `json:"public_key"`
	Address   string `json:"address"`
}

// ownedPeer is a peer this helper created. Present=false is kept as a tombstone so
// a remove whose acknowledgement was lost can be retried safely.
type ownedPeer struct {
	Address string `json:"address"`
	Present bool   `json:"present"`
}

type peerState struct {
	Peers map[string]ownedPeer `json:"peers"`
}

// wgClient is the part of *wgctrl.Client the helper uses; tests supply a fake.
type wgClient interface {
	Device(name string) (*wgtypes.Device, error)
	ConfigureDevice(name string, cfg wgtypes.Config) error
}

type helper struct {
	client    wgClient
	subnet    netip.Prefix
	protected map[string]bool
	statePath string
}

func main() {
	operation := ""
	if len(os.Args) == 2 {
		operation = os.Args[1]
	}
	caller := callerName()
	var err error
	switch {
	case operation == "status" && allowed(caller, statusUser, manageUser):
		err = printStatus()
	case operation == "manage" && allowed(caller, manageUser):
		err = runManage(os.Stdin)
	case operation == "restore" && allowed(caller, manageUser):
		err = runRestore()
	default:
		err = errInvalid
	}
	if err != nil {
		var code rejection
		if !errors.As(err, &code) {
			code = errNode
		}
		json.NewEncoder(os.Stdout).Encode(map[string]any{"ok": false, "error": code})
		os.Exit(1)
	}
}

func callerName() string {
	u, err := user.LookupId(strconv.Itoa(os.Getuid()))
	if err != nil {
		return ""
	}
	return u.Username
}

func allowed(caller string, names ...string) bool {
	return caller == "root" || slices.Contains(names, caller)
}

// newHelper opens netlink and reads the node's subnet from wg0's IPv4 address.
func newHelper() (*helper, *wgctrl.Client, error) {
	client, err := wgctrl.New()
	if err != nil {
		return nil, nil, err
	}
	subnet, err := interfaceSubnet()
	if err != nil {
		client.Close()
		return nil, nil, err
	}
	protected, err := readProtected(protectedPath)
	if err != nil {
		client.Close()
		return nil, nil, err
	}
	return &helper{client: client, subnet: subnet, protected: protected, statePath: filepath.Join(stateDir, "peers.json")}, client, nil
}

func interfaceSubnet() (netip.Prefix, error) {
	link, err := net.InterfaceByName(interfaceName)
	if err != nil {
		return netip.Prefix{}, err
	}
	addrs, err := link.Addrs()
	if err != nil {
		return netip.Prefix{}, err
	}
	for _, a := range addrs {
		if p, err := netip.ParsePrefix(a.String()); err == nil && p.Addr().Is4() {
			if subnet := p.Masked(); wireguard.ValidSubnet(subnet) {
				return subnet, nil
			}
		}
	}
	return netip.Prefix{}, errors.New("wg0 has no 10.8.x.1/24 address")
}

// readProtected lists keys that must never be changed, one per line. The installer
// writes the static peers from wg0.conf here (for example the management peer).
func readProtected(path string) (map[string]bool, error) {
	keys := map[string]bool{}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return keys, nil
	}
	if err != nil {
		return nil, err
	}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if !wireguard.ValidKey(line) {
			return nil, errors.New("invalid protected key")
		}
		keys[line] = true
	}
	return keys, nil
}

func runManage(stdin io.Reader) error {
	raw, err := io.ReadAll(io.LimitReader(stdin, maxRequest+1))
	if err != nil || len(raw) > maxRequest {
		return errInvalid
	}
	req, err := parseRequest(raw)
	if err != nil {
		return err
	}
	h, client, err := newHelper()
	if err != nil {
		return err
	}
	defer client.Close()
	unlock, err := lockState(filepath.Join(stateDir, "lock"))
	if err != nil {
		return err
	}
	defer unlock()
	if err = h.manage(req); err != nil {
		return err
	}
	return json.NewEncoder(os.Stdout).Encode(map[string]bool{"ok": true})
}

func runRestore() error {
	h, client, err := newHelper()
	if err != nil {
		return err
	}
	defer client.Close()
	unlock, err := lockState(filepath.Join(stateDir, "lock"))
	if err != nil {
		return err
	}
	defer unlock()
	restored, err := h.restore()
	if err != nil {
		return err
	}
	return json.NewEncoder(os.Stdout).Encode(map[string]any{"ok": true, "restored": restored})
}

// parseRequest accepts exactly the documented fields and canonical keys.
func parseRequest(raw []byte) (request, error) {
	var req request
	decoder := json.NewDecoder(strings.NewReader(string(raw)))
	decoder.DisallowUnknownFields()
	if decoder.Decode(&req) != nil || decoder.More() {
		return req, errInvalid
	}
	if !wireguard.ValidKey(req.PublicKey) {
		return req, errInvalid
	}
	switch req.Operation {
	case "add", "remove":
		if _, err := netip.ParseAddr(req.Address); err != nil {
			return req, errInvalid
		}
	case "remove-drift":
		if req.Address != "" {
			return req, errInvalid
		}
	default:
		return req, errInvalid
	}
	return req, nil
}

// manage applies one request. Intent is persisted before the kernel is changed,
// and every change is read back before success is reported.
func (h *helper) manage(req request) error {
	device, err := h.client.Device(interfaceName)
	if err != nil {
		return errNode
	}
	if req.PublicKey == device.PublicKey.String() {
		return errNodeKey
	}
	if h.protected[req.PublicKey] {
		return errProtected
	}
	state, err := loadState(h.statePath)
	if err != nil {
		return err
	}
	runtime := runtimePeers(device)
	owned, isOwned := state.Peers[req.PublicKey]

	switch req.Operation {
	case "add":
		if !wireguard.ManagedAddress(h.subnet, req.Address) {
			return errAddress
		}
		if isOwned && owned.Address != req.Address {
			return errOwnership
		}
		if _, exists := runtime[req.PublicKey]; exists && !isOwned {
			return errUnmanaged
		}
		target := netip.MustParseAddr(req.Address)
		for key, prefixes := range runtime {
			if key != req.PublicKey && overlaps(prefixes, target) {
				return errConflict
			}
		}
		for key, p := range state.Peers {
			if key != req.PublicKey && p.Present && p.Address == req.Address {
				return errConflict
			}
		}
		state.Peers[req.PublicKey] = ownedPeer{Address: req.Address, Present: true}
		if err = saveState(h.statePath, state); err != nil {
			return err
		}
		if err = h.setPeer(req.PublicKey, req.Address); err != nil {
			return err
		}
		return h.verify(req.PublicKey, req.Address)

	case "remove":
		if !wireguard.ManagedAddress(h.subnet, req.Address) {
			return errAddress
		}
		if !isOwned {
			if _, exists := runtime[req.PublicKey]; exists {
				return errUnmanaged
			}
			return nil // A pending device revoked before its first apply has no peer.
		}
		if owned.Address != req.Address {
			return errOwnership
		}
		state.Peers[req.PublicKey] = ownedPeer{Address: owned.Address, Present: false}
		if err = saveState(h.statePath, state); err != nil {
			return err
		}
		return h.removePeer(req.PublicKey)

	default: // remove-drift: an administrator explicitly asked to delete an unmanaged peer.
		if isOwned && owned.Present {
			return errManaged
		}
		prefixes, exists := runtime[req.PublicKey]
		if !exists {
			return nil
		}
		gateway := h.subnet.Addr().Next()
		if overlaps(prefixes, gateway) || overlaps(prefixes, gateway.Next()) {
			return errAddress
		}
		return h.removePeer(req.PublicKey)
	}
}

// restore re-adds owned peers that are missing, e.g. after wg0 was recreated.
func (h *helper) restore() (int, error) {
	device, err := h.client.Device(interfaceName)
	if err != nil {
		return 0, errNode
	}
	state, err := loadState(h.statePath)
	if err != nil {
		return 0, err
	}
	runtime := runtimePeers(device)
	restored := 0
	for key, p := range state.Peers {
		if !p.Present || h.protected[key] || !wireguard.ManagedAddress(h.subnet, p.Address) {
			continue
		}
		if prefixes, ok := runtime[key]; ok && len(prefixes) == 1 && prefixes[0] == netip.PrefixFrom(netip.MustParseAddr(p.Address), 32) {
			continue
		}
		if err = h.setPeer(key, p.Address); err != nil {
			return restored, err
		}
		restored++
	}
	return restored, nil
}

func (h *helper) setPeer(key, address string) error {
	public, err := wgtypes.ParseKey(key)
	if err != nil {
		return errInvalid
	}
	ip := net.ParseIP(address).To4()
	cfg := wgtypes.Config{Peers: []wgtypes.PeerConfig{{
		PublicKey:         public,
		ReplaceAllowedIPs: true,
		AllowedIPs:        []net.IPNet{{IP: ip, Mask: net.CIDRMask(32, 32)}},
	}}}
	if h.client.ConfigureDevice(interfaceName, cfg) != nil {
		return errNode
	}
	return nil
}

func (h *helper) removePeer(key string) error {
	public, err := wgtypes.ParseKey(key)
	if err != nil {
		return errInvalid
	}
	cfg := wgtypes.Config{Peers: []wgtypes.PeerConfig{{PublicKey: public, Remove: true}}}
	if h.client.ConfigureDevice(interfaceName, cfg) != nil {
		return errNode
	}
	device, err := h.client.Device(interfaceName)
	if err != nil {
		return errNode
	}
	if _, exists := runtimePeers(device)[key]; exists {
		return errVerification
	}
	return nil
}

func (h *helper) verify(key, address string) error {
	device, err := h.client.Device(interfaceName)
	if err != nil {
		return errNode
	}
	prefixes := runtimePeers(device)[key]
	if len(prefixes) != 1 || prefixes[0] != netip.PrefixFrom(netip.MustParseAddr(address), 32) {
		return errVerification
	}
	return nil
}

func runtimePeers(device *wgtypes.Device) map[string][]netip.Prefix {
	peers := map[string][]netip.Prefix{}
	for _, p := range device.Peers {
		prefixes := []netip.Prefix{}
		for _, n := range p.AllowedIPs {
			if prefix, err := netip.ParsePrefix(n.String()); err == nil {
				prefixes = append(prefixes, prefix)
			}
		}
		peers[p.PublicKey.String()] = prefixes
	}
	return peers
}

func overlaps(prefixes []netip.Prefix, ip netip.Addr) bool {
	for _, p := range prefixes {
		if p.Contains(ip) {
			return true
		}
	}
	return false
}

func loadState(path string) (peerState, error) {
	state := peerState{Peers: map[string]ownedPeer{}}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return state, nil
	}
	if err != nil || json.Unmarshal(data, &state) != nil || state.Peers == nil {
		return state, errNode
	}
	return state, nil
}

// saveState replaces the file atomically so a crash leaves the old or new version.
func saveState(path string, state peerState) error {
	data, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return errNode
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".peers-*")
	if err != nil {
		return errNode
	}
	defer os.Remove(tmp.Name())
	_, err = tmp.Write(append(data, '\n'))
	if err == nil {
		err = tmp.Sync()
	}
	if closeErr := tmp.Close(); err == nil {
		err = closeErr
	}
	if err != nil || os.Rename(tmp.Name(), path) != nil {
		return errNode
	}
	return nil
}

// statusPeer matches the JSON the control plane's SSHDriver parses.
type statusPeer struct {
	PublicKey       string `json:"public_key"`
	LatestHandshake int64  `json:"latest_handshake"`
	ReceiveBytes    int64  `json:"receive_bytes"`
	TransmitBytes   int64  `json:"transmit_bytes"`
	AllowedIPs      string `json:"allowed_ips"`
}

func printStatus() error {
	service := exec.Command("/usr/bin/systemctl", "is-active", "--quiet", "wg-quick@"+interfaceName).Run() == nil
	out := map[string]any{"interface_up": false, "service_active": service, "public_key": "", "listen_port": 0, "peers": []statusPeer{}}
	link, err := net.InterfaceByName(interfaceName)
	if err != nil {
		return json.NewEncoder(os.Stdout).Encode(out) // A missing interface is reported as down.
	}
	client, err := wgctrl.New()
	if err != nil {
		return err
	}
	defer client.Close()
	device, err := client.Device(interfaceName)
	if err != nil {
		return err
	}
	peers := []statusPeer{}
	for _, p := range device.Peers {
		handshake := int64(0)
		if !p.LastHandshakeTime.IsZero() && p.LastHandshakeTime.After(time.Unix(0, 0)) {
			handshake = p.LastHandshakeTime.Unix()
		}
		ips := []string{}
		for _, n := range p.AllowedIPs {
			ips = append(ips, n.String())
		}
		peers = append(peers, statusPeer{p.PublicKey.String(), handshake, p.ReceiveBytes, p.TransmitBytes, strings.Join(ips, " ")})
	}
	out["interface_up"] = link.Flags&net.FlagUp != 0
	out["public_key"] = device.PublicKey.String()
	out["listen_port"] = device.ListenPort
	out["peers"] = peers
	if err = json.NewEncoder(os.Stdout).Encode(out); err != nil {
		return fmt.Errorf("write status: %w", err)
	}
	return nil
}
