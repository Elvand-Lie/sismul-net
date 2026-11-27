package main

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"net/netip"
	"net/url"
	"os"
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
func testSchema(t *testing.T) (*store.Store, string, NodeConfig) {
	t.Helper()
	path := os.Getenv("SISMULNET_TEST_CONFIG")
	if path == "" {
		t.Skip("set SISMULNET_TEST_CONFIG to the external application config for PostgreSQL tests")
	}
	config, err := loadConfig(path)
	if err != nil || len(config.Nodes) == 0 {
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
	return s, u.String(), config.Nodes[0]
}

func testDatabase(t *testing.T) databaseFixture {
	t.Helper()
	s, dsn, n := testSchema(t)
	ctx := context.Background()
	if err := s.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	record := store.Node{ID: n.ID, Region: n.Region, Endpoint: n.Endpoint, PublicKey: n.PublicKey, Subnet: n.Subnet}
	if err := s.EnsureNode(ctx, record); err != nil {
		t.Fatal(err)
	}
	return databaseFixture{s, dsn, record}
}
func generateTestConfig(n store.Node, address string) (string, string, error) {
	return wireguard.Generate(n.Endpoint, n.PublicKey, netip.MustParsePrefix(n.Subnet), address, wireguard.Tunnel{})
}

// newFake simulates the node with the original unmanaged .2 demonstration peer.
func newFake(serverKey string) *node.FakeDriver {
	demo := base64.StdEncoding.EncodeToString([]byte(strings.Repeat("d", 32)))
	f := node.NewFakeDriver("local-1", "Test region", serverKey)
	f.Peers[demo] = node.Peer{PublicKey: demo, AllowedIPs: "10.8.1.2/32"}
	return f
}

func TestPostgresLifecycleAndRestart(t *testing.T) {
	f := testDatabase(t)
	ctx := context.Background()
	driver := newFake(f.Node.PublicKey)
	worker := reconcile.New(f.Store, f.Node.ID, driver)
	d, config, err := f.Store.Create(ctx, store.NewDevice{OwnerID: 1, Name: "University laptop", Kind: "laptop", NodeID: f.Node.ID}, generateTestConfig)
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
	_, state, err := f.Store.Revoke(ctx, d.ID, 1)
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
	d, _, err := f.Store.Create(ctx, store.NewDevice{OwnerID: 1, Name: "Retry device", Kind: "laptop", NodeID: f.Node.ID}, generateTestConfig)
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
			d, _, err := f.Store.Create(ctx, store.NewDevice{OwnerID: 1, Name: "Concurrent", Kind: "laptop", NodeID: f.Node.ID}, generateTestConfig)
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
	devices, err := f.Store.Devices(ctx, 0)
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
	d, _, err := f.Store.Create(ctx, store.NewDevice{OwnerID: 1, Name: "Racing revoke", Kind: "laptop", NodeID: f.Node.ID}, generateTestConfig)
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
		if _, _, err := f.Store.Revoke(ctx, d.ID, 1); err != nil {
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

func TestFailedPeerDoesNotBlockOtherDevices(t *testing.T) {
	f := testDatabase(t)
	ctx := context.Background()
	driver := newFake(f.Node.PublicKey)
	worker := reconcile.New(f.Store, f.Node.ID, driver)
	first, _, err := f.Store.Create(ctx, store.NewDevice{OwnerID: 1, Name: "Failure", Kind: "laptop", NodeID: f.Node.ID}, generateTestConfig)
	if err != nil {
		t.Fatal(err)
	}
	second, _, err := f.Store.Create(ctx, store.NewDevice{OwnerID: 1, Name: "Healthy", Kind: "laptop", NodeID: f.Node.ID}, generateTestConfig)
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
	d, _, err := f.Store.Create(ctx, store.NewDevice{OwnerID: 1, Name: "Protected node", Kind: "laptop", NodeID: f.Node.ID}, generateTestConfig)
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

// Each region has its own subnet, worker and failure domain.
func TestIndependentRegions(t *testing.T) {
	f := testDatabase(t)
	ctx := context.Background()
	second := store.Node{ID: "region-2", Region: "Second region", Endpoint: "192.0.2.20:51820", PublicKey: base64.StdEncoding.EncodeToString([]byte(strings.Repeat("r", 32))), Subnet: "10.8.2.0/24"}
	if err := f.Store.EnsureNode(ctx, second); err != nil {
		t.Fatal(err)
	}
	firstDriver, secondDriver := newFake(f.Node.PublicKey), node.NewFakeDriver(second.ID, second.Region, second.PublicKey)
	firstWorker, secondWorker := reconcile.New(f.Store, f.Node.ID, firstDriver), reconcile.New(f.Store, second.ID, secondDriver)
	a, _, err := f.Store.Create(ctx, store.NewDevice{OwnerID: 1, Name: "First", Kind: "laptop", NodeID: f.Node.ID}, generateTestConfig)
	if err != nil {
		t.Fatal(err)
	}
	b, config, err := f.Store.Create(ctx, store.NewDevice{OwnerID: 1, Name: "Second", Kind: "phone", NodeID: second.ID}, generateTestConfig)
	if err != nil {
		t.Fatal(err)
	}
	if a.Address != "10.8.1.3" || b.Address != "10.8.2.3" || !strings.Contains(config, "AllowedIPs = 10.8.2.0/24") {
		t.Fatalf("regions share an address space: %s %s", a.Address, b.Address)
	}
	secondDriver.FailStatus = true // the second region is down
	firstWorker.Once(ctx)
	secondWorker.Once(ctx)
	if d, _ := f.Store.Device(ctx, a.ID); d.State != "active" {
		t.Fatal("a failing region blocked another region")
	}
	if d, _ := f.Store.Device(ctx, b.ID); d.State != "pending" || d.LastError == "" {
		t.Fatal("device on the failing region not kept pending with an error")
	}
	if _, ok := firstDriver.Peers[b.PublicKey]; ok {
		t.Fatal("peer applied to the wrong region")
	}
	secondDriver.FailStatus = false
	secondWorker.Once(ctx)
	if d, _ := f.Store.Device(ctx, b.ID); d.State != "active" || len(secondDriver.Peers) != 1 {
		t.Fatal("recovered region did not reconcile its own peer")
	}
}

// Transfer totals stay visible as history after the peer is removed from the node.
func TestCountersKeptAfterRevocation(t *testing.T) {
	f := testDatabase(t)
	ctx := context.Background()
	driver := newFake(f.Node.PublicKey)
	worker := reconcile.New(f.Store, f.Node.ID, driver)
	d, _, err := f.Store.Create(ctx, store.NewDevice{OwnerID: 1, Name: "Counted", Kind: "laptop", NodeID: f.Node.ID}, generateTestConfig)
	if err != nil {
		t.Fatal(err)
	}
	worker.Once(ctx)
	p := driver.Peers[d.PublicKey]
	p.ReceiveBytes, p.TransmitBytes, p.LatestHandshake = 5000, 7000, time.Now().Unix()
	driver.Peers[d.PublicKey] = p
	worker.Once(ctx)
	if _, _, err = f.Store.Revoke(ctx, d.ID, 1); err != nil {
		t.Fatal(err)
	}
	worker.Once(ctx)
	worker.Once(ctx)
	d, _ = f.Store.Device(ctx, d.ID)
	if d.State != "revoked" || d.RxBytes != 5000 || d.TxBytes != 7000 || d.LastHandshake == 0 {
		t.Fatalf("history lost after revocation: %+v", d)
	}
}
