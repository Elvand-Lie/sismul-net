package reconcile

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"time"

	"github.com/Elvand-Lie/sismul-net/internal/node"
	"github.com/Elvand-Lie/sismul-net/internal/store"
)

type Worker struct {
	Store  *store.Store
	NodeID string
	Driver node.NodeDriver
	wake   chan struct{}
}

func New(s *store.Store, id string, d node.NodeDriver) *Worker {
	return &Worker{Store: s, NodeID: id, Driver: d, wake: make(chan struct{}, 1)}
}
func (w *Worker) Wake() {
	select {
	case w.wake <- struct{}{}:
	default:
	}
}

// Run has one worker per configured node. Failed operations stay in SQL for retry.
func (w *Worker) Run(ctx context.Context) {
	ticker := time.NewTicker(3 * time.Second)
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
	status := w.Driver.Status(ctx)
	if !status.Observed || status.State != "operational" || status.PublicKey != expectedKey {
		message := "node observation unavailable"
		if status.Observed && status.PublicKey != expectedKey {
			message = "node server key differs from database"
		}
		if _, err = tx.ExecContext(ctx, `UPDATE nodes SET last_error=$2 WHERE id=$1`, w.NodeID, message); err != nil {
			return err
		}
		if _, err = tx.ExecContext(ctx, `UPDATE peers SET last_error='node observation unavailable',attempts=attempts+1 WHERE node_id=$1 AND state<>'revoked'`, w.NodeID); err != nil {
			return err
		}
		return tx.Commit()
	}
	mutated := false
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
			status = w.Driver.Status(ctx)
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
		if status.Observed {
			if _, err = tx.ExecContext(ctx, `UPDATE peers SET last_observed_at=now(),last_handshake=greatest(last_handshake,$2) WHERE id=$1`, device.PeerID, observed.LatestHandshake); err != nil {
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
	// Unmanaged keys, including the demonstration peer, are reported and never removed.
	managed := map[string]bool{}
	for _, d := range devices {
		if d.State != "revoked" {
			managed[d.PublicKey] = true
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
	return tx.Commit()
}

func find(status node.Status, key string) (node.Peer, bool) {
	for _, peer := range status.Peers {
		if peer.PublicKey == key {
			return peer, true
		}
	}
	return node.Peer{}, false
}
