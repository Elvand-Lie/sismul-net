package main

import (
	"database/sql"
	"encoding/base64"
	"errors"
	"html/template"
	"log"
	"net/http"
	"net/netip"
	"strconv"

	"github.com/gin-gonic/gin"
	qrcode "github.com/skip2/go-qrcode"

	"github.com/Elvand-Lie/sismul-net/internal/node"
	"github.com/Elvand-Lie/sismul-net/internal/store"
	"github.com/Elvand-Lie/sismul-net/internal/wireguard"
)

// regionView joins a node's desired metadata with its latest observation.
type regionView struct {
	Node     store.Node
	Status   node.Status
	Summary  store.NodeSummary
	Settings regionSettings
}

type dashboardStats struct {
	Devices, Active, Pending, Revoking, Live  int
	Nodes, Operational, Failing, Drift, Users int
}

type lifecycleStep struct{ Name, Class string }

// nodeStatus prefers the reconciler's recent observation, so page views and polling
// do not open extra SSH sessions to the node.
func (a *webApp) nodeStatus(c *gin.Context, id string) node.Status {
	if w := a.workers[id]; w != nil {
		if s, ok := w.Observed(w.FreshFor()); ok {
			return s
		}
	}
	if d := a.drivers[id]; d != nil {
		return d.Status(c.Request.Context())
	}
	return node.Status{Name: id, State: "unconfigured", Detail: "No driver configured"}
}

func (a *webApp) regions(c *gin.Context) ([]regionView, error) {
	nodes, err := a.store.Nodes(c.Request.Context())
	if err != nil {
		return nil, err
	}
	summaries, err := a.store.NodeSummaries(c.Request.Context())
	if err != nil {
		return nil, err
	}
	result := []regionView{}
	for _, n := range nodes {
		result = append(result, regionView{Node: n, Status: a.nodeStatus(c, n.ID), Summary: summaries[n.ID], Settings: a.settings[n.ID]})
	}
	return result, nil
}

// ownedDevices returns the caller's devices; admins see every device.
func (a *webApp) ownedDevices(c *gin.Context) ([]store.Device, error) {
	s := a.session(c)
	owner := s.User.ID
	if s.User.IsAdmin() {
		owner = 0
	}
	return a.store.Devices(c.Request.Context(), owner)
}

func deviceStats(devices []store.Device) dashboardStats {
	var st dashboardStats
	for _, d := range devices {
		switch d.State {
		case "active":
			st.Active++
		case "pending":
			st.Pending++
		case "revoking":
			st.Revoking++
		}
		if d.State != "revoked" {
			st.Devices++
		}
		if d.Activity() == "active recently" {
			st.Live++
		}
	}
	return st
}

func (a *webApp) dashboard(c *gin.Context) {
	devices, err := a.ownedDevices(c)
	if err != nil {
		a.renderError(c, http.StatusServiceUnavailable, "Daftar perangkat tidak bisa dimuat.")
		return
	}
	regions, err := a.regions(c)
	if err != nil {
		a.renderError(c, http.StatusServiceUnavailable, "Daftar wilayah tidak bisa dimuat.")
		return
	}
	// Statistics cover every device; only the table is filtered and paged.
	filter := readFilter(c)
	shown, page := filterDevices(devices, filter)
	filter.Page = page.Number
	a.render(c, http.StatusOK, "dashboard", view{Title: "Dasbor", Active: "dashboard", Devices: shown, Filter: filter, Page: page, Regions: regions, Map: buildRegionMap(regions), Stats: deviceStats(devices)})
}

func (a *webApp) deviceTable(c *gin.Context) {
	devices, err := a.ownedDevices(c)
	if err != nil {
		c.Status(http.StatusServiceUnavailable)
		return
	}
	filter := readFilter(c)
	shown, page := filterDevices(devices, filter)
	filter.Page = page.Number
	// A search or page change (not the table's own polling) updates the address bar,
	// so the filtered page can be bookmarked or reloaded.
	if c.GetHeader("HX-Request") == "true" && c.GetHeader("HX-Trigger") != "device-table" {
		c.Header("HX-Replace-Url", "/?"+string(filter.Encode()))
	}
	a.fragment(c, "device-table", view{Devices: shown, Filter: filter, Page: page})
}

func (a *webApp) newDevice(c *gin.Context) {
	a.renderNewDevice(c, http.StatusOK, "", map[string]string{"kind": "laptop", "tunnel": "full"})
}

func (a *webApp) renderNewDevice(c *gin.Context, code int, message string, form map[string]string) {
	regions, err := a.regions(c)
	if err != nil {
		a.renderError(c, http.StatusServiceUnavailable, "Daftar wilayah tidak bisa dimuat.")
		return
	}
	if form["region"] == "" {
		for _, r := range regions {
			if r.Node.Accepting {
				form["region"] = r.Node.ID
				break
			}
		}
	}
	a.render(c, code, "device_new", view{Title: "Tambah perangkat", Active: "new", Regions: regions, Kinds: store.DeviceKinds, Form: form, Error: message})
}

// createDevice commits a pending peer and returns the client configuration exactly once.
// The private key exists only in this response; SQL stores the public key only.
func (a *webApp) createDevice(c *gin.Context) {
	s := a.session(c)
	name, kind, region := c.PostForm("name"), c.PostForm("kind"), c.PostForm("region")
	form := map[string]string{"name": name, "kind": kind, "region": region, "tunnel": c.PostForm("tunnel")}
	if a.drivers[region] == nil {
		a.renderNewDevice(c, http.StatusBadRequest, "Pilih wilayah yang tersedia.", form)
		return
	}
	tunnel := a.tunnel(region, form["tunnel"] == "full")
	request := store.NewDevice{OwnerID: s.User.ID, Name: name, Kind: kind, NodeID: region, FullTunnel: tunnel.Full}
	d, config, err := a.store.Create(c.Request.Context(), request, generator(tunnel))
	if errors.Is(err, store.ErrInvalid) {
		a.renderNewDevice(c, http.StatusBadRequest, "Nama, jenis perangkat, atau wilayah tidak valid.", form)
		return
	}
	if errors.Is(err, store.ErrClosed) {
		a.renderNewDevice(c, http.StatusBadRequest, "Wilayah ini sedang tidak menerima perangkat baru. Pilih wilayah lain.", form)
		return
	}
	if errors.Is(err, store.ErrFull) {
		a.renderNewDevice(c, http.StatusBadRequest, "Tidak ada alamat VPN yang tersisa di wilayah ini.", form)
		return
	}
	if err != nil {
		log.Printf("create device: %v", err)
		a.renderError(c, http.StatusServiceUnavailable, "Perangkat gagal disimpan sehingga konfigurasi belum dibuat.")
		return
	}
	d.OwnerEmail = s.User.Email
	a.renderCreated(c, d, config, "")
}

// tunnel builds the client tunnel options for a region. A full tunnel is only
// offered where the node actually forwards to the Internet.
func (a *webApp) tunnel(region string, full bool) wireguard.Tunnel {
	settings := a.settings[region]
	return wireguard.Tunnel{Full: settings.Egress && full, DNS: settings.DNS, MTU: settings.MTU}
}

func generator(tunnel wireguard.Tunnel) func(store.Node, string) (string, string, error) {
	return func(n store.Node, address string) (string, string, error) {
		subnet, err := netip.ParsePrefix(n.Subnet)
		if err != nil {
			return "", "", err
		}
		return wireguard.Generate(n.Endpoint, n.PublicKey, subnet, address, tunnel)
	}
}

// renderCreated shows a new configuration exactly once.
func (a *webApp) renderCreated(c *gin.Context, d store.Device, config, notice string) {
	v := view{Title: "Perangkat dibuat", Active: "new", Device: d, Steps: lifecycle(d.State), Config: config, Simulated: a.settings[d.NodeID].Simulated, Notice: notice}
	// The QR code is built in memory and embedded as a data URL: it is never
	// written to disk, cached, logged or exposed through a separate URL.
	if png, err := qrcode.Encode(config, qrcode.Medium, 320); err == nil {
		v.QRCode = template.URL("data:image/png;base64," + base64.StdEncoding.EncodeToString(png))
	}
	c.Header("X-Sismulnet-Device-ID", strconv.FormatInt(d.ID, 10))
	a.render(c, http.StatusOK, "device_created", v)
	a.wake(d.NodeID)
}

// regenerateDevice issues a new key and configuration for a lost one and revokes
// the old peer. The private key is never stored, so the old file cannot be re-sent.
func (a *webApp) regenerateDevice(c *gin.Context) {
	d, ok := a.visibleDevice(c)
	if !ok {
		return
	}
	s := a.session(c)
	if d.OwnerID != s.User.ID {
		// An admin may revoke, but must not receive another user's private key.
		a.renderError(c, http.StatusForbidden, "Hanya pemilik perangkat yang dapat membuat konfigurasi baru.")
		return
	}
	tunnel := a.tunnel(d.NodeID, d.FullTunnel)
	next, config, err := a.store.Regenerate(c.Request.Context(), d.ID, s.User.ID, tunnel.Full, generator(tunnel))
	switch {
	case errors.Is(err, store.ErrInvalid):
		a.renderError(c, http.StatusConflict, "Konfigurasi baru hanya bisa dibuat untuk perangkat yang masih aktif atau menunggu.")
		return
	case errors.Is(err, store.ErrFull):
		a.renderError(c, http.StatusConflict, "Tidak ada alamat VPN yang tersisa di wilayah ini.")
		return
	case errors.Is(err, sql.ErrNoRows):
		a.renderError(c, http.StatusNotFound, "Perangkat tidak ditemukan.")
		return
	case err != nil:
		log.Printf("regenerate device: %v", err)
		a.renderError(c, http.StatusServiceUnavailable, "Konfigurasi baru gagal dibuat. Konfigurasi lama tidak diubah.")
		return
	}
	next.OwnerEmail = s.User.Email
	a.renderCreated(c, next, config, "Konfigurasi lama sedang dicabut dari node. Gunakan konfigurasi baru di bawah ini.")
}

// visibleDevice enforces ownership; other users' devices look like missing pages.
func (a *webApp) visibleDevice(c *gin.Context) (store.Device, bool) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		a.renderError(c, http.StatusNotFound, "Perangkat tidak ditemukan.")
		return store.Device{}, false
	}
	d, err := a.store.Device(c.Request.Context(), id)
	s := a.session(c)
	if errors.Is(err, sql.ErrNoRows) || err == nil && d.OwnerID != s.User.ID && !s.User.IsAdmin() {
		a.renderError(c, http.StatusNotFound, "Perangkat tidak ditemukan.")
		return store.Device{}, false
	}
	if err != nil {
		a.renderError(c, http.StatusServiceUnavailable, "Data perangkat tidak bisa dimuat.")
		return store.Device{}, false
	}
	return d, true
}

func (a *webApp) deviceView(c *gin.Context, d store.Device) (view, error) {
	history, err := a.store.History(c.Request.Context(), d.ID)
	return view{Title: d.Name, Device: d, History: history, Steps: lifecycle(d.State), Simulated: a.settings[d.NodeID].Simulated}, err
}

func (a *webApp) deviceDetail(c *gin.Context) {
	d, ok := a.visibleDevice(c)
	if !ok {
		return
	}
	v, err := a.deviceView(c, d)
	if err != nil {
		a.renderError(c, http.StatusServiceUnavailable, "Riwayat status perangkat tidak bisa dimuat.")
		return
	}
	a.render(c, http.StatusOK, "device_detail", v)
}

// deviceStatus is polled by HTMX while the device is pending or revoking.
func (a *webApp) deviceStatus(c *gin.Context) {
	d, ok := a.visibleDevice(c)
	if !ok {
		return
	}
	v, err := a.deviceView(c, d)
	if err != nil {
		c.Status(http.StatusServiceUnavailable)
		return
	}
	a.fragment(c, "device-status", v)
}

// revokeDevice only records "revoking"; the reconciler removes the peer and
// marks it revoked after the node confirms the key is gone.
func (a *webApp) revokeDevice(c *gin.Context) {
	d, ok := a.visibleDevice(c)
	if !ok {
		return
	}
	nodeID, _, err := a.store.Revoke(c.Request.Context(), d.ID, a.session(c).User.ID)
	if err != nil {
		a.renderError(c, http.StatusServiceUnavailable, "Permintaan pencabutan akses gagal disimpan.")
		return
	}
	a.wake(nodeID)
	if c.GetHeader("HX-Request") != "true" {
		c.Redirect(http.StatusSeeOther, "/devices/"+strconv.FormatInt(d.ID, 10))
		return
	}
	if d, err = a.store.Device(c.Request.Context(), d.ID); err != nil {
		c.Status(http.StatusServiceUnavailable)
		return
	}
	v, err := a.deviceView(c, d)
	if err != nil {
		c.Status(http.StatusServiceUnavailable)
		return
	}
	a.fragment(c, "device-status", v)
}

func (a *webApp) wake(nodeID string) {
	if w := a.workers[nodeID]; w != nil {
		w.Wake()
	}
}

// lifecycle marks the provisioning steps for the progress indicator.
func lifecycle(state string) []lifecycleStep {
	names := []string{"pending", "active", "revoking", "revoked"}
	current := 0
	for i, n := range names {
		if n == state {
			current = i
		}
	}
	steps := make([]lifecycleStep, len(names))
	for i, n := range names {
		class := "todo"
		if i < current {
			class = "done"
		} else if i == current {
			class = "current"
		}
		steps[i] = lifecycleStep{n, class}
	}
	return steps
}

// health is an unauthenticated readiness probe for the demo launcher. It exposes
// only node health and the server's public key, never peers or devices.
func (a *webApp) health(c *gin.Context) {
	nodes, err := a.store.Nodes(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"state": "database unavailable"})
		return
	}
	type nodeHealth struct {
		ID        string `json:"id"`
		State     string `json:"state"`
		Observed  bool   `json:"observed"`
		PublicKey string `json:"public_key,omitempty"`
		PeerCount int    `json:"peer_count"`
		Simulated bool   `json:"simulated"`
	}
	result := []nodeHealth{}
	overall := "operational"
	for _, n := range nodes {
		s := a.nodeStatus(c, n.ID)
		if s.State != "operational" {
			overall = "degraded"
		}
		result = append(result, nodeHealth{n.ID, s.State, s.Observed, s.PublicKey, s.PeerCount, a.settings[n.ID].Simulated})
	}
	c.JSON(http.StatusOK, gin.H{"state": overall, "database": "ok", "nodes": result})
}

func (a *webApp) apiNodes(c *gin.Context) {
	regions, err := a.regions(c)
	if err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "database unavailable"})
		return
	}
	statuses := []node.Status{}
	for _, r := range regions {
		statuses = append(statuses, r.Status)
	}
	c.JSON(http.StatusOK, statuses)
}
