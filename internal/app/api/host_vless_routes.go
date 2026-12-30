package api

import (
	"encoding/json"
	"net/http"
	"slices"
	"strings"

	adminapp "github.com/rebeccapanel/rebecca/internal/app/admin"
	"github.com/rebeccapanel/rebecca/internal/app/jsonvalue"
	"github.com/rebeccapanel/rebecca/internal/app/xrayconfig"
)

func (s *Server) handleHostVLESSRoutes(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, 405, "method not allowed")
		return
	}
	if err := requireHostsPermission(r); err != nil {
		writeServiceError(w, err)
		return
	}
	tag := strings.TrimSpace(r.URL.Query().Get("inboundTag"))
	if tag == "" {
		writeError(w, 400, "missing inboundTag")
		return
	}
	principal, _ := r.Context().Value(adminContextKey).(adminPrincipal)
	details := principal.Role == string(adminapp.RoleFullAccess) || principal.Role == string(adminapp.RoleSudo) && principal.Context.Admin.Permissions.Sudo.Xray
	configs, err := s.configRepo.IterStoredConfigs(r.Context())
	if err != nil {
		writeConfigError(w, err)
		return
	}
	routes := []xrayconfig.VLESSRoute{}
	for _, cfg := range configs {
		if !slices.Contains(xrayconfig.VLESSInboundTags(cfg.Config), tag) {
			continue
		}
		for _, row := range xrayconfig.VLESSRoutes(cfg.Config, tag) {
			if details {
				row.Target = cfg.TargetID
			} else {
				row = xrayconfig.VLESSRoute{First: row.First, Last: row.Last}
			}
			routes = append(routes, row)
		}
	}
	writeJSON(w, 200, routes)
}

type routeImpact struct {
	Host    string `json:"host"`
	Target  string `json:"target"`
	ID      int    `json:"id"`
	Missing bool   `json:"missing"`
}

func matchingVLESSRoutes(id int, rows []xrayconfig.VLESSRoute) []xrayconfig.VLESSRoute {
	var found []xrayconfig.VLESSRoute
	for _, row := range rows {
		if id >= row.First && id <= row.Last {
			row.Rule = 0
			found = append(found, row)
		}
	}
	return found
}

func affectedRoutes(target string, before, after map[string]any, hosts map[string][]hostResponse) []routeImpact {
	var changes []routeImpact
	nextTags := xrayconfig.VLESSInboundTags(after)
	for _, tag := range xrayconfig.VLESSInboundTags(before) {
		old := xrayconfig.VLESSRoutes(before, tag)
		var next []xrayconfig.VLESSRoute
		if slices.Contains(nextTags, tag) {
			next = xrayconfig.VLESSRoutes(after, tag)
		}
		for _, host := range hosts[tag] {
			selected, _ := host.ClientSettings["vlessRoutes"].([]any)
			for _, item := range selected {
				v, _ := item.(map[string]any)
				id := jsonvalue.Int(v["id"])
				prev, current := matchingVLESSRoutes(id, old), matchingVLESSRoutes(id, next)
				if len(prev) > 0 && !slices.Equal(prev, current) {
					changes = append(changes, routeImpact{host.Remark, target, id, len(current) == 0})
				}
			}
		}
	}
	return changes
}

func (s *Server) handleVLESSImpact(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, 405, "method not allowed")
		return
	}
	var input struct {
		Target     string
		Config     map[string]any
		Operations []xrayconfig.PropagationOp
	}
	if json.NewDecoder(r.Body).Decode(&input) != nil || input.Config == nil {
		writeError(w, 400, "invalid preview")
		return
	}
	configs, err := s.configRepo.IterStoredConfigs(r.Context())
	if err != nil {
		writeConfigError(w, err)
		return
	}
	var tags []string
	for _, cfg := range configs {
		tags = append(tags, xrayconfig.VLESSInboundTags(cfg.Config)...)
	}
	hosts, err := queryHostsGroupedByInbound(r.Context(), s.db, tags)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	changes := []routeImpact{}
	found := false
	for _, cfg := range configs {
		var next map[string]any
		if cfg.TargetID == input.Target {
			next = input.Config
			found = true
		} else if len(input.Operations) > 0 {
			next = xrayconfig.PreviewVLESSConfig(cfg, input.Operations)
		} else {
			continue
		}
		changes = append(changes, affectedRoutes(cfg.TargetID, cfg.Config, next, hosts)...)
	}
	if !found {
		writeError(w, 404, "unknown configuration target")
		return
	}
	writeJSON(w, 200, changes)
}
