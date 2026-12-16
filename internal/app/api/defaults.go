package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	adminapp "github.com/rebeccapanel/rebecca/internal/app/admin"
	defaultsapp "github.com/rebeccapanel/rebecca/internal/app/defaults"
)

func canManageDefaults(admin adminapp.Admin) bool {
	if admin.Role == adminapp.RoleFullAccess {
		return true
	}
	return admin.Role == adminapp.RoleSudo && admin.Permissions.Sudo.Settings
}

func (s *Server) defaultsEnv(ctx context.Context, actor adminapp.Admin) defaultsapp.Env {
	exists := func(query string, args ...any) bool {
		var n int64
		if err := s.db.QueryRowContext(ctx, query, args...).Scan(&n); err != nil {
			return false
		}
		return n > 0
	}
	return defaultsapp.Env{
		Now: time.Now().UTC(),
		ServiceOK: func(id int64) bool {
			if actor.Role.IsGlobal() {
				return exists(`SELECT COUNT(*) FROM services WHERE id = ?`, id)
			}
			return exists(`SELECT COUNT(*) FROM service_admins WHERE service_id = ? AND admin_id = ?`, id, actor.ID)
		},
		HostOK: func(id int64) bool { return exists(`SELECT COUNT(*) FROM hosts WHERE id = ?`, id) },
		AdminOK: func(id int64) bool {
			return exists(`SELECT COUNT(*) FROM admins WHERE id = ? AND status != 'deleted'`, id)
		},
		GroupOK: func(id int64, entityType string) bool {
			return exists(`SELECT COUNT(*) FROM entity_groups WHERE id = ? AND entity_type = ?`, id, entityType)
		},
	}
}

func (s *Server) handleDefaults(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	principal, _ := r.Context().Value(adminContextKey).(adminPrincipal)
	actor := principal.Context.Admin
	if !canManageDefaults(actor) {
		writeError(w, http.StatusForbidden, "You're not allowed")
		return
	}
	switch r.Method {
	case http.MethodGet:
		current, err := defaultsapp.Load(r.Context(), s.db)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, current)
	case http.MethodPut:
		if !strings.HasPrefix(strings.ToLower(r.Header.Get("Authorization")), "bearer ") && !requestOriginAllowed(r) {
			writeError(w, http.StatusForbidden, "Invalid request origin")
			return
		}
		var payload defaultsapp.Defaults
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&payload); err != nil {
			writeError(w, http.StatusBadRequest, "invalid request body")
			return
		}
		clean, err := defaultsapp.Sanitize(payload)
		if err != nil {
			status := http.StatusInternalServerError
			if errors.Is(err, defaultsapp.ErrInvalid) {
				status = http.StatusUnprocessableEntity
			}
			writeError(w, status, err.Error())
			return
		}
		if err := defaultsapp.Save(r.Context(), s.db, clean); err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, clean)
	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func (s *Server) handleDefaultsEffective(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	principal, _ := r.Context().Value(adminContextKey).(adminPrincipal)
	actor := principal.Context.Admin
	current, err := defaultsapp.Load(r.Context(), s.db)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	env := s.defaultsEnv(r.Context(), actor)
	out := map[string]any{"users": defaultsapp.SuggestUser(current.Users, actor, env)}
	if actor.Role.IsGlobal() {
		admins := current.Admins
		admins.ServiceIDs = keepIDs(admins.ServiceIDs, env.ServiceOK)
		services := current.Services
		services.HostIDs = keepIDs(services.HostIDs, env.HostOK)
		services.AdminIDs = keepIDs(services.AdminIDs, env.AdminOK)
		full := actor.Role == adminapp.RoleFullAccess
		perms := actor.Permissions
		if full || perms.AdminManagement.CanEdit {
			if !canManageDefaults(actor) {
				admins.PermissionsByRole = nil
			}
			out["admins"] = admins
		}
		if full || perms.Sudo.Nodes {
			out["nodes"] = current.Nodes
		}
		if full || perms.Sections.Hosts {
			out["hosts"] = current.Hosts
		}
		if full || perms.Sections.Services {
			out["services"] = services
		}
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) fillCreateDefaults(w http.ResponseWriter, r *http.Request, kind string) {
	if r.Body == nil {
		return
	}
	raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 2<<20))
	_ = r.Body.Close()
	if err != nil {
		r.Body = io.NopCloser(bytes.NewReader(raw))
		return
	}
	r.Body = io.NopCloser(bytes.NewReader(raw))
	body := defaultsapp.Body{}
	if err := json.Unmarshal(raw, &body); err != nil || body == nil {
		return
	}
	principal, _ := r.Context().Value(adminContextKey).(adminPrincipal)
	actor := principal.Context.Admin
	current, err := defaultsapp.Load(r.Context(), s.db)
	if err != nil {
		return
	}
	env := s.defaultsEnv(r.Context(), actor)
	switch kind {
	case "user":
		defaultsapp.FillUser(body, defaultsapp.SuggestUser(current.Users, actor, env), env)
	case "admin":
		defaultsapp.FillAdmin(body, current.Admins, actor, env)
	case "node":
		defaultsapp.FillNode(body, current.Nodes)
	case "service":
		defaultsapp.FillService(body, current.Services, env)
	default:
		return
	}
	filled, err := json.Marshal(body)
	if err != nil {
		return
	}
	r.Body = io.NopCloser(bytes.NewReader(filled))
	r.ContentLength = int64(len(filled))
}

func keepIDs(ids []int64, ok func(int64) bool) []int64 {
	out := []int64{}
	for _, id := range ids {
		if ok == nil || ok(id) {
			out = append(out, id)
		}
	}
	return out
}
