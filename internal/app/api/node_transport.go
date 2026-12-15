package api

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/rebeccapanel/rebecca/internal/app/nodecontroller"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/encoding/protojson"
)

func (s *Server) handleNodeTransport(w http.ResponseWriter, r *http.Request, nodeID int64) {
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()
	w.Header().Set("Cache-Control", "no-store")
	switch r.Method {
	case http.MethodGet:
	case http.MethodPut:
		s.nodeControlMu.RLock()
		defer s.nodeControlMu.RUnlock()
		var update nodecontroller.TransportUpdate
		if err := decodeOptionalJSON(r, &update); err != nil {
			writeError(w, http.StatusBadRequest, "invalid control transport settings")
			return
		}
		if err := s.nodeController.SetControlTransport(ctx, nodeID, update); err != nil {
			writeTransportError(w, err)
			return
		}
	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	settings, err := s.nodeController.ControlTransport(ctx, nodeID)
	if err != nil {
		writeTransportError(w, err)
		return
	}
	responseStatus := http.StatusOK
	if r.Method == http.MethodPut && settings.ActiveGeneration != settings.Generation {
		responseStatus = http.StatusAccepted
	}
	writeJSON(w, responseStatus, settings)
}

func (s *Server) handleNodeTransportBootstrap(w http.ResponseWriter, r *http.Request, nodeID int64) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	profile, err := s.nodeController.ControlBootstrap(r.Context(), nodeID)
	if err != nil {
		writeTransportError(w, err)
		return
	}
	content, err := (protojson.MarshalOptions{Indent: "  "}).Marshal(profile)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not encode control bootstrap")
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Content-Disposition", `attachment; filename="rebecca-control-bootstrap.json"`)
	_, _ = w.Write(content)
}

func (s *Server) handleNodeConnectionDiagnostics(w http.ResponseWriter, r *http.Request, nodeID int64) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()
	result, err := s.nodeController.DiagnoseConnection(ctx, nodeID)
	if errors.Is(err, nodecontroller.ErrTransportNotFound) {
		writeError(w, http.StatusNotFound, "node not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not check node connection")
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) handleRevokeNodeTransportIdentity(w http.ResponseWriter, r *http.Request, nodeID int64) {
	if r.Method != http.MethodDelete {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if err := s.nodeController.RevokeControlIdentity(r.Context(), nodeID); err != nil {
		writeTransportError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func writeTransportError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, nodecontroller.ErrTransportNotFound):
		writeError(w, http.StatusNotFound, "node not found")
	case errors.Is(err, nodecontroller.ErrTransportConflict):
		writeError(w, http.StatusConflict, "transport settings changed or the certificate is already enrolled")
	case errors.Is(err, nodecontroller.ErrTransportActivating):
		writeError(w, http.StatusConflict, err.Error())
	case errors.Is(err, nodecontroller.ErrControlNotConfigured):
		writeError(w, http.StatusConflict, err.Error())
	case status.Code(err) == codes.InvalidArgument:
		writeError(w, http.StatusBadRequest, status.Convert(err).Message())
	default:
		writeError(w, http.StatusInternalServerError, "could not save or load node transport")
	}
}
