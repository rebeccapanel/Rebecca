package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/rebeccapanel/rebecca/internal/app/logging"
	"github.com/rebeccapanel/rebecca/internal/app/notifications"
	"github.com/rebeccapanel/rebecca/internal/app/xrayconfig"
)

func (s *Server) handleCoreConfig(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		target := strings.TrimSpace(r.URL.Query().Get("target"))
		if target == "" {
			target = xrayconfig.MasterTargetID
		}
		config, err := s.configRepo.GetTargetRawConfig(r.Context(), target)
		if err != nil {
			writeConfigError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, config)
	case http.MethodPut:
		target := strings.TrimSpace(r.URL.Query().Get("target"))
		if target == "" {
			target = xrayconfig.MasterTargetID
		}
		var payload map[string]any
		if err := decodeOptionalJSON(r, &payload); err != nil || payload == nil {
			writeError(w, http.StatusBadRequest, "invalid request body")
			return
		}
		if err := xrayconfig.ValidateExecutableOutbounds(payload); err != nil {
			writeConfigError(w, err)
			return
		}
		config, err := s.configRepo.SaveTargetRawConfig(r.Context(), target, payload)
		if err != nil {
			writeConfigError(w, err)
			return
		}
		s.kickNodeOperationsSoon()
		writeJSON(w, http.StatusOK, config)
	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func (s *Server) handleCoreConfigTargets(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/api/core/config/targets" {
		writeError(w, http.StatusNotFound, "Not Found")
		return
	}
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	targets, err := s.configRepo.ListConfigTargets(r.Context())
	if err != nil {
		writeConfigError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"targets": targets})
}

func (s *Server) handleCoreConfigTargetPath(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	rest := strings.Trim(strings.TrimPrefix(r.URL.Path, "/api/core/config/targets/"), "/")
	parts := strings.Split(rest, "/")
	if len(parts) != 2 || parts[1] != "mode" {
		writeError(w, http.StatusNotFound, "Not Found")
		return
	}
	nodeID, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil || nodeID <= 0 {
		writeError(w, http.StatusBadRequest, "Invalid node id")
		return
	}
	var payload struct {
		Mode string `json:"mode"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	mode := strings.TrimSpace(payload.Mode)
	if err := s.configRepo.SetNodeConfigMode(r.Context(), nodeID, mode); err != nil {
		writeConfigError(w, err)
		return
	}
	s.kickNodeOperationsSoon()
	writeJSON(w, http.StatusOK, map[string]any{"target": xrayconfig.NodeTargetID(nodeID), "mode": mode})
}

func writeConfigError(w http.ResponseWriter, err error) {
	if writeCompositeConflict(w, err) {
		return
	}
	detail := err.Error()
	lowered := strings.ToLower(detail)
	var syntaxErr *json.SyntaxError
	switch {
	case errors.As(err, &syntaxErr), strings.Contains(lowered, "invalid request body"):
		writeError(w, http.StatusBadRequest, detail)
	case strings.Contains(lowered, "invalid xray config target"), strings.Contains(lowered, "invalid target"), strings.Contains(lowered, "invalid xray config mode"):
		writeError(w, http.StatusBadRequest, detail)
	case strings.Contains(lowered, "node not found"):
		writeError(w, http.StatusNotFound, "Node not found")
	case strings.Contains(lowered, "config doesn't have"), strings.Contains(lowered, "all inbounds"), strings.Contains(lowered, "all outbounds"), strings.Contains(lowered, "duplicate"):
		writeError(w, http.StatusBadRequest, detail)
	case strings.Contains(lowered, "invalid inbound"), strings.Contains(lowered, "invalid outbound"), strings.Contains(lowered, "xpaddingbytes"), strings.Contains(lowered, "realitysettings"), strings.Contains(lowered, "port must"):
		writeError(w, http.StatusBadRequest, detail)
	case strings.Contains(lowered, "tls certificate"):
		writeError(w, http.StatusBadRequest, detail)
	default:
		writeError(w, http.StatusInternalServerError, detail)
	}
}

func (s *Server) handleCoreConfigPropagatePreview(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	var op xrayconfig.PropagationOp
	if err := decodeOptionalJSON(r, &op); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	targets, err := s.configRepo.PreviewPropagation(r.Context(), op)
	if err != nil {
		writeConfigError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"targets": targets})
}

func (s *Server) handleCoreConfigPropagate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	var op xrayconfig.PropagationOp
	if err := decodeOptionalJSON(r, &op); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	targets, err := s.configRepo.ApplyPropagation(r.Context(), op)
	if err != nil {
		writeConfigError(w, err)
		return
	}
	s.kickNodeOperationsSoon()
	s.notifyPropagationFailures(r, targets)
	writeJSON(w, http.StatusOK, map[string]any{"targets": targets})
}

func (s *Server) notifyPropagationFailures(r *http.Request, targets []xrayconfig.PropagationResult) {
	failed := []string{}
	for _, target := range targets {
		if target.Error == "" || target.Status != xrayconfig.PropagationOK {
			continue
		}
		name := target.Name
		if name == "" {
			name = target.ID
		}
		failed = append(failed, name+": "+target.Error)
	}
	principal := notificationPrincipal(r)
	if len(failed) == 0 || principal.ID == 0 {
		return
	}
	title := fmt.Sprintf("Xray group update failed on %d node(s)", len(failed))
	if _, _, err := s.notificationService().Send(r.Context(), notifications.Sender{ID: principal.ID, Username: principal.Username}, title, strings.Join(failed, "\n"), []int64{principal.ID}); err != nil {
		logging.Warnf(logging.ComponentRuntime, "xray group update notification failed: %v", err)
	}
}
