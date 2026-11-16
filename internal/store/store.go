package store

import (
	"context"
	"database/sql"
	_ "embed"
	"errors"
	"strings"
	"time"
	"unicode"

	_ "github.com/jackc/pgx/v5/stdlib"
)

//go:embed migrations/001_devices.sql
var schema string

var ErrInvalid = errors.New("invalid device name or region")
var ErrFull = errors.New("no free addresses on this node")

type Store struct{ DB *sql.DB }
type Node struct {
	ID, Region, Endpoint, PublicKey, LastError string
	LastObserved                               sql.NullTime
	Drift                                      string
}
type Device struct {
	ID, PeerID                                                            int64
	Name, NodeID, Region, PublicKey, Address, State, LastError, NodeError string
	CreatedAt                                                             time.Time
	LastObserved                                                          sql.NullTime
	LastHandshake                                                         int64
	Attempts                                                              int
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

// Migrate applies the additive first schema once, under a database lock.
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
	var exists bool
	if err = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM schema_migrations WHERE version=1)`).Scan(&exists); err != nil {
		return err
	}
	if !exists {
		if _, err = tx.ExecContext(ctx, schema); err != nil {
			return err
		}
		if _, err = tx.ExecContext(ctx, `INSERT INTO schema_migrations(version) VALUES(1)`); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// EnsureNode never silently replaces an existing node's endpoint or server key.
func (s *Store) EnsureNode(ctx context.Context, n Node) error {
	_, err := s.DB.ExecContext(ctx, `INSERT INTO nodes(id,region,endpoint,public_key) VALUES($1,$2,$3,$4) ON CONFLICT(id) DO NOTHING`, n.ID, n.Region, n.Endpoint, n.PublicKey)
	if err != nil {
		return err
	}
	var endpoint, key string
	if err = s.DB.QueryRowContext(ctx, `SELECT endpoint,public_key FROM nodes WHERE id=$1`, n.ID).Scan(&endpoint, &key); err != nil {
		return err
	}
	if endpoint != n.Endpoint || key != n.PublicKey {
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
	rows, err := s.DB.QueryContext(ctx, `SELECT id,region,endpoint,public_key,last_error,last_observed_at,drift::text FROM nodes WHERE enabled ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []Node{}
	for rows.Next() {
		var n Node
		if err = rows.Scan(&n.ID, &n.Region, &n.Endpoint, &n.PublicKey, &n.LastError, &n.LastObserved, &n.Drift); err != nil {
			return nil, err
		}
		result = append(result, n)
	}
	return result, rows.Err()
}

// Create serializes address allocation per node. Configuration generation happens
// before commit; only its public key is written to SQL, never the private config.
func (s *Store) Create(ctx context.Context, name, nodeID string, generate func(Node, string) (string, string, error)) (Device, string, error) {
	name = strings.TrimSpace(name)
	if name == "" || len([]rune(name)) > 100 || strings.IndexFunc(name, unicode.IsControl) >= 0 {
		return Device{}, "", ErrInvalid
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return Device{}, "", err
	}
	defer tx.Rollback()
	var n Node
	err = tx.QueryRowContext(ctx, `SELECT id,region,endpoint,public_key FROM nodes WHERE id=$1 AND enabled FOR UPDATE`, nodeID).Scan(&n.ID, &n.Region, &n.Endpoint, &n.PublicKey)
	if errors.Is(err, sql.ErrNoRows) {
		return Device{}, "", ErrInvalid
	}
	if err != nil {
		return Device{}, "", err
	}
	var address string
	err = tx.QueryRowContext(ctx, `SELECT host(inet '10.8.1.0'+candidate) FROM generate_series(3,254) candidate WHERE NOT EXISTS(SELECT 1 FROM peers WHERE node_id=$1 AND state<>'revoked' AND address=inet '10.8.1.0'+candidate) ORDER BY candidate LIMIT 1`, nodeID).Scan(&address)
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
	d := Device{Name: name, NodeID: n.ID, Region: n.Region, PublicKey: key, Address: address, State: "pending"}
	err = tx.QueryRowContext(ctx, `INSERT INTO devices(owner_id,name,public_key) VALUES(1,$1,$2) RETURNING id,created_at`, name, key).Scan(&d.ID, &d.CreatedAt)
	if err != nil {
		return Device{}, "", err
	}
	err = tx.QueryRowContext(ctx, `INSERT INTO peers(device_id,node_id,address) VALUES($1,$2,$3::inet) RETURNING id`, d.ID, nodeID, address).Scan(&d.PeerID)
	if err != nil {
		return Device{}, "", err
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO audit_log(actor_id,device_id,event) VALUES(1,$1,'pending')`, d.ID); err != nil {
		return Device{}, "", err
	}
	if err = tx.Commit(); err != nil {
		return Device{}, "", err
	}
	return d, config, nil
}

const deviceSelect = `SELECT d.id,p.id,d.name,p.node_id,n.region,d.public_key,host(p.address),p.state,p.last_error,n.last_error,d.created_at,p.last_observed_at,p.last_handshake,p.attempts FROM devices d JOIN peers p ON p.device_id=d.id JOIN nodes n ON n.id=p.node_id`

func scanDevices(rows *sql.Rows) ([]Device, error) {
	defer rows.Close()
	result := []Device{}
	for rows.Next() {
		var d Device
		if err := rows.Scan(&d.ID, &d.PeerID, &d.Name, &d.NodeID, &d.Region, &d.PublicKey, &d.Address, &d.State, &d.LastError, &d.NodeError, &d.CreatedAt, &d.LastObserved, &d.LastHandshake, &d.Attempts); err != nil {
			return nil, err
		}
		result = append(result, d)
	}
	return result, rows.Err()
}
func (s *Store) Devices(ctx context.Context) ([]Device, error) {
	rows, err := s.DB.QueryContext(ctx, deviceSelect+` ORDER BY d.id DESC`)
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
func (s *Store) Revoke(ctx context.Context, id int64) (string, string, error) {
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
		if _, err = tx.ExecContext(ctx, `INSERT INTO audit_log(actor_id,device_id,event) VALUES(1,$1,'revoking')`, id); err != nil {
			return "", "", err
		}
	}
	return nodeID, state, tx.Commit()
}

func (d Device) Activity() string {
	if d.State == "revoked" {
		return "peer removed"
	}
	if d.NodeError != "" || !d.LastObserved.Valid || time.Since(d.LastObserved.Time) > 20*time.Second {
		return "not observed recently"
	}
	if d.LastHandshake == 0 {
		return "never seen"
	}
	age := time.Now().Unix() - d.LastHandshake
	if age >= 0 && age <= 180 {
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
