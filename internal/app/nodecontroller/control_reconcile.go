package nodecontroller

import (
	"context"
	"fmt"
	"sort"
	"sync"
	"time"

	"github.com/rebeccapanel/rebecca/internal/app/nodeclient"
	"github.com/rebeccapanel/rebecca/internal/controltransport"
	nodev1 "github.com/rebeccapanel/rebecca/internal/proto/node/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (c Controller) reconcileControlLoop(ctx context.Context) {
	tick := time.NewTicker(2 * time.Second)
	defer tick.Stop()
	var workers sync.WaitGroup
	defer workers.Wait()
	slots := make(chan struct{}, 8)
	processing := make(map[int64]bool)
	var mu sync.Mutex
	var cursor int64
	for {
		var pending []int64
		if hub := c.control.hub(); hub != nil {
			hub.sweep(ctx)
			pending = c.pendingTransportNodes(ctx)
		}
		if len(pending) > 0 {
			start := sort.Search(len(pending), func(i int) bool { return pending[i] > cursor })
			for i := range pending {
				nodeID := pending[(start+i)%len(pending)]
				mu.Lock()
				if processing[nodeID] {
					mu.Unlock()
					continue
				}
				select {
				case slots <- struct{}{}:
					processing[nodeID] = true
					cursor = nodeID
					mu.Unlock()
					workers.Go(func() {
						defer func() {
							mu.Lock()
							delete(processing, nodeID)
							<-slots
							mu.Unlock()
						}()
						attempt, cancel := context.WithTimeout(ctx, 15*time.Second)
						defer cancel()
						c.reconcileControl(attempt, nodeID)
					})
				default:
					mu.Unlock()
				}
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}

func (c Controller) pendingTransportNodes(ctx context.Context) []int64 {
	rows, err := c.repo.db.QueryContext(ctx, `SELECT t.node_id FROM node_control_transports t
		JOIN nodes n ON n.id=t.node_id WHERE desired_generation<>active_generation
		AND (identity_revoked=0 OR desired_direction=?)
		AND LOWER(n.status) NOT IN ('disabled','limited','deleted') ORDER BY t.node_id`, controltransport.Direct)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var pending []int64
	for rows.Next() {
		var nodeID int64
		if err := rows.Scan(&nodeID); err != nil {
			return nil
		}
		pending = append(pending, nodeID)
	}
	return pending
}

func (c Controller) reconcileControl(ctx context.Context, nodeID int64) {
	unlock, err := c.lockNodeContext(ctx, nodeID)
	if err != nil {
		return
	}
	defer unlock()
	saved, err := loadTransport(ctx, c.repo.db, nodeID)
	if err != nil || saved.ActiveGeneration == saved.Generation {
		return
	}
	if err := c.tryControlSwitch(ctx, nodeID, saved); err != nil {
		message := status.Convert(err).Message()
		if len(message) > 250 {
			message = message[:250]
		}
		writeCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), time.Second)
		defer cancel()
		_, _ = c.repo.db.ExecContext(writeCtx, `UPDATE node_control_transports SET last_error=?
			WHERE node_id=? AND desired_generation=? AND active_generation<>? AND last_error<>?`,
			message, nodeID, saved.Generation, saved.Generation, message)
	}
}

func (c Controller) tryControlSwitch(ctx context.Context, nodeID int64, saved savedTransport) error {
	if saved.Direction == controltransport.Reverse && saved.IdentityRevoked {
		return status.Error(codes.FailedPrecondition, "reverse identity revoked; register a new node certificate")
	}
	node, err := c.repo.Node(ctx, nodeID)
	if err != nil {
		return status.Error(codes.Unavailable, "could not load the node")
	}
	if node.Status == "disabled" || node.Status == "limited" {
		return status.Error(codes.FailedPrecondition, "node is disabled or limited")
	}
	activation := &nodev1.TransportActivation{Direction: saved.Direction, Generation: saved.Generation}
	var candidate *nodeclient.Client
	if saved.Direction == controltransport.Reverse {
		candidate = c.control.hub().client(nodeID, saved.Generation)
	} else {
		// If the node already fenced the previous path before a lost reply,
		// probing the target first can finish the interrupted switch.
		probe, stop := context.WithTimeout(ctx, 3*time.Second)
		candidate, err = c.dialDirect(probe, node, true)
		stop()
		if err == nil {
			defer candidate.Close()
		} else {
			return status.Error(codes.Unavailable, "master cannot reach the node's direct management port")
		}
	}
	if candidate != nil {
		check, cancel := context.WithTimeout(ctx, 3*time.Second)
		_, err := candidate.Transport().Inspect(check, activation)
		cancel()
		if err == nil {
			return c.activateControl(ctx, node, candidate, activation)
		}
		if status.Code(err) == codes.Unimplemented {
			return status.Error(codes.FailedPrecondition, "upgrade Rebecca-node for transport changes")
		}
	}
	active, _, err := c.dial(ctx, nodeID)
	if err != nil {
		if saved.Direction == controltransport.Reverse && saved.HasCertificate {
			return status.Error(codes.Unavailable, "waiting for the reverse node; check the bootstrap, proxy and master port")
		}
		return status.Error(codes.Unavailable, "active management path is unreachable; register the node identity and use the bootstrap if needed")
	}
	profile, err := c.control.requestedProfile(nodeID, saved)
	if err != nil {
		return status.Error(codes.FailedPrecondition, err.Error())
	}
	prepared, err := active.Transport().Prepare(ctx, profile)
	if status.Code(err) == codes.Unimplemented {
		return status.Error(codes.FailedPrecondition, "upgrade Rebecca-node for transport changes")
	}
	if err != nil {
		return status.Error(codes.Unavailable, "node could not prepare the new control route")
	}
	if saved.Direction == controltransport.Direct {
		return c.activateControl(ctx, node, candidate, activation)
	}
	cert, err := decodeNodeIdentity(prepared.GetCertificatePem())
	if err != nil {
		return status.Error(codes.FailedPrecondition, "node returned an invalid reverse identity")
	}
	fingerprint := certificateHash(cert)
	if saved.Fingerprint != "" && saved.Fingerprint != fingerprint {
		return status.Error(codes.FailedPrecondition, "node identity differs from the enrolled certificate")
	}
	if saved.Fingerprint == "" {
		result, err := c.repo.db.ExecContext(ctx, `UPDATE node_control_transports SET certificate_fingerprint=?
			WHERE node_id=? AND desired_generation=? AND identity_revoked=0 AND certificate_fingerprint IS NULL
			AND NOT EXISTS (SELECT 1 FROM node_revoked_control_identities WHERE certificate_fingerprint=?)`,
			fingerprint, nodeID, saved.Generation, fingerprint)
		if err != nil {
			return status.Error(codes.FailedPrecondition, "could not register the node identity; it may already be registered")
		}
		if count, err := result.RowsAffected(); err != nil || count != 1 {
			return status.Error(codes.FailedPrecondition, "the submitted identity was revoked or the request changed")
		}
	}
	if prepared.GetPendingError() != "" {
		return status.Error(codes.Unavailable, prepared.GetPendingError())
	}
	return status.Error(codes.Unavailable, "waiting for the node to connect to the master through the configured route")
}

func (c Controller) activateControl(ctx context.Context, node NodeRow, client *nodeclient.Client, change *nodev1.TransportActivation) error {
	// Freeze the requested generation before sending a command that might
	// reach the node even if the response is lost.
	if _, err := c.repo.db.ExecContext(ctx, `UPDATE node_control_transports SET activating_generation=?
		WHERE node_id=? AND desired_generation=?`, change.GetGeneration(), node.ID, change.GetGeneration()); err != nil {
		return status.Error(codes.Unavailable, "could not record the activation attempt")
	}
	result, err := client.Transport().Activate(ctx, change)
	if err != nil || result.GetAppliedGeneration() != change.GetGeneration() || result.GetAppliedDirection() != change.GetDirection() {
		return status.Error(codes.Unavailable, "node has not confirmed activation")
	}
	res, err := c.repo.db.ExecContext(ctx, `UPDATE node_control_transports
		SET active_direction=?, active_generation=?, activating_generation=0, last_error='' WHERE node_id=? AND desired_generation=?`,
		change.GetDirection(), change.GetGeneration(), node.ID, change.GetGeneration())
	if err != nil {
		return status.Error(codes.Unavailable, "could not persist activation on the master")
	}
	if n, err := res.RowsAffected(); err != nil || n != 1 {
		return ErrTransportConflict
	}
	if c.nodeClients != nil {
		if cached, ok := c.nodeClients.LoadAndDelete(node.ID); ok {
			_ = cached.(cachedNodeClient).client.Close()
		}
	}
	var keep uint64
	if change.GetDirection() == controltransport.Reverse {
		keep = change.GetGeneration()
	}
	c.control.hub().drop(node.ID, keep)
	c.clearHealthFailures(node.ID)
	// Establish v1 capabilities promptly and reconcile through normal health.
	// An already-running Xray needs no new runtime revision just for a route change.
	if keep != 0 {
		refreshNodeHandshake(ctx, client)
	}
	return nil
}

func (h *reverseHub) sweep(ctx context.Context) {
	h.mu.Lock()
	snapshot := make(map[sessionKey]*reverseSession, len(h.sessions))
	for key, session := range h.sessions {
		snapshot[key] = session
	}
	h.mu.Unlock()
	if len(snapshot) == 0 {
		return
	}
	rows, err := h.repo.db.QueryContext(ctx, `SELECT t.node_id, t.active_direction, t.active_generation,
		t.desired_direction, t.desired_generation FROM node_control_transports t JOIN nodes n ON n.id=t.node_id
		WHERE t.identity_revoked=0 AND LOWER(n.status) NOT IN ('disabled','limited','deleted')
		AND (t.active_direction=? OR t.desired_direction=?)`, controltransport.Reverse, controltransport.Reverse)
	if err != nil {
		return
	}
	defer rows.Close()
	for rows.Next() {
		var id int64
		var active, desired string
		var activeGen, desiredGen uint64
		if err := rows.Scan(&id, &active, &activeGen, &desired, &desiredGen); err != nil {
			return
		}
		keepIfCurrent := func(direction string, generation uint64) {
			key := sessionKey{id, generation}
			if session := snapshot[key]; direction == controltransport.Reverse && session != nil && time.Now().Before(session.validUntil) {
				delete(snapshot, key)
			}
		}
		keepIfCurrent(active, activeGen)
		keepIfCurrent(desired, desiredGen)
	}
	if rows.Err() != nil {
		return
	}
	for key, session := range snapshot {
		h.mu.Lock()
		same := h.sessions[key] == session
		if same {
			delete(h.sessions, key)
		}
		h.mu.Unlock()
		if same {
			session.close()
		}
	}
}

func (c Controller) transportDialError(nodeID int64, generation uint64) error {
	return fmt.Errorf("node %d is waiting for its reverse control connection (generation %d)", nodeID, generation)
}

func (c Controller) lockCurrentTransportResult(ctx context.Context, node NodeRow, client *nodeclient.Client) (func(), bool) {
	if c.control == nil || node.ID == 0 {
		return func() {}, true
	}
	unlock, err := c.lockNodeContext(ctx, node.ID)
	if err != nil {
		return nil, false
	}
	active, err := loadTransport(ctx, c.repo.db, node.ID)
	if err != nil || active.ActiveGeneration != node.TransportGeneration {
		unlock()
		return nil, false
	}
	if active.ActiveDirection == controltransport.Reverse && client != nil && c.ControlListenerBound() {
		latest := c.control.hub().client(node.ID, node.TransportGeneration)
		if latest != nil && latest != client {
			unlock()
			return nil, false
		}
	}
	if active.ActiveDirection == controltransport.Direct && client != nil && c.nodeClients != nil {
		latest, ok := c.nodeClients.Load(node.ID)
		if !ok || latest.(cachedNodeClient).client != client {
			unlock()
			return nil, false
		}
	}
	return unlock, true
}
