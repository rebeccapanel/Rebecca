package defaults

import (
	"encoding/json"
	"math"
	"time"

	adminapp "github.com/rebeccapanel/rebecca/internal/app/admin"
)

const bytesPerGB = 1024 * 1024 * 1024

type Env struct {
	Now       time.Time
	ServiceOK func(id int64) bool
	HostOK    func(id int64) bool
	AdminOK   func(id int64) bool
	GroupOK   func(id int64, entityType string) bool
}

func (e Env) now() time.Time {
	if e.Now.IsZero() {
		return time.Now().UTC()
	}
	return e.Now
}

type UserSuggestion struct {
	ServiceID              *int64   `json:"service_id"`
	DataLimitGB            *float64 `json:"data_limit_gb,omitempty"`
	ExpireDays             *int64   `json:"expire_days,omitempty"`
	Status                 *string  `json:"status,omitempty"`
	OnHoldExpireDays       *int64   `json:"on_hold_expire_days,omitempty"`
	DataLimitResetStrategy *string  `json:"data_limit_reset_strategy,omitempty"`
	IPLimit                *int64   `json:"ip_limit,omitempty"`
	SpeedLimitMbps         *float64 `json:"speed_limit_mbps,omitempty"`
	Flow                   *string  `json:"flow,omitempty"`
	Note                   *string  `json:"note,omitempty"`
	GroupID                *int64   `json:"group_id,omitempty"`
	Tags                   []string `json:"tags,omitempty"`
	GenerateUsername       bool     `json:"generate_username"`
}

func SuggestUser(d Users, actor adminapp.Admin, env Env) UserSuggestion {
	global := actor.Role.IsGlobal()
	p := actor.Permissions.Users
	out := UserSuggestion{GenerateUsername: d.GenerateUsername}

	for _, id := range d.ServiceIDs {
		if env.ServiceOK == nil || env.ServiceOK(id) {
			sid := id
			out.ServiceID = &sid
			break
		}
	}

	if d.DataLimitGB != nil && *d.DataLimitGB > 0 {
		bytes := int64(math.Round(*d.DataLimitGB * bytesPerGB))
		okMax := global || p.MaxDataLimitPerUser == nil || *p.MaxDataLimitPerUser <= 0 || bytes <= *p.MaxDataLimitPerUser
		okMin := global || p.MinDataLimitPerUser == nil || *p.MinDataLimitPerUser <= 0 || bytes >= *p.MinDataLimitPerUser
		if okMax && okMin {
			out.DataLimitGB = d.DataLimitGB
		}
	}

	onHold := d.Status != nil && *d.Status == "on_hold" && (global || p.CreateOnHold)
	if onHold {
		status := "on_hold"
		out.Status = &status
		if d.OnHoldExpireDays != nil && *d.OnHoldExpireDays > 0 {
			out.OnHoldExpireDays = d.OnHoldExpireDays
		}
	} else if d.ExpireDays != nil && *d.ExpireDays > 0 {
		out.ExpireDays = d.ExpireDays
	}

	if d.DataLimitResetStrategy != nil && *d.DataLimitResetStrategy != "no_reset" && (global || p.PeriodicUsageReset) {
		out.DataLimitResetStrategy = d.DataLimitResetStrategy
	}
	if d.IPLimit != nil && *d.IPLimit > 0 {
		if global || (p.ManageIPLimit && (p.MaxIPLimitPerUser == nil || *p.MaxIPLimitPerUser <= 0 || *d.IPLimit <= *p.MaxIPLimitPerUser)) {
			out.IPLimit = d.IPLimit
		}
	}
	if d.SpeedLimitMbps != nil && *d.SpeedLimitMbps > 0 {
		kbps := int64(math.Round(*d.SpeedLimitMbps * 1000))
		if global || (p.ManageSpeedLimit && (p.MaxSpeedLimitPerUser == nil || *p.MaxSpeedLimitPerUser <= 0 || kbps <= *p.MaxSpeedLimitPerUser)) {
			out.SpeedLimitMbps = d.SpeedLimitMbps
		}
	}
	if d.Flow != nil && *d.Flow != "" && (global || p.SetFlow) {
		out.Flow = d.Flow
	}
	if d.Note != nil && *d.Note != "" {
		out.Note = d.Note
	}
	if d.GroupID != nil && (env.GroupOK == nil || env.GroupOK(*d.GroupID, "user")) {
		out.GroupID = d.GroupID
	}
	if len(d.Tags) > 0 {
		out.Tags = d.Tags
	}
	return out
}

type Body map[string]json.RawMessage

func (b Body) set(key string, value any) {
	if _, exists := b[key]; exists {
		return
	}
	raw, err := json.Marshal(value)
	if err != nil {
		return
	}
	b[key] = raw
}

func (b Body) str(key string) string {
	raw, ok := b[key]
	if !ok {
		return ""
	}
	var value string
	_ = json.Unmarshal(raw, &value)
	return value
}

func (b Body) has(key string) bool {
	_, ok := b[key]
	return ok
}

func FillUser(b Body, s UserSuggestion, env Env) {
	now := env.now()
	if s.ServiceID != nil {
		b.set("service_id", *s.ServiceID)
	}
	status := b.str("status")
	if status == "" && s.Status != nil {
		status = *s.Status
		b.set("status", status)
	}
	if status == "on_hold" {
		if s.OnHoldExpireDays != nil && !b.has("on_hold_expire_duration") {
			b.set("on_hold_expire_duration", *s.OnHoldExpireDays*86400)
		}
	} else if s.ExpireDays != nil && !b.has("expire") {
		b.set("expire", now.Add(time.Duration(*s.ExpireDays)*24*time.Hour).Unix())
	}
	if s.DataLimitGB != nil {
		b.set("data_limit", int64(math.Round(*s.DataLimitGB*bytesPerGB)))
	}
	if s.DataLimitResetStrategy != nil {
		b.set("data_limit_reset_strategy", *s.DataLimitResetStrategy)
	}
	if s.IPLimit != nil {
		b.set("ip_limit", *s.IPLimit)
	}
	if s.SpeedLimitMbps != nil {
		b.set("speed_limit_kbps", int64(math.Round(*s.SpeedLimitMbps*1000)))
	}
	if s.Flow != nil {
		b.set("flow", *s.Flow)
	}
	if s.Note != nil {
		b.set("note", *s.Note)
	}
	if s.GroupID != nil {
		b.set("group_id", *s.GroupID)
	}
	if len(s.Tags) > 0 {
		b.set("tags", s.Tags)
	}
}

func filterIDs(ids []int64, ok func(int64) bool) []int64 {
	out := []int64{}
	for _, id := range ids {
		if ok == nil || ok(id) {
			out = append(out, id)
		}
	}
	return out
}

func canGrantRole(actor adminapp.Admin, role string) bool {
	if role != "sudo" {
		return true
	}
	return actor.HasFullAccess() || actor.Permissions.AdminManagement.CanManageSudo
}

func FillAdmin(b Body, d Admins, actor adminapp.Admin, env Env) {
	role := b.str("role")
	if role == "" && d.Role != nil && canGrantRole(actor, *d.Role) {
		role = *d.Role
		b.set("role", role)
	}
	if role == "" {
		role = "standard"
	}
	if raw, ok := d.PermissionsByRole[role]; ok && !b.has("permissions") {
		var perms adminapp.AdminPermissions
		if json.Unmarshal(raw, &perms) == nil {
			grantable := actor.HasFullAccess() || actor.Permissions.AdminManagement.CanManageSudo || !perms.AdminManagement.CanManageSudo
			if grantable {
				b["permissions"] = raw
			}
		}
	}
	if role == "full_access" {
		return
	}
	if d.TrafficLimitMode != nil {
		b.set("traffic_limit_mode", *d.TrafficLimitMode)
	}
	if d.UseServiceTrafficLimits != nil {
		b.set("use_service_traffic_limits", *d.UseServiceTrafficLimits)
	}
	if d.ShowUserTraffic != nil {
		b.set("show_user_traffic", *d.ShowUserTraffic)
	}
	if d.UsersLimit != nil && *d.UsersLimit > 0 {
		b.set("users_limit", *d.UsersLimit)
	}
	if d.DataLimitGB != nil && *d.DataLimitGB > 0 {
		b.set("data_limit", int64(math.Round(*d.DataLimitGB*bytesPerGB)))
	}
	if d.ExpireDays != nil && *d.ExpireDays > 0 {
		b.set("expire", env.now().Add(time.Duration(*d.ExpireDays)*24*time.Hour).Unix())
	}
	if d.Require2FA != nil {
		b.set("require_2fa", *d.Require2FA)
	}
	if len(d.ServiceIDs) > 0 && !b.has("services") && !b.has("service_limits") {
		if ids := filterIDs(d.ServiceIDs, env.ServiceOK); len(ids) > 0 {
			b["services"] = mustJSON(ids)
		}
	}
	if d.GroupID != nil && (env.GroupOK == nil || env.GroupOK(*d.GroupID, "admin")) {
		b.set("group_id", *d.GroupID)
	}
	if len(d.Tags) > 0 {
		b.set("tags", d.Tags)
	}
}

func mustJSON(value any) json.RawMessage {
	raw, _ := json.Marshal(value)
	return raw
}

func FillNode(b Body, d Nodes) {
	if d.Port != nil {
		b.set("port", *d.Port)
	}
	if d.APIPort != nil {
		b.set("api_port", *d.APIPort)
	}
	if d.UsageCoefficient != nil {
		b.set("usage_coefficient", *d.UsageCoefficient)
	}
	if d.DataLimitGB != nil && *d.DataLimitGB > 0 {
		b.set("data_limit", int64(math.Round(*d.DataLimitGB*bytesPerGB)))
	}
	if d.Note != nil && *d.Note != "" {
		b.set("note", *d.Note)
	}
}

func FillService(b Body, d Services, env Env) {
	if d.UsageCoefficient != nil {
		b.set("usage_coefficient", *d.UsageCoefficient)
	}
	if len(d.AdminIDs) > 0 {
		if ids := filterIDs(d.AdminIDs, env.AdminOK); len(ids) > 0 {
			b.set("admin_ids", ids)
		}
	}
	if len(d.HostIDs) > 0 && !b.has("hosts") {
		hosts := []map[string]any{}
		for index, id := range filterIDs(d.HostIDs, env.HostOK) {
			hosts = append(hosts, map[string]any{"host_id": id, "sort": index})
		}
		if len(hosts) > 0 {
			b["hosts"] = mustJSON(hosts)
		}
	}
}
