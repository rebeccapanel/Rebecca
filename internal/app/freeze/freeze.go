package freeze

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
)

const (
	ScopePanel   = "panel"
	ScopeService = "service"

	ModeTime = "time"
	ModeFull = "full"

	kindUser  = "user"
	kindAdmin = "admin"
)

var (
	ErrInvalid  = errors.New("invalid freeze")
	ErrConflict = errors.New("an active freeze already covers this")
	ErrNotFound = errors.New("active freeze not found")
)

type Freeze struct {
	ID             int64  `json:"id"`
	Scope          string `json:"scope"`
	ServiceID      *int64 `json:"service_id"`
	Mode           string `json:"mode"`
	StartedAt      int64  `json:"started_at"`
	EndsAt         *int64 `json:"ends_at"`
	EndedAt        *int64 `json:"ended_at"`
	CreatedBy      *int64 `json:"created_by"`
	AffectedUsers  int64  `json:"affected_users"`
	AffectedAdmins int64  `json:"affected_admins"`
}

type Queryer interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}

type Execer interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
}

type State struct {
	panel      *Freeze
	services   map[int64]Freeze
	userMarks  map[int64]int64
	adminMarks map[int64]int64
}

const columns = `id, scope, service_id, mode, started_at, ends_at, ended_at, created_by, affected_users, affected_admins`

func List(ctx context.Context, q Queryer, activeOnly bool) ([]Freeze, error) {
	query := `SELECT ` + columns + ` FROM freezes`
	if activeOnly {
		query += ` WHERE ended_at IS NULL`
	}
	rows, err := q.QueryContext(ctx, query+` ORDER BY id DESC LIMIT 100`)
	if err != nil {
		if missingTable(err) {
			return []Freeze{}, nil
		}
		return nil, err
	}
	defer rows.Close()
	result := []Freeze{}
	for rows.Next() {
		var item Freeze
		var serviceID, endsAt, endedAt, createdBy sql.NullInt64
		if err := rows.Scan(&item.ID, &item.Scope, &serviceID, &item.Mode, &item.StartedAt, &endsAt, &endedAt, &createdBy, &item.AffectedUsers, &item.AffectedAdmins); err != nil {
			return nil, err
		}
		item.ServiceID, item.EndsAt, item.EndedAt, item.CreatedBy = pointer(serviceID), pointer(endsAt), pointer(endedAt), pointer(createdBy)
		result = append(result, item)
	}
	return result, rows.Err()
}

func Load(ctx context.Context, q Queryer) (State, error) {
	var state State
	active, err := List(ctx, q, true)
	if err != nil || len(active) == 0 {
		return state, err
	}
	state.services = map[int64]Freeze{}
	for _, item := range active {
		if item.Scope == ScopePanel {
			state.panel = &item
		} else if item.ServiceID != nil {
			state.services[*item.ServiceID] = item
		}
	}
	rows, err := q.QueryContext(ctx, `SELECT kind, target_id, set_at FROM freeze_marks`)
	if err != nil {
		return state, err
	}
	defer rows.Close()
	state.userMarks, state.adminMarks = map[int64]int64{}, map[int64]int64{}
	for rows.Next() {
		var kind string
		var id, at int64
		if err := rows.Scan(&kind, &id, &at); err != nil {
			return state, err
		}
		if kind == kindAdmin {
			state.adminMarks[id] = at
		} else {
			state.userMarks[id] = at
		}
	}
	return state, rows.Err()
}

func (s State) Active() bool { return s.panel != nil || len(s.services) > 0 }

func (s State) userFreeze(serviceID *int64) (Freeze, bool) {
	if s.panel != nil {
		return *s.panel, true
	}
	if serviceID == nil {
		return Freeze{}, false
	}
	item, ok := s.services[*serviceID]
	return item, ok
}

func (s State) Full(serviceID *int64) bool {
	item, ok := s.userFreeze(serviceID)
	return ok && item.Mode == ModeFull
}

func (s State) Cutoff(serviceID *int64, now int64) int64 {
	if item, ok := s.userFreeze(serviceID); ok {
		return item.StartedAt
	}
	return now
}

func (s State) AdminCutoff(now int64) int64 {
	if s.panel != nil {
		return s.panel.StartedAt
	}
	return now
}

func (s State) UserExpire(userID int64, serviceID, expire *int64, now int64) *int64 {
	item, ok := s.userFreeze(serviceID)
	if !ok {
		return expire
	}
	return shifted(expire, max(item.StartedAt, s.userMarks[userID]), now)
}

func (s State) AdminExpire(adminID int64, expire *int64, now int64) *int64 {
	if s.panel == nil {
		return expire
	}
	return shifted(expire, max(s.panel.StartedAt, s.adminMarks[adminID]), now)
}

func shifted(expire *int64, reference, now int64) *int64 {
	if expire == nil || *expire <= 0 || *expire <= reference || now <= reference {
		return expire
	}
	value := *expire + now - reference
	return &value
}

func (s State) DueClause(expireColumn, serviceColumn string, now int64) (string, []any) {
	if s.panel != nil {
		return expireColumn + " <= ?", []any{s.panel.StartedAt}
	}
	clause, args := expireColumn+" <= ?", []any{now}
	for id, item := range s.services {
		clause += " AND NOT (COALESCE(" + serviceColumn + ", 0) = ? AND " + expireColumn + " > ?)"
		args = append(args, id, item.StartedAt)
	}
	return "(" + clause + ")", args
}

func MarkUser(ctx context.Context, exec Execer, userID int64, now time.Time) error {
	return mark(ctx, exec, kindUser, userID, now)
}

func MarkAdmin(ctx context.Context, exec Execer, adminID int64, now time.Time) error {
	return mark(ctx, exec, kindAdmin, adminID, now)
}

func mark(ctx context.Context, exec Execer, kind string, id int64, now time.Time) error {
	if _, err := exec.ExecContext(ctx, `DELETE FROM freeze_marks WHERE kind = ? AND target_id = ?`, kind, id); err != nil {
		if missingTable(err) {
			return nil
		}
		return err
	}
	_, err := exec.ExecContext(ctx, `INSERT INTO freeze_marks (kind, target_id, set_at)
SELECT ?, ?, ? FROM freezes WHERE ended_at IS NULL LIMIT 1`, kind, id, now.UTC().Unix())
	return err
}

func Start(ctx context.Context, tx *sql.Tx, request Freeze, now time.Time) (Freeze, error) {
	request.StartedAt = now.UTC().Unix()
	request.EndedAt = nil
	if request.Mode != ModeTime && request.Mode != ModeFull {
		return Freeze{}, fmt.Errorf("%w: mode must be time or full", ErrInvalid)
	}
	if request.EndsAt != nil && *request.EndsAt <= request.StartedAt {
		return Freeze{}, fmt.Errorf("%w: end time must be in the future", ErrInvalid)
	}
	switch request.Scope {
	case ScopePanel:
		request.ServiceID = nil
	case ScopeService:
		if request.ServiceID == nil {
			return Freeze{}, fmt.Errorf("%w: service_id is required", ErrInvalid)
		}
		var count int
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM services WHERE id = ?`, *request.ServiceID).Scan(&count); err != nil {
			return Freeze{}, err
		}
		if count == 0 {
			return Freeze{}, fmt.Errorf("%w: service not found", ErrInvalid)
		}
	default:
		return Freeze{}, fmt.Errorf("%w: scope must be panel or service", ErrInvalid)
	}
	active, err := List(ctx, tx, true)
	if err != nil {
		return Freeze{}, err
	}
	for _, item := range active {
		if request.Scope == ScopePanel || item.Scope == ScopePanel || *item.ServiceID == *request.ServiceID {
			return Freeze{}, ErrConflict
		}
	}
	result, err := tx.ExecContext(ctx, `INSERT INTO freezes (scope, service_id, mode, started_at, ends_at, created_by) VALUES (?, ?, ?, ?, ?, ?)`,
		request.Scope, request.ServiceID, request.Mode, request.StartedAt, request.EndsAt, request.CreatedBy)
	if err != nil {
		return Freeze{}, err
	}
	request.ID, err = result.LastInsertId()
	return request, err
}

func End(ctx context.Context, tx *sql.Tx, id int64, at time.Time) (Freeze, error) {
	active, err := List(ctx, tx, true)
	if err != nil {
		return Freeze{}, err
	}
	var item Freeze
	for _, candidate := range active {
		if candidate.ID == id {
			item = candidate
		}
	}
	if item.ID == 0 {
		return Freeze{}, ErrNotFound
	}
	end := max(at.UTC().Unix(), item.StartedAt)
	claim, err := tx.ExecContext(ctx, `UPDATE freezes SET ended_at = ? WHERE id = ? AND ended_at IS NULL`, end, id)
	if err != nil {
		return Freeze{}, err
	}
	if changed, err := claim.RowsAffected(); err != nil {
		return Freeze{}, err
	} else if changed != 1 {
		return Freeze{}, ErrNotFound
	}

	scope, scopeArgs := "", []any{}
	if item.Scope == ScopeService {
		scope, scopeArgs = " AND service_id = ?", []any{*item.ServiceID}
	}
	if item.AffectedUsers, err = extend(ctx, tx, "users", kindUser, "status <> 'deleted'"+scope, scopeArgs, item.StartedAt, end); err != nil {
		return Freeze{}, err
	}
	if item.Scope == ScopePanel {
		if item.AffectedAdmins, err = extend(ctx, tx, "admins", kindAdmin, "status <> 'deleted'", nil, item.StartedAt, end); err != nil {
			return Freeze{}, err
		}
	}
	if err := extendHoldTimeouts(ctx, tx, scope, scopeArgs, time.Duration(end-item.StartedAt)*time.Second); err != nil {
		return Freeze{}, err
	}

	cleanup := `DELETE FROM freeze_marks`
	if item.Scope == ScopeService {
		cleanup += ` WHERE kind = 'user' AND target_id IN (SELECT id FROM users WHERE service_id = ?)`
	}
	if _, err := tx.ExecContext(ctx, cleanup, scopeArgs...); err != nil {
		return Freeze{}, err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE freezes SET affected_users = ?, affected_admins = ? WHERE id = ?`, item.AffectedUsers, item.AffectedAdmins, id); err != nil {
		return Freeze{}, err
	}
	item.EndedAt = &end
	return item, nil
}

func extend(ctx context.Context, tx *sql.Tx, table, kind, where string, whereArgs []any, start, end int64) (int64, error) {
	reference := `COALESCE((SELECT m.set_at FROM freeze_marks m WHERE m.kind = '` + kind + `' AND m.target_id = ` + table + `.id), ?)`
	args := append([]any{end, start, start}, whereArgs...)
	result, err := tx.ExecContext(ctx, `UPDATE `+table+` SET expire = expire + (? - `+reference+`)
WHERE expire IS NOT NULL AND expire > 0 AND expire > `+reference+` AND `+where, args...)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}

func extendHoldTimeouts(ctx context.Context, tx *sql.Tx, scope string, scopeArgs []any, duration time.Duration) error {
	rows, err := tx.QueryContext(ctx, `SELECT id, on_hold_timeout FROM users WHERE status = 'on_hold' AND on_hold_timeout IS NOT NULL`+scope, scopeArgs...)
	if err != nil {
		return err
	}
	timeouts := map[int64]time.Time{}
	for rows.Next() {
		var id int64
		var raw any
		if err := rows.Scan(&id, &raw); err != nil {
			rows.Close()
			return err
		}
		if value, ok := parseTime(raw); ok {
			timeouts[id] = value
		}
	}
	if err := rows.Close(); err != nil {
		return err
	}
	if err := rows.Err(); err != nil {
		return err
	}
	for id, value := range timeouts {
		if _, err := tx.ExecContext(ctx, `UPDATE users SET on_hold_timeout = ? WHERE id = ?`, value.Add(duration).UTC().Format("2006-01-02 15:04:05.000000"), id); err != nil {
			return err
		}
	}
	return nil
}

func parseTime(raw any) (time.Time, bool) {
	var text string
	switch value := raw.(type) {
	case time.Time:
		return value, true
	case []byte:
		text = string(value)
	case string:
		text = value
	}
	for _, layout := range []string{"2006-01-02 15:04:05.999999", time.RFC3339Nano, "2006-01-02T15:04:05.999999"} {
		if parsed, err := time.Parse(layout, text); err == nil {
			return parsed, true
		}
	}
	return time.Time{}, false
}

func missingTable(err error) bool {
	text := strings.ToLower(err.Error())
	return strings.Contains(text, "freeze") && (strings.Contains(text, "no such table") || strings.Contains(text, "doesn't exist"))
}

func pointer(value sql.NullInt64) *int64 {
	if !value.Valid {
		return nil
	}
	return &value.Int64
}
