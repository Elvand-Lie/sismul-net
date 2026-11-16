package main

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"html"
	"net/http/httptest"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Elvand-Lie/sismul-net/internal/node"
	"github.com/Elvand-Lie/sismul-net/internal/reconcile"
	"github.com/Elvand-Lie/sismul-net/internal/store"
	"github.com/Elvand-Lie/sismul-net/internal/wireguard"
	"github.com/jackc/pgx/v5/pgconn"
)

type databaseFixture struct {
	Store *store.Store
	DSN   string
	Node  store.Node
}

// Integration tests use a new schema in the dedicated test database, never live data.
func testDatabase(t *testing.T) databaseFixture {
	t.Helper()
	path := os.Getenv("SISMULNET_TEST_CONFIG")
	if path == "" {
		t.Skip("set SISMULNET_TEST_CONFIG to the external application config for PostgreSQL tests")
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal("cannot read test configuration")
	}
	var config ApplicationConfig
	if json.Unmarshal(raw, &config) != nil || len(config.Nodes) == 0 {
		t.Fatal("invalid test configuration")
	}
	u, err := url.Parse(config.DatabaseURL)
	if err != nil {
		t.Fatal("invalid test database URL")
	}
	u.Path = "/sismulnet_test"
	ctx := context.Background()
	admin, err := store.Open(ctx, u.String())
	if err != nil {
		t.Fatal(err)
	}
	var name string
	if admin.DB.QueryRow(`SELECT current_database()`).Scan(&name) != nil || name != "sismulnet_test" {
		t.Fatal("test database safety guard")
	}
	var random [8]byte
	rand.Read(random[:])
	schema := "test_" + hex.EncodeToString(random[:])
	if _, err = admin.DB.Exec(`CREATE SCHEMA ` + schema); err != nil {
		t.Fatal(err)
	}
	query := u.Query()
	query.Set("search_path", schema)
	u.RawQuery = query.Encode()
	s, err := store.Open(ctx, u.String())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.DB.Close(); admin.DB.Exec(`DROP SCHEMA ` + schema + ` CASCADE`); admin.DB.Close() })
	if err = s.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	n := config.Nodes[0]
	record := store.Node{ID: n.ID, Region: n.Region, Endpoint: n.Endpoint, PublicKey: n.PublicKey}
	if err = s.EnsureNode(ctx, record); err != nil {
		t.Fatal(err)
	}
	return databaseFixture{s, u.String(), record}
}
func generateTestConfig(n store.Node, address string) (string, string, error) {
	return wireguard.Generate(n.Endpoint, n.PublicKey, address, false)
}

// FakeDriver is only a test double. Production always uses the configured SSH driver.
type FakeDriver struct {
	Peers                                                   map[string]node.Peer
	FailStatus, FailApply, FailRemove, FalseAcknowledgement bool
	ApplyCalls, RemoveCalls                                 int
	BeforeApply                                             func()
	ApplyFailureKey                                         string
	ServerKey                                               string
}

func newFake(serverKey string) *FakeDriver {
	demo := base64.StdEncoding.EncodeToString([]byte(strings.Repeat("d", 32)))
	return &FakeDriver{ServerKey: serverKey, Peers: map[string]node.Peer{demo: {PublicKey: demo, AllowedIPs: "10.8.1.2/32"}}}
}
func (f *FakeDriver) Status(context.Context) node.Status {
	if f.FailStatus {
		return node.Status{State: "unreachable"}
	}
	s := node.Status{State: "operational", PublicKey: f.ServerKey, Observed: true, InterfaceUp: true, ServiceActive: true, CheckedAt: time.Now()}
	for _, peer := range f.Peers {
		s.Peers = append(s.Peers, peer)
	}
	s.PeerCount = len(s.Peers)
	return s
}
func (f *FakeDriver) ApplyPeer(_ context.Context, p node.PeerConfig) error {
	f.ApplyCalls++
	if f.BeforeApply != nil {
		fn := f.BeforeApply
		f.BeforeApply = nil
		fn()
	}
	if f.FailApply || p.PublicKey == f.ApplyFailureKey {
		return errors.New("test node apply failure")
	}
	if !f.FalseAcknowledgement {
		f.Peers[p.PublicKey] = node.Peer{PublicKey: p.PublicKey, AllowedIPs: p.Address + "/32"}
	}
	return nil
}
func (f *FakeDriver) RemovePeer(_ context.Context, p node.PeerConfig) error {
	f.RemoveCalls++
	if f.FailRemove {
		return errors.New("test node remove failure")
	}
	if !f.FalseAcknowledgement {
		delete(f.Peers, p.PublicKey)
	}
	return nil
}

func TestPostgresLifecycleAndRestart(t *testing.T) {
	f := testDatabase(t)
	ctx := context.Background()
	driver := newFake(f.Node.PublicKey)
	worker := reconcile.New(f.Store, f.Node.ID, driver)
	d, config, err := f.Store.Create(ctx, "University laptop", f.Node.ID, generateTestConfig)
	if err != nil {
		t.Fatal(err)
	}
	if d.State != "pending" || d.Address != "10.8.1.3" || !strings.Contains(config, "Address = 10.8.1.3/32") {
		t.Fatal("invalid pending allocation/configuration")
	}
	if err = worker.Once(ctx); err != nil {
		t.Fatal(err)
	}
	d, err = f.Store.Device(ctx, d.ID)
	if err != nil || d.State != "active" || driver.ApplyCalls != 1 {
		t.Fatal("peer was not confirmed active")
	}
	reopened, err := store.Open(ctx, f.DSN)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.DB.Close()
	persisted, err := reopened.Device(ctx, d.ID)
	if err != nil || persisted.State != "active" {
		t.Fatal("device did not survive reopening the application store")
	}
	if err = reopened.Migrate(ctx); err != nil {
		t.Fatal("migration not idempotent", err)
	}
	_, state, err := f.Store.Revoke(ctx, d.ID)
	if err != nil || state != "revoking" {
		t.Fatal("revoking desired state not persisted")
	}
	driver.FailRemove = true
	if err = worker.Once(ctx); err != nil {
		t.Fatal(err)
	}
	d, _ = f.Store.Device(ctx, d.ID)
	if d.State != "revoking" || d.LastError == "" {
		t.Fatal("failed revoke was falsely successful")
	}
	driver.FailRemove = false
	driver.FalseAcknowledgement = true
	worker.Once(ctx)
	d, _ = f.Store.Device(ctx, d.ID)
	if d.State != "revoking" {
		t.Fatal("unconfirmed removal marked revoked")
	}
	driver.FalseAcknowledgement = false
	if err = worker.Once(ctx); err != nil {
		t.Fatal(err)
	}
	d, _ = f.Store.Device(ctx, d.ID)
	if d.State != "revoked" || len(driver.Peers) != 1 {
		t.Fatal("revoke or unmanaged peer protection failed")
	}
	history, err := f.Store.History(ctx, d.ID)
	if err != nil {
		t.Fatal(err)
	}
	events := []string{}
	for _, event := range history {
		events = append(events, event.Event)
	}
	if strings.Join(events, ",") != "pending,active,revoking,revoked" {
		t.Fatal("incorrect lifecycle history", events)
	}
	nodes, err := f.Store.Nodes(ctx)
	if err != nil || nodes[0].Drift == "[]" {
		t.Fatal("unmanaged peer not reported as drift")
	}
}

func TestNodeFailureRetryAndRepair(t *testing.T) {
	f := testDatabase(t)
	ctx := context.Background()
	driver := newFake(f.Node.PublicKey)
	worker := reconcile.New(f.Store, f.Node.ID, driver)
	d, _, err := f.Store.Create(ctx, "Retry device", f.Node.ID, generateTestConfig)
	if err != nil {
		t.Fatal(err)
	}
	driver.FailStatus = true
	worker.Once(ctx)
	current, _ := f.Store.Device(ctx, d.ID)
	if current.State != "pending" || current.LastError == "" || driver.ApplyCalls != 0 {
		t.Fatal("failed observation was marked successful")
	}
	driver.FailStatus = false
	driver.FailApply = true
	worker.Once(ctx)
	current, _ = f.Store.Device(ctx, d.ID)
	if current.State != "pending" || current.Attempts < 2 {
		t.Fatal("failed apply not retained for retry")
	}
	driver.FailApply = false
	driver.FalseAcknowledgement = true
	worker.Once(ctx)
	current, _ = f.Store.Device(ctx, d.ID)
	if current.State != "pending" {
		t.Fatal("acknowledgement without observed peer was trusted")
	}
	driver.FalseAcknowledgement = false
	worker.Once(ctx)
	current, _ = f.Store.Device(ctx, d.ID)
	if current.State != "active" {
		t.Fatal("retry did not activate peer")
	}
	delete(driver.Peers, d.PublicKey)
	worker.Once(ctx)
	if _, ok := driver.Peers[d.PublicKey]; !ok {
		t.Fatal("missing active peer not repaired")
	}
	if len(driver.Peers) != 2 {
		t.Fatal("unmanaged demonstration peer modified")
	}
}

func TestConstraintsAndConcurrentAllocation(t *testing.T) {
	f := testDatabase(t)
	ctx := context.Background()
	var wg sync.WaitGroup
	var mu sync.Mutex
	addresses := map[string]bool{}
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			d, _, err := f.Store.Create(ctx, "Concurrent", f.Node.ID, generateTestConfig)
			if err != nil {
				t.Error(err)
				return
			}
			mu.Lock()
			defer mu.Unlock()
			if addresses[d.Address] {
				t.Error("duplicate address allocated")
			}
			addresses[d.Address] = true
		}()
	}
	wg.Wait()
	if len(addresses) != 8 {
		t.Fatal("concurrent allocation lost requests")
	}
	devices, err := f.Store.Devices(ctx)
	if err != nil {
		t.Fatal(err)
	}
	d := devices[0]
	expectConstraint := func(err error, name string) {
		t.Helper()
		var pg *pgconn.PgError
		if !errors.As(err, &pg) || pg.Code != "23505" || pg.ConstraintName != name {
			t.Fatalf("expected %s unique constraint, got %v", name, err)
		}
	}
	_, err = f.Store.DB.Exec(`INSERT INTO peers(device_id,node_id,address) VALUES($1,$2,'10.8.1.200')`, d.ID, d.NodeID)
	expectConstraint(err, "peer_device_assignment")
	key := base64.StdEncoding.EncodeToString([]byte(strings.Repeat("n", 32)))
	var otherID int64
	if err = f.Store.DB.QueryRow(`INSERT INTO devices(owner_id,name,public_key) VALUES(1,'Other',$1) RETURNING id`, key).Scan(&otherID); err != nil {
		t.Fatal(err)
	}
	_, err = f.Store.DB.Exec(`INSERT INTO peers(device_id,node_id,address) VALUES($1,$2,$3::inet)`, otherID, d.NodeID, d.Address)
	expectConstraint(err, "peer_address_in_use")
	_, err = f.Store.DB.Exec(`INSERT INTO devices(owner_id,name,public_key) VALUES(1,'Duplicate',$1)`, d.PublicKey)
	expectConstraint(err, "devices_public_key_key")
	_, err = f.Store.DB.Exec(`INSERT INTO peers(device_id,node_id,address) VALUES($1,$2,'10.8.1.2')`, otherID, d.NodeID)
	var pg *pgconn.PgError
	if !errors.As(err, &pg) || pg.Code != "23514" {
		t.Fatal("reserved demonstration address accepted")
	}
}

func TestWorkerLockAndRevokeDuringApply(t *testing.T) {
	f := testDatabase(t)
	ctx := context.Background()
	driver := newFake(f.Node.PublicKey)
	worker := reconcile.New(f.Store, f.Node.ID, driver)
	d, _, err := f.Store.Create(ctx, "Racing revoke", f.Node.ID, generateTestConfig)
	if err != nil {
		t.Fatal(err)
	}
	tx, err := f.Store.DB.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = tx.Exec(`SELECT pg_advisory_xact_lock(724196,hashtext($1))`, f.Node.ID); err != nil {
		t.Fatal(err)
	}
	if err = worker.Once(ctx); err != nil {
		t.Fatal(err)
	}
	if driver.ApplyCalls != 0 {
		t.Fatal("second node worker bypassed database lock")
	}
	tx.Rollback()
	driver.BeforeApply = func() {
		if _, _, err := f.Store.Revoke(ctx, d.ID); err != nil {
			t.Error(err)
		}
	}
	if err = worker.Once(ctx); err != nil {
		t.Fatal(err)
	}
	current, _ := f.Store.Device(ctx, d.ID)
	if current.State != "revoking" {
		t.Fatal("apply overwrote a concurrent revoke")
	}
	if err = worker.Once(ctx); err != nil {
		t.Fatal(err)
	}
	current, _ = f.Store.Device(ctx, d.ID)
	if current.State != "revoked" {
		t.Fatal("concurrent revoke was lost")
	}
}

func TestWebOneTimeConfigurationAndCSRF(t *testing.T) {
	f := testDatabase(t)
	ctx := context.Background()
	driver := newFake(f.Node.PublicKey)
	worker := reconcile.New(f.Store, f.Node.ID, driver)
	app := newDeviceApplication(f.Store, map[string]node.NodeDriver{f.Node.ID: driver}, map[string]*reconcile.Worker{f.Node.ID: worker})
	request := func(method, path, body string) *httptest.ResponseRecorder {
		t.Helper()
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		r.Host = "127.0.0.1:8081"
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		w := httptest.NewRecorder()
		app.ServeHTTP(w, r)
		return w
	}
	form := request("GET", "/devices/new", "")
	token := regexp.MustCompile(`name="csrf" value="([^"]+)"`).FindStringSubmatch(form.Body.String())
	if len(token) != 2 {
		t.Fatal("missing CSRF token")
	}
	denied := request("POST", "/devices", "name=Denied&region=local-1")
	if denied.Code != 403 {
		t.Fatal("missing CSRF accepted")
	}
	created := request("POST", "/devices", url.Values{"name": {"<script>University</script>"}, "region": {f.Node.ID}, "csrf": {token[1]}}.Encode())
	if created.Code != 200 || created.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("create response failed: %d", created.Code)
	}
	match := regexp.MustCompile(`(?s)<textarea[^>]*>(.*?)</textarea>`).FindStringSubmatch(created.Body.String())
	if len(match) != 2 {
		t.Fatal("one-time configuration missing")
	}
	config := html.UnescapeString(match[1])
	privateLine := strings.Split(config, "\n")[1]
	id, err := strconv.ParseInt(created.Header().Get("X-Sismulnet-Device-ID"), 10, 64)
	if err != nil {
		t.Fatal(err)
	}
	d, err := f.Store.Device(ctx, id)
	if err != nil || d.State != "pending" {
		t.Fatal("create did not persist pending")
	}
	if strings.Contains(created.Body.String(), "<script>University</script>") {
		t.Fatal("device name not escaped")
	}
	worker.Once(ctx)
	detail := request("GET", "/devices/"+strconv.FormatInt(id, 10), "")
	if strings.Contains(detail.Body.String(), privateLine) || strings.Contains(detail.Body.String(), "<textarea") {
		t.Fatal("private configuration was retrievable again")
	}
	if request("GET", "/devices/"+strconv.FormatInt(id, 10)+"/configuration", "").Code != 404 {
		t.Fatal("unexpected config retrieval endpoint")
	}
	revoked := request("POST", "/devices/"+strconv.FormatInt(id, 10)+"/revoke", url.Values{"csrf": {token[1]}}.Encode())
	if revoked.Code != 200 || !strings.Contains(revoked.Body.String(), "revoking") {
		t.Fatal("revoking not shown")
	}
	worker.Once(ctx)
	d, _ = f.Store.Device(ctx, id)
	if d.State != "revoked" {
		t.Fatal("web revoke was not reconciled")
	}
	r := httptest.NewRequest("POST", "http://127.0.0.1:8081/devices", strings.NewReader(url.Values{"csrf": {token[1]}}.Encode()))
	r.Header.Set("Origin", "https://evil.invalid")
	r.Header.Set("Sec-Fetch-Site", "cross-site")
	w := httptest.NewRecorder()
	app.ServeHTTP(w, r)
	if w.Code != 403 {
		t.Fatal("cross-origin request accepted")
	}
}

func TestFailedPeerDoesNotBlockOtherDevices(t *testing.T) {
	f := testDatabase(t)
	ctx := context.Background()
	driver := newFake(f.Node.PublicKey)
	worker := reconcile.New(f.Store, f.Node.ID, driver)
	first, _, err := f.Store.Create(ctx, "Failure", f.Node.ID, generateTestConfig)
	if err != nil {
		t.Fatal(err)
	}
	second, _, err := f.Store.Create(ctx, "Healthy", f.Node.ID, generateTestConfig)
	if err != nil {
		t.Fatal(err)
	}
	driver.ApplyFailureKey = first.PublicKey
	if err = worker.Once(ctx); err != nil {
		t.Fatal(err)
	}
	if err = worker.Once(ctx); err != nil {
		t.Fatal(err)
	}
	bad, _ := f.Store.Device(ctx, first.ID)
	good, _ := f.Store.Device(ctx, second.ID)
	if bad.State != "pending" || bad.LastError == "" || good.State != "active" {
		t.Fatal("one failed peer blocked another device")
	}
	driver.ApplyFailureKey = ""
	if err = worker.Once(ctx); err != nil {
		t.Fatal(err)
	}
	bad, _ = f.Store.Device(ctx, first.ID)
	if bad.State != "active" {
		t.Fatal("failed peer was not retried")
	}
}

func TestDisabledOrWrongIdentityNodeDoesNotProvision(t *testing.T) {
	f := testDatabase(t)
	ctx := context.Background()
	driver := newFake(f.Node.PublicKey)
	worker := reconcile.New(f.Store, f.Node.ID, driver)
	d, _, err := f.Store.Create(ctx, "Protected node", f.Node.ID, generateTestConfig)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = f.Store.DB.Exec(`UPDATE nodes SET enabled=false WHERE id=$1`, f.Node.ID); err != nil {
		t.Fatal(err)
	}
	if err = worker.Once(ctx); err != nil {
		t.Fatal(err)
	}
	if driver.ApplyCalls != 0 {
		t.Fatal("disabled node changed")
	}
	if _, err = f.Store.DB.Exec(`UPDATE nodes SET enabled=true WHERE id=$1`, f.Node.ID); err != nil {
		t.Fatal(err)
	}
	driver.ServerKey = base64.StdEncoding.EncodeToString([]byte(strings.Repeat("z", 32)))
	if err = worker.Once(ctx); err != nil {
		t.Fatal(err)
	}
	current, _ := f.Store.Device(ctx, d.ID)
	if current.State != "pending" || driver.ApplyCalls != 0 {
		t.Fatal("wrong server identity was provisioned")
	}
}
