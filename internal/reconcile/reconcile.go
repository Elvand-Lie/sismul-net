package reconcile

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"math"
	"sync"
	"time"

	"github.com/Elvand-Lie/sismul-net/internal/node"
	"github.com/Elvand-Lie/sismul-net/internal/store"
)

// Worker is the single writer for one node: web handlers only change desired state
// in PostgreSQL, and only this loop calls the NodeDriver to change the node.
type Worker struct {
	Store  *store.Store
	NodeID string
	Driver node.NodeDriver
	// Interval is the periodic check between wake signals. Each check is one SSH
	// status call to the node, so remote VPS nodes use a longer interval than the
	// local prototype. Zero means DefaultInterval.
	Interval time.Duration
	wake     chan struct{}

	mu   sync.Mutex
	last node.Status // latest observation, reused by dashboards instead of extra SSH calls
}

// DefaultInterval keeps the local demo responsive; wake signals make changes
// apply immediately either way.
const DefaultInterval = 3 * time.Second

func New(s *store.Store, id string, d node.NodeDriver) *Worker {
	return &Worker{Store: s, NodeID: id, Driver: d, wake: make(chan struct{}, 1)}
}

func (w *Worker) interval() time.Duration {
	if w.Interval <= 0 {
		return DefaultInterval
	}
	return w.Interval
}

// FreshFor is how long an observation counts as current: two check intervals, and
// at least 15 seconds, so dashboard polling never opens its own SSH session while
// the worker is on schedule.
func (w *Worker) FreshFor() time.Duration {
	return max(15*time.Second, 2*w.interval())
}

// Observed returns the latest node status seen by this worker, if it is recent.
func (w *Worker) Observed(maxAge time.Duration) (node.Status, bool) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.last.CheckedAt.IsZero() || time.Since(w.last.CheckedAt) > maxAge {
		return node.Status{}, false
	}
	return w.last, true
}

func (w *Worker) observe(ctx context.Context) node.Status {
	status := w.Driver.Status(ctx)
	w.mu.Lock()
	w.last = status
	w.mu.Unlock()
	return status
}

// Wake is a non-blocking hint after a desired-state commit. If it is dropped or the
// process stops first, the ticker still finds the pending row in PostgreSQL.
func (w *Worker) Wake() {
	select {
	case w.wake <- struct{}{}:
	default:
	}
}

// Run has one worker per configured node. Failed operations stay in SQL for retry.
func (w *Worker) Run(ctx context.Context) {
	ticker := time.NewTicker(w.interval())
	defer ticker.Stop()
	for {
		cycle, cancel := context.WithTimeout(ctx, 30*time.Second)
		if err := w.Once(cycle); err != nil && ctx.Err() == nil {
			log.Printf("reconcile %s: database cycle failed", w.NodeID)
		}
		cancel()
		select {
		case <-ctx.Done():
			return
		case <-w.wake:
		case <-ticker.C:
		}
	}
}

// Once uses a transaction-scoped advisory lock to exclude another app's worker.
// Remote operations are idempotent: a failed commit is safely retried next time.
func (w *Worker) Once(ctx context.Context) error {
	tx, err := w.Store.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var locked bool
	if err = tx.QueryRowContext(ctx, `SELECT pg_try_advisory_xact_lock(724196,hashtext($1))`, w.NodeID).Scan(&locked); err != nil {
		return err
	}
	if !locked {
		return nil
	}
	var enabled bool
	var expectedKey string
	if err = tx.QueryRowContext(ctx, `SELECT enabled,public_key FROM nodes WHERE id=$1`, w.NodeID).Scan(&enabled, &expectedKey); err != nil {
		return err
	}
	if !enabled {
		return tx.Commit()
	}
	devices, err := w.Store.PeersForNode(ctx, tx, w.NodeID)
	if err != nil {
		return err
	}
	status := w.observe(ctx)
	if !status.Observed || status.State != "operational" || status.PublicKey != expectedKey {
		message := "node observation unavailable"
		if status.Observed && status.PublicKey != expectedKey {
			message = "node server key differs from database"
		}
		// Peers before the node row: every transaction takes these locks in the order
		// peers, then nodes (Regenerate locks a peer and then its node).
		if _, err = tx.ExecContext(ctx, `UPDATE peers SET last_error='node observation unavailable',attempts=attempts+1 WHERE node_id=$1 AND state<>'revoked'`, w.NodeID); err != nil {
			return err
		}
		if _, err = tx.ExecContext(ctx, `UPDATE nodes SET last_error=$2 WHERE id=$1`, w.NodeID, message); err != nil {
			return err
		}
		return tx.Commit()
	}
	// mutated: this cycle made its one remote change. backlog: another peer still
	// needs one. progressed: the change was confirmed, so waking again is not a hot
	// loop on a failing peer.
	mutated, backlog, progressed := false, false, false
	for _, device := range devices {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if device.State == "revoked" {
			continue
		}
		observed, exists := find(status, device.PublicKey)
		action := ""
		var opErr error
		peer := node.PeerConfig{PublicKey: device.PublicKey, Address: device.Address}
		needsChange := device.State == "revoking" || device.State == "pending" || !exists || observed.AllowedIPs != device.Address+"/32"
		// One remote change per transaction keeps a slow batch from rolling back forever.
		// Least-attempted peers go first, so one failing device does not block the rest.
		if needsChange && mutated {
			backlog = true
			continue
		}
		if needsChange {
			mutated = true
		}
		switch {
		case device.State == "revoking":
			action = "revoked"
			opErr = w.Driver.RemovePeer(ctx, peer)
		case device.State == "pending" || !exists || observed.AllowedIPs != device.Address+"/32":
			action = "active"
			opErr = w.Driver.ApplyPeer(ctx, peer)
		}
		if action != "" && opErr == nil {
			status = w.observe(ctx)
			observed, exists = find(status, device.PublicKey)
			if !status.Observed || status.State != "operational" || action == "active" && (!exists || observed.AllowedIPs != device.Address+"/32") || action == "revoked" && exists {
				opErr = errors.New("node did not confirm the requested peer state")
			}
		}
		if opErr != nil {
			// Drivers expose sanitized errors only; no request/config secrets reach SQL.
			if _, err = tx.ExecContext(ctx, `UPDATE peers SET last_error=$2,attempts=attempts+1 WHERE id=$1 AND state<>'revoked'`, device.PeerID, opErr.Error()); err != nil {
				return err
			}
			continue
		}
		if action != "" {
			progressed = true
			expected := "revoking"
			if action == "active" {
				expected = device.State
			}
			result, e := tx.ExecContext(ctx, `UPDATE peers SET state=$2,last_error='',attempts=attempts+1,applied_at=CASE WHEN $2='active' THEN coalesce(applied_at,now()) ELSE applied_at END,revoked_at=CASE WHEN $2='revoked' THEN now() ELSE revoked_at END WHERE id=$1 AND state=$3`, device.PeerID, action, expected)
			if e != nil {
				return e
			}
			count, e := result.RowsAffected()
			if e != nil {
				return e
			}
			if count > 0 {
				if _, err = tx.ExecContext(ctx, `INSERT INTO audit_log(device_id,event) VALUES($1,$2)`, device.ID, action); err != nil {
					return err
				}
			}
		}
		if status.Observed && exists {
			// Counters are the node's current totals; they restart when a peer is re-added.
			// A removed peer keeps its last observed totals as history.
			if _, err = tx.ExecContext(ctx, `UPDATE peers SET last_observed_at=now(),last_handshake=greatest(last_handshake,$2),rx_bytes=$3,tx_bytes=$4 WHERE id=$1`, device.PeerID, observed.LatestHandshake, counter(observed.ReceiveBytes), counter(observed.TransmitBytes)); err != nil {
				return err
			}
		} else if status.Observed {
			if _, err = tx.ExecContext(ctx, `UPDATE peers SET last_observed_at=now() WHERE id=$1`, device.PeerID); err != nil {
				return err
			}
		}
	}
	if !status.Observed || status.State != "operational" {
		if _, err = tx.ExecContext(ctx, `UPDATE nodes SET last_error='node observation unavailable' WHERE id=$1`, w.NodeID); err != nil {
			return err
		}
		return tx.Commit()
	}
	// Unmanaged keys, including the demonstration peer, are reported and only removed
	// after an explicit administrator request.
	managed := map[string]bool{}
	for _, d := range devices {
		if d.State != "revoked" {
			managed[d.PublicKey] = true
		}
	}
	if !mutated {
		if status, err = w.removeRequestedDrift(ctx, tx, status, managed); err != nil {
			return err
		}
		if !status.Observed {
			// Keep the previous drift list rather than storing an empty observation.
			return tx.Commit()
		}
	}
	drift := []node.Peer{}
	for _, p := range status.Peers {
		if !managed[p.PublicKey] {
			drift = append(drift, p)
		}
	}
	data, err := json.Marshal(drift)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `UPDATE nodes SET last_observed_at=now(),last_error='',drift=$2::jsonb WHERE id=$1`, w.NodeID, string(data))
	if err != nil {
		return err
	}
	if err = tx.Commit(); err != nil {
		return err
	}
	if backlog && progressed {
		// Drain queued changes now instead of one per interval (30 s on remote nodes).
		w.Wake()
	}
	return nil
}

// removeRequestedDrift executes at most one pending administrator request per cycle.
// A key that became managed, or that the node refuses (protected), is marked
// refused and never retried; transient failures stay pending with an error.
func (w *Worker) removeRequestedDrift(ctx context.Context, tx *sql.Tx, status node.Status, managed map[string]bool) (node.Status, error) {
	var id int64
	var key string
	err := tx.QueryRowContext(ctx, `SELECT id,public_key FROM drift_removals WHERE node_id=$1 AND state='pending' ORDER BY attempts,id LIMIT 1 FOR UPDATE`, w.NodeID).Scan(&id, &key)
	if errors.Is(err, sql.ErrNoRows) {
		return status, nil
	}
	if err != nil {
		return status, err
	}
	finish := func(state, message, event string) error {
		if _, err := tx.ExecContext(ctx, `UPDATE drift_removals SET state=$2,last_error=$3,attempts=attempts+1,completed_at=now() WHERE id=$1`, id, state, message); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, `INSERT INTO audit_log(event,target,detail) VALUES($1,$2,$3)`, event, w.NodeID, key)
		return err
	}
	if managed[key] {
		return status, finish("refused", "key belongs to a managed device", "drift_removal_refused")
	}
	if _, present := find(status, key); !present {
		return status, finish("removed", "", "drift_removed")
	}
	opErr := w.Driver.RemoveDrift(ctx, key)
	if opErr == nil {
		status = w.observe(ctx)
		if _, present := find(status, key); present || !status.Observed {
			opErr = errors.New("node did not confirm drift removal")
		}
	}
	var rejected *node.RejectedError
	switch {
	case opErr == nil:
		return status, finish("removed", "", "drift_removed")
	case errors.As(opErr, &rejected):
		return status, finish("refused", opErr.Error(), "drift_removal_refused")
	}
	_, err = tx.ExecContext(ctx, `UPDATE drift_removals SET attempts=attempts+1,last_error=$2 WHERE id=$1`, id, opErr.Error())
	return status, err
}

func counter(v uint64) int64 {
	if v > math.MaxInt64 {
		return math.MaxInt64
	}
	return int64(v)
}

func find(status node.Status, key string) (node.Peer, bool) {
	for _, peer := range status.Peers {
		if peer.PublicKey == key {
			return peer, true
		}
	}
	return node.Peer{}, false
}
