package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"net/netip"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/Elvand-Lie/sismul-net/internal/node"
	"github.com/Elvand-Lie/sismul-net/internal/store"
	"github.com/Elvand-Lie/sismul-net/internal/wireguard"
)

// driftView lists peers on a node that no SismulNet record manages. They are shown
// for review and never removed automatically (a stale DB must not wipe a node).
type driftView struct {
	NodeID string
	Stale  bool
	Peers  []driftPeer
}

type driftPeer struct {
	node.Peer
	Protected bool // gateway or reserved management address: the node refuses removal
	Pending   bool // an administrator already requested removal
}

// topologyView positions the control plane and nodes for the architecture diagram.
type topologyView struct {
	Width int
	Nodes []topologyNode
}
type topologyNode struct {
	X               int
	ID, Label, Kind string
	Simulated       bool
}

// transferChart is a horizontal bar chart of per-device WireGuard byte counters.
type transferChart struct {
	Rows []transferRow
	Max  int64
}
type transferRow struct {
	Y                int
	Label            string
	DeviceID         int64
	Rx, Tx           int64
	RxWidth, TxWidth int
}

const chartBarWidth = 360

func buildTopology(regions []regionView) topologyView {
	n := max(len(regions), 1)
	t := topologyView{Width: max(n*230, 600)}
	for i, r := range regions {
		t.Nodes = append(t.Nodes, topologyNode{X: (2*i + 1) * t.Width / (2 * n), ID: r.Node.ID, Label: r.Node.Region, Kind: r.Status.State, Simulated: r.Settings.Simulated})
	}
	return t
}

func buildTransfer(devices []store.Device) transferChart {
	active := []store.Device{}
	for _, d := range devices {
		if d.State != "revoked" && d.RxBytes+d.TxBytes > 0 {
			active = append(active, d)
		}
	}
	slices.SortFunc(active, func(x, y store.Device) int {
		switch {
		case x.RxBytes+x.TxBytes > y.RxBytes+y.TxBytes:
			return -1
		case x.RxBytes+x.TxBytes < y.RxBytes+y.TxBytes:
			return 1
		}
		return 0
	})
	if len(active) > 8 {
		active = active[:8]
	}
	chart := transferChart{}
	for _, d := range active {
		chart.Max = max(chart.Max, d.RxBytes, d.TxBytes)
	}
	for i, d := range active {
		chart.Rows = append(chart.Rows, transferRow{
			Y: i * 44, Label: d.Name, DeviceID: d.ID, Rx: d.RxBytes, Tx: d.TxBytes,
			RxWidth: scale(d.RxBytes, chart.Max), TxWidth: scale(d.TxBytes, chart.Max),
		})
	}
	return chart
}

func scale(v, maximum int64) int {
	if maximum == 0 || v == 0 {
		return 0
	}
	return max(int(v*chartBarWidth/maximum), 2)
}

func (a *webApp) adminDashboard(c *gin.Context) {
	ctx := c.Request.Context()
	regions, err := a.regions(c)
	if err != nil {
		a.renderError(c, http.StatusServiceUnavailable, "Daftar node tidak bisa dimuat.")
		return
	}
	devices, err := a.store.Devices(ctx, 0)
	if err != nil {
		a.renderError(c, http.StatusServiceUnavailable, "Daftar perangkat tidak bisa dimuat.")
		return
	}
	users, err := a.store.Users(ctx)
	if err != nil {
		a.renderError(c, http.StatusServiceUnavailable, "Daftar pengguna tidak bisa dimuat.")
		return
	}
	audit, err := a.store.AuditLog(ctx, 12)
	if err != nil {
		a.renderError(c, http.StatusServiceUnavailable, "Log audit tidak bisa dimuat.")
		return
	}
	removals, err := a.store.DriftRemovals(ctx)
	if err != nil {
		a.renderError(c, http.StatusServiceUnavailable, "Permintaan penghapusan peer tidak bisa dimuat.")
		return
	}
	pending := map[string]bool{}
	for _, r := range removals {
		if r.State == "pending" {
			pending[r.NodeID+"|"+r.PublicKey] = true
		}
	}
	stats := deviceStats(devices)
	drift := []driftView{}
	for _, r := range regions {
		stats.Nodes++
		if r.Status.State == "operational" {
			stats.Operational++
		}
		stats.Failing += r.Summary.Failing
		var peers []node.Peer
		if json.Unmarshal([]byte(r.Node.Drift), &peers) == nil && len(peers) > 0 {
			view := driftView{NodeID: r.Node.ID, Stale: r.Node.LastError != ""}
			for _, p := range peers {
				protected := reservedPeer(r.Node.Subnet, p.AllowedIPs)
				// The management peer (.2) is expected on every node; only real strays count.
				if !protected {
					stats.Drift++
				}
				view.Peers = append(view.Peers, driftPeer{Peer: p, Protected: protected, Pending: pending[r.Node.ID+"|"+p.PublicKey]})
			}
			drift = append(drift, view)
		}
	}
	for _, u := range users {
		if u.Active {
			stats.Users++
		}
	}
	failing := []store.Device{}
	for _, d := range devices {
		if d.InProgress() && d.LastError != "" {
			failing = append(failing, d)
		}
	}
	notice, problem := a.adminNotice(c)
	a.render(c, http.StatusOK, "admin", view{
		Title: "Node dan peer", Active: "admin", Regions: regions, Topology: buildTopology(regions), Map: buildRegionMap(regions),
		Devices: failing, Drift: drift, Removals: removals, Transfer: buildTransfer(devices), Audit: audit, Stats: stats,
		Notice: notice, Error: problem,
	})
}

var notices = map[string]string{
	"drift":  "Permintaan penghapusan sudah dicatat. Hasilnya akan tampil pada daftar di bawah.",
	"region": "Ketersediaan wilayah diperbarui.",
}

// adminNotice turns the redirect after a node action into a message. Only known
// node IDs and status values are echoed back.
func (a *webApp) adminNotice(c *gin.Context) (notice, problem string) {
	done, id := c.Query("done"), c.Query("node")
	if done != "tested" && done != "resync" {
		return notices[done], ""
	}
	if a.drivers[id] == nil {
		return "", ""
	}
	if done == "resync" {
		return "Sinkronisasi " + id + " diminta. Hasilnya tampil pada kartu wilayah dalam beberapa detik.", ""
	}
	state := c.Query("state")
	if !slices.Contains([]string{"operational", "degraded", "unreachable", "unconfigured", "error"}, state) {
		state = "unreachable"
	}
	switch {
	case state != "operational":
		return "", "Uji SSH ke " + id + ": " + webLabel(state) + ". Periksa tunnel manajemen, kunci host SSH yang disematkan, dan layanan di node."
	case c.Query("key") == "differs":
		return "", "Uji SSH ke " + id + " berhasil, tetapi kunci publik WireGuard node berbeda dari catatan di basis data."
	case c.Query("key") != "ok":
		return "", "Uji SSH ke " + id + " berhasil, tetapi kunci publik node tidak bisa dibandingkan dengan basis data. Coba lagi."
	}
	return "Uji SSH ke " + id + " berhasil: kunci host SSH cocok, WireGuard berjalan, dan kunci publik node sesuai catatan.", ""
}

// testNode runs one live, read-only status call over the restricted SSH account.
// SSH refuses a node whose host key differs from the pinned one, so success also
// proves the host key. It changes nothing on the node.
func (a *webApp) testNode(c *gin.Context) {
	id := c.Param("id")
	driver := a.drivers[id]
	if driver == nil {
		a.renderError(c, http.StatusBadRequest, "Node tidak dikenal.")
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 12*time.Second) // under the server's 20 s write timeout
	defer cancel()
	status := driver.Status(ctx)
	key := "unknown"
	if nodes, err := a.store.Nodes(ctx); err == nil {
		for _, n := range nodes {
			if n.ID == id && status.Observed {
				key = map[bool]string{true: "ok", false: "differs"}[n.PublicKey == status.PublicKey]
			}
		}
	}
	if err := a.store.RecordEvent(ctx, a.session(c).User.ID, "node_tested", id, status.State); err != nil {
		log.Print("audit: cannot record node test")
	}
	c.Redirect(http.StatusSeeOther, "/admin?"+url.Values{"done": {"tested"}, "node": {id}, "state": {status.State}, "key": {key}}.Encode())
}

// resyncNode wakes the node's reconciler now instead of waiting for its interval.
// The reconciler stays the only writer; this is only a hint.
func (a *webApp) resyncNode(c *gin.Context) {
	id := c.Param("id")
	if a.drivers[id] == nil {
		a.renderError(c, http.StatusBadRequest, "Node tidak dikenal.")
		return
	}
	if err := a.store.RecordEvent(c.Request.Context(), a.session(c).User.ID, "node_resync", id, ""); err != nil {
		log.Print("audit: cannot record resync request")
	}
	a.wake(id)
	c.Redirect(http.StatusSeeOther, "/admin?"+url.Values{"done": {"resync"}, "node": {id}}.Encode())
}

// setNodeAccepting opens or closes a region for new devices.
func (a *webApp) setNodeAccepting(c *gin.Context) {
	id := c.Param("id")
	if a.drivers[id] == nil {
		a.renderError(c, http.StatusBadRequest, "Node tidak dikenal.")
		return
	}
	err := a.store.SetNodeAccepting(c.Request.Context(), a.session(c).User.ID, id, c.PostForm("accepting") == "true")
	if err != nil {
		a.renderError(c, http.StatusServiceUnavailable, "Ketersediaan wilayah gagal diubah.")
		return
	}
	c.Redirect(http.StatusSeeOther, "/admin?done=region")
}

// reservedPeer reports peers on the gateway (.1) or the reserved management
// address (.2). The UI hides their remove button; the node refuses them anyway.
func reservedPeer(subnet, allowedIPs string) bool {
	network, err := netip.ParsePrefix(subnet)
	if err != nil {
		return true
	}
	gateway := network.Addr().Next()
	for _, field := range strings.Fields(strings.ReplaceAll(allowedIPs, ",", " ")) {
		p, err := netip.ParsePrefix(field)
		if err != nil || p.Contains(gateway) || p.Contains(gateway.Next()) {
			return true
		}
	}
	return false
}

// requestDriftRemoval records an explicit administrator decision to delete an
// unmanaged peer. Only the node's reconciler performs the deletion.
func (a *webApp) requestDriftRemoval(c *gin.Context) {
	nodeID, key := c.Param("id"), c.PostForm("public_key")
	if a.drivers[nodeID] == nil || !wireguard.ValidKey(key) {
		a.renderError(c, http.StatusBadRequest, "Node atau peer tidak dikenal.")
		return
	}
	err := a.store.RequestDriftRemoval(c.Request.Context(), a.session(c).User.ID, nodeID, key)
	if errors.Is(err, store.ErrInvalid) {
		a.renderError(c, http.StatusBadRequest, "Kunci ini milik perangkat terkelola. Cabut aksesnya dari halaman perangkat.")
		return
	}
	if err != nil {
		a.renderError(c, http.StatusServiceUnavailable, "Permintaan penghapusan peer gagal disimpan.")
		return
	}
	a.wake(nodeID)
	c.Redirect(http.StatusSeeOther, "/admin?done=drift")
}

func (a *webApp) users(c *gin.Context) {
	a.renderUsers(c, http.StatusOK, view{Form: map[string]string{"role": "user"}})
}

func (a *webApp) renderUsers(c *gin.Context, code int, v view) {
	users, err := a.store.Users(c.Request.Context())
	if err != nil {
		a.renderError(c, http.StatusServiceUnavailable, "Daftar pengguna tidak bisa dimuat.")
		return
	}
	v.Title, v.Active, v.Users = "Pengguna", "users", users
	if c.Query("done") == "created" {
		v.Notice = "Akun berhasil dibuat. Bagikan kata sandi awal secara pribadi. Pengguna bisa menggantinya melalui halaman Akun."
	} else if c.Query("done") == "updated" {
		v.Notice = "Status akun berhasil diperbarui."
	}
	a.render(c, code, "users", v)
}

func (a *webApp) createUser(c *gin.Context) {
	form := map[string]string{"email": c.PostForm("email"), "name": c.PostForm("name"), "role": c.PostForm("role")}
	_, err := a.store.CreateUser(c.Request.Context(), a.session(c).User.ID, form["email"], form["name"], c.PostForm("password"), form["role"])
	switch {
	case errors.Is(err, store.ErrAccount):
		a.renderUsers(c, http.StatusBadRequest, view{Form: form, Error: "Isi email yang valid, nama, peran, dan kata sandi 10 hingga 72 karakter."})
	case errors.Is(err, store.ErrDuplicateEmail):
		a.renderUsers(c, http.StatusBadRequest, view{Form: form, Error: "Email ini sudah terdaftar."})
	case err != nil:
		a.renderError(c, http.StatusServiceUnavailable, "Akun gagal dibuat.")
	default:
		c.Redirect(http.StatusSeeOther, "/admin/users?done=created")
	}
}

// setUserActive deactivates (revoking all live peers) or reactivates an account.
func (a *webApp) setUserActive(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		a.renderError(c, http.StatusNotFound, "Pengguna tidak ditemukan.")
		return
	}
	nodes, err := a.store.SetUserActive(c.Request.Context(), a.session(c).User.ID, id, c.PostForm("active") == "true")
	switch {
	case errors.Is(err, sql.ErrNoRows):
		a.renderError(c, http.StatusNotFound, "Pengguna tidak ditemukan.")
		return
	case errors.Is(err, store.ErrAccount):
		a.renderUsers(c, http.StatusBadRequest, view{Form: map[string]string{"role": "user"}, Error: "Anda tidak bisa menonaktifkan akun sendiri."})
		return
	case err != nil:
		a.renderError(c, http.StatusServiceUnavailable, "Status akun gagal diubah.")
		return
	}
	for _, n := range nodes {
		a.wake(n)
	}
	c.Redirect(http.StatusSeeOther, "/admin/users?done=updated")
}

func (a *webApp) auditLog(c *gin.Context) {
	entries, err := a.store.AuditLog(c.Request.Context(), 200)
	if err != nil {
		a.renderError(c, http.StatusServiceUnavailable, "Log audit tidak bisa dimuat.")
		return
	}
	a.render(c, http.StatusOK, "audit", view{Title: "Log audit", Active: "audit", Audit: entries})
}
