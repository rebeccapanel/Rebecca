package api

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"time"

	adminapp "github.com/rebeccapanel/rebecca/internal/app/admin"
	"github.com/rebeccapanel/rebecca/internal/app/freeze"
	"github.com/rebeccapanel/rebecca/internal/app/logging"
)

type freezeResponse struct {
	Active  []freeze.Freeze `json:"active"`
	History []freeze.Freeze `json:"history,omitempty"`
}

func (s *Server) handleFreeze(w http.ResponseWriter, r *http.Request) {
	principal := principalOf(r)
	fullAccess := principal.Role == string(adminapp.RoleFullAccess)
	switch r.Method {
	case http.MethodGet:
		items, err := freeze.List(r.Context(), s.db, false)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		response := freezeResponse{Active: []freeze.Freeze{}}
		for _, item := range items {
			if item.EndedAt == nil {
				response.Active = append(response.Active, item)
			}
		}
		if fullAccess {
			response.History = items
		}
		writeJSON(w, http.StatusOK, response)
	case http.MethodPost:
		if !fullAccess {
			writeError(w, http.StatusForbidden, "You're not allowed")
			return
		}
		var payload freeze.Freeze
		if err := decodeOptionalJSON(r, &payload); err != nil {
			writeError(w, http.StatusBadRequest, "invalid request body")
			return
		}
		payload.CreatedBy = &principal.ID
		var started freeze.Freeze
		err := s.changeFreeze(r.Context(), func(tx *sql.Tx) (err error) {
			started, err = freeze.Start(r.Context(), tx, payload, time.Now())
			return err
		})
		if err != nil {
			writeFreezeError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, started)
	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func (s *Server) handleFreezeEnd(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if principalOf(r).Role != string(adminapp.RoleFullAccess) {
		writeError(w, http.StatusForbidden, "You're not allowed")
		return
	}
	var payload struct {
		ID int64 `json:"id"`
	}
	if err := decodeOptionalJSON(r, &payload); err != nil || payload.ID <= 0 {
		writeError(w, http.StatusBadRequest, "id is required")
		return
	}
	var ended freeze.Freeze
	err := s.changeFreeze(r.Context(), func(tx *sql.Tx) (err error) {
		ended, err = freeze.End(r.Context(), tx, payload.ID, time.Now())
		return err
	})
	if err != nil {
		writeFreezeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, ended)
}

func (s *Server) changeFreeze(ctx context.Context, change func(*sql.Tx) error) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := change(tx); err != nil {
		return err
	}
	if err := enqueueNodeOperationTx(ctx, tx, "sync_config", nil, nil, map[string]any{"source": "freeze"}); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	s.kickNodeOperationsSoon()
	return nil
}

func (s *Server) endDueFreezes(ctx context.Context) {
	items, err := freeze.List(ctx, s.db, true)
	if err != nil {
		logging.Warnf(logging.ComponentUser, "freeze review failed: %v", err)
		return
	}
	for _, item := range items {
		if item.EndsAt == nil || *item.EndsAt > time.Now().Unix() {
			continue
		}
		err := s.changeFreeze(ctx, func(tx *sql.Tx) error {
			_, err := freeze.End(ctx, tx, item.ID, time.Unix(*item.EndsAt, 0))
			return err
		})
		if err != nil && !errors.Is(err, freeze.ErrNotFound) {
			logging.Warnf(logging.ComponentUser, "freeze %d could not be ended: %v", item.ID, err)
		}
	}
}

func writeFreezeError(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	switch {
	case errors.Is(err, freeze.ErrInvalid):
		status = http.StatusBadRequest
	case errors.Is(err, freeze.ErrConflict):
		status = http.StatusConflict
	case errors.Is(err, freeze.ErrNotFound):
		status = http.StatusNotFound
	}
	writeError(w, status, err.Error())
}
