//go:build windows

package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"os"
	"path/filepath"
	"regexp"
	"sync"
	"time"
)

// stored is what the app keeps between runs, in %LOCALAPPDATA%\SismulNet\desktop.
// Configs (with private keys) stay in that per-user folder, like a downloaded .conf.
type stored struct {
	Email    string   `json:"email"`
	Cookie   string   `json:"cookie"`
	Selected string   `json:"selected"`
	Active   string   `json:"active"` // region of the tunnel this app installed
	Regions  []region `json:"regions"`
}

// view is what the window shows; the page polls it every second.
type view struct {
	SignedIn     bool     `json:"signed_in"`
	Email        string   `json:"email"`
	Phase        string   `json:"phase"` // off, connecting, on, error
	Region       string   `json:"region"`
	RegionName   string   `json:"region_name"`
	Selected     string   `json:"selected"`
	Regions      []region `json:"regions"`
	Fallback     string   `json:"fallback"`
	Note         string   `json:"note"`
	HandshakeAgo int64    `json:"handshake_ago"` // seconds, -1 if none yet
	Rx           int64    `json:"rx"`
	Tx           int64    `json:"tx"`
	WireGuard    bool     `json:"wireguard"`
}

type controller struct {
	mu    sync.Mutex
	dir   string
	api   *api
	wg    wireguard
	st    stored
	v     view
	busy  bool
	upAt  time.Time
	probe time.Time // when probing for a handshake began; zero when not probing
	gw    string    // node gateway inside the tunnel, e.g. 10.8.2.1
}

func newController(dir string, a *api, wg wireguard) *controller {
	c := &controller{dir: dir, api: a, wg: wg}
	os.MkdirAll(filepath.Join(dir, "configs"), 0o700)
	if b, err := os.ReadFile(filepath.Join(dir, "state.json")); err == nil {
		json.Unmarshal(b, &c.st)
	}
	c.v = view{Phase: "off", HandshakeAgo: -1, WireGuard: wg.Installed()}
	// A tunnel left running by an earlier session is picked up again.
	if c.st.Active != "" && wg.Running() {
		c.v.Phase, c.v.Region, c.v.RegionName = "on", c.st.Active, c.regionName(c.st.Active)
		c.upAt = time.Now()
		c.gw = gatewayOf(c.readConfig(c.st.Active))
	}
	go c.monitor()
	return c
}

func (c *controller) save() {
	b, _ := json.MarshalIndent(c.st, "", " ")
	os.WriteFile(filepath.Join(c.dir, "state.json"), b, 0o600)
}

func (c *controller) configPath(id string) string {
	return filepath.Join(c.dir, "configs", id+".conf")
}

func (c *controller) readConfig(id string) string {
	b, _ := os.ReadFile(c.configPath(id))
	return string(b)
}

func (c *controller) regionName(id string) string {
	for _, r := range c.st.Regions {
		if r.ID == id {
			return r.Name
		}
	}
	return id
}

// fallbackFor picks Auckland, or the first other region when Auckland is the primary.
func (c *controller) fallbackFor(primary string) *region {
	for _, r := range c.st.Regions {
		if r.ID == "akl-1" && r.ID != primary {
			return &r
		}
	}
	for _, r := range c.st.Regions {
		if r.ID != primary {
			return &r
		}
	}
	return nil
}

// View returns a snapshot for the window.
func (c *controller) View() view {
	c.mu.Lock()
	defer c.mu.Unlock()
	v := c.v
	v.SignedIn = c.st.Cookie != "" || c.haveAnyConfig()
	v.Email, v.Selected, v.Regions = c.st.Email, c.st.Selected, c.st.Regions
	if fb := c.fallbackFor(c.st.Selected); fb != nil {
		v.Fallback = fb.Name
	}
	v.WireGuard = c.wg.Installed()
	return v
}

func (c *controller) haveAnyConfig() bool {
	m, _ := filepath.Glob(filepath.Join(c.dir, "configs", "*.conf"))
	return len(m) > 0
}

// Login signs in and loads the regions.
func (c *controller) Login(email, password string) error {
	cookie, err := c.api.login(email, password)
	if errors.Is(err, errCredentials) {
		return fmt.Errorf("Email atau kata sandi salah.")
	}
	if errors.Is(err, errRateLimited) {
		return fmt.Errorf("Terlalu banyak percobaan. Tunggu 15 menit.")
	}
	if err != nil {
		return fmt.Errorf("Server tidak bisa dihubungi: %v", err)
	}
	s, err := c.api.session(cookie)
	if err != nil {
		return fmt.Errorf("Sesi tidak bisa dibuka: %v", err)
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.st.Email, c.st.Cookie, c.st.Regions = s.Email, cookie, s.Regions
	if c.st.Selected == "" && len(s.Regions) > 0 {
		c.st.Selected = s.Regions[0].ID
		for _, r := range s.Regions {
			if r.ID == "tyo-1" {
				c.st.Selected = r.ID
			}
		}
	}
	c.save()
	return nil
}

// Select chooses a region; when connected, the tunnel moves there at once.
func (c *controller) Select(id string) {
	c.mu.Lock()
	if id == c.st.Selected || c.regionName(id) == id {
		c.mu.Unlock()
		return
	}
	c.st.Selected = id
	c.save()
	reconnect := c.v.Phase == "on" || c.v.Phase == "error"
	c.mu.Unlock()
	if reconnect {
		c.Connect()
	}
}

// Toggle connects when off and disconnects when on.
func (c *controller) Toggle() {
	c.mu.Lock()
	phase := c.v.Phase
	c.mu.Unlock()
	if phase == "on" || phase == "connecting" {
		c.Disconnect()
		return
	}
	c.Connect()
}

func (c *controller) Connect() {
	c.mu.Lock()
	if c.busy {
		c.mu.Unlock()
		return
	}
	c.busy = true
	region := c.st.Selected
	c.v.Phase, c.v.Note, c.v.Region, c.v.RegionName = "connecting", "", region, c.regionName(region)
	c.mu.Unlock()
	go func() {
		err := c.connect(region, "")
		c.mu.Lock()
		c.busy = false
		if err != nil {
			c.v.Phase, c.v.Note = "error", err.Error()
		}
		c.mu.Unlock()
	}()
}

func (c *controller) connect(region, note string) error {
	if !c.wg.Installed() {
		return fmt.Errorf("WireGuard untuk Windows belum terpasang. Pasang dari wireguard.com/install, lalu buka aplikasi ini lagi.")
	}
	if err := c.ensureConfig(region, false); err != nil {
		return err
	}
	// The spare region's device is created up front, so failover works without a session.
	c.mu.Lock()
	fb := c.fallbackFor(region)
	c.mu.Unlock()
	if fb != nil {
		c.ensureConfig(fb.ID, true)
	}
	return c.up(region, note)
}

// ensureConfig creates the device for a region on first use and keeps its config.
func (c *controller) ensureConfig(id string, spare bool) error {
	if _, err := os.Stat(c.configPath(id)); err == nil {
		return nil
	}
	c.mu.Lock()
	cookie, name := c.st.Cookie, c.regionName(id)
	c.mu.Unlock()
	if cookie == "" {
		return fmt.Errorf("Sesi berakhir. Keluar lalu masuk lagi untuk membuat perangkat di %s.", name)
	}
	s, err := c.api.session(cookie)
	if errors.Is(err, errSignedOut) {
		return fmt.Errorf("Sesi berakhir. Keluar lalu masuk lagi untuk membuat perangkat di %s.", name)
	}
	if err != nil {
		return fmt.Errorf("Server tidak bisa dihubungi: %v", err)
	}
	device := "PC " + name
	if spare {
		device += " (cadangan)"
	}
	config, err := c.api.createDevice(cookie, s.CSRF, id, device)
	if err != nil {
		return fmt.Errorf("Perangkat tidak bisa dibuat di %s: %v", name, err)
	}
	return os.WriteFile(c.configPath(id), []byte(config), 0o600)
}

// up replaces the running tunnel with the region's config.
func (c *controller) up(region, note string) error {
	config := c.readConfig(region)
	if config == "" {
		return fmt.Errorf("Konfigurasi %s tidak ada.", c.regionName(region))
	}
	// WireGuard names the tunnel after the file, so the active config is always sismulnet.conf.
	active := filepath.Join(c.dir, tunnelName+".conf")
	if err := os.WriteFile(active, []byte(config), 0o600); err != nil {
		return err
	}
	c.wg.Down()
	if err := c.wg.Up(active); err != nil {
		return fmt.Errorf("Tunnel gagal dinyalakan: %v", err)
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.st.Active = region
	c.save()
	c.upAt, c.probe, c.gw = time.Now(), time.Time{}, gatewayOf(config)
	c.v.Phase, c.v.Region, c.v.RegionName, c.v.Note = "on", region, c.regionName(region), note
	c.v.HandshakeAgo, c.v.Rx, c.v.Tx = -1, 0, 0
	return nil
}

func (c *controller) Disconnect() {
	c.wg.Down()
	c.mu.Lock()
	defer c.mu.Unlock()
	c.st.Active = ""
	c.save()
	c.v.Phase, c.v.Note, c.v.HandshakeAgo, c.v.Rx, c.v.Tx = "off", "", -1, 0, 0
	os.Remove(filepath.Join(c.dir, tunnelName+".conf"))
}

// Reset forgets the stored configs; the next connect creates new devices.
func (c *controller) Reset() {
	c.Disconnect()
	files, _ := filepath.Glob(filepath.Join(c.dir, "configs", "*.conf"))
	for _, f := range files {
		os.Remove(f)
	}
}

// Logout disconnects and removes the session and the configs from this PC. The devices
// stay in the dashboard until they are revoked there.
func (c *controller) Logout() {
	c.Reset()
	c.mu.Lock()
	defer c.mu.Unlock()
	c.st = stored{}
	c.save()
}

// monitor mirrors the Android app: every 3 s it reads the handshake. WireGuard renews the
// handshake only while traffic flows, so an old handshake may just mean an idle PC. When
// it gets old (none 15 s after connecting, or older than the 2-minute rekey plus slack),
// small probes go to the node's gateway through the tunnel to force a new handshake. Only
// 30 s of probing without one means the region is not answering: then move to the spare.
func (c *controller) monitor() {
	for range time.Tick(3 * time.Second) {
		c.mu.Lock()
		on := c.v.Phase == "on" && !c.busy
		c.mu.Unlock()
		if !on {
			continue
		}
		hs, rx, tx, err := c.wg.Stats()
		now := time.Now()
		c.mu.Lock()
		if err == nil {
			c.v.Rx, c.v.Tx = rx, tx
			c.v.HandshakeAgo = -1
			if !hs.IsZero() {
				c.v.HandshakeAgo = int64(now.Sub(hs).Seconds())
			}
		}
		var stale bool
		if hs.IsZero() {
			stale = now.Sub(c.upAt) > 15*time.Second
		} else {
			stale = now.Sub(hs) > 135*time.Second
		}
		if !stale {
			c.probe = time.Time{}
			c.mu.Unlock()
			continue
		}
		if c.probe.IsZero() || hs.After(c.probe) {
			c.probe = now
		}
		gw, probing, region, selected := c.gw, now.Sub(c.probe), c.v.Region, c.st.Selected
		c.mu.Unlock()
		sendProbe(gw)
		if probing < 30*time.Second {
			continue
		}
		c.mu.Lock()
		fb := c.fallbackFor(region)
		name := c.regionName(region)
		c.mu.Unlock()
		if fb != nil && region == selected {
			if _, err := os.Stat(c.configPath(fb.ID)); err == nil {
				c.mu.Lock()
				c.busy = true
				c.mu.Unlock()
				err := c.up(fb.ID, fmt.Sprintf("%s tidak merespons, dialihkan ke %s", name, fb.Name))
				c.mu.Lock()
				c.busy = false
				if err != nil {
					c.v.Phase, c.v.Note = "error", err.Error()
				}
				c.mu.Unlock()
				continue
			}
		}
		c.mu.Lock()
		c.v.Phase, c.v.Note = "error", fmt.Sprintf("Server %s tidak merespons", name)
		c.mu.Unlock()
	}
}

var addressLine = regexp.MustCompile(`(?m)^\s*Address\s*=\s*([0-9.]+)`)

// gatewayOf turns the config's Address (e.g. 10.8.2.3/32) into the node gateway 10.8.2.1.
func gatewayOf(config string) string {
	m := addressLine.FindStringSubmatch(config)
	if m == nil {
		return ""
	}
	a, err := netip.ParseAddr(m[1])
	if err != nil || !a.Is4() {
		return ""
	}
	b := a.As4()
	b[3] = 1
	return netip.AddrFrom4(b).String()
}

// sendProbe sends one byte to the discard port of the gateway; its only job is to make
// WireGuard handshake.
func sendProbe(gw string) {
	if gw == "" {
		return
	}
	if conn, err := net.Dial("udp", net.JoinHostPort(gw, "9")); err == nil {
		conn.Write([]byte{0})
		conn.Close()
	}
}
