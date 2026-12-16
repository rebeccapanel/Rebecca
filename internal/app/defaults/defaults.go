package defaults

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	adminapp "github.com/rebeccapanel/rebecca/internal/app/admin"
)

type Users struct {
	ServiceIDs             []int64  `json:"service_ids"`
	DataLimitGB            *float64 `json:"data_limit_gb"`
	ExpireDays             *int64   `json:"expire_days"`
	Status                 *string  `json:"status"`
	OnHoldExpireDays       *int64   `json:"on_hold_expire_days"`
	DataLimitResetStrategy *string  `json:"data_limit_reset_strategy"`
	IPLimit                *int64   `json:"ip_limit"`
	SpeedLimitMbps         *float64 `json:"speed_limit_mbps"`
	Flow                   *string  `json:"flow"`
	Note                   *string  `json:"note"`
	GroupID                *int64   `json:"group_id"`
	Tags                   []string `json:"tags"`
	GenerateUsername       bool     `json:"generate_username"`
}

type Admins struct {
	Role                    *string                    `json:"role"`
	PermissionsByRole       map[string]json.RawMessage `json:"permissions_by_role"`
	TrafficLimitMode        *string                    `json:"traffic_limit_mode"`
	UseServiceTrafficLimits *bool                      `json:"use_service_traffic_limits"`
	ShowUserTraffic         *bool                      `json:"show_user_traffic"`
	UsersLimit              *int64                     `json:"users_limit"`
	DataLimitGB             *float64                   `json:"data_limit_gb"`
	ExpireDays              *int64                     `json:"expire_days"`
	ServiceIDs              []int64                    `json:"service_ids"`
	Require2FA              *bool                      `json:"require_2fa"`
	GroupID                 *int64                     `json:"group_id"`
	Tags                    []string                   `json:"tags"`
}

type Nodes struct {
	Port             *int64   `json:"port"`
	APIPort          *int64   `json:"api_port"`
	UsageCoefficient *float64 `json:"usage_coefficient"`
	DataLimitGB      *float64 `json:"data_limit_gb"`
	Note             *string  `json:"note"`
}

type Hosts struct {
	Port          *int64  `json:"port"`
	Security      *string `json:"security"`
	ALPN          *string `json:"alpn"`
	Fingerprint   *string `json:"fingerprint"`
	SNI           *string `json:"sni"`
	Host          *string `json:"host"`
	Path          *string `json:"path"`
	AllowInsecure *bool   `json:"allowinsecure"`
	MuxEnable     *bool   `json:"mux_enable"`
}

type Services struct {
	UsageCoefficient *float64 `json:"usage_coefficient"`
	HostIDs          []int64  `json:"host_ids"`
	AdminIDs         []int64  `json:"admin_ids"`
}

type Defaults struct {
	Users    Users                      `json:"users"`
	Admins   Admins                     `json:"admins"`
	Nodes    Nodes                      `json:"nodes"`
	Hosts    Hosts                      `json:"hosts"`
	Services Services                   `json:"services"`
	Extra    map[string]json.RawMessage `json:"extra,omitempty"`
}

var ErrInvalid = errors.New("invalid defaults")

func invalid(format string, args ...any) error {
	return fmt.Errorf("%w: %s", ErrInvalid, fmt.Sprintf(format, args...))
}

func Load(ctx context.Context, db *sql.DB) (Defaults, error) {
	var raw string
	err := db.QueryRowContext(ctx, `SELECT data FROM panel_defaults WHERE id = 1`).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return Defaults{}, nil
	}
	if err != nil {
		return Defaults{}, err
	}
	var d Defaults
	if strings.TrimSpace(raw) == "" {
		return Defaults{}, nil
	}
	if err := json.Unmarshal([]byte(raw), &d); err != nil {
		return Defaults{}, nil
	}
	return d, nil
}

func Save(ctx context.Context, db *sql.DB, d Defaults) error {
	payload, err := json.Marshal(d)
	if err != nil {
		return err
	}
	now := time.Now().UTC().Format("2006-01-02 15:04:05")
	res, err := db.ExecContext(ctx, `UPDATE panel_defaults SET data = ?, updated_at = ? WHERE id = 1`, string(payload), now)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n > 0 {
		return nil
	}
	_, err = db.ExecContext(ctx, `INSERT INTO panel_defaults (id, data, updated_at) VALUES (1, ?, ?)`, string(payload), now)
	return err
}

var resetStrategies = map[string]bool{"no_reset": true, "day": true, "week": true, "month": true, "year": true}

func cleanIDs(ids []int64) []int64 {
	out := []int64{}
	seen := map[int64]bool{}
	for _, id := range ids {
		if id <= 0 || seen[id] {
			continue
		}
		seen[id] = true
		out = append(out, id)
	}
	return out
}

func cleanTags(tags []string) []string {
	out := []string{}
	seen := map[string]bool{}
	for _, tag := range tags {
		tag = strings.TrimSpace(tag)
		key := strings.ToLower(tag)
		if tag == "" || len(tag) > 64 || seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, tag)
		if len(out) >= 20 {
			break
		}
	}
	return out
}

func okFloat(v *float64, min, max float64) bool {
	return v == nil || (!math.IsNaN(*v) && !math.IsInf(*v, 0) && *v >= min && *v <= max)
}

func okInt(v *int64, min, max int64) bool {
	return v == nil || (*v >= min && *v <= max)
}

func trimPtr(v *string, max int) (*string, error) {
	if v == nil {
		return nil, nil
	}
	s := strings.TrimSpace(*v)
	if len([]rune(s)) > max {
		return nil, invalid("text is too long")
	}
	return &s, nil
}

func Sanitize(d Defaults) (Defaults, error) {
	u := &d.Users
	u.ServiceIDs = cleanIDs(u.ServiceIDs)
	u.Tags = cleanTags(u.Tags)
	if !okFloat(u.DataLimitGB, 0, 1e6) || !okInt(u.ExpireDays, 0, 36500) || !okInt(u.OnHoldExpireDays, 0, 36500) ||
		!okInt(u.IPLimit, 0, 1e6) || !okFloat(u.SpeedLimitMbps, 0, 1e6) || !okInt(u.GroupID, 1, math.MaxInt64) {
		return d, invalid("user default is out of range")
	}
	if u.Status != nil {
		if *u.Status != "active" && *u.Status != "on_hold" {
			return d, invalid("user status must be active or on_hold")
		}
	}
	if u.DataLimitResetStrategy != nil && !resetStrategies[*u.DataLimitResetStrategy] {
		return d, invalid("unknown reset strategy")
	}
	var err error
	if u.Flow, err = trimPtr(u.Flow, 64); err != nil {
		return d, err
	}
	if u.Note, err = trimPtr(u.Note, 500); err != nil {
		return d, err
	}

	a := &d.Admins
	a.ServiceIDs = cleanIDs(a.ServiceIDs)
	a.Tags = cleanTags(a.Tags)
	if a.Role != nil {
		switch *a.Role {
		case "standard", "reseller", "sudo":
		default:
			return d, invalid("admin role must be standard, reseller or sudo")
		}
	}
	if a.TrafficLimitMode != nil && *a.TrafficLimitMode != "used_traffic" && *a.TrafficLimitMode != "created_traffic" {
		return d, invalid("unknown traffic limit mode")
	}
	if !okInt(a.UsersLimit, 0, 1e9) || !okFloat(a.DataLimitGB, 0, 1e7) || !okInt(a.ExpireDays, 0, 36500) || !okInt(a.GroupID, 1, math.MaxInt64) {
		return d, invalid("admin default is out of range")
	}
	for role, raw := range a.PermissionsByRole {
		if role != "standard" && role != "reseller" && role != "sudo" {
			return d, invalid("permissions can only be set for standard, reseller and sudo")
		}
		var perms adminapp.AdminPermissions
		if err := json.Unmarshal(raw, &perms); err != nil {
			return d, invalid("permissions for %s are malformed", role)
		}
		normalized, err := json.Marshal(perms)
		if err != nil {
			return d, err
		}
		a.PermissionsByRole[role] = normalized
	}
	if len(a.PermissionsByRole) == 0 {
		a.PermissionsByRole = nil
	}

	n := &d.Nodes
	if !okInt(n.Port, 1, 65535) || !okInt(n.APIPort, 1, 65535) || !okFloat(n.UsageCoefficient, 0.01, 100) || !okFloat(n.DataLimitGB, 0, 1e7) {
		return d, invalid("node default is out of range")
	}
	if n.Note, err = trimPtr(n.Note, 500); err != nil {
		return d, err
	}

	h := &d.Hosts
	if !okInt(h.Port, 1, 65535) {
		return d, invalid("host port is out of range")
	}
	for _, p := range []**string{&h.Security, &h.ALPN, &h.Fingerprint, &h.SNI, &h.Host, &h.Path} {
		if *p, err = trimPtr(*p, 512); err != nil {
			return d, err
		}
	}
	if h.Security != nil {
		switch *h.Security {
		case "inbound_default", "none", "tls":
		default:
			return d, invalid("unknown host security")
		}
	}

	s := &d.Services
	s.HostIDs = cleanIDs(s.HostIDs)
	s.AdminIDs = cleanIDs(s.AdminIDs)
	if !okFloat(s.UsageCoefficient, 0.01, 100) {
		return d, invalid("service coefficient must be between 0.01 and 100")
	}

	for key, raw := range d.Extra {
		if !json.Valid(raw) || len(raw) > 64*1024 {
			return d, invalid("extra section %s is malformed", key)
		}
	}
	return d, nil
}
