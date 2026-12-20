package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"html"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/Elvand-Lie/sismul-net/internal/node"
	"github.com/Elvand-Lie/sismul-net/internal/reconcile"
	"github.com/Elvand-Lie/sismul-net/internal/store"
)

// browser keeps one session cookie, like a real browser tab.
type browser struct {
	t      *testing.T
	app    http.Handler
	cookie string
}

func (b *browser) do(method, path string, form url.Values, headers map[string]string) *httptest.ResponseRecorder {
	b.t.Helper()
	var body *strings.Reader
	if form != nil {
		body = strings.NewReader(form.Encode())
	} else {
		body = strings.NewReader("")
	}
	r := httptest.NewRequest(method, path, body)
	r.Host = "127.0.0.1:8081"
	r.RemoteAddr = "127.0.0.1:50000"
	if form != nil {
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	if b.cookie != "" {
		r.AddCookie(&http.Cookie{Name: sessionCookie, Value: b.cookie})
	}
	for k, v := range headers {
		r.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	b.app.ServeHTTP(w, r)
	for _, c := range w.Result().Cookies() {
		if c.Name == sessionCookie {
			b.cookie = c.Value
		}
	}
	return w
}

var csrfPattern = regexp.MustCompile(`name="csrf-token" content="([^"]+)"`)

func (b *browser) csrf() string {
	b.t.Helper()
	m := csrfPattern.FindStringSubmatch(b.do("GET", "/", nil, nil).Body.String())
	if len(m) != 2 {
		b.t.Fatal("no CSRF token on dashboard")
	}
	return m[1]
}

func (b *browser) login(email, password string) *httptest.ResponseRecorder {
	return b.do("POST", "/login", url.Values{"email": {email}, "password": {password}}, nil)
}

type webFixture struct {
	databaseFixture
	driver *node.FakeDriver
	worker *reconcile.Worker
	app    http.Handler
}

func newWebFixture(t *testing.T) webFixture {
	f := testDatabase(t)
	driver := newFake(f.Node.PublicKey)
	worker := reconcile.New(f.Store, f.Node.ID, driver)
	app, err := newWebApplication(f.Store, map[string]node.NodeDriver{f.Node.ID: driver}, map[string]*reconcile.Worker{f.Node.ID: worker}, webOptions{})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if _, err = f.Store.BootstrapAdmin(ctx, "admin@sismulnet.test", "Admin", "admin-password-1"); err != nil {
		t.Fatal(err)
	}
	if _, err = f.Store.CreateUser(ctx, 1, "user@sismulnet.test", "Student", "user-password-1", "user"); err != nil {
		t.Fatal(err)
	}
	if _, err = f.Store.CreateUser(ctx, 1, "other@sismulnet.test", "Other", "other-password-1", "user"); err != nil {
		t.Fatal(err)
	}
	return webFixture{f, driver, worker, app}
}

func TestAuthenticationSessionsAndRateLimit(t *testing.T) {
	w := newWebFixture(t)
	b := &browser{t: t, app: w.app}
	if r := b.do("GET", "/", nil, nil); r.Code != http.StatusSeeOther || r.Header().Get("Location") != "/login" {
		t.Fatalf("anonymous dashboard not redirected: %d", r.Code)
	}
	if r := b.do("GET", "/devices/1/status", nil, map[string]string{"HX-Request": "true"}); r.Code != http.StatusUnauthorized || r.Header().Get("HX-Redirect") != "/login" {
		t.Fatal("anonymous HTMX poll not redirected")
	}
	for _, public := range []string{"/login", "/about", "/healthz", "/static/app.css"} {
		if r := b.do("GET", public, nil, nil); r.Code != http.StatusOK {
			t.Fatalf("%s: %d", public, r.Code)
		}
	}
	about := b.do("GET", "/about", nil, nil).Body.String()
	if !strings.Contains(about, "Elvand Lie Nababan") || !strings.Contains(about, "Wikky Fawwaz Al Maki") {
		t.Fatal("about page lacks attribution")
	}
	if r := b.login("user@sismulnet.test", "wrong-password"); r.Code != http.StatusUnauthorized || b.cookie != "" {
		t.Fatal("wrong password accepted")
	}
	if r := b.login("USER@sismulnet.test", "user-password-1"); r.Code != http.StatusSeeOther || b.cookie == "" {
		t.Fatalf("valid login failed: %d", r.Code)
	}
	cookie := b.do("GET", "/", nil, nil)
	if cookie.Code != 200 || !strings.Contains(cookie.Body.String(), "Perangkat saya") {
		t.Fatal("dashboard not shown after login")
	}
	var stored []byte
	if err := w.Store.DB.QueryRow(`SELECT token_hash FROM sessions LIMIT 1`).Scan(&stored); err != nil || strings.Contains(string(stored), b.cookie) {
		t.Fatal("session token must be stored hashed")
	}
	if r := b.do("GET", "/admin", nil, nil); r.Code != http.StatusForbidden {
		t.Fatal("user reached admin page")
	}
	if r := b.do("GET", "/api/nodes", nil, nil); r.Code != http.StatusForbidden {
		t.Fatal("user reached node API")
	}
	if r := b.do("POST", "/logout", url.Values{}, nil); r.Code != http.StatusForbidden {
		t.Fatal("logout without CSRF accepted")
	}
	token := b.csrf()
	old := b.cookie
	if r := b.do("POST", "/logout", url.Values{"csrf": {token}}, nil); r.Code != http.StatusSeeOther {
		t.Fatal("logout failed")
	}
	b.cookie = old
	if r := b.do("GET", "/", nil, nil); r.Code != http.StatusSeeOther {
		t.Fatal("session still valid after logout")
	}

	// Five failures for one account from one address lock out further attempts,
	// including the correct password, for the window.
	attacker := &browser{t: t, app: w.app}
	for i := 0; i < perAccountLimit; i++ {
		attacker.login("other@sismulnet.test", "guess-"+strconv.Itoa(i))
	}
	if r := attacker.login("other@sismulnet.test", "other-password-1"); r.Code != http.StatusTooManyRequests {
		t.Fatalf("rate limit not applied: %d", r.Code)
	}
	var failed int
	w.Store.DB.QueryRow(`SELECT count(*) FROM audit_log WHERE event='login_failed'`).Scan(&failed)
	if failed < perAccountLimit {
		t.Fatal("failed logins not audited")
	}
	// A failed login has no signed-in actor: the log names an unknown visitor, not "Sistem".
	admin := &browser{t: t, app: w.app}
	admin.login("admin@sismulnet.test", "admin-password-1")
	for _, page := range []string{"/admin", "/admin/audit"} {
		body := admin.do("GET", page, nil, nil).Body.String()
		if !strings.Contains(body, "Tidak dikenal") || strings.Contains(body, ">Gagal masuk</span> Sistem") {
			t.Fatalf("%s does not show failed logins as an unknown visitor", page)
		}
	}
}

func TestDeviceOwnershipOneTimeConfigAndRevoke(t *testing.T) {
	w := newWebFixture(t)
	ctx := context.Background()
	user := &browser{t: t, app: w.app}
	user.login("user@sismulnet.test", "user-password-1")
	token := user.csrf()
	if r := user.do("POST", "/devices", url.Values{"name": {"Denied"}, "kind": {"laptop"}, "region": {w.Node.ID}}, nil); r.Code != http.StatusForbidden {
		t.Fatal("missing CSRF accepted")
	}
	if r := user.do("POST", "/devices", url.Values{"name": {"x"}, "kind": {"toaster"}, "region": {w.Node.ID}, "csrf": {token}}, nil); r.Code != http.StatusBadRequest {
		t.Fatal("invalid device kind accepted")
	}
	created := user.do("POST", "/devices", url.Values{"name": {"<script>Laptop</script>"}, "kind": {"phone"}, "region": {w.Node.ID}, "csrf": {token}}, nil)
	body := created.Body.String()
	if created.Code != 200 || created.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("create failed: %d", created.Code)
	}
	if strings.Contains(body, "<script>Laptop</script>") {
		t.Fatal("device name not escaped")
	}
	if !strings.Contains(body, `src="data:image/png;base64,`) {
		t.Fatal("QR code missing from one-time response")
	}
	if csp := created.Header().Get("Content-Security-Policy"); !strings.Contains(csp, "script-src 'self'") {
		t.Fatal("missing CSP")
	}
	match := regexp.MustCompile(`(?s)<textarea[^>]*>(.*?)</textarea>`).FindStringSubmatch(body)
	if len(match) != 2 {
		t.Fatal("one-time configuration missing")
	}
	privateLine := strings.Split(html.UnescapeString(match[1]), "\n")[1]
	if !strings.HasPrefix(privateLine, "PrivateKey = ") {
		t.Fatal("unexpected configuration layout")
	}
	id := created.Header().Get("X-Sismulnet-Device-ID")
	d, err := w.Store.Device(ctx, mustInt(t, id))
	if err != nil || d.State != "pending" || d.Kind != "phone" || d.OwnerEmail != "user@sismulnet.test" {
		t.Fatal("create did not persist pending device for its owner")
	}

	// Polling shows pending until the reconciler confirms the peer on the node.
	poll := user.do("GET", "/devices/"+id+"/status", nil, map[string]string{"HX-Request": "true"})
	if !strings.Contains(poll.Body.String(), `hx-trigger="every 2s"`) || !strings.Contains(poll.Body.String(), `data-state="pending">Menunggu<`) {
		t.Fatal("pending status fragment does not poll")
	}
	w.worker.Once(ctx)
	poll = user.do("GET", "/devices/"+id+"/status", nil, map[string]string{"HX-Request": "true"})
	if strings.Contains(poll.Body.String(), "hx-trigger") || !strings.Contains(poll.Body.String(), `data-state="active">Terdaftar<`) {
		t.Fatal("active status fragment should stop polling")
	}
	detail := user.do("GET", "/devices/"+id, nil, nil).Body.String()
	if strings.Contains(detail, privateLine) || strings.Contains(detail, "<textarea") || strings.Contains(detail, "data:image/png") {
		t.Fatal("private configuration was retrievable again")
	}

	// Another user cannot see or revoke it; the admin can see it.
	other := &browser{t: t, app: w.app}
	other.login("other@sismulnet.test", "other-password-1")
	if r := other.do("GET", "/devices/"+id, nil, nil); r.Code != http.StatusNotFound {
		t.Fatal("other user saw a foreign device")
	}
	if r := other.do("POST", "/devices/"+id+"/revoke", url.Values{"csrf": {other.csrf()}}, nil); r.Code != http.StatusNotFound {
		t.Fatal("other user revoked a foreign device")
	}
	if strings.Contains(other.do("GET", "/devices/table", nil, nil).Body.String(), "Laptop") {
		t.Fatal("device table leaked a foreign device")
	}
	admin := &browser{t: t, app: w.app}
	admin.login("admin@sismulnet.test", "admin-password-1")
	if r := admin.do("GET", "/devices/"+id, nil, nil); r.Code != 200 {
		t.Fatal("admin cannot inspect a device")
	}
	adminPage := admin.do("GET", "/admin", nil, nil)
	if adminPage.Code != 200 || !strings.Contains(adminPage.Body.String(), "10.8.1.2/32") {
		t.Fatal("admin dashboard does not report the unmanaged drift peer")
	}

	// HTMX revoke swaps the status card and records revoking first.
	revoked := user.do("POST", "/devices/"+id+"/revoke", url.Values{}, map[string]string{"HX-Request": "true", "X-CSRF-Token": token})
	if revoked.Code != 200 || !strings.Contains(revoked.Body.String(), `data-state="revoking">Sedang dicabut<`) || !strings.Contains(revoked.Body.String(), `id="device-status"`) {
		t.Fatalf("HTMX revoke failed: %d", revoked.Code)
	}
	w.worker.Once(ctx)
	if d, _ = w.Store.Device(ctx, d.ID); d.State != "revoked" || len(w.driver.Peers) != 1 {
		t.Fatal("web revoke was not reconciled or touched the unmanaged peer")
	}

	// Cross-site form posts are refused before reaching any handler.
	r := httptest.NewRequest("POST", "http://127.0.0.1:8081/devices", strings.NewReader(url.Values{"csrf": {token}}.Encode()))
	r.Header.Set("Sec-Fetch-Site", "cross-site")
	r.AddCookie(&http.Cookie{Name: sessionCookie, Value: user.cookie})
	rec := httptest.NewRecorder()
	w.app.ServeHTTP(rec, r)
	if rec.Code != http.StatusForbidden {
		t.Fatal("cross-origin request accepted")
	}
	r = httptest.NewRequest("GET", "/login", nil)
	r.Host = "attacker.example"
	rec = httptest.NewRecorder()
	w.app.ServeHTTP(rec, r)
	if rec.Code != http.StatusForbidden {
		t.Fatal("unexpected Host header accepted")
	}
}

func TestDeactivationRevokesDevicesAndEndsSessions(t *testing.T) {
	w := newWebFixture(t)
	ctx := context.Background()
	user := &browser{t: t, app: w.app}
	user.login("user@sismulnet.test", "user-password-1")
	created := user.do("POST", "/devices", url.Values{"name": {"Phone"}, "kind": {"phone"}, "region": {w.Node.ID}, "csrf": {user.csrf()}}, nil)
	id := mustInt(t, created.Header().Get("X-Sismulnet-Device-ID"))
	w.worker.Once(ctx)

	admin := &browser{t: t, app: w.app}
	admin.login("admin@sismulnet.test", "admin-password-1")
	token := admin.csrf()
	if r := admin.do("POST", "/admin/users/1/active", url.Values{"active": {"false"}, "csrf": {token}}, nil); r.Code != http.StatusBadRequest {
		t.Fatal("admin deactivated itself")
	}
	var userID int64
	w.Store.DB.QueryRow(`SELECT id FROM users WHERE email='user@sismulnet.test'`).Scan(&userID)
	if r := admin.do("POST", "/admin/users/"+strconv.FormatInt(userID, 10)+"/active", url.Values{"active": {"false"}, "csrf": {token}}, nil); r.Code != http.StatusSeeOther {
		t.Fatal("deactivation failed")
	}
	if d, _ := w.Store.Device(ctx, id); d.State != "revoking" {
		t.Fatal("deactivation did not request revocation")
	}
	if r := user.do("GET", "/", nil, nil); r.Code != http.StatusSeeOther {
		t.Fatal("deactivated user kept a session")
	}
	if r := user.login("user@sismulnet.test", "user-password-1"); r.Code != http.StatusUnauthorized {
		t.Fatal("deactivated user signed in")
	}
	w.worker.Once(ctx)
	if d, _ := w.Store.Device(ctx, id); d.State != "revoked" {
		t.Fatal("deactivated user's peer not removed")
	}
	audit := admin.do("GET", "/admin/audit", nil, nil).Body.String()
	for _, event := range []string{"user_deactivated", "revoking", "revoked", "login"} {
		if !strings.Contains(audit, `data-event="`+event+`"`) {
			t.Fatalf("audit log lacks %s", event)
		}
	}
	created = admin.do("POST", "/admin/users", url.Values{"email": {"new@sismulnet.test"}, "name": {"New"}, "password": {"short"}, "role": {"user"}, "csrf": {token}}, nil)
	if created.Code != http.StatusBadRequest {
		t.Fatal("weak password accepted")
	}
	created = admin.do("POST", "/admin/users", url.Values{"email": {"new@sismulnet.test"}, "name": {"New"}, "password": {"new-password-1"}, "role": {"user"}, "csrf": {token}}, nil)
	if created.Code != http.StatusSeeOther {
		t.Fatal("admin could not create a user")
	}
	if fresh := (&browser{t: t, app: w.app}).login("new@sismulnet.test", "new-password-1"); fresh.Code != http.StatusSeeOther {
		t.Fatal("new user cannot sign in")
	}
	var health struct {
		State string `json:"state"`
		Nodes []struct {
			ID        string `json:"id"`
			PublicKey string `json:"public_key"`
		} `json:"nodes"`
	}
	if json.Unmarshal(user.do("GET", "/healthz", nil, nil).Body.Bytes(), &health) != nil || len(health.Nodes) != 1 || health.Nodes[0].PublicKey != w.Node.PublicKey {
		t.Fatal("health probe incomplete")
	}
}

// The live demo database is at schema version 1; upgrading must keep its devices.
func TestMigrationFromVersionOnePreservesDevices(t *testing.T) {
	s, _, n := testSchema(t)
	ctx := context.Background()
	v1, err := os.ReadFile("internal/store/migrations/001_devices.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.DB.Exec(`CREATE TABLE schema_migrations(version integer PRIMARY KEY, applied_at timestamptz NOT NULL DEFAULT now())`); err != nil {
		t.Fatal(err)
	}
	if _, err = s.DB.Exec(string(v1)); err != nil {
		t.Fatal(err)
	}
	if _, err = s.DB.Exec(`INSERT INTO schema_migrations(version) VALUES(1)`); err != nil {
		t.Fatal(err)
	}
	if _, err = s.DB.Exec(`INSERT INTO nodes(id,region,endpoint,public_key) VALUES($1,$2,$3,$4)`, n.ID, n.Region, n.Endpoint, n.PublicKey); err != nil {
		t.Fatal(err)
	}
	key := strings.Repeat("A", 42) + "E="
	var deviceID int64
	if err = s.DB.QueryRow(`INSERT INTO devices(owner_id,name,public_key) VALUES(1,'Legacy',$1) RETURNING id`, key).Scan(&deviceID); err != nil {
		t.Fatal(err)
	}
	if _, err = s.DB.Exec(`INSERT INTO peers(device_id,node_id,address,state) VALUES($1,$2,'10.8.1.3','active')`, deviceID, n.ID); err != nil {
		t.Fatal(err)
	}
	if err = s.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	if err = s.Migrate(ctx); err != nil {
		t.Fatal("second migration run failed", err)
	}
	d, err := s.Device(ctx, deviceID)
	if err != nil || d.State != "active" || d.Address != "10.8.1.3" || d.Kind != "other" {
		t.Fatal("version 1 device not preserved", err)
	}
	if err = s.EnsureNode(ctx, store.Node{ID: n.ID, Region: n.Region, Endpoint: n.Endpoint, PublicKey: n.PublicKey, Subnet: "10.8.1.0/24"}); err != nil {
		t.Fatal(err)
	}
	admin, err := s.BootstrapAdmin(ctx, "owner@sismulnet.test", "Owner", "owner-password-1")
	if err != nil || admin.ID != 1 {
		t.Fatal("legacy operator was not claimed as the first admin")
	}
	if devices, _ := s.Devices(ctx, admin.ID); len(devices) != 1 {
		t.Fatal("claimed admin does not own the legacy device")
	}
	// A second region uses its own /24 and cannot overlap the first.
	if err = s.EnsureNode(ctx, store.Node{ID: "region-2", Region: "Second", Endpoint: "192.0.2.20:51820", PublicKey: n.PublicKey, Subnet: "10.8.1.0/24"}); err == nil {
		t.Fatal("overlapping subnet accepted")
	}
	if err = s.EnsureNode(ctx, store.Node{ID: "region-2", Region: "Second", Endpoint: "192.0.2.20:51820", PublicKey: n.PublicKey, Subnet: "10.8.2.0/24"}); err != nil {
		t.Fatal(err)
	}
	d2, _, err := s.Create(ctx, store.NewDevice{OwnerID: admin.ID, Name: "Second region device", Kind: "desktop", NodeID: "region-2"}, generateTestConfig)
	if err != nil || d2.Address != "10.8.2.3" {
		t.Fatal("second region did not allocate from its own subnet", err, d2.Address)
	}
}

func mustInt(t *testing.T, s string) int64 {
	t.Helper()
	v, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		t.Fatal("bad integer", s)
	}
	return v
}

func TestDriftRemovalAndFullTunnel(t *testing.T) {
	f := testDatabase(t)
	ctx := context.Background()
	driver := newFake(f.Node.PublicKey)
	stray := strings.Repeat("S", 42) + "Q="
	driver.Peers[stray] = node.Peer{PublicKey: stray, AllowedIPs: "10.8.1.90/32"}
	worker := reconcile.New(f.Store, f.Node.ID, driver)
	app, err := newWebApplication(f.Store, map[string]node.NodeDriver{f.Node.ID: driver}, map[string]*reconcile.Worker{f.Node.ID: worker},
		webOptions{Regions: map[string]regionSettings{f.Node.ID: {Egress: true, DNS: []string{"9.9.9.9"}}}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = f.Store.BootstrapAdmin(ctx, "admin@sismulnet.test", "Admin", "admin-password-1"); err != nil {
		t.Fatal(err)
	}
	admin := &browser{t: t, app: app}
	admin.login("admin@sismulnet.test", "admin-password-1")
	token := admin.csrf()

	// Full tunnel only where the region has egress; DNS comes from the region.
	created := admin.do("POST", "/devices", url.Values{"name": {"Full"}, "kind": {"laptop"}, "region": {f.Node.ID}, "tunnel": {"full"}, "csrf": {token}}, nil)
	body := html.UnescapeString(created.Body.String())
	if !strings.Contains(body, "AllowedIPs = 0.0.0.0/0, ::/0") || !strings.Contains(body, "DNS = 9.9.9.9") {
		t.Fatal("full tunnel configuration not issued")
	}
	split := html.UnescapeString(admin.do("POST", "/devices", url.Values{"name": {"Split"}, "kind": {"phone"}, "region": {f.Node.ID}, "tunnel": {"split"}, "csrf": {token}}, nil).Body.String())
	if !strings.Contains(split, "AllowedIPs = 10.8.1.0/24") || strings.Contains(split, "DNS =") {
		t.Fatal("split tunnel configuration not issued")
	}
	worker.Once(ctx)
	worker.Once(ctx)

	page := admin.do("GET", "/admin", nil, nil).Body.String()
	if !strings.Contains(page, `value="`+stray+`"`) {
		t.Fatal("removable drift peer has no remove action")
	}
	demo := base64.StdEncoding.EncodeToString([]byte(strings.Repeat("d", 32)))
	if strings.Contains(page, `name="public_key" value="`+demo+`"`) {
		t.Fatal("protected management peer offered for removal")
	}
	full, _ := f.Store.Devices(ctx, 0)
	if r := admin.do("POST", "/admin/nodes/"+f.Node.ID+"/drift", url.Values{"public_key": {full[0].PublicKey}, "csrf": {token}}, nil); r.Code != http.StatusBadRequest {
		t.Fatal("managed key accepted as drift")
	}
	if r := admin.do("POST", "/admin/nodes/"+f.Node.ID+"/drift", url.Values{"public_key": {stray}}, nil); r.Code != http.StatusForbidden {
		t.Fatal("drift removal without CSRF accepted")
	}
	// Even if requested directly, the protected peer is refused and kept.
	for _, key := range []string{stray, demo} {
		if r := admin.do("POST", "/admin/nodes/"+f.Node.ID+"/drift", url.Values{"public_key": {key}, "csrf": {token}}, nil); r.Code != http.StatusSeeOther {
			t.Fatalf("drift request failed: %d", r.Code)
		}
	}
	if _, ok := driver.Peers[stray]; !ok {
		t.Fatal("handler changed the node directly")
	}
	worker.Once(ctx)
	worker.Once(ctx)
	if _, ok := driver.Peers[stray]; ok {
		t.Fatal("requested drift peer not removed by the reconciler")
	}
	if _, ok := driver.Peers[demo]; !ok {
		t.Fatal("protected peer removed")
	}
	var removed, refused int
	f.Store.DB.QueryRow(`SELECT count(*) FILTER (WHERE state='removed'), count(*) FILTER (WHERE state='refused') FROM drift_removals`).Scan(&removed, &refused)
	if removed != 1 || refused != 1 {
		t.Fatalf("drift outcomes not recorded: removed=%d refused=%d", removed, refused)
	}
	if d, _ := f.Store.Device(ctx, full[1].ID); d.State != "active" || len(driver.Peers) != 3 {
		t.Fatal("drift removal disturbed managed peers")
	}
}
