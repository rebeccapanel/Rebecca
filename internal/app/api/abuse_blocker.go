package api

import (
	"errors"
	"net/http"

	"github.com/rebeccapanel/rebecca/internal/app/abuseblock"
)

type abuseBlockerResponse struct {
	abuseblock.Settings
	Defaults abuseblock.Settings `json:"defaults"`
}

func (s *Server) handleAbuseBlocker(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		settings, err := abuseblock.Load(r.Context(), s.db)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, abuseBlockerResponse{Settings: settings, Defaults: abuseblock.Defaults()})
	case http.MethodPut:
		var payload abuseblock.Settings
		if err := decodeOptionalJSON(r, &payload); err != nil || payload.IPs == nil || payload.Domains == nil {
			writeError(w, http.StatusBadRequest, "invalid request body")
			return
		}
		settings, err := abuseblock.Normalize(payload)
		if err != nil {
			status := http.StatusInternalServerError
			if errors.Is(err, abuseblock.ErrInvalid) {
				status = http.StatusBadRequest
			}
			writeError(w, status, err.Error())
			return
		}
		tx, err := s.db.BeginTx(r.Context(), nil)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		defer tx.Rollback()
		if err := abuseblock.Save(r.Context(), tx, settings); err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		if err := enqueueNodeOperationTx(r.Context(), tx, "sync_config", nil, nil, map[string]any{"source": "abuse_blocker"}); err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		if err := tx.Commit(); err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		s.kickNodeOperationsSoon()
		writeJSON(w, http.StatusOK, abuseBlockerResponse{Settings: settings, Defaults: abuseblock.Defaults()})
	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}
