package main

import (
	"context"
	"fmt"
	"html"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"testing"

	"github.com/Elvand-Lie/sismul-net/internal/store"
)

var configKey = regexp.MustCompile(`PrivateKey = (\S+)`)

func TestRegenerateReplacesPeer(t *testing.T) {
	w := newWebFixture(t)
	ctx := context.Background()
	user := &browser{t: t, app: w.app}
	user.login("user@sismulnet.test", "user-password-1")
	created := user.do("POST", "/devices", url.Values{"name": {"Phone"}, "kind": {"phone"}, "region": {w.Node.ID}, "csrf": {user.csrf()}}, nil)
	oldID := mustInt(t, created.Header().Get("X-Sismulnet-Device-ID"))
	w.worker.Once(ctx)
	old, _ := w.Store.Device(ctx, oldID)
	if old.State != "active" {
		t.Fatal("device not active before regeneration")
	}

	// An admin may revoke a user's device but must not receive its new private key.
	admin := &browser{t: t, app: w.app}
	admin.login("admin@sismulnet.test", "admin-password-1")
	if r := admin.do("POST", fmt.Sprintf("/devices/%d/regenerate", oldID), url.Values{"csrf": {admin.csrf()}}, nil); r.Code != http.StatusForbidden {
		t.Fatalf("admin regenerated another user's device: %d", r.Code)
	}

	r := user.do("POST", fmt.Sprintf("/devices/%d/regenerate", oldID), url.Values{"csrf": {user.csrf()}}, nil)
	body := html.UnescapeString(r.Body.String())
	if r.Code != http.StatusOK || !configKey.MatchString(body) || !strings.Contains(body, "data:image/png;base64,") {
		t.Fatalf("regeneration did not return a new one-time configuration: %d", r.Code)
	}
	newID := mustInt(t, r.Header().Get("X-Sismulnet-Device-ID"))
	next, _ := w.Store.Device(ctx, newID)
	old, _ = w.Store.Device(ctx, oldID)
	if newID == oldID || next.PublicKey == old.PublicKey || next.Name != "Phone" || next.State != "pending" || old.State != "revoking" {
		t.Fatal("regeneration must create a new key and move the old peer to revoking")
	}

	// One remote change per cycle: two cycles remove the old peer and add the new one.
	w.worker.Once(ctx)
	w.worker.Once(ctx)
	old, _ = w.Store.Device(ctx, oldID)
	next, _ = w.Store.Device(ctx, newID)
	if _, ok := w.driver.Peers[old.PublicKey]; ok || old.State != "revoked" {
		t.Fatal("old peer still on the node")
	}
	if _, ok := w.driver.Peers[next.PublicKey]; !ok || next.State != "active" {
		t.Fatal("new peer not applied")
	}
	if r := user.do("POST", fmt.Sprintf("/devices/%d/regenerate", oldID), url.Values{"csrf": {user.csrf()}}, nil); r.Code != http.StatusConflict {
		t.Fatalf("a revoked device was regenerated: %d", r.Code)
	}

	// A search updates the address bar; the table's own polling does not.
	search := user.do("GET", "/devices/table?q=Phone&state=active", nil, map[string]string{"HX-Request": "true", "HX-Trigger": "device-filter"})
	if got := search.Header().Get("HX-Replace-Url"); got != "/?q=Phone&state=active" || !strings.Contains(search.Body.String(), "Phone") {
		t.Fatalf("search did not update the address bar: %q", got)
	}
	if poll := user.do("GET", "/devices/table?q=Phone", nil, map[string]string{"HX-Request": "true", "HX-Trigger": "device-table"}); poll.Header().Get("HX-Replace-Url") != "" {
		t.Fatal("polling must not rewrite the address bar")
	}
}

func TestRegionAvailabilityAndNodeActions(t *testing.T) {
	w := newWebFixture(t)
	ctx := context.Background()
	user := &browser{t: t, app: w.app}
	user.login("user@sismulnet.test", "user-password-1")
	created := user.do("POST", "/devices", url.Values{"name": {"Laptop"}, "kind": {"laptop"}, "region": {w.Node.ID}, "csrf": {user.csrf()}}, nil)
	existing := mustInt(t, created.Header().Get("X-Sismulnet-Device-ID"))
	w.worker.Once(ctx)

	if r := user.do("POST", "/admin/nodes/"+w.Node.ID+"/accepting", url.Values{"accepting": {"false"}, "csrf": {user.csrf()}}, nil); r.Code != http.StatusForbidden {
		t.Fatal("a user changed region availability")
	}
	admin := &browser{t: t, app: w.app}
	admin.login("admin@sismulnet.test", "admin-password-1")
	if r := admin.do("POST", "/admin/nodes/"+w.Node.ID+"/accepting", url.Values{"accepting": {"false"}, "csrf": {admin.csrf()}}, nil); r.Code != http.StatusSeeOther {
		t.Fatalf("close region failed: %d", r.Code)
	}

	// A closed region refuses new devices but keeps serving and reconciling old ones.
	r := user.do("POST", "/devices", url.Values{"name": {"Tablet"}, "kind": {"tablet"}, "region": {w.Node.ID}, "csrf": {user.csrf()}}, nil)
	if r.Code != http.StatusBadRequest || !strings.Contains(r.Body.String(), "tidak menerima perangkat baru") {
		t.Fatalf("closed region accepted a new device: %d", r.Code)
	}
	if !strings.Contains(user.do("GET", "/devices/new", nil, nil).Body.String(), " disabled>") {
		t.Fatal("closed region still selectable")
	}
	if r := user.do("POST", fmt.Sprintf("/devices/%d/regenerate", existing), url.Values{"csrf": {user.csrf()}}, nil); r.Code != http.StatusOK {
		t.Fatalf("replacement in a closed region refused: %d", r.Code)
	}
	// The replacement goes first (fewer attempts); the next cycle removes the old peer.
	w.worker.Once(ctx)
	w.worker.Once(ctx)
	if d, _ := w.Store.Device(ctx, existing); d.State != "revoked" {
		t.Fatal("reconciler stopped on a closed region")
	}
	admin.do("POST", "/admin/nodes/"+w.Node.ID+"/accepting", url.Values{"accepting": {"true"}, "csrf": {admin.csrf()}}, nil)
	if r := user.do("POST", "/devices", url.Values{"name": {"Tablet"}, "kind": {"tablet"}, "region": {w.Node.ID}, "csrf": {user.csrf()}}, nil); r.Code != http.StatusOK {
		t.Fatalf("reopened region refused a device: %d", r.Code)
	}

	// The SSH test is read-only and reports the observed state and key check.
	test := admin.do("POST", "/admin/nodes/"+w.Node.ID+"/test", url.Values{"csrf": {admin.csrf()}}, nil)
	location := test.Header().Get("Location")
	if test.Code != http.StatusSeeOther || !strings.Contains(location, "state=operational") || !strings.Contains(location, "key=ok") {
		t.Fatalf("node test redirect: %d %s", test.Code, location)
	}
	if !strings.Contains(admin.do("GET", location, nil, nil).Body.String(), "berhasil") {
		t.Fatal("node test result not shown")
	}
	if !strings.Contains(admin.do("GET", "/admin?done=tested&node="+w.Node.ID+"&state=%3Cb%3E&key=ok", nil, nil).Body.String(), "Tidak terjangkau") {
		t.Fatal("unknown state values must not be echoed")
	}
	if r := admin.do("POST", "/admin/nodes/"+w.Node.ID+"/resync", url.Values{"csrf": {admin.csrf()}}, nil); r.Code != http.StatusSeeOther {
		t.Fatal("resync request failed")
	}
	if r := admin.do("POST", "/admin/nodes/nope/test", url.Values{"csrf": {admin.csrf()}}, nil); r.Code != http.StatusBadRequest {
		t.Fatal("unknown node accepted")
	}
	entries, _ := w.Store.AuditLog(ctx, 50)
	seen := map[string]bool{}
	for _, e := range entries {
		seen[e.Event] = true
	}
	for _, event := range []string{"region_closed", "region_opened", "node_tested", "node_resync"} {
		if !seen[event] {
			t.Fatalf("audit log lacks %s", event)
		}
	}
}

func TestDeviceFilterAndPages(t *testing.T) {
	devices := []store.Device{}
	for i := range 45 {
		state := "active"
		if i%5 == 0 {
			state = "revoked"
		}
		devices = append(devices, store.Device{ID: int64(i), Name: fmt.Sprintf("device-%02d", i), State: state, NodeID: "tyo-1", Region: "Tokyo", OwnerEmail: "a@b.test"})
	}
	devices[7].Name, devices[7].NodeID = "Kantor Laptop", "akl-1"

	shown, page := filterDevices(devices, deviceFilter{Page: 1})
	if len(shown) != devicesPerPage || page.Total != 45 || page.Pages != 3 || page.HasPrev() || !page.HasNext() {
		t.Fatalf("first page wrong: %+v", page)
	}
	shown, page = filterDevices(devices, deviceFilter{Page: 9})
	if page.Number != 3 || len(shown) != 5 || page.From != 41 || page.To != 45 {
		t.Fatalf("page not clamped to the last one: %+v", page)
	}
	if shown, _ = filterDevices(devices, deviceFilter{Query: "kantor", Page: 1}); len(shown) != 1 || shown[0].ID != 7 {
		t.Fatal("case-insensitive name search failed")
	}
	if shown, _ = filterDevices(devices, deviceFilter{Region: "akl-1", Page: 1}); len(shown) != 1 {
		t.Fatal("region filter failed")
	}
	if _, page = filterDevices(devices, deviceFilter{State: "revoked", Page: 1}); page.Total != 9 {
		t.Fatalf("state filter failed: %d", page.Total)
	}
	if shown, page = filterDevices(devices, deviceFilter{Query: "none", Page: 1}); len(shown) != 0 || page.Pages != 1 || page.From != 0 {
		t.Fatal("empty result must be one empty page")
	}
	if got := string(deviceFilter{Query: `a&b "x"`, State: "active", Page: 2}.Encode()); got != "page=2&q=a%26b+%22x%22&state=active" {
		t.Fatalf("filter encoding: %s", got)
	}
}

func TestRegionMapPlacesConfiguredNodes(t *testing.T) {
	regions := []regionView{
		{Node: store.Node{ID: "tyo-1", Region: "Tokyo"}, Settings: regionSettings{Located: true, Latitude: 35.68, Longitude: 139.69}},
		{Node: store.Node{ID: "akl-1", Region: "Auckland"}, Settings: regionSettings{Located: true, Latitude: -36.85, Longitude: 174.76}},
		{Node: store.Node{ID: "local-1", Region: "Local"}},
	}
	m := buildRegionMap(regions)
	if m.Width != 720 || m.Height != 280 || len(m.Land) == 0 {
		t.Fatal("unexpected map frame")
	}
	if len(m.Nodes) != 2 || len(m.Unplaced) != 1 || m.Unplaced[0] != "local-1" {
		t.Fatal("nodes without coordinates must be listed, not guessed")
	}
	tokyo, auckland := m.Nodes[0], m.Nodes[1]
	if int(tokyo.X) != 639 || int(tokyo.Y) != 88 {
		t.Fatalf("Tokyo projected to %.1f,%.1f", tokyo.X, tokyo.Y)
	}
	if !auckland.LabelLeft || auckland.LabelX >= auckland.X {
		t.Fatal("labels in the eastern part must sit left of the dot")
	}
	frankfurt := buildRegionMap([]regionView{{Node: store.Node{ID: "fra-1"}, Settings: regionSettings{Located: true, Latitude: 50.11, Longitude: 8.68}}}).Nodes[0]
	if frankfurt.LabelLeft || frankfurt.LabelX <= frankfurt.X {
		t.Fatal("labels away from the edge sit right of the dot")
	}
}

func TestRegionMapSeparatesCloseLabels(t *testing.T) {
	m := buildRegionMap([]regionView{
		{Node: store.Node{ID: "sel-1", Region: "Seoul"}, Settings: regionSettings{Located: true, Latitude: 37.57, Longitude: 126.98}},
		{Node: store.Node{ID: "tyo-1", Region: "Tokyo"}, Settings: regionSettings{Located: true, Latitude: 35.68, Longitude: 139.69}},
		{Node: store.Node{ID: "akl-1", Region: "Auckland"}, Settings: regionSettings{Located: true, Latitude: -36.85, Longitude: 174.76}},
	})
	seoul, tokyo, auckland := m.Nodes[0], m.Nodes[1], m.Nodes[2]
	if gap := tokyo.LabelY - seoul.LabelY; gap < labelLine {
		t.Fatalf("Seoul and Tokyo labels %.1f units apart, want at least %v", gap, labelLine)
	}
	if auckland.LabelY != auckland.Y+4 {
		t.Fatalf("a lone label moved: %.1f", auckland.LabelY)
	}
}
