package nodecontroller

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"github.com/rebeccapanel/rebecca/internal/app/freeze"
	"math"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/rebeccapanel/rebecca/internal/app/xrayconfig"
)

const usagePersistBatchSize = 200
const usageOnlineTouchInterval = 10 * time.Second

var (
	usageFlushMu        sync.Mutex
	usageHistoryFlushMu sync.Mutex
	usageUserWriteMu    sync.Mutex
)

type usageExecer interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
}

type UserUsageDelta struct {
	UserID             int64
	Value              int64
	Online             bool
	InboundCoefficient float64
}

type OutboundUsageDelta struct {
	Tag  string
	Up   int64
	Down int64
}

type InboundUsageDelta struct {
	Tag  string
	Up   int64
	Down int64
}

type UsagePersistOptions struct {
	SkipNodeUsageHistory     bool
	SkipNodeUserUsageHistory bool
}

type usageUserMapping struct {
	UserID    int64
	AdminID   sql.NullInt64
	ServiceID sql.NullInt64
}

type userSpeedIdentity struct {
	Username  string
	AdminID   *int64
	ServiceID *int64
}

type usageQueuedOperation struct {
	OperationType string
	UserID        int64
}

type UsageFlushResult struct {
	UserRows     int `json:"user_rows"`
	OutboundRows int `json:"outbound_rows"`
	Operations   int `json:"operations"`
}

type UsageHistoryFlushResult struct {
	UserRows       int `json:"user_rows"`
	OutboundRows   int `json:"outbound_rows"`
	OrphanUserRows int `json:"orphan_user_rows"`
}

type stagedUserUsageRow struct {
	ID          int64
	NodeID      int64
	UserID      int64
	UsedTraffic int64
	Online      bool
	CreatedAt   time.Time
}

type stagedOutboundUsageRow struct {
	ID              int64
	NodeID          int64
	Tag             string
	Uplink          int64
	Downlink        int64
	InboundUplink   int64
	InboundDownlink int64
	CreatedAt       time.Time
}

type usageHistoryKey struct {
	Bucket time.Time
	NodeID int64
}

type usageLifecycleRow struct {
	ID                   int64
	Status               string
	UsedTraffic          int64
	DataLimit            sql.NullInt64
	Expire               sql.NullInt64
	OnlineAt             any
	OnHoldExpireDuration sql.NullInt64
	OnHoldTimeout        any
	EditAt               any
	CreatedAt            any
	LastStatusChange     any
	ServiceID            sql.NullInt64
}

type usageNextPlanRow struct {
	ID                  int64
	DataLimit           int64
	Expire              sql.NullInt64
	AddRemainingTraffic bool
	FireOnEither        bool
	IncreaseDataLimit   bool
	StartOnFirstConnect bool
	TriggerOn           string
}

func (r Repository) UsageNodes(ctx context.Context, nodeID int64, limit int) ([]NodeRow, error) {
	query := `SELECT
	id,
	COALESCE(name, ''),
	address,
	port,
	api_port,
	status,
	xray_version,
	message,
	certificate,
	certificate_key,
	xray_config_mode,
	xray_config,
	usage_coefficient
FROM nodes
WHERE LOWER(COALESCE(status, '')) = 'connected'`
	args := []any{}
	if nodeID > 0 {
		query += ` AND id = ?`
		args = append(args, nodeID)
	}
	query += ` ORDER BY id`
	if limit > 0 {
		query += ` LIMIT ?`
		args = append(args, limit)
	}

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []NodeRow
	for rows.Next() {
		row, err := scanNodeRow(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, row)
	}
	return result, rows.Err()
}

func (r Repository) InboundUsageCoefficients(ctx context.Context) (map[string]float64, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT tag, COALESCE(usage_coefficient, 1) FROM inbounds`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := map[string]float64{}
	for rows.Next() {
		var tag string
		var coefficient float64
		if err := rows.Scan(&tag, &coefficient); err != nil {
			return nil, err
		}
		tag = strings.TrimSpace(tag)
		if tag != "" {
			result[tag] = normalizeUsageFactor(coefficient)
		}
	}
	return result, rows.Err()
}

func (r Repository) IPLimitedUserIDs(ctx context.Context) ([]string, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id FROM users WHERE COALESCE(ip_limit, 0) > 0`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []string
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		result = append(result, strconv.FormatInt(id, 10))
	}
	return result, rows.Err()
}

func (r Repository) UserSpeedIdentities(ctx context.Context, userIDs []int64) (map[int64]userSpeedIdentity, error) {
	result := make(map[int64]userSpeedIdentity, len(userIDs))
	err := forEachInt64Chunk(userIDs, usagePersistBatchSize, func(chunk []int64) error {
		rows, err := r.db.QueryContext(ctx, `SELECT id, username, admin_id, service_id FROM users WHERE id IN (`+placeholders(len(chunk))+`)`, int64Args(chunk)...)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var id int64
			var username string
			var adminID, serviceID sql.NullInt64
			if err := rows.Scan(&id, &username, &adminID, &serviceID); err != nil {
				return err
			}
			identity := userSpeedIdentity{Username: username}
			if adminID.Valid {
				value := adminID.Int64
				identity.AdminID = &value
			}
			if serviceID.Valid {
				value := serviceID.Int64
				identity.ServiceID = &value
			}
			result[id] = identity
		}
		return rows.Err()
	})
	return result, err
}

type nodeRowScanner interface {
	Scan(dest ...any) error
}

func scanNodeRow(scanner nodeRowScanner) (NodeRow, error) {
	var row NodeRow
	var xrayVersion, message, cert, key, mode sql.NullString
	var rawConfig sql.NullString
	err := scanner.Scan(
		&row.ID,
		&row.Name,
		&row.Address,
		&row.Port,
		&row.APIPort,
		&row.Status,
		&xrayVersion,
		&message,
		&cert,
		&key,
		&mode,
		&rawConfig,
		&row.UsageCoefficient,
	)
	if err != nil {
		return NodeRow{}, err
	}
	row.XrayVersion = xrayVersion.String
	row.Message = message.String
	row.Certificate = cert.String
	row.CertificateKey = key.String
	row.XrayConfigMode = mode.String
	if rawConfig.Valid && strings.TrimSpace(rawConfig.String) != "" {
		row.XrayConfig = json.RawMessage(rawConfig.String)
	}
	if row.UsageCoefficient <= 0 {
		row.UsageCoefficient = 1
	}
	return row, nil
}

func (r Repository) PersistCollectedUsage(ctx context.Context, node NodeRow, userDeltas []UserUsageDelta, outboundDeltas []OutboundUsageDelta, optionValues ...UsagePersistOptions) error {
	if len(userDeltas) == 0 && len(outboundDeltas) == 0 {
		return nil
	}
	options := mergeUsagePersistOptions(optionValues)
	if len(userDeltas) > 0 {
		usageUserWriteMu.Lock()
		defer usageUserWriteMu.Unlock()
	}
	now := time.Now().UTC()
	_, onlineUsers := aggregateUserUsageForStage(node, userDeltas)
	if err := r.touchUsersOnline(ctx, keysStructInt64(onlineUsers)); err != nil {
		return fmt.Errorf("update user online status: %w", err)
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	bucket := now.Truncate(time.Hour)

	filteredUsers, operations, err := r.persistUserUsage(ctx, tx, node, userDeltas, bucket, now, options)
	if err != nil {
		return fmt.Errorf("persist user usage: %w", err)
	}
	if err := r.persistOutboundUsage(ctx, tx, node, outboundDeltas, bucket, now, options); err != nil {
		return fmt.Errorf("persist outbound usage: %w", err)
	}
	if len(operations) > 0 {
		if err := r.enqueueUsageOperations(ctx, tx, operations, now); err != nil {
			return fmt.Errorf("enqueue usage operations: %w", err)
		}
	}
	_ = filteredUsers

	return tx.Commit()
}

func (r Repository) StoreCollectedUsage(ctx context.Context, node NodeRow, userBatchID string, userDeltas []UserUsageDelta, outboundBatchID string, outboundDeltas []OutboundUsageDelta, optionValues ...UsagePersistOptions) error {
	return r.StoreCollectedUsageWithInbounds(ctx, node, userBatchID, userDeltas, outboundBatchID, outboundDeltas, nil, optionValues...)
}

func (r Repository) StoreCollectedUsageWithInbounds(ctx context.Context, node NodeRow, userBatchID string, userDeltas []UserUsageDelta, outboundBatchID string, outboundDeltas []OutboundUsageDelta, inboundDeltas []InboundUsageDelta, optionValues ...UsagePersistOptions) error {
	if len(userDeltas) == 0 && len(outboundDeltas) == 0 && len(inboundDeltas) == 0 {
		return nil
	}
	options := mergeUsagePersistOptions(optionValues)
	userBatchID = strings.TrimSpace(userBatchID)
	outboundBatchID = strings.TrimSpace(outboundBatchID)

	normalizedUsers, onlineUsers := aggregateUserUsageForStage(node, userDeltas)
	normalizedOutbound := aggregateOutboundUsageForStage(outboundDeltas)
	normalizedInbound := aggregateInboundUsageForStage(inboundDeltas)
	if len(normalizedUsers) == 0 && len(onlineUsers) == 0 && len(normalizedOutbound) == 0 && len(normalizedInbound) == 0 {
		return nil
	}
	now := time.Now().UTC()
	directUserWrite := userBatchID == "" && len(normalizedUsers) > 0
	if directUserWrite {
		usageUserWriteMu.Lock()
		defer usageUserWriteMu.Unlock()
	}
	touchOnline := r.TouchUsersOnline
	if directUserWrite {
		touchOnline = r.touchUsersOnline
	}
	if err := touchOnline(ctx, keysStructInt64(onlineUsers)); err != nil {
		return fmt.Errorf("stage online users: %w", err)
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := r.queueRuntimeSyncForStaleUsersTx(ctx, tx, node.ID, unionInt64Keys(normalizedUsers, onlineUsers), now); err != nil {
		return fmt.Errorf("stage stale runtime user cleanup: %w", err)
	}

	var operations []usageQueuedOperation
	if len(normalizedUsers) > 0 {
		if userBatchID != "" {
			first, err := r.claimUsageBatch(ctx, tx, node.ID, "user", userBatchID)
			if err != nil {
				return fmt.Errorf("claim user usage batch: %w", err)
			}
			if first {
				if err := r.insertStagedUserUsage(ctx, tx, node.ID, userBatchID, normalizedUsers, now); err != nil {
					return fmt.Errorf("stage user usage: %w", err)
				}
			}
		} else {
			direct := usageMapToDeltas(normalizedUsers, onlineUsers)
			_, ops, err := r.persistUserUsage(ctx, tx, NodeRow{ID: node.ID, UsageCoefficient: 1}, direct, now.Truncate(time.Hour), now, options)
			if err != nil {
				return fmt.Errorf("persist unbatched user usage: %w", err)
			}
			operations = append(operations, ops...)
		}
	}
	if len(normalizedOutbound) > 0 || len(normalizedInbound) > 0 {
		if outboundBatchID != "" {
			first, err := r.claimUsageBatch(ctx, tx, node.ID, "outbound", outboundBatchID)
			if err != nil {
				return fmt.Errorf("claim outbound usage batch: %w", err)
			}
			if first {
				if err := r.insertStagedOutboundUsage(ctx, tx, node.ID, outboundBatchID, normalizedOutbound, normalizedInbound, now); err != nil {
					return fmt.Errorf("stage outbound usage: %w", err)
				}
			}
		} else {
			if err := r.persistOutboundUsage(ctx, tx, node, outboundMapToDeltas(normalizedOutbound), now.Truncate(time.Hour), now, options); err != nil {
				return fmt.Errorf("persist unbatched outbound usage: %w", err)
			}
			if err := r.persistInboundUsage(ctx, tx, inboundMapToDeltas(normalizedInbound)); err != nil {
				return fmt.Errorf("persist unbatched inbound usage: %w", err)
			}
		}
	}
	if len(operations) > 0 {
		if err := r.enqueueUsageOperations(ctx, tx, operations, now); err != nil {
			return fmt.Errorf("enqueue unbatched usage operations: %w", err)
		}
	}
	return tx.Commit()
}

func (r Repository) FlushStagedUsage(ctx context.Context, limit int, optionValues ...UsagePersistOptions) (UsageFlushResult, error) {
	if limit <= 0 {
		limit = 1000
	}
	usageFlushMu.Lock()
	defer usageFlushMu.Unlock()

	userRows, err := r.pendingStagedUserUsage(ctx, limit)
	if err != nil {
		return UsageFlushResult{}, err
	}
	outboundRows, err := r.pendingStagedOutboundUsage(ctx, limit)
	if err != nil {
		return UsageFlushResult{}, err
	}
	if len(userRows) == 0 && len(outboundRows) == 0 {
		return UsageFlushResult{}, nil
	}
	if len(userRows) > 0 {
		usageUserWriteMu.Lock()
		defer usageUserWriteMu.Unlock()
	}

	options := mergeUsagePersistOptions(optionValues)
	accountingOptions := options
	accountingOptions.SkipNodeUsageHistory = true
	accountingOptions.SkipNodeUserUsageHistory = true
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return UsageFlushResult{}, err
	}
	defer tx.Rollback()

	now := time.Now().UTC()
	bucket := now.Truncate(time.Hour)
	var operations []usageQueuedOperation

	for nodeID, rows := range groupStagedUsersByNode(userRows) {
		deltas := make([]UserUsageDelta, 0, len(rows))
		for _, row := range rows {
			deltas = append(deltas, UserUsageDelta{UserID: row.UserID, Value: row.UsedTraffic, Online: row.Online})
		}
		_, ops, err := r.persistUserUsage(ctx, tx, NodeRow{ID: nodeID, UsageCoefficient: 1}, deltas, bucket, now, accountingOptions)
		if err != nil {
			return UsageFlushResult{}, fmt.Errorf("flush staged user usage node=%d: %w", nodeID, err)
		}
		operations = append(operations, ops...)
	}
	for nodeID, rows := range groupStagedOutboundsByNode(outboundRows) {
		deltas := make([]OutboundUsageDelta, 0, len(rows))
		inboundDeltas := make([]InboundUsageDelta, 0, len(rows))
		for _, row := range rows {
			if row.Uplink > 0 || row.Downlink > 0 {
				deltas = append(deltas, OutboundUsageDelta{Tag: row.Tag, Up: row.Uplink, Down: row.Downlink})
			}
			if row.InboundUplink > 0 || row.InboundDownlink > 0 {
				inboundDeltas = append(inboundDeltas, InboundUsageDelta{Tag: row.Tag, Up: row.InboundUplink, Down: row.InboundDownlink})
			}
		}
		if err := r.persistOutboundUsage(ctx, tx, NodeRow{ID: nodeID, UsageCoefficient: 1}, deltas, bucket, now, accountingOptions); err != nil {
			return UsageFlushResult{}, fmt.Errorf("flush staged outbound usage node=%d: %w", nodeID, err)
		}
		if err := r.persistInboundUsage(ctx, tx, inboundDeltas); err != nil {
			return UsageFlushResult{}, fmt.Errorf("flush staged inbound usage node=%d: %w", nodeID, err)
		}
	}
	if len(operations) > 0 {
		if err := r.enqueueUsageOperations(ctx, tx, operations, now); err != nil {
			return UsageFlushResult{}, fmt.Errorf("enqueue staged usage operations: %w", err)
		}
	}
	if err := r.markStagedUserUsageProcessed(ctx, tx, stagedUserIDs(userRows), now); err != nil {
		return UsageFlushResult{}, err
	}
	if err := r.markStagedOutboundUsageProcessed(ctx, tx, stagedOutboundIDs(outboundRows), now); err != nil {
		return UsageFlushResult{}, err
	}
	if options.SkipNodeUserUsageHistory {
		if err := r.markStagedUserUsageHistoryProcessed(ctx, tx, stagedUserIDs(userRows), now); err != nil {
			return UsageFlushResult{}, err
		}
	}
	if options.SkipNodeUsageHistory {
		if err := r.markStagedOutboundUsageHistoryProcessed(ctx, tx, stagedOutboundIDs(outboundRows), now); err != nil {
			return UsageFlushResult{}, err
		}
	}
	if err := tx.Commit(); err != nil {
		return UsageFlushResult{}, err
	}
	return UsageFlushResult{UserRows: len(userRows), OutboundRows: len(outboundRows), Operations: len(operations)}, nil
}

func (r Repository) FlushStagedUsageHistory(ctx context.Context, limit int, options UsagePersistOptions) (UsageHistoryFlushResult, error) {
	if limit <= 0 {
		limit = 1000
	}
	usageHistoryFlushMu.Lock()
	defer usageHistoryFlushMu.Unlock()

	// A node may flush usage after its user was deleted. Replaying that stale
	// history row violates the users foreign key and otherwise retries forever.
	// Current (unprocessed) rows are intentionally left for the normal flush.
	orphanRows := 0
	if result, err := r.db.ExecContext(ctx, `DELETE FROM node_usage_user_queue
WHERE processed_at IS NOT NULL
  AND history_processed_at IS NULL
  AND NOT EXISTS (SELECT 1 FROM users WHERE users.id = node_usage_user_queue.user_id)`); err != nil {
		return UsageHistoryFlushResult{}, err
	} else if affected, err := result.RowsAffected(); err == nil {
		orphanRows = int(affected)
	}

	userRows, err := r.pendingStagedUserUsageHistory(ctx, limit)
	if err != nil {
		return UsageHistoryFlushResult{}, err
	}
	outboundRows, err := r.pendingStagedOutboundUsageHistory(ctx, limit)
	if err != nil {
		return UsageHistoryFlushResult{}, err
	}
	if len(userRows) == 0 && len(outboundRows) == 0 {
		return UsageHistoryFlushResult{OrphanUserRows: orphanRows}, nil
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return UsageHistoryFlushResult{}, err
	}
	defer tx.Rollback()
	userUsage := map[usageHistoryKey]map[int64]int64{}
	for _, row := range userRows {
		if options.SkipNodeUserUsageHistory {
			continue
		}
		if row.UsedTraffic <= 0 {
			continue
		}
		key := usageHistoryKey{Bucket: row.CreatedAt.Truncate(time.Hour), NodeID: row.NodeID}
		if userUsage[key] == nil {
			userUsage[key] = map[int64]int64{}
		}
		userUsage[key][row.UserID] = addUsageDelta(userUsage[key][row.UserID], row.UsedTraffic)
	}
	for key, usage := range userUsage {
		if err := r.batchUpsertNodeUserUsage(ctx, tx, key.Bucket, key.NodeID, usage); err != nil {
			return UsageHistoryFlushResult{}, err
		}
	}
	nodeUsage := map[usageHistoryKey]OutboundUsageDelta{}
	for _, row := range outboundRows {
		if options.SkipNodeUsageHistory {
			continue
		}
		key := usageHistoryKey{Bucket: row.CreatedAt.Truncate(time.Hour), NodeID: row.NodeID}
		delta := nodeUsage[key]
		delta.Up = addUsageDelta(delta.Up, row.Uplink)
		delta.Down = addUsageDelta(delta.Down, row.Downlink)
		nodeUsage[key] = delta
	}
	for key, usage := range nodeUsage {
		if usage.Up == 0 && usage.Down == 0 {
			continue
		}
		if err := r.upsertNodeUsage(ctx, tx, key.Bucket, key.NodeID, usage.Up, usage.Down); err != nil {
			return UsageHistoryFlushResult{}, err
		}
	}
	now := time.Now().UTC()
	if err := r.markStagedUserUsageHistoryProcessed(ctx, tx, stagedUserIDs(userRows), now); err != nil {
		return UsageHistoryFlushResult{}, err
	}
	if err := r.markStagedOutboundUsageHistoryProcessed(ctx, tx, stagedOutboundIDs(outboundRows), now); err != nil {
		return UsageHistoryFlushResult{}, err
	}
	if err := tx.Commit(); err != nil {
		return UsageHistoryFlushResult{}, err
	}
	return UsageHistoryFlushResult{UserRows: len(userRows), OutboundRows: len(outboundRows), OrphanUserRows: orphanRows}, nil
}

func mergeUsagePersistOptions(optionValues []UsagePersistOptions) UsagePersistOptions {
	var merged UsagePersistOptions
	for _, options := range optionValues {
		merged.SkipNodeUsageHistory = merged.SkipNodeUsageHistory || options.SkipNodeUsageHistory
		merged.SkipNodeUserUsageHistory = merged.SkipNodeUserUsageHistory || options.SkipNodeUserUsageHistory
	}
	return merged
}

func aggregateUserUsageForStage(node NodeRow, deltas []UserUsageDelta) (map[int64]int64, map[int64]struct{}) {
	aggregated := map[int64]int64{}
	onlineUsers := map[int64]struct{}{}
	for _, delta := range deltas {
		if delta.UserID <= 0 {
			continue
		}
		if delta.Online {
			onlineUsers[delta.UserID] = struct{}{}
		}
		if delta.Value <= 0 {
			continue
		}
		value := scaleUserUsage(delta.Value, node.UsageCoefficient, delta.InboundCoefficient)
		if value <= 0 {
			continue
		}
		aggregated[delta.UserID] = addUsageDelta(aggregated[delta.UserID], value)
		onlineUsers[delta.UserID] = struct{}{}
	}
	return aggregated, onlineUsers
}

func normalizeUsageFactor(value float64) float64 {
	if value <= 0 || math.IsNaN(value) || math.IsInf(value, 0) {
		return 1
	}
	return value
}

func scaleUserUsage(value int64, factors ...float64) int64 {
	if value <= 0 {
		return 0
	}
	factor := 1.0
	for _, item := range factors {
		factor *= normalizeUsageFactor(item)
		if math.IsInf(factor, 0) || factor >= float64(math.MaxInt64) {
			return math.MaxInt64
		}
	}
	scaled := math.Round(float64(value) * factor)
	if math.IsInf(scaled, 0) || scaled >= float64(math.MaxInt64) {
		return math.MaxInt64
	}
	if scaled <= 0 {
		return 0
	}
	return int64(scaled)
}

func aggregateOutboundUsageForStage(deltas []OutboundUsageDelta) map[string]OutboundUsageDelta {
	byTag := map[string]OutboundUsageDelta{}
	for _, delta := range deltas {
		tag := strings.TrimSpace(delta.Tag)
		if tag == "" {
			continue
		}
		item := byTag[tag]
		item.Tag = tag
		item.Up = addUsageDelta(item.Up, delta.Up)
		item.Down = addUsageDelta(item.Down, delta.Down)
		if item.Up != 0 || item.Down != 0 {
			byTag[tag] = item
		}
	}
	return byTag
}

func aggregateInboundUsageForStage(deltas []InboundUsageDelta) map[string]InboundUsageDelta {
	byTag := map[string]InboundUsageDelta{}
	for _, delta := range deltas {
		tag := xrayconfig.CanonicalInboundTag(delta.Tag)
		if tag == "" {
			continue
		}
		item := byTag[tag]
		item.Tag = tag
		item.Up = addUsageDelta(item.Up, delta.Up)
		item.Down = addUsageDelta(item.Down, delta.Down)
		if item.Up != 0 || item.Down != 0 {
			byTag[tag] = item
		}
	}
	return byTag
}

func addUsageDelta(current int64, delta int64) int64 {
	if delta <= 0 {
		return current
	}
	if current > math.MaxInt64-delta {
		return math.MaxInt64
	}
	return current + delta
}

func usageMapToDeltas(usageByUser map[int64]int64, onlineUsers map[int64]struct{}) []UserUsageDelta {
	seen := make(map[int64]struct{}, len(usageByUser)+len(onlineUsers))
	result := make([]UserUsageDelta, 0, len(usageByUser)+len(onlineUsers))
	for _, userID := range keysInt64(usageByUser) {
		_, online := onlineUsers[userID]
		result = append(result, UserUsageDelta{UserID: userID, Value: usageByUser[userID], Online: online})
		seen[userID] = struct{}{}
	}
	onlineIDs := keysStructInt64(onlineUsers)
	for _, userID := range onlineIDs {
		if _, ok := seen[userID]; ok {
			continue
		}
		result = append(result, UserUsageDelta{UserID: userID, Online: true})
	}
	return result
}

func outboundMapToDeltas(byTag map[string]OutboundUsageDelta) []OutboundUsageDelta {
	tags := make([]string, 0, len(byTag))
	for tag := range byTag {
		tags = append(tags, tag)
	}
	sort.Strings(tags)
	result := make([]OutboundUsageDelta, 0, len(tags))
	for _, tag := range tags {
		result = append(result, byTag[tag])
	}
	return result
}

func inboundMapToDeltas(byTag map[string]InboundUsageDelta) []InboundUsageDelta {
	tags := make([]string, 0, len(byTag))
	for tag := range byTag {
		tags = append(tags, tag)
	}
	sort.Strings(tags)
	result := make([]InboundUsageDelta, 0, len(tags))
	for _, tag := range tags {
		result = append(result, byTag[tag])
	}
	return result
}

func (r Repository) persistUserUsage(ctx context.Context, tx *sql.Tx, node NodeRow, deltas []UserUsageDelta, bucket time.Time, now time.Time, options UsagePersistOptions) (map[int64]int64, []usageQueuedOperation, error) {
	aggregated := map[int64]int64{}
	onlineUsers := map[int64]struct{}{}
	for _, delta := range deltas {
		if delta.UserID <= 0 {
			continue
		}
		if delta.Online {
			onlineUsers[delta.UserID] = struct{}{}
		}
		if delta.Value <= 0 {
			continue
		}
		value := scaleUserUsage(delta.Value, node.UsageCoefficient, delta.InboundCoefficient)
		if value <= 0 {
			continue
		}
		aggregated[delta.UserID] = addUsageDelta(aggregated[delta.UserID], value)
		onlineUsers[delta.UserID] = struct{}{}
	}
	if len(aggregated) == 0 && len(onlineUsers) == 0 {
		return aggregated, nil, nil
	}

	mapping, err := r.loadUsageUserMapping(ctx, tx, unionInt64Keys(aggregated, onlineUsers))
	if err != nil {
		return nil, nil, fmt.Errorf("load user mapping: %w", err)
	}
	if _, err := r.queueRuntimeSyncForStaleUsersTx(ctx, tx, node.ID, unionInt64Keys(aggregated, onlineUsers), now, mapping); err != nil {
		return nil, nil, fmt.Errorf("queue stale runtime user cleanup: %w", err)
	}
	if len(mapping) == 0 {
		return map[int64]int64{}, nil, nil
	}

	adminUsage := map[int64]int64{}
	serviceUsage := map[int64]int64{}
	adminServiceUsage := map[[2]int64]int64{}
	persistedUserUsage := map[int64]int64{}
	coefficients, err := r.adminServiceUsageCoefficientsTx(ctx, tx, mapping)
	if err != nil {
		return nil, nil, fmt.Errorf("load admin usage coefficients: %w", err)
	}

	for _, userID := range keysInt64(aggregated) {
		value := aggregated[userID]
		row, ok := mapping[userID]
		if !ok {
			delete(aggregated, userID)
			continue
		}
		persistedUserUsage[userID] = value
		charged := value
		if row.AdminID.Valid && row.ServiceID.Valid {
			pair := [2]int64{row.AdminID.Int64, row.ServiceID.Int64}
			charged = scaleUserUsage(value, coefficients[pair])
			adminServiceUsage[pair] += charged
		}
		if row.AdminID.Valid {
			adminUsage[row.AdminID.Int64] += charged
		}
		if row.ServiceID.Valid {
			serviceUsage[row.ServiceID.Int64] += value
		}
	}
	if len(persistedUserUsage) > 0 {
		if err := r.batchIncrementUsersUsage(ctx, tx, persistedUserUsage); err != nil {
			return nil, nil, fmt.Errorf("update user usage: %w", err)
		}
		if !options.SkipNodeUserUsageHistory {
			if err := r.batchUpsertNodeUserUsage(ctx, tx, bucket, node.ID, persistedUserUsage); err != nil {
				return nil, nil, fmt.Errorf("upsert node user usage node=%d: %w", node.ID, err)
			}
		}
	}

	for _, adminID := range keysInt64(adminUsage) {
		value := adminUsage[adminID]
		if _, err := tx.ExecContext(
			ctx,
			`UPDATE admins
SET users_usage = COALESCE(users_usage, 0) + ?,
    lifetime_usage = COALESCE(lifetime_usage, 0) + ?
WHERE id = ?`,
			value,
			value,
			adminID,
		); err != nil {
			return nil, nil, fmt.Errorf("update admin %d usage: %w", adminID, err)
		}
	}

	for _, serviceID := range keysInt64(serviceUsage) {
		value := serviceUsage[serviceID]
		if _, err := tx.ExecContext(
			ctx,
			`UPDATE services
SET used_traffic = COALESCE(used_traffic, 0) + ?,
    lifetime_used_traffic = COALESCE(lifetime_used_traffic, 0) + ?,
    users_usage = COALESCE(users_usage, 0) + ?,
    updated_at = ?
WHERE id = ?`,
			value,
			value,
			value,
			r.timeArg(now),
			serviceID,
		); err != nil {
			return nil, nil, fmt.Errorf("update service %d usage: %w", serviceID, err)
		}
	}

	for _, key := range keysAdminService(adminServiceUsage) {
		value := adminServiceUsage[key]
		if _, err := tx.ExecContext(
			ctx,
			`UPDATE service_admins
SET used_traffic = COALESCE(used_traffic, 0) + ?,
    lifetime_used_traffic = COALESCE(lifetime_used_traffic, 0) + ?,
    updated_at = ?
WHERE admin_id = ? AND service_id = ?`,
			value,
			value,
			r.timeArg(now),
			key[0],
			key[1],
		); err != nil {
			return nil, nil, fmt.Errorf("update admin-service admin=%d service=%d usage: %w", key[0], key[1], err)
		}
	}

	operations, err := r.enforceUsageLifecycle(ctx, tx, keysInt64(persistedUserUsage), now)
	if err != nil {
		return nil, nil, fmt.Errorf("enforce lifecycle: %w", err)
	}
	return persistedUserUsage, operations, nil
}

func (r Repository) adminServiceUsageCoefficientsTx(ctx context.Context, tx *sql.Tx, mapping map[int64]usageUserMapping) (map[[2]int64]float64, error) {
	serviceIDs := map[int64]struct{}{}
	for _, row := range mapping {
		if row.AdminID.Valid && row.ServiceID.Valid {
			serviceIDs[row.ServiceID.Int64] = struct{}{}
		}
	}
	coefficients := map[[2]int64]float64{}
	if len(serviceIDs) == 0 {
		return coefficients, nil
	}
	rows, err := tx.QueryContext(ctx, `SELECT s.id, COALESCE(s.usage_coefficient, 1), sa.admin_id, sa.usage_coefficient
FROM services s
LEFT JOIN service_admins sa ON sa.service_id = s.id
WHERE s.id IN (`+placeholders(len(serviceIDs))+`)`, int64Args(keysStructInt64(serviceIDs))...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	serviceDefaults := map[int64]float64{}
	overrides := map[[2]int64]float64{}
	for rows.Next() {
		var serviceID int64
		var serviceDefault float64
		var adminID sql.NullInt64
		var override sql.NullFloat64
		if err := rows.Scan(&serviceID, &serviceDefault, &adminID, &override); err != nil {
			return nil, err
		}
		serviceDefaults[serviceID] = normalizeUsageFactor(serviceDefault)
		if adminID.Valid && override.Valid {
			overrides[[2]int64{adminID.Int64, serviceID}] = normalizeUsageFactor(override.Float64)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for _, row := range mapping {
		if !row.AdminID.Valid || !row.ServiceID.Valid {
			continue
		}
		pair := [2]int64{row.AdminID.Int64, row.ServiceID.Int64}
		if override, ok := overrides[pair]; ok {
			coefficients[pair] = override
			continue
		}
		coefficients[pair] = serviceDefaults[row.ServiceID.Int64]
	}
	return coefficients, nil
}

func (r Repository) loadUsageUserMapping(ctx context.Context, tx *sql.Tx, userIDs []int64) (map[int64]usageUserMapping, error) {
	if len(userIDs) == 0 {
		return map[int64]usageUserMapping{}, nil
	}
	query := `SELECT id, admin_id, service_id FROM users WHERE COALESCE(status, '') IN ('active', 'on_hold') AND id IN (` + placeholders(len(userIDs)) + `)`
	rows, err := tx.QueryContext(ctx, query, int64Args(userIDs)...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := map[int64]usageUserMapping{}
	for rows.Next() {
		var row usageUserMapping
		if err := rows.Scan(&row.UserID, &row.AdminID, &row.ServiceID); err != nil {
			return nil, err
		}
		result[row.UserID] = row
	}
	return result, rows.Err()
}

func (r Repository) queueRuntimeSyncForStaleUsersTx(ctx context.Context, tx *sql.Tx, nodeID int64, reportedUserIDs []int64, now time.Time, loaded ...map[int64]usageUserMapping) (int, error) {
	if nodeID <= 0 || len(reportedUserIDs) == 0 {
		return 0, nil
	}
	mapping := map[int64]usageUserMapping{}
	var err error
	if len(loaded) > 0 && loaded[0] != nil {
		mapping = loaded[0]
	} else {
		mapping, err = r.loadUsageUserMapping(ctx, tx, reportedUserIDs)
		if err != nil {
			return 0, err
		}
	}
	staleCount := 0
	for _, userID := range reportedUserIDs {
		if userID <= 0 {
			continue
		}
		if _, ok := mapping[userID]; !ok {
			staleCount++
		}
	}
	if staleCount == 0 {
		return 0, nil
	}
	return staleCount, nil
}

func (r Repository) batchTouchUsersOnline(ctx context.Context, exec usageExecer, userIDs []int64, now time.Time) error {
	cutoff := now.Add(-usageOnlineTouchInterval)
	return forEachInt64Chunk(userIDs, usagePersistBatchSize, func(chunk []int64) error {
		query := `INSERT INTO user_presence (user_id, online_at)
SELECT id, ? FROM users
WHERE COALESCE(status, '') IN ('active', 'on_hold') AND id IN (` + placeholders(len(chunk)) + `)`
		args := make([]any, 0, 2+len(chunk))
		args = append(args, r.timeArg(now))
		args = append(args, int64Args(chunk)...)
		args = append(args, r.timeArg(cutoff))
		if r.dialect == "sqlite" {
			query += ` ON CONFLICT(user_id) DO UPDATE SET online_at = excluded.online_at
WHERE user_presence.online_at < ?`
		} else {
			query += ` ON DUPLICATE KEY UPDATE online_at = IF(user_presence.online_at < ?, VALUES(online_at), user_presence.online_at)`
		}
		_, err := exec.ExecContext(ctx, query, args...)
		return err
	})
}

func (r Repository) TouchUsersOnline(ctx context.Context, userIDs []int64) error {
	// ponytail: one process-wide lock coordinates the two batched writers of
	// users rows; shard it only if usage persistence becomes CPU-bound.
	usageUserWriteMu.Lock()
	defer usageUserWriteMu.Unlock()
	return r.touchUsersOnline(ctx, userIDs)
}

func (r Repository) touchUsersOnline(ctx context.Context, userIDs []int64) error {
	userIDs = uniquePositiveInt64(userIDs)
	if len(userIDs) == 0 {
		return nil
	}
	sort.Slice(userIDs, func(i, j int) bool { return userIDs[i] < userIDs[j] })
	now := time.Now().UTC()
	return retryTransientUsageWrite(ctx, func() error {
		// Each chunk is an independent, idempotent update. This avoids retaining
		// thousands of row locks while the next collector starts.
		return r.batchTouchUsersOnline(ctx, r.db, userIDs, now)
	})
}

func (r Repository) insertStagedUserUsage(ctx context.Context, tx *sql.Tx, nodeID int64, batchID string, usageByUser map[int64]int64, now time.Time) error {
	userIDs := keysInt64(usageByUser)
	return forEachInt64Chunk(userIDs, usagePersistBatchSize, func(chunk []int64) error {
		var builder strings.Builder
		builder.WriteString(`INSERT INTO node_usage_user_queue (node_id, batch_id, user_id, used_traffic, online, created_at, history_processed_at) VALUES `)
		args := make([]any, 0, len(chunk)*6)
		for i, userID := range chunk {
			if i > 0 {
				builder.WriteString(",")
			}
			builder.WriteString("(?, ?, ?, ?, 1, ?, NULL)")
			args = append(args, nodeID, batchID, userID, usageByUser[userID], r.timeArg(now))
		}
		if r.dialect == "sqlite" {
			builder.WriteString(` ON CONFLICT(node_id, batch_id, user_id) DO UPDATE SET online = CASE WHEN excluded.online > node_usage_user_queue.online THEN excluded.online ELSE node_usage_user_queue.online END`)
		} else {
			builder.WriteString(` ON DUPLICATE KEY UPDATE online = GREATEST(online, VALUES(online))`)
		}
		_, err := tx.ExecContext(ctx, builder.String(), args...)
		return err
	})
}

func (r Repository) insertStagedOutboundUsage(ctx context.Context, tx *sql.Tx, nodeID int64, batchID string, outbounds map[string]OutboundUsageDelta, inbounds map[string]InboundUsageDelta, now time.Time) error {
	tagSet := make(map[string]struct{}, len(outbounds)+len(inbounds))
	for tag := range outbounds {
		tagSet[tag] = struct{}{}
	}
	for tag := range inbounds {
		tagSet[tag] = struct{}{}
	}
	tags := make([]string, 0, len(tagSet))
	for tag := range tagSet {
		tags = append(tags, tag)
	}
	sort.Strings(tags)
	for start := 0; start < len(tags); start += usagePersistBatchSize {
		end := start + usagePersistBatchSize
		if end > len(tags) {
			end = len(tags)
		}
		chunk := tags[start:end]
		var builder strings.Builder
		builder.WriteString(`INSERT INTO node_usage_outbound_queue (node_id, batch_id, tag, uplink, downlink, inbound_uplink, inbound_downlink, created_at, history_processed_at) VALUES `)
		args := make([]any, 0, len(chunk)*8)
		for i, tag := range chunk {
			if i > 0 {
				builder.WriteString(",")
			}
			outbound := outbounds[tag]
			inbound := inbounds[tag]
			builder.WriteString("(?, ?, ?, ?, ?, ?, ?, ?, NULL)")
			args = append(args, nodeID, batchID, tag, outbound.Up, outbound.Down, inbound.Up, inbound.Down, r.timeArg(now))
		}
		if r.dialect == "sqlite" {
			builder.WriteString(` ON CONFLICT(node_id, batch_id, tag) DO UPDATE SET
inbound_uplink = CASE WHEN excluded.inbound_uplink > node_usage_outbound_queue.inbound_uplink THEN excluded.inbound_uplink ELSE node_usage_outbound_queue.inbound_uplink END,
inbound_downlink = CASE WHEN excluded.inbound_downlink > node_usage_outbound_queue.inbound_downlink THEN excluded.inbound_downlink ELSE node_usage_outbound_queue.inbound_downlink END
WHERE node_usage_outbound_queue.processed_at IS NULL`)
		} else {
			builder.WriteString(` ON DUPLICATE KEY UPDATE
inbound_uplink = IF(processed_at IS NULL, GREATEST(inbound_uplink, VALUES(inbound_uplink)), inbound_uplink),
inbound_downlink = IF(processed_at IS NULL, GREATEST(inbound_downlink, VALUES(inbound_downlink)), inbound_downlink)`)
		}
		if _, err := tx.ExecContext(ctx, builder.String(), args...); err != nil {
			return err
		}
	}
	return nil
}

func (r Repository) batchIncrementUsersUsage(ctx context.Context, tx *sql.Tx, usageByUser map[int64]int64) error {
	userIDs := keysInt64(usageByUser)
	return forEachInt64Chunk(userIDs, usagePersistBatchSize, func(chunk []int64) error {
		var builder strings.Builder
		builder.WriteString(`UPDATE users SET used_traffic = COALESCE(used_traffic, 0) + CASE id `)
		args := make([]any, 0, len(chunk)*3)
		for _, userID := range chunk {
			builder.WriteString("WHEN ? THEN ? ")
			args = append(args, userID, usageByUser[userID])
		}
		builder.WriteString(`ELSE 0 END WHERE id IN (`)
		builder.WriteString(placeholders(len(chunk)))
		builder.WriteString(`)`)
		args = append(args, int64Args(chunk)...)
		_, err := tx.ExecContext(ctx, builder.String(), args...)
		return err
	})
}

func (r Repository) batchUpsertNodeUserUsage(ctx context.Context, tx *sql.Tx, bucket time.Time, nodeID int64, usageByUser map[int64]int64) error {
	userIDs := keysInt64(usageByUser)
	return forEachInt64Chunk(userIDs, usagePersistBatchSize, func(chunk []int64) error {
		var builder strings.Builder
		builder.WriteString(`INSERT INTO node_user_usages (created_at, user_id, node_id, used_traffic) VALUES `)
		args := make([]any, 0, len(chunk)*4)
		for i, userID := range chunk {
			if i > 0 {
				builder.WriteString(",")
			}
			builder.WriteString("(?, ?, ?, ?)")
			args = append(args, r.timeArg(bucket), userID, nodeID, usageByUser[userID])
		}
		if r.dialect == "sqlite" {
			builder.WriteString(`
ON CONFLICT(created_at, user_id, node_id) DO UPDATE
SET used_traffic = COALESCE(node_user_usages.used_traffic, 0) + excluded.used_traffic`)
		} else {
			builder.WriteString(`
ON DUPLICATE KEY UPDATE used_traffic = COALESCE(used_traffic, 0) + VALUES(used_traffic)`)
		}
		_, err := tx.ExecContext(ctx, builder.String(), args...)
		return err
	})
}

func (r Repository) enforceUsageLifecycle(ctx context.Context, tx *sql.Tx, userIDs []int64, now time.Time) ([]usageQueuedOperation, error) {
	if len(userIDs) == 0 {
		return nil, nil
	}
	nowUnix := now.Unix()
	query := `SELECT id,
       status,
       COALESCE(used_traffic, 0),
       data_limit,
       expire,
	       (SELECT up.online_at FROM user_presence up WHERE up.user_id = users.id),
       on_hold_expire_duration,
       on_hold_timeout,
       edit_at,
       created_at,
       last_status_change,
       service_id
FROM users
WHERE id IN (` + placeholders(len(userIDs)) + `)
  AND status IN ('active', 'on_hold')
ORDER BY id`
	args := int64Args(userIDs)
	rows, err := tx.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	lifecycleRows := make([]usageLifecycleRow, 0, len(userIDs))
	var operations []usageQueuedOperation
	for rows.Next() {
		var row usageLifecycleRow
		if err := rows.Scan(
			&row.ID,
			&row.Status,
			&row.UsedTraffic,
			&row.DataLimit,
			&row.Expire,
			&row.OnlineAt,
			&row.OnHoldExpireDuration,
			&row.OnHoldTimeout,
			&row.EditAt,
			&row.CreatedAt,
			&row.LastStatusChange,
			&row.ServiceID,
		); err != nil {
			rows.Close()
			return nil, err
		}
		lifecycleRows = append(lifecycleRows, row)
	}
	if err := rows.Close(); err != nil {
		return nil, err
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	frozen, err := freeze.Load(ctx, tx)
	if err != nil {
		return nil, err
	}
	for _, row := range lifecycleRows {
		var serviceID *int64
		if row.ServiceID.Valid {
			serviceID = &row.ServiceID.Int64
		}
		cutoff := frozen.Cutoff(serviceID, nowUnix)

		activatedFromHold := false
		if row.Status == "on_hold" && usageShouldActivateOnHold(row, time.Unix(cutoff, 0).UTC()) {
			expire := any(nil)
			if row.Expire.Valid {
				expire = row.Expire.Int64
			}
			if row.OnHoldExpireDuration.Valid {
				expiresAt := now.Unix() + row.OnHoldExpireDuration.Int64
				expire = expiresAt
				row.Expire = sql.NullInt64{Int64: expiresAt, Valid: true}
			}
			if _, err := tx.ExecContext(
				ctx,
				`UPDATE users
SET status = 'active', expire = ?, on_hold_expire_duration = NULL, on_hold_timeout = NULL, last_status_change = ?
WHERE id = ?`,
				expire,
				r.timeArg(now),
				row.ID,
			); err != nil {
				return nil, err
			}
			if err := freeze.MarkUser(ctx, tx, row.ID, now); err != nil {
				return nil, err
			}
			activatedFromHold = true
			row.Status = "active"
		}

		limited := row.DataLimit.Valid && row.DataLimit.Int64 > 0 && row.UsedTraffic >= row.DataLimit.Int64
		expired := row.Expire.Valid && row.Expire.Int64 > 0 && row.Expire.Int64 <= cutoff
		if !limited && !expired {
			if activatedFromHold {
				operations = append(operations, usageQueuedOperation{OperationType: "enable_user", UserID: row.ID})
			}
			continue
		}

		plan, err := r.usageNextPlan(ctx, tx, row.ID)
		if err != nil {
			return nil, err
		}
		if plan != nil && usageNextPlanMatches(plan, row, limited, expired) {
			op, err := r.applyUsageNextPlan(ctx, tx, row, *plan, now)
			if err != nil {
				return nil, err
			}
			operations = append(operations, op)
			continue
		}

		targetStatus := "expired"
		if limited {
			targetStatus = "limited"
		}
		if _, err := tx.ExecContext(
			ctx,
			`UPDATE users SET status = ?, last_status_change = ? WHERE id = ?`,
			targetStatus,
			r.timeArg(now),
			row.ID,
		); err != nil {
			return nil, err
		}
		operations = append(operations, usageQueuedOperation{OperationType: "disable_user", UserID: row.ID})
	}
	return operations, nil
}

func (r Repository) persistOutboundUsage(ctx context.Context, tx *sql.Tx, node NodeRow, deltas []OutboundUsageDelta, bucket time.Time, now time.Time, options UsagePersistOptions) error {
	byTag := map[string]OutboundUsageDelta{}
	for _, delta := range deltas {
		tag := strings.TrimSpace(delta.Tag)
		if tag == "" {
			continue
		}
		item := byTag[tag]
		item.Tag = tag
		item.Up = addUsageDelta(item.Up, delta.Up)
		item.Down = addUsageDelta(item.Down, delta.Down)
		byTag[tag] = item
	}
	if len(byTag) == 0 {
		return nil
	}

	var totalUp, totalDown int64
	for _, delta := range byTag {
		totalUp = addUsageDelta(totalUp, delta.Up)
		totalDown = addUsageDelta(totalDown, delta.Down)
		if err := r.upsertOutboundTraffic(ctx, tx, node.ID, delta, now); err != nil {
			return fmt.Errorf("upsert outbound traffic tag=%s node=%d: %w", delta.Tag, node.ID, err)
		}
	}
	if totalUp != 0 || totalDown != 0 {
		if !options.SkipNodeUsageHistory {
			if err := r.upsertNodeUsage(ctx, tx, bucket, node.ID, totalUp, totalDown); err != nil {
				return fmt.Errorf("upsert node usage node=%d: %w", node.ID, err)
			}
		}
		if err := r.incrementSystemUsage(ctx, tx, totalUp, totalDown); err != nil {
			return fmt.Errorf("increment system usage: %w", err)
		}
		if _, err := tx.ExecContext(
			ctx,
			`UPDATE nodes
SET uplink = COALESCE(uplink, 0) + ?,
    downlink = COALESCE(downlink, 0) + ?
WHERE id = ?
  AND LOWER(COALESCE(status, '')) <> 'deleted'`,
			totalUp,
			totalDown,
			node.ID,
		); err != nil {
			return fmt.Errorf("update node %d totals: %w", node.ID, err)
		}
		if _, err := tx.ExecContext(
			ctx,
			`UPDATE nodes
SET status = 'limited',
    message = 'Data limit reached',
    last_status_change = ?
WHERE id = ?
  AND LOWER(COALESCE(status, '')) NOT IN ('deleted', 'disabled')
  AND data_limit IS NOT NULL
  AND data_limit > 0
  AND (COALESCE(uplink, 0) + COALESCE(downlink, 0)) >= data_limit`,
			r.timeArg(now),
			node.ID,
		); err != nil {
			return fmt.Errorf("limit node %d by data limit: %w", node.ID, err)
		}
	}
	return nil
}

func (r Repository) persistInboundUsage(ctx context.Context, tx *sql.Tx, deltas []InboundUsageDelta) error {
	byTag := aggregateInboundUsageForStage(deltas)
	tags := make([]string, 0, len(byTag))
	for tag := range byTag {
		tags = append(tags, tag)
	}
	sort.Strings(tags)
	for _, tag := range tags {
		delta := byTag[tag]
		if _, err := tx.ExecContext(ctx, `UPDATE inbounds
SET uplink = CASE
		WHEN COALESCE(uplink, 0) < 0 THEN ?
        WHEN COALESCE(uplink, 0) > ? THEN ?
        ELSE COALESCE(uplink, 0) + ?
    END,
    downlink = CASE
		WHEN COALESCE(downlink, 0) < 0 THEN ?
        WHEN COALESCE(downlink, 0) > ? THEN ?
        ELSE COALESCE(downlink, 0) + ?
    END
WHERE tag = ?`,
			delta.Up, math.MaxInt64-delta.Up, int64(math.MaxInt64), delta.Up,
			delta.Down, math.MaxInt64-delta.Down, int64(math.MaxInt64), delta.Down,
			tag,
		); err != nil {
			return fmt.Errorf("increment inbound %q: %w", tag, err)
		}
	}
	return nil
}

func (r Repository) upsertNodeUsage(ctx context.Context, tx *sql.Tx, bucket time.Time, nodeID int64, up int64, down int64) error {
	if r.dialect == "sqlite" {
		_, err := tx.ExecContext(
			ctx,
			`INSERT INTO node_usages (created_at, node_id, uplink, downlink)
VALUES (?, ?, ?, ?)
ON CONFLICT(created_at, node_id) DO UPDATE
SET uplink = COALESCE(node_usages.uplink, 0) + excluded.uplink,
    downlink = COALESCE(node_usages.downlink, 0) + excluded.downlink`,
			r.timeArg(bucket),
			nodeID,
			up,
			down,
		)
		return err
	}
	_, err := tx.ExecContext(
		ctx,
		`INSERT INTO node_usages (created_at, node_id, uplink, downlink)
VALUES (?, ?, ?, ?)
ON DUPLICATE KEY UPDATE
    uplink = COALESCE(uplink, 0) + VALUES(uplink),
    downlink = COALESCE(downlink, 0) + VALUES(downlink)`,
		r.timeArg(bucket),
		nodeID,
		up,
		down,
	)
	return err
}

func (r Repository) upsertOutboundTraffic(ctx context.Context, tx *sql.Tx, nodeID int64, delta OutboundUsageDelta, now time.Time) error {
	targetID := fmt.Sprintf("node:%d", nodeID)
	outboundID := "tag_" + delta.Tag
	if r.dialect == "sqlite" {
		_, err := tx.ExecContext(
			ctx,
			`INSERT INTO outbound_traffic (target_id, node_id, outbound_id, tag, uplink, downlink, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT(target_id, outbound_id) DO UPDATE
SET node_id = excluded.node_id,
    tag = excluded.tag,
    uplink = COALESCE(outbound_traffic.uplink, 0) + excluded.uplink,
    downlink = COALESCE(outbound_traffic.downlink, 0) + excluded.downlink,
    updated_at = excluded.updated_at`,
			targetID,
			nodeID,
			outboundID,
			delta.Tag,
			delta.Up,
			delta.Down,
			r.timeArg(now),
			r.timeArg(now),
		)
		return err
	}
	_, err := tx.ExecContext(
		ctx,
		`INSERT INTO outbound_traffic (target_id, node_id, outbound_id, tag, uplink, downlink, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?)
ON DUPLICATE KEY UPDATE
    node_id = VALUES(node_id),
    tag = VALUES(tag),
    uplink = COALESCE(uplink, 0) + VALUES(uplink),
    downlink = COALESCE(downlink, 0) + VALUES(downlink),
    updated_at = VALUES(updated_at)`,
		targetID,
		nodeID,
		outboundID,
		delta.Tag,
		delta.Up,
		delta.Down,
		r.timeArg(now),
		r.timeArg(now),
	)
	return err
}

func (r Repository) incrementSystemUsage(ctx context.Context, tx *sql.Tx, up int64, down int64) error {
	if r.dialect == "sqlite" {
		_, err := tx.ExecContext(
			ctx,
			`INSERT INTO master_usage (id, uplink, downlink)
VALUES (1, ?, ?)
ON CONFLICT(id) DO UPDATE
SET uplink = COALESCE(master_usage.uplink, 0) + excluded.uplink,
    downlink = COALESCE(master_usage.downlink, 0) + excluded.downlink`,
			up,
			down,
		)
		return err
	}
	_, err := tx.ExecContext(
		ctx,
		"INSERT INTO `master_usage` (id, uplink, downlink)\n"+
			`VALUES (1, ?, ?)
ON DUPLICATE KEY UPDATE
    uplink = COALESCE(uplink, 0) + VALUES(uplink),
    downlink = COALESCE(downlink, 0) + VALUES(downlink)`,
		up,
		down,
	)
	return err
}

func usageShouldActivateOnHold(user usageLifecycleRow, now time.Time) bool {
	base := usageDBTime(user.LastStatusChange)
	if created := usageDBTime(user.CreatedAt); created != nil {
		base = created
	}
	if edit := usageDBTime(user.EditAt); edit != nil {
		base = edit
	}
	if online := usageDBTime(user.OnlineAt); online != nil && (base == nil || !online.Before(*base)) {
		return true
	}
	timeout := usageDBTime(user.OnHoldTimeout)
	return timeout != nil && !timeout.After(now)
}

func usageDBTime(value any) *time.Time {
	switch typed := value.(type) {
	case nil:
		return nil
	case time.Time:
		parsed := typed.UTC()
		return &parsed
	case []byte:
		return parseUsageTime(string(typed))
	case string:
		return parseUsageTime(typed)
	default:
		return parseUsageTime(fmt.Sprint(typed))
	}
}

func parseUsageTime(value string) *time.Time {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}
	for _, layout := range []string{
		time.RFC3339Nano,
		time.RFC3339,
		"2006-01-02 15:04:05.999999999-07:00",
		"2006-01-02 15:04:05.999999-07:00",
		"2006-01-02 15:04:05-07:00",
		"2006-01-02 15:04:05.999999999",
		"2006-01-02 15:04:05.999999",
		"2006-01-02 15:04:05",
	} {
		if parsed, err := time.Parse(layout, value); err == nil {
			parsed = parsed.UTC()
			return &parsed
		}
	}
	return nil
}

func (r Repository) usageNextPlan(ctx context.Context, tx *sql.Tx, userID int64) (*usageNextPlanRow, error) {
	var plan usageNextPlanRow
	err := tx.QueryRowContext(
		ctx,
		`SELECT id,
		        COALESCE(data_limit, 0),
		        expire,
		        COALESCE(add_remaining_traffic, 0),
		        COALESCE(fire_on_either, 1),
		        COALESCE(increase_data_limit, 0),
		        COALESCE(start_on_first_connect, 0),
		        COALESCE(trigger_on, 'either')
		   FROM next_plans
		  WHERE user_id = ?
		  ORDER BY position, id
		  LIMIT 1`,
		userID,
	).Scan(
		&plan.ID,
		&plan.DataLimit,
		&plan.Expire,
		&plan.AddRemainingTraffic,
		&plan.FireOnEither,
		&plan.IncreaseDataLimit,
		&plan.StartOnFirstConnect,
		&plan.TriggerOn,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "no such table") {
			return nil, nil
		}
		return nil, err
	}
	return &plan, nil
}

func usageNextPlanMatches(plan *usageNextPlanRow, user usageLifecycleRow, limited bool, expired bool) bool {
	if plan == nil || (!limited && !expired) {
		return false
	}
	if plan.StartOnFirstConnect && usageDBTime(user.OnlineAt) == nil && user.UsedTraffic == 0 {
		return false
	}
	trigger := strings.TrimSpace(plan.TriggerOn)
	if trigger == "" {
		trigger = "either"
	}
	return plan.FireOnEither ||
		trigger == "either" ||
		(trigger == "data" && limited) ||
		(trigger == "expire" && expired) ||
		(limited && expired)
}

func (r Repository) applyUsageNextPlan(ctx context.Context, tx *sql.Tx, user usageLifecycleRow, plan usageNextPlanRow, now time.Time) (usageQueuedOperation, error) {
	currentLimit := int64(0)
	if user.DataLimit.Valid {
		currentLimit = user.DataLimit.Int64
	}
	newLimit := plan.DataLimit
	if plan.IncreaseDataLimit {
		newLimit = currentLimit + plan.DataLimit
	} else if plan.AddRemainingTraffic {
		remaining := currentLimit - user.UsedTraffic
		if remaining < 0 {
			remaining = 0
		}
		newLimit = plan.DataLimit + remaining
	}
	expire := any(nil)
	if user.Expire.Valid {
		expire = user.Expire.Int64
	}
	if plan.Expire.Valid {
		expire = plan.Expire.Int64
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO user_usage_logs (user_id, used_traffic_at_reset, reset_at) VALUES (?, ?, ?)`, user.ID, user.UsedTraffic, r.timeArg(now)); err != nil {
		return usageQueuedOperation{}, err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM node_user_usages WHERE user_id = ?`, user.ID); err != nil {
		return usageQueuedOperation{}, err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE users SET used_traffic = 0, data_limit = ?, expire = ?, status = 'active', last_status_change = ? WHERE id = ?`, newLimit, expire, r.timeArg(now), user.ID); err != nil {
		return usageQueuedOperation{}, err
	}
	if plan.Expire.Valid {
		if err := freeze.MarkUser(ctx, tx, user.ID, now); err != nil {
			return usageQueuedOperation{}, err
		}
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM next_plans WHERE id = ?`, plan.ID); err != nil {
		return usageQueuedOperation{}, err
	}
	if err := r.compactUsageNextPlans(ctx, tx, user.ID); err != nil {
		return usageQueuedOperation{}, err
	}
	opType := "update_user"
	if user.Status != "active" && user.Status != "on_hold" {
		opType = "enable_user"
	}
	return usageQueuedOperation{OperationType: opType, UserID: user.ID}, nil
}

func (r Repository) compactUsageNextPlans(ctx context.Context, tx *sql.Tx, userID int64) error {
	rows, err := tx.QueryContext(ctx, `SELECT id FROM next_plans WHERE user_id = ? ORDER BY position, id`, userID)
	if err != nil {
		return err
	}
	defer rows.Close()
	position := int64(0)
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE next_plans SET position = ? WHERE id = ?`, position, id); err != nil {
			return err
		}
		position++
	}
	return rows.Err()
}

func (r Repository) enqueueUsageOperations(ctx context.Context, tx *sql.Tx, operations []usageQueuedOperation, now time.Time) error {
	if len(operations) == 0 {
		return nil
	}
	rows, err := tx.QueryContext(ctx, `SELECT id FROM nodes WHERE LOWER(COALESCE(status, '')) = 'connected' ORDER BY id`)
	if err != nil {
		return err
	}
	var nodeIDs []int64
	for rows.Next() {
		var nodeID int64
		if err := rows.Scan(&nodeID); err != nil {
			rows.Close()
			return err
		}
		nodeIDs = append(nodeIDs, nodeID)
	}
	if err := rows.Close(); err != nil {
		return err
	}
	if len(nodeIDs) == 0 {
		return nil
	}
	payload, err := json.Marshal(map[string]string{"queued_at": now.Format(time.RFC3339Nano)})
	if err != nil {
		return err
	}
	for _, nodeID := range nodeIDs {
		for _, operation := range operations {
			if _, err := tx.ExecContext(ctx, `
UPDATE node_operations
SET status = 'done', updated_at = ?
WHERE node_id = ?
  AND user_id = ?
  AND status IN ('pending', 'retrying')
  AND operation_type IN ('add_user', 'update_user', 'remove_user', 'disable_user', 'enable_user')`,
				r.timeArg(now),
				nodeID,
				operation.UserID,
			); err != nil {
				return err
			}
			key := operationKey(operation.OperationType, nodeID, operation.UserID, now)
			_, err := tx.ExecContext(
				ctx,
				`INSERT INTO node_operations (operation_type, node_id, user_id, payload, status, attempts, idempotency_key, created_at, updated_at)
VALUES (?, ?, ?, ?, 'pending', 0, ?, ?, ?)`,
				operation.OperationType,
				nodeID,
				operation.UserID,
				string(payload),
				key,
				r.timeArg(now),
				r.timeArg(now),
			)
			if err != nil {
				return err
			}
		}
	}
	return nil
}

func (r Repository) queueSyncConfigTx(ctx context.Context, tx *sql.Tx, nodeID int64, payload any, now time.Time) error {
	if nodeID <= 0 {
		return nil
	}
	var existing int64
	err := tx.QueryRowContext(ctx, `
SELECT id
FROM node_operations
WHERE node_id = ?
  AND operation_type = 'sync_config'
  AND status IN ('pending', 'retrying')
  AND LOWER(COALESCE(payload, '')) NOT LIKE '%"config_json"%'
LIMIT 1`, nodeID).Scan(&existing)
	if err == nil {
		return nil
	}
	if err != sql.ErrNoRows {
		return err
	}
	payloadJSON, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	keySource := fmt.Sprintf("sync_config:%d:%s:%d", nodeID, string(payloadJSON), now.UnixNano())
	sum := sha256.Sum256([]byte(keySource))
	key := hex.EncodeToString(sum[:])
	_, err = tx.ExecContext(
		ctx,
		`INSERT INTO node_operations (operation_type, node_id, user_id, payload, status, attempts, idempotency_key, created_at, updated_at)
VALUES ('sync_config', ?, NULL, ?, 'pending', 0, ?, ?, ?)`,
		nodeID,
		string(payloadJSON),
		key,
		r.timeArg(now),
		r.timeArg(now),
	)
	if isNodeOperationUniqueConstraint(err) {
		return nil
	}
	return err
}

func (r Repository) pendingStagedUserUsage(ctx context.Context, limit int) ([]stagedUserUsageRow, error) {
	return r.queryStagedUserUsage(ctx, `SELECT id, node_id, user_id, used_traffic, online, created_at
FROM node_usage_user_queue
WHERE processed_at IS NULL
ORDER BY id
LIMIT ?`, limit)
}

func (r Repository) pendingStagedUserUsageHistory(ctx context.Context, limit int) ([]stagedUserUsageRow, error) {
	return r.queryStagedUserUsage(ctx, `SELECT id, node_id, user_id, used_traffic, online, created_at
FROM node_usage_user_queue
WHERE processed_at IS NOT NULL AND history_processed_at IS NULL
ORDER BY id
LIMIT ?`, limit)
}

func (r Repository) queryStagedUserUsage(ctx context.Context, query string, limit int) ([]stagedUserUsageRow, error) {
	rows, err := r.db.QueryContext(ctx, query, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]stagedUserUsageRow, 0, limit)
	for rows.Next() {
		var row stagedUserUsageRow
		var online int
		var createdAt any
		if err := rows.Scan(&row.ID, &row.NodeID, &row.UserID, &row.UsedTraffic, &online, &createdAt); err != nil {
			return nil, err
		}
		parsed := usageDBTime(createdAt)
		if parsed == nil {
			return nil, fmt.Errorf("invalid staged user usage created_at for row %d", row.ID)
		}
		row.Online = online != 0
		row.CreatedAt = *parsed
		result = append(result, row)
	}
	return result, rows.Err()
}

func (r Repository) pendingStagedOutboundUsage(ctx context.Context, limit int) ([]stagedOutboundUsageRow, error) {
	return r.queryStagedOutboundUsage(ctx, `SELECT id, node_id, tag, uplink, downlink, inbound_uplink, inbound_downlink, created_at
FROM node_usage_outbound_queue
WHERE processed_at IS NULL
ORDER BY id
LIMIT ?`, limit)
}

func (r Repository) pendingStagedOutboundUsageHistory(ctx context.Context, limit int) ([]stagedOutboundUsageRow, error) {
	return r.queryStagedOutboundUsage(ctx, `SELECT id, node_id, tag, uplink, downlink, inbound_uplink, inbound_downlink, created_at
FROM node_usage_outbound_queue
WHERE processed_at IS NOT NULL AND history_processed_at IS NULL
ORDER BY id
LIMIT ?`, limit)
}

func (r Repository) queryStagedOutboundUsage(ctx context.Context, query string, limit int) ([]stagedOutboundUsageRow, error) {
	rows, err := r.db.QueryContext(ctx, query, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]stagedOutboundUsageRow, 0, limit)
	for rows.Next() {
		var row stagedOutboundUsageRow
		var createdAt any
		if err := rows.Scan(&row.ID, &row.NodeID, &row.Tag, &row.Uplink, &row.Downlink, &row.InboundUplink, &row.InboundDownlink, &createdAt); err != nil {
			return nil, err
		}
		parsed := usageDBTime(createdAt)
		if parsed == nil {
			return nil, fmt.Errorf("invalid staged outbound usage created_at for row %d", row.ID)
		}
		row.CreatedAt = *parsed
		result = append(result, row)
	}
	return result, rows.Err()
}

func (r Repository) markStagedUserUsageProcessed(ctx context.Context, tx *sql.Tx, ids []int64, now time.Time) error {
	return forEachInt64Chunk(ids, usagePersistBatchSize, func(chunk []int64) error {
		query := `UPDATE node_usage_user_queue SET processed_at = ? WHERE id IN (` + placeholders(len(chunk)) + `)`
		args := make([]any, 0, 1+len(chunk))
		args = append(args, r.timeArg(now))
		args = append(args, int64Args(chunk)...)
		_, err := tx.ExecContext(ctx, query, args...)
		return err
	})
}

func (r Repository) markStagedOutboundUsageProcessed(ctx context.Context, tx *sql.Tx, ids []int64, now time.Time) error {
	return forEachInt64Chunk(ids, usagePersistBatchSize, func(chunk []int64) error {
		query := `UPDATE node_usage_outbound_queue SET processed_at = ? WHERE id IN (` + placeholders(len(chunk)) + `)`
		args := make([]any, 0, 1+len(chunk))
		args = append(args, r.timeArg(now))
		args = append(args, int64Args(chunk)...)
		_, err := tx.ExecContext(ctx, query, args...)
		return err
	})
}

func (r Repository) markStagedUserUsageHistoryProcessed(ctx context.Context, tx *sql.Tx, ids []int64, now time.Time) error {
	return r.markStagedUsageHistoryProcessed(ctx, tx, "node_usage_user_queue", ids, now)
}

func (r Repository) markStagedOutboundUsageHistoryProcessed(ctx context.Context, tx *sql.Tx, ids []int64, now time.Time) error {
	return r.markStagedUsageHistoryProcessed(ctx, tx, "node_usage_outbound_queue", ids, now)
}

func (r Repository) markStagedUsageHistoryProcessed(ctx context.Context, tx *sql.Tx, table string, ids []int64, now time.Time) error {
	return forEachInt64Chunk(ids, usagePersistBatchSize, func(chunk []int64) error {
		query := `UPDATE ` + table + ` SET history_processed_at = ? WHERE id IN (` + placeholders(len(chunk)) + `)`
		args := make([]any, 0, 1+len(chunk))
		args = append(args, r.timeArg(now))
		args = append(args, int64Args(chunk)...)
		_, err := tx.ExecContext(ctx, query, args...)
		return err
	})
}

func (r Repository) PruneProcessedUsageQueue(ctx context.Context, cutoff time.Time, limit int) (int, error) {
	if limit <= 0 {
		limit = 1000
	}
	total := 0
	for _, table := range []string{"node_usage_user_queue", "node_usage_outbound_queue"} {
		rows, err := r.db.QueryContext(ctx, `SELECT id FROM `+table+`
WHERE processed_at IS NOT NULL AND history_processed_at IS NOT NULL AND processed_at < ?
ORDER BY id LIMIT ?`, r.timeArg(cutoff), limit)
		if err != nil {
			return total, err
		}
		ids := make([]int64, 0, limit)
		for rows.Next() {
			var id int64
			if err := rows.Scan(&id); err != nil {
				rows.Close()
				return total, err
			}
			ids = append(ids, id)
		}
		if err := rows.Close(); err != nil {
			return total, err
		}
		if len(ids) == 0 {
			continue
		}
		if err := forEachInt64Chunk(ids, usagePersistBatchSize, func(chunk []int64) error {
			query := `DELETE FROM ` + table + ` WHERE id IN (` + placeholders(len(chunk)) + `)`
			result, err := r.db.ExecContext(ctx, query, int64Args(chunk)...)
			if err != nil {
				return err
			}
			if affected, err := result.RowsAffected(); err == nil {
				total += int(affected)
			}
			return nil
		}); err != nil {
			return total, err
		}
	}
	return total, nil
}

// CompactOldNodeUserUsageDay replaces the oldest complete day before cutoff
// with one row per user and node while preserving the exact traffic total.
func (r Repository) CompactOldNodeUserUsageDay(ctx context.Context, cutoff time.Time) (int, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	nonMidnight := "TIME(created_at) <> '00:00:00'"
	if r.dialect == "sqlite" {
		nonMidnight = "strftime('%H:%M:%S', created_at) <> '00:00:00'"
	}
	var oldest any
	err = tx.QueryRowContext(ctx, `SELECT MIN(created_at)
FROM node_user_usages
WHERE created_at < ? AND user_id IS NOT NULL AND node_id IS NOT NULL AND `+nonMidnight, r.timeArg(cutoff)).Scan(&oldest)
	if err != nil {
		return 0, err
	}
	oldestTime := usageDBTime(oldest)
	if oldestTime == nil {
		return 0, nil
	}
	dayStart := time.Date(oldestTime.Year(), oldestTime.Month(), oldestTime.Day(), 0, 0, 0, 0, time.UTC)
	dayEnd := dayStart.AddDate(0, 0, 1)

	rows, err := tx.QueryContext(ctx, `SELECT user_id, node_id, COALESCE(SUM(used_traffic), 0), COUNT(*)
FROM node_user_usages
WHERE created_at >= ? AND created_at < ? AND user_id IS NOT NULL AND node_id IS NOT NULL
GROUP BY user_id, node_id`, r.timeArg(dayStart), r.timeArg(dayEnd))
	if err != nil {
		return 0, err
	}
	usageByNode := map[int64]map[int64]int64{}
	sourceRows := 0
	for rows.Next() {
		var userID, nodeID, usedTraffic int64
		var count int
		if err := rows.Scan(&userID, &nodeID, &usedTraffic, &count); err != nil {
			rows.Close()
			return 0, err
		}
		if usageByNode[nodeID] == nil {
			usageByNode[nodeID] = map[int64]int64{}
		}
		usageByNode[nodeID][userID] = usedTraffic
		sourceRows += count
	}
	if err := rows.Close(); err != nil {
		return 0, err
	}
	if err := rows.Err(); err != nil {
		return 0, err
	}

	if _, err := tx.ExecContext(ctx, `DELETE FROM node_user_usages
WHERE created_at >= ? AND created_at < ? AND user_id IS NOT NULL AND node_id IS NOT NULL`, r.timeArg(dayStart), r.timeArg(dayEnd)); err != nil {
		return 0, err
	}
	for nodeID, usageByUser := range usageByNode {
		if err := r.batchUpsertNodeUserUsage(ctx, tx, dayStart, nodeID, usageByUser); err != nil {
			return 0, err
		}
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return sourceRows, nil
}

func groupStagedUsersByNode(rows []stagedUserUsageRow) map[int64][]stagedUserUsageRow {
	result := make(map[int64][]stagedUserUsageRow)
	for _, row := range rows {
		if row.NodeID <= 0 || row.UserID <= 0 {
			continue
		}
		result[row.NodeID] = append(result[row.NodeID], row)
	}
	return result
}

func groupStagedOutboundsByNode(rows []stagedOutboundUsageRow) map[int64][]stagedOutboundUsageRow {
	result := make(map[int64][]stagedOutboundUsageRow)
	for _, row := range rows {
		if row.NodeID <= 0 || strings.TrimSpace(row.Tag) == "" {
			continue
		}
		result[row.NodeID] = append(result[row.NodeID], row)
	}
	return result
}

func stagedUserIDs(rows []stagedUserUsageRow) []int64 {
	result := make([]int64, 0, len(rows))
	for _, row := range rows {
		if row.ID > 0 {
			result = append(result, row.ID)
		}
	}
	return result
}

func stagedOutboundIDs(rows []stagedOutboundUsageRow) []int64 {
	result := make([]int64, 0, len(rows))
	for _, row := range rows {
		if row.ID > 0 {
			result = append(result, row.ID)
		}
	}
	return result
}

func operationKey(operationType string, nodeID int64, userID int64, now time.Time) string {
	sum := sha256.Sum256([]byte(operationType + ":" + strconv.FormatInt(nodeID, 10) + ":" + strconv.FormatInt(userID, 10) + ":" + strconv.FormatInt(now.UnixNano(), 10)))
	return hex.EncodeToString(sum[:])
}

func keysInt64(values map[int64]int64) []int64 {
	result := make([]int64, 0, len(values))
	for key := range values {
		result = append(result, key)
	}
	sort.Slice(result, func(i, j int) bool { return result[i] < result[j] })
	return result
}

func keysAdminService(values map[[2]int64]int64) [][2]int64 {
	result := make([][2]int64, 0, len(values))
	for key := range values {
		result = append(result, key)
	}
	sort.Slice(result, func(i, j int) bool {
		if result[i][0] == result[j][0] {
			return result[i][1] < result[j][1]
		}
		return result[i][0] < result[j][0]
	})
	return result
}

func keysStructInt64(values map[int64]struct{}) []int64 {
	result := make([]int64, 0, len(values))
	for key := range values {
		result = append(result, key)
	}
	sort.Slice(result, func(i, j int) bool { return result[i] < result[j] })
	return result
}

func unionInt64Keys(values map[int64]int64, keys map[int64]struct{}) []int64 {
	seen := make(map[int64]struct{}, len(values)+len(keys))
	for key := range values {
		seen[key] = struct{}{}
	}
	for key := range keys {
		seen[key] = struct{}{}
	}
	result := make([]int64, 0, len(seen))
	for key := range seen {
		result = append(result, key)
	}
	sort.Slice(result, func(i, j int) bool { return result[i] < result[j] })
	return result
}

func int64Args(values []int64) []any {
	result := make([]any, 0, len(values))
	for _, value := range values {
		result = append(result, value)
	}
	return result
}

func forEachInt64Chunk(values []int64, size int, fn func([]int64) error) error {
	if size <= 0 {
		size = usagePersistBatchSize
	}
	for start := 0; start < len(values); start += size {
		end := start + size
		if end > len(values) {
			end = len(values)
		}
		if err := fn(values[start:end]); err != nil {
			return err
		}
	}
	return nil
}

func forEachOutboundChunk(values []OutboundUsageDelta, size int, fn func([]OutboundUsageDelta) error) error {
	if size <= 0 {
		size = usagePersistBatchSize
	}
	for start := 0; start < len(values); start += size {
		end := start + size
		if end > len(values) {
			end = len(values)
		}
		if err := fn(values[start:end]); err != nil {
			return err
		}
	}
	return nil
}

func placeholders(count int) string {
	if count <= 0 {
		return ""
	}
	return strings.TrimRight(strings.Repeat("?,", count), ",")
}

func maxInt64Usage(value int64, minimum int64) int64 {
	if value < minimum {
		return minimum
	}
	return value
}
