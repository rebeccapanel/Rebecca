package defaults

import (
	"encoding/json"
	"testing"
	"time"

	adminapp "github.com/rebeccapanel/rebecca/internal/app/admin"
)

func f64(v float64) *float64 { return &v }
func i64(v int64) *int64     { return &v }
func str(v string) *string   { return &v }

func TestServicePriorityPicksFirstVisible(t *testing.T) {
	d := Users{ServiceIDs: []int64{10, 20, 30}}
	env := Env{ServiceOK: func(id int64) bool { return id == 20 || id == 30 }}
	got := SuggestUser(d, adminapp.Admin{Role: adminapp.RoleStandard}, env)
	if got.ServiceID == nil || *got.ServiceID != 20 {
		t.Fatalf("expected service 20, got %v", got.ServiceID)
	}
	env.ServiceOK = func(int64) bool { return false }
	if got := SuggestUser(d, adminapp.Admin{Role: adminapp.RoleStandard}, env); got.ServiceID != nil {
		t.Fatalf("expected no service, got %v", *got.ServiceID)
	}
}

func TestSuggestUserSkipsWhatAdminMayNotSet(t *testing.T) {
	d := Users{
		DataLimitGB:    f64(50),
		IPLimit:        i64(3),
		SpeedLimitMbps: f64(10),
		Flow:           str("xtls-rprx-vision"),
		Status:         str("on_hold"),
	}
	standard := adminapp.Admin{Role: adminapp.RoleStandard}
	got := SuggestUser(d, standard, Env{})
	if got.IPLimit != nil || got.SpeedLimitMbps != nil || got.Flow != nil || got.Status != nil {
		t.Fatalf("restricted fields leaked: %+v", got)
	}
	if got.DataLimitGB == nil {
		t.Fatalf("data limit should pass without caps")
	}
	standard.Permissions.Users.ManageIPLimit = true
	standard.Permissions.Users.MaxIPLimitPerUser = i64(2)
	if got := SuggestUser(d, standard, Env{}); got.IPLimit != nil {
		t.Fatalf("ip limit above the admin cap must be skipped")
	}
	max := int64(10 * 1024 * 1024 * 1024)
	standard.Permissions.Users.MaxDataLimitPerUser = &max
	if got := SuggestUser(d, standard, Env{}); got.DataLimitGB != nil {
		t.Fatalf("data limit above the admin cap must be skipped")
	}
	sudo := adminapp.Admin{Role: adminapp.RoleSudo}
	got = SuggestUser(d, sudo, Env{})
	if got.IPLimit == nil || got.SpeedLimitMbps == nil || got.Flow == nil || got.Status == nil {
		t.Fatalf("global admins should receive every default: %+v", got)
	}
}

func TestFillUserKeepsExplicitValues(t *testing.T) {
	now := time.Unix(1_700_000_000, 0)
	body := Body{}
	_ = json.Unmarshal([]byte(`{"username":"a","data_limit":null,"status":"active"}`), &body)
	sid := int64(7)
	FillUser(body, UserSuggestion{ServiceID: &sid, DataLimitGB: f64(5), ExpireDays: i64(30), Note: str("hi")}, Env{Now: now})
	if string(body["data_limit"]) != "null" {
		t.Fatalf("explicit null must stay, got %s", body["data_limit"])
	}
	if string(body["service_id"]) != "7" || string(body["note"]) != `"hi"` {
		t.Fatalf("defaults were not applied: %v", body)
	}
	if string(body["expire"]) != "1702592000" {
		t.Fatalf("expire = %s", body["expire"])
	}
}

func TestFillUserOnHoldUsesDuration(t *testing.T) {
	body := Body{}
	_ = json.Unmarshal([]byte(`{"username":"a"}`), &body)
	status := "on_hold"
	FillUser(body, UserSuggestion{Status: &status, OnHoldExpireDays: i64(2), ExpireDays: i64(30)}, Env{})
	if string(body["on_hold_expire_duration"]) != "172800" || body.has("expire") {
		t.Fatalf("unexpected on_hold fill: %v", body)
	}
}

func TestFillAdminPermissionsByRole(t *testing.T) {
	d := Admins{PermissionsByRole: map[string]json.RawMessage{"standard": json.RawMessage(`{"users":{"create":true}}`)}}
	body := Body{}
	_ = json.Unmarshal([]byte(`{"username":"x","password":"secret1"}`), &body)
	FillAdmin(body, d, adminapp.Admin{Role: adminapp.RoleFullAccess}, Env{})
	if !body.has("permissions") {
		t.Fatalf("permissions default missing")
	}
	explicit := Body{}
	_ = json.Unmarshal([]byte(`{"username":"x","permissions":{"users":{"create":false}}}`), &explicit)
	FillAdmin(explicit, d, adminapp.Admin{Role: adminapp.RoleFullAccess}, Env{})
	if string(explicit["permissions"]) != `{"users":{"create":false}}` {
		t.Fatalf("explicit permissions overwritten: %s", explicit["permissions"])
	}
}

func TestFillAdminSudoRoleNeedsGrantRight(t *testing.T) {
	d := Admins{Role: str("sudo")}
	body := Body{}
	FillAdmin(body, d, adminapp.Admin{Role: adminapp.RoleSudo}, Env{})
	if body.has("role") {
		t.Fatalf("a sudo without sudo management must not get a sudo default role")
	}
	FillAdmin(body, d, adminapp.Admin{Role: adminapp.RoleFullAccess}, Env{})
	if string(body["role"]) != `"sudo"` {
		t.Fatalf("full access should receive the default role")
	}
}

func TestSanitizeRejectsBadValues(t *testing.T) {
	bad := []Defaults{
		{Users: Users{Status: str("expired")}},
		{Users: Users{ExpireDays: i64(-1)}},
		{Users: Users{DataLimitGB: f64(-5)}},
		{Nodes: Nodes{Port: i64(70000)}},
		{Services: Services{UsageCoefficient: f64(0)}},
		{Admins: Admins{PermissionsByRole: map[string]json.RawMessage{"full_access": json.RawMessage(`{}`)}}},
		{Admins: Admins{PermissionsByRole: map[string]json.RawMessage{"standard": json.RawMessage(`[1]`)}}},
	}
	for i, item := range bad {
		if _, err := Sanitize(item); err == nil {
			t.Fatalf("case %d should be rejected", i)
		}
	}
	good, err := Sanitize(Defaults{Users: Users{ServiceIDs: []int64{2, 2, -1, 3}, Tags: []string{" a ", "A", ""}}})
	if err != nil {
		t.Fatal(err)
	}
	if len(good.Users.ServiceIDs) != 2 || len(good.Users.Tags) != 1 {
		t.Fatalf("not normalized: %+v", good.Users)
	}
}
