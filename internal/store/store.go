package store

import (
	"context"
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode"

	_ "github.com/jackc/pgx/v5/stdlib"
)

//go:embed migrations/*.sql
var migrations embed.FS

// Applied in order; each file runs once inside the migration transaction.
var migrationFiles = []string{"001_devices.sql", "002_accounts_regions.sql", "003_drift_tunnels.sql", "004_region_availability.sql"}

var ErrInvalid = errors.New("invalid device name, type or region")
var ErrFull = errors.New("no free addresses on this node")
var ErrClosed = errors.New("region does not accept new devices")

// ActivityWindow is how recent a handshake must be to count as "active recently".
// It is an activity hint, not a WireGuard session state.
var ActivityWindow = 180 * time.Second

// ObservationWindow is how old the reconciler's last look at a peer may be before
// the peer shows as "not observed recently". It must exceed the reconcile interval.
var ObservationWindow = 20 * time.Second

type Store struct{ DB *sql.DB }
type Node struct {
	ID, Region, Endpoint, PublicKey, Subnet, LastError string
	LastObserved                                       sql.NullTime
	Drift                                              string
	Accepting                                          bool // offered for new devices
}
type Device struct {
	ID, PeerID, OwnerID                                                   int64
	Name, NodeID, Region, PublicKey, Address, State, LastError, NodeError string
	Kind, OwnerEmail                                                      string
	CreatedAt                                                             time.Time
	LastObserved                                                          sql.NullTime
	LastHandshake, RxBytes, TxBytes                                       int64
	Attempts                                                              int
	FullTunnel                                                            bool
}

// NewDevice is a registration request from the web form.
type NewDevice struct {
	OwnerID    int64
	Name, Kind string
	NodeID     string
	FullTunnel bool
}

// Open checks connectivity without including credentials in returned errors.
func Open(ctx context.Context, dsn string) (*Store, error) {
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, errors.New("invalid PostgreSQL configuration")
	}
	db.SetMaxOpenConns(8)
	db.SetMaxIdleConns(4)
	if err = db.PingContext(ctx); err != nil {
		db.Close()
		return nil, errors.New("PostgreSQL connection failed")
	}
	return &Store{DB: db}, nil
}

// Migrate applies pending schema versions in one transaction under a database lock,
// so two starting processes cannot interleave and a failure leaves no partial schema.
func (s *Store) Migrate(ctx context.Context) error {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock(724195)`); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations(version integer PRIMARY KEY, applied_at timestamptz NOT NULL DEFAULT now())`); err != nil {
		return err
	}
	for i, name := range migrationFiles {
		version := i + 1
		var exists bool
		if err = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM schema_migrations WHERE version=$1)`, version).Scan(&exists); err != nil {
			return err
		}
		if exists {
			continue
		}
		body, err := migrations.ReadFile("migrations/" + name)
		if err != nil {
			return err
		}
		if _, err = tx.ExecContext(ctx, string(body)); err != nil {
			return fmt.Errorf("migration %d: %w", version, err)
		}
		if _, err = tx.ExecContext(ctx, `INSERT INTO schema_migrations(version) VALUES($1)`, version); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// EnsureNode never silently replaces an existing node's endpoint, key or subnet.
func (s *Store) EnsureNode(ctx context.Context, n Node) error {
	_, err := s.DB.ExecContext(ctx, `INSERT INTO nodes(id,region,endpoint,public_key,subnet) VALUES($1,$2,$3,$4,$5::cidr) ON CONFLICT(id) DO NOTHING`, n.ID, n.Region, n.Endpoint, n.PublicKey, n.Subnet)
	if err != nil {
		return errors.New("cannot register node " + n.ID + "; check its subnet is a unique 10.8.x.0/24")
	}
	var endpoint, key, subnet string
	if err = s.DB.QueryRowContext(ctx, `SELECT endpoint,public_key,subnet::text FROM nodes WHERE id=$1`, n.ID).Scan(&endpoint, &key, &subnet); err != nil {
		return err
	}
	if endpoint != n.Endpoint || key != n.PublicKey || subnet != n.Subnet {
		return errors.New("node metadata differs; review the database node before changing it")
	}
	return nil
}

// UpdateEndpoint changes public metadata with an identity and old-value guard.
// Accepting the new endpoint too lets an interrupted external-file repair be retried.
func (s *Store) UpdateEndpoint(ctx context.Context, id, key, previous, next string) error {
	result, err := s.DB.ExecContext(ctx, `UPDATE nodes SET endpoint=$4 WHERE id=$1 AND public_key=$2 AND endpoint IN ($3,$4)`, id, key, previous, next)
	if err != nil {
		return errors.New("database endpoint update failed")
	}
	count, err := result.RowsAffected()
	if err != nil || count != 1 {
		return errors.New("node identity or previous endpoint differs; no metadata changed")
	}
	return nil
}

func (s *Store) Nodes(ctx context.Context) ([]Node, error) {
	rows, err := s.DB.QueryContext(ctx, `SELECT id,region,endpoint,public_key,subnet::text,last_error,last_observed_at,drift::text,accepting FROM nodes WHERE enabled ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []Node{}
	for rows.Next() {
		var n Node
		if err = rows.Scan(&n.ID, &n.Region, &n.Endpoint, &n.PublicKey, &n.Subnet, &n.LastError, &n.LastObserved, &n.Drift, &n.Accepting); err != nil {
			return nil, err
		}
		result = append(result, n)
	}
	return result, rows.Err()
}

// DeviceKinds are the selectable device types (icons only; no behavioural change).
var DeviceKinds = []string{"laptop", "phone", "tablet", "desktop", "other"}

// ValidDeviceName rejects empty, oversized and control-character names.
func ValidDeviceName(name string) bool {
	return name != "" && len([]rune(name)) <= 100 && strings.IndexFunc(name, unicode.IsControl) < 0
}

// Create serializes address allocation per node. Configuration generation happens
// before commit; only its public key is written to SQL, never the private config.
func (s *Store) Create(ctx context.Context, req NewDevice, generate func(Node, string) (string, string, error)) (Device, string, error) {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return Device{}, "", err
	}
	defer tx.Rollback()
	d, config, err := create(ctx, tx, req, generate, true, "")
	if err != nil {
		return Device{}, "", err
	}
	if err = tx.Commit(); err != nil {
		return Device{}, "", err
	}
	return d, config, nil
}

// create allocates an address and inserts the device and its pending peer in the
// caller's transaction. A closed region refuses new devices unless replacing one.
func create(ctx context.Context, tx *sql.Tx, req NewDevice, generate func(Node, string) (string, string, error), newDevice bool, detail string) (Device, string, error) {
	name, kind, nodeID, ownerID := strings.TrimSpace(req.Name), req.Kind, req.NodeID, req.OwnerID
	if !ValidDeviceName(name) || !slices.Contains(DeviceKinds, kind) {
		return Device{}, "", ErrInvalid
	}
	var n Node
	err := tx.QueryRowContext(ctx, `SELECT id,region,endpoint,public_key,subnet::text,accepting FROM nodes WHERE id=$1 AND enabled FOR UPDATE`, nodeID).Scan(&n.ID, &n.Region, &n.Endpoint, &n.PublicKey, &n.Subnet, &n.Accepting)
	if errors.Is(err, sql.ErrNoRows) {
		return Device{}, "", ErrInvalid
	}
	if err != nil {
		return Device{}, "", err
	}
	if newDevice && !n.Accepting {
		return Device{}, "", ErrClosed
	}
	// The node row lock serializes allocators; the partial unique index is the backstop.
	var address string
	err = tx.QueryRowContext(ctx, `SELECT host(set_masklen(n.subnet::inet + candidate, 32)) FROM nodes n, generate_series(3,254) candidate
		WHERE n.id=$1 AND NOT EXISTS(SELECT 1 FROM peers p WHERE p.node_id=n.id AND p.state<>'revoked' AND p.address=set_masklen(n.subnet::inet + candidate, 32))
		ORDER BY candidate LIMIT 1`, nodeID).Scan(&address)
	if errors.Is(err, sql.ErrNoRows) {
		return Device{}, "", ErrFull
	}
	if err != nil {
		return Device{}, "", err
	}
	config, key, err := generate(n, address)
	if err != nil {
		return Device{}, "", err
	}
	d := Device{Name: name, Kind: kind, NodeID: n.ID, Region: n.Region, PublicKey: key, Address: address, State: "pending", OwnerID: ownerID, FullTunnel: req.FullTunnel}
	err = tx.QueryRowContext(ctx, `INSERT INTO devices(owner_id,name,kind,public_key,full_tunnel) SELECT id,$2,$3,$4,$5 FROM users WHERE id=$1 AND active RETURNING id,created_at`, ownerID, name, kind, key, req.FullTunnel).Scan(&d.ID, &d.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return Device{}, "", ErrInvalid
	}
	if err != nil {
		return Device{}, "", err
	}
	err = tx.QueryRowContext(ctx, `INSERT INTO peers(device_id,node_id,address) VALUES($1,$2,$3::inet) RETURNING id`, d.ID, nodeID, address).Scan(&d.PeerID)
	if err != nil {
		return Device{}, "", err
	}
	if err = audit(ctx, tx, ownerID, d.ID, "pending", n.ID, detail); err != nil {
		return Device{}, "", err
	}
	return d, config, nil
}

// Regenerate replaces a lost configuration: the old peer moves to revoking and a new
// device with a new key and address is created in the same transaction, so the
// owner is never left with both or neither. Only the owner may regenerate, because
// the response contains the new private key.
// fullTunnel is what the new configuration actually grants: the region may have lost
// internet egress since the device was created.
func (s *Store) Regenerate(ctx context.Context, id, ownerID int64, fullTunnel bool, generate func(Node, string) (string, string, error)) (Device, string, error) {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return Device{}, "", err
	}
	defer tx.Rollback()
	var req NewDevice
	var state string
	err = tx.QueryRowContext(ctx, `SELECT d.owner_id,d.name,d.kind,p.node_id,d.full_tunnel,p.state FROM devices d JOIN peers p ON p.device_id=d.id WHERE d.id=$1 FOR UPDATE OF p`, id).
		Scan(&req.OwnerID, &req.Name, &req.Kind, &req.NodeID, &req.FullTunnel, &state)
	if errors.Is(err, sql.ErrNoRows) || err == nil && req.OwnerID != ownerID {
		return Device{}, "", sql.ErrNoRows
	}
	if err != nil {
		return Device{}, "", err
	}
	if state != "pending" && state != "active" {
		return Device{}, "", ErrInvalid
	}
	req.FullTunnel = fullTunnel
	if _, err = tx.ExecContext(ctx, `UPDATE peers SET state='revoking',last_error='' WHERE device_id=$1`, id); err != nil {
		return Device{}, "", err
	}
	if err = audit(ctx, tx, ownerID, id, "revoking", req.NodeID, "regenerated"); err != nil {
		return Device{}, "", err
	}
	d, config, err := create(ctx, tx, req, generate, false, fmt.Sprintf("replaces device %d", id))
	if err != nil {
		return Device{}, "", err
	}
	if err = tx.Commit(); err != nil {
		return Device{}, "", err
	}
	return d, config, nil
}

// SetNodeAccepting opens or closes a region for new devices. Existing peers and
// reconciliation are unaffected.
func (s *Store) SetNodeAccepting(ctx context.Context, actorID int64, id string, accepting bool) error {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	result, err := tx.ExecContext(ctx, `UPDATE nodes SET accepting=$2 WHERE id=$1 AND enabled`, id, accepting)
	if err != nil {
		return err
	}
	if count, err := result.RowsAffected(); err != nil || count != 1 {
		return sql.ErrNoRows
	}
	event := "region_closed"
	if accepting {
		event = "region_opened"
	}
	if err = audit(ctx, tx, actorID, 0, event, id, ""); err != nil {
		return err
	}
	return tx.Commit()
}

const deviceSelect = `SELECT d.id,p.id,d.owner_id,coalesce(u.email,u.display_name),d.name,d.kind,p.node_id,n.region,d.public_key,host(p.address),p.state,p.last_error,n.last_error,d.created_at,p.last_observed_at,p.last_handshake,p.rx_bytes,p.tx_bytes,p.attempts,d.full_tunnel
FROM devices d JOIN peers p ON p.device_id=d.id JOIN nodes n ON n.id=p.node_id JOIN users u ON u.id=d.owner_id`

func scanDevices(rows *sql.Rows) ([]Device, error) {
	defer rows.Close()
	result := []Device{}
	for rows.Next() {
		var d Device
		if err := rows.Scan(&d.ID, &d.PeerID, &d.OwnerID, &d.OwnerEmail, &d.Name, &d.Kind, &d.NodeID, &d.Region, &d.PublicKey, &d.Address, &d.State, &d.LastError, &d.NodeError, &d.CreatedAt, &d.LastObserved, &d.LastHandshake, &d.RxBytes, &d.TxBytes, &d.Attempts, &d.FullTunnel); err != nil {
			return nil, err
		}
		result = append(result, d)
	}
	return result, rows.Err()
}

// Devices lists one owner's devices, or every device when ownerID is 0 (admin view).
func (s *Store) Devices(ctx context.Context, ownerID int64) ([]Device, error) {
	rows, err := s.DB.QueryContext(ctx, deviceSelect+` WHERE $1=0 OR d.owner_id=$1 ORDER BY p.state='revoked', d.id DESC`, ownerID)
	if err != nil {
		return nil, err
	}
	return scanDevices(rows)
}
func (s *Store) Device(ctx context.Context, id int64) (Device, error) {
	rows, err := s.DB.QueryContext(ctx, deviceSelect+` WHERE d.id=$1`, id)
	if err != nil {
		return Device{}, err
	}
	devices, err := scanDevices(rows)
	if err != nil {
		return Device{}, err
	}
	if len(devices) == 0 {
		return Device{}, sql.ErrNoRows
	}
	return devices[0], nil
}
func (s *Store) PeersForNode(ctx context.Context, tx *sql.Tx, id string) ([]Device, error) {
	rows, err := tx.QueryContext(ctx, deviceSelect+` WHERE p.node_id=$1 ORDER BY p.attempts,p.id`, id)
	if err != nil {
		return nil, err
	}
	return scanDevices(rows)
}

// Revoke writes desired state only. The reconciler confirms actual removal later.
func (s *Store) Revoke(ctx context.Context, id, actorID int64) (string, string, error) {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return "", "", err
	}
	defer tx.Rollback()
	var nodeID, state string
	err = tx.QueryRowContext(ctx, `SELECT node_id,state FROM peers WHERE device_id=$1 FOR UPDATE`, id).Scan(&nodeID, &state)
	if err != nil {
		return "", "", err
	}
	if state == "pending" || state == "active" {
		state = "revoking"
		if _, err = tx.ExecContext(ctx, `UPDATE peers SET state='revoking',last_error='' WHERE device_id=$1`, id); err != nil {
			return "", "", err
		}
		if err = audit(ctx, tx, actorID, id, "revoking", nodeID, ""); err != nil {
			return "", "", err
		}
	}
	return nodeID, state, tx.Commit()
}

// InProgress reports a desired state the reconciler has not yet confirmed.
func (d Device) InProgress() bool { return d.State == "pending" || d.State == "revoking" }

// CanRevoke reports whether a revoke request would change desired state.
func (d Device) CanRevoke() bool { return d.State == "pending" || d.State == "active" }

// Activity is derived from the latest observed handshake. WireGuard has no session,
// so "inactive" means "no recent handshake", not "disconnected".
func (d Device) Activity() string {
	if d.State == "revoked" {
		return "peer removed"
	}
	if d.NodeError != "" || d.LastObserved.Valid && time.Since(d.LastObserved.Time) > ObservationWindow {
		return "not observed recently"
	}
	if d.LastHandshake == 0 || !d.LastObserved.Valid {
		return "never seen"
	}
	age := time.Now().Unix() - d.LastHandshake
	if age >= 0 && age <= int64(ActivityWindow/time.Second) {
		return "active recently"
	}
	return "inactive"
}

type Event struct {
	Event     string
	CreatedAt time.Time
}

func (s *Store) History(ctx context.Context, id int64) ([]Event, error) {
	rows, err := s.DB.QueryContext(ctx, `SELECT event,created_at FROM audit_log WHERE device_id=$1 ORDER BY id`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []Event{}
	for rows.Next() {
		var e Event
		if err = rows.Scan(&e.Event, &e.CreatedAt); err != nil {
			return nil, err
		}
		result = append(result, e)
	}
	return result, rows.Err()
}

// NodeSummary counts managed peers per lifecycle state for the admin dashboard.
type NodeSummary struct {
	NodeID                             string
	Pending, Active, Revoking, Revoked int
	Failing                            int
	RxBytes, TxBytes                   int64
}

func (s *Store) NodeSummaries(ctx context.Context) (map[string]NodeSummary, error) {
	rows, err := s.DB.QueryContext(ctx, `SELECT node_id,
		count(*) FILTER (WHERE state='pending'), count(*) FILTER (WHERE state='active'),
		count(*) FILTER (WHERE state='revoking'), count(*) FILTER (WHERE state='revoked'),
		count(*) FILTER (WHERE state IN ('pending','revoking') AND last_error<>''),
		coalesce(sum(rx_bytes) FILTER (WHERE state<>'revoked'),0), coalesce(sum(tx_bytes) FILTER (WHERE state<>'revoked'),0)
		FROM peers GROUP BY node_id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := map[string]NodeSummary{}
	for rows.Next() {
		var n NodeSummary
		if err = rows.Scan(&n.NodeID, &n.Pending, &n.Active, &n.Revoking, &n.Revoked, &n.Failing, &n.RxBytes, &n.TxBytes); err != nil {
			return nil, err
		}
		result[n.NodeID] = n
	}
	return result, rows.Err()
}

// DriftRemoval is an administrator's request to delete one unmanaged peer.
type DriftRemoval struct {
	ID        int64
	NodeID    string
	PublicKey string
	State     string
	LastError string
	Attempts  int
	CreatedAt time.Time
}

// RequestDriftRemoval records the request only; the node's reconciler executes it.
// Keys that belong to a managed device are refused here and again on the node.
func (s *Store) RequestDriftRemoval(ctx context.Context, actorID int64, nodeID, publicKey string) error {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var managed bool
	if err = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM peers p JOIN devices d ON d.id=p.device_id WHERE p.node_id=$1 AND d.public_key=$2 AND p.state<>'revoked')`, nodeID, publicKey).Scan(&managed); err != nil {
		return err
	}
	if managed {
		return ErrInvalid
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO drift_removals(node_id,public_key,requested_by) VALUES($1,$2,$3) ON CONFLICT DO NOTHING`, nodeID, publicKey, actorID); err != nil {
		return err
	}
	if err = audit(ctx, tx, actorID, 0, "drift_removal_requested", nodeID, publicKey); err != nil {
		return err
	}
	return tx.Commit()
}

// DriftRemovals lists recent requests, newest first, for the admin dashboard.
func (s *Store) DriftRemovals(ctx context.Context) ([]DriftRemoval, error) {
	rows, err := s.DB.QueryContext(ctx, `SELECT id,node_id,public_key,state,last_error,attempts,created_at FROM drift_removals ORDER BY id DESC LIMIT 20`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []DriftRemoval{}
	for rows.Next() {
		var r DriftRemoval
		if err = rows.Scan(&r.ID, &r.NodeID, &r.PublicKey, &r.State, &r.LastError, &r.Attempts, &r.CreatedAt); err != nil {
			return nil, err
		}
		result = append(result, r)
	}
	return result, rows.Err()
}
