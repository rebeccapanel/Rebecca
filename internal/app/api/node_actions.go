package api

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"strings"
	"time"

	nodeapp "github.com/rebeccapanel/rebecca/internal/app/node"
	"github.com/rebeccapanel/rebecca/internal/app/nodecontroller"
	telegramapp "github.com/rebeccapanel/rebecca/internal/app/telegram"
	"github.com/rebeccapanel/rebecca/internal/controltransport"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (s *Server) handleNodeRoot(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/api/node" {
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	var payload struct {
		nodeapp.NodeCreate
		Transport *nodecontroller.TransportUpdate `json:"transport"`
	}
	s.fillCreateDefaults(w, r, "node")
	if err := decodeOptionalJSON(r, &payload); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	if payload.Transport != nil {
		s.nodeControlMu.RLock()
		defer s.nodeControlMu.RUnlock()
	}
	mutations := s.withNodeControlSettings(payload.Transport, true)
	node, err := mutations.CreateNode(ctx, payload.NodeCreate)
	if err != nil {
		writeNodeMutationError(w, err)
		return
	}
	s.telegramReports.NodeCreated(r.Context(), telegramNodeReport(node, "", telegramActor(r)))
	writeJSON(w, http.StatusOK, node)
}

func (s *Server) handleNodeSettings(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	settings, err := s.nodeMutations.Settings(ctx)
	if err != nil {
		writeNodeMutationError(w, err)
		return
	}
	s.nodeControlMu.RLock()
	settings.ReverseAvailable = s.nodeController.ReverseControlAvailable()
	problem := s.nodeControlProblem
	s.nodeControlMu.RUnlock()
	if settings.ReverseAvailable {
		problem = ""
	} else if problem == "" {
		problem = controlDisabled
		if s.nodeController.ControlListenerBound() {
			problem = controlCertExpired
		}
	}
	writeJSON(w, http.StatusOK, struct {
		nodeapp.NodeSettings
		ReverseProblem nodeControlProblem `json:"reverse_problem,omitempty"`
	}{settings, problem})
}

func (s *Server) handleNodeCertificateNew(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()
	pending, err := s.nodeMutations.CreatePendingCertificate(ctx, nodeapp.DefaultPendingCertificateTTL)
	if err != nil {
		writeNodeMutationError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"certificate":       pending.Certificate,
		"certificate_key":   pending.CertificateKey,
		"certificate_token": pending.Token,
	})
}

func (s *Server) handleNodeUpdate(w http.ResponseWriter, r *http.Request, nodeID int64) {
	var payload struct {
		nodeapp.NodeModify
		Transport *nodecontroller.TransportUpdate `json:"transport"`
	}
	if err := decodeOptionalJSON(r, &payload); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	unlock, err := s.nodeController.LockNodeControl(ctx, nodeID)
	if err != nil {
		writeTransportError(w, err)
		return
	}
	defer unlock()
	before, err := s.nodeMutations.GetNode(ctx, nodeID)
	if err != nil {
		writeNodeMutationError(w, err)
		return
	}
	requestedStatus := strings.TrimSpace(ptrStringText(payload.Status))
	if before.Status == nodeapp.StatusConnected && requestedStatus != nodeapp.StatusDisabled &&
		requestedStatus != nodeapp.StatusLimited && payload.HasForwardProxyUpdate() {
		proxy, changed, err := before.ForwardProxyChange(payload.NodeModify)
		if err != nil {
			writeNodeMutationError(w, err)
			return
		}
		if changed {
			if err := s.nodeController.CheckForwardProxy(ctx, nodeID, payload.NodeModify, proxy); err != nil {
				if status.Code(err) == codes.FailedPrecondition {
					writeError(w, http.StatusUnprocessableEntity, status.Convert(err).Message())
				} else {
					writeNodeMutationError(w, err)
				}
				return
			}
		}
	}
	if payload.Transport != nil {
		s.nodeControlMu.RLock()
		defer s.nodeControlMu.RUnlock()
	}
	mutations := s.withNodeControlSettings(payload.Transport, false)
	node, err := mutations.UpdateNode(ctx, nodeID, payload.NodeModify)
	if err != nil {
		writeNodeMutationError(w, err)
		return
	}
	if strings.TrimSpace(before.Status) != "" && before.Status != node.Status {
		s.telegramReports.NodeStatusChanged(r.Context(), telegramNodeReport(node, before.Status, telegramActor(r)))
	}
	writeJSON(w, http.StatusOK, node)
}

func (s *Server) withNodeControlSettings(edit *nodecontroller.TransportUpdate, creating bool) nodeapp.Repository {
	if edit == nil {
		return s.nodeMutations
	}
	return s.nodeMutations.WithControlSettings(edit.Direction == controltransport.Reverse, func(ctx context.Context, tx *sql.Tx, id int64) error {
		return s.nodeController.SaveNodeControl(ctx, tx, id, *edit, creating)
	})
}

func (s *Server) handleNodeDelete(w http.ResponseWriter, r *http.Request, nodeID int64) {
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	unlock, err := s.nodeController.LockNodeControl(ctx, nodeID)
	if err != nil {
		writeTransportError(w, err)
		return
	}
	defer unlock()
	before, _ := s.nodeMutations.GetNode(ctx, nodeID)
	if err := s.nodeMutations.DeleteNode(ctx, nodeID); err != nil {
		writeNodeMutationError(w, err)
		return
	}
	s.telegramReports.NodeDeleted(r.Context(), telegramNodeReport(before, "", telegramActor(r)))
	writeJSON(w, http.StatusOK, map[string]any{})
}

func (s *Server) handleNodeCertificateRegenerate(w http.ResponseWriter, r *http.Request, nodeID int64) {
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	unlock, err := s.nodeController.LockNodeControl(ctx, nodeID)
	if err != nil {
		writeTransportError(w, err)
		return
	}
	defer unlock()
	node, err := s.nodeMutations.RegenerateNodeCertificate(ctx, nodeID)
	if err != nil {
		writeNodeMutationError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, node)
}

func (s *Server) handleNodeUsageReset(w http.ResponseWriter, r *http.Request, nodeID int64) {
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	node, err := s.nodeMutations.ResetNodeUsage(ctx, nodeID)
	if err != nil {
		writeNodeMutationError(w, err)
		return
	}
	s.telegramReports.NodeUsageReset(r.Context(), telegramNodeReport(node, "", telegramActor(r)))
	writeJSON(w, http.StatusOK, node)
}

func telegramNodeReport(node nodeapp.NodeResponse, previousStatus string, actor string) telegramapp.NodeReport {
	return telegramapp.NodeReport{
		Name:             firstNonEmpty(node.Name, "node"),
		Address:          node.Address,
		APIPort:          node.APIPort,
		UsageCoefficient: node.UsageCoefficient,
		DataLimit:        node.DataLimit,
		Status:           node.Status,
		PreviousStatus:   previousStatus,
		Message:          ptrStringText(node.Message),
		Actor:            actor,
	}
}

func writeNodeMutationError(w http.ResponseWriter, err error) {
	if writeCompositeConflict(w, err) {
		return
	}
	switch {
	case errors.Is(err, nodecontroller.ErrControlNotConfigured), errors.Is(err, nodecontroller.ErrTransportConflict),
		errors.Is(err, nodecontroller.ErrTransportActivating), status.Code(err) == codes.InvalidArgument:
		writeTransportError(w, err)
	case nodeapp.IsKind(err, nodeapp.ErrorNotFound):
		writeError(w, http.StatusNotFound, err.Error())
	case nodeapp.IsKind(err, nodeapp.ErrorConflict):
		writeError(w, http.StatusConflict, err.Error())
	case nodeapp.IsKind(err, nodeapp.ErrorInvalid), nodeapp.IsKind(err, nodeapp.ErrorExpired):
		writeError(w, http.StatusBadRequest, err.Error())
	default:
		writeError(w, http.StatusInternalServerError, err.Error())
	}
}
