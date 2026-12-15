package api

import (
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/rebeccapanel/rebecca/internal/app/nodecontroller"
	installers "github.com/rebeccapanel/rebecca/scripts/rebecca"
)

func nodeInstallScript(contents []byte) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		_, _ = w.Write(contents)
	}
}

func registerInstallRoutes(r chi.Router, s *Server) {
	r.Get("/node-install/installer.sh", nodeInstallScript(installers.NodeBinary))
	r.Get("/node-install/install_latest_xray.sh", nodeInstallScript(installers.Xray))
	r.Get("/node-install/{id}/binary/{arch}", s.handleInstallBinary)
	r.Post("/node-install/{id}/prepare", s.handleInstallPrepare)
	r.Post("/node-install/{id}/finish", s.handleInstallFinish)
}

var nodeInstallArchs = []string{"amd64", "arm64", "386", "armv5", "armv6", "armv7", "s390x"}

func (s *Server) openInstallBinary(arch string) (*os.File, error) {
	dir := s.cfg.NodeInstallArtifactDir
	if dir == "" {
		return nil, os.ErrNotExist
	}
	if !slices.Contains(nodeInstallArchs, arch) {
		return nil, os.ErrNotExist
	}
	f, err := os.Open(filepath.Join(dir, "rebecca-node-linux-"+arch))
	if err != nil {
		return nil, err
	}
	st, err := f.Stat()
	if err != nil || !st.Mode().IsRegular() || st.Size() == 0 {
		f.Close()
		return nil, os.ErrNotExist
	}
	return f, nil
}

func (s *Server) handleInstallIssue(w http.ResponseWriter, r *http.Request, id int64) {
	w.Header().Set("Cache-Control", "no-store")
	if r.Method != http.MethodPost {
		writeError(w, 405, "method not allowed")
		return
	}
	var input struct {
		Generation uint64 `json:"generation"`
	}
	if err := decodeOptionalJSON(r, &input); err != nil || input.Generation == 0 {
		writeError(w, 400, "expected the saved transport generation")
		return
	}
	for _, arch := range nodeInstallArchs {
		if f, err := s.openInstallBinary(arch); err == nil {
			f.Close()
			ticket, err := s.nodeController.IssueInstall(r.Context(), id, input.Generation)
			if err != nil {
				writeTransportError(w, err)
				return
			}
			writeJSON(w, 200, ticket)
			return
		}
	}
	writeError(w, 409, "Install a matching Rebecca-node binary in REBECCA_NODE_INSTALL_ARTIFACT_DIR on the panel first.")
}

func installCredentials(w http.ResponseWriter, r *http.Request) (int64, string, bool) {
	w.Header().Set("Cache-Control", "no-store")
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if err != nil || id <= 0 || !ok || len(token) != 43 {
		writeError(w, 403, "invalid installation command")
		return 0, "", false
	}
	return id, token, true
}

func installError(w http.ResponseWriter, err error) {
	if errors.Is(err, nodecontroller.ErrInstallDenied) {
		writeError(w, 403, err.Error())
		return
	}
	writeTransportError(w, err)
}

func (s *Server) handleInstallBinary(w http.ResponseWriter, r *http.Request) {
	id, token, ok := installCredentials(w, r)
	if !ok {
		return
	}
	if _, err := s.nodeController.InstallPlan(r.Context(), id, token); err != nil {
		installError(w, err)
		return
	}
	f, err := s.openInstallBinary(chi.URLParam(r, "arch"))
	if err != nil {
		writeError(w, 404, "no compatible binary for this architecture on the panel")
		return
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		writeError(w, 500, "binary unavailable")
		return
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	http.ServeContent(w, r, "rebecca-node", st.ModTime(), f)
}

func (s *Server) handleInstallPrepare(w http.ResponseWriter, r *http.Request) {
	id, token, ok := installCredentials(w, r)
	if !ok {
		return
	}
	plan, err := s.nodeController.InstallPlan(r.Context(), id, token)
	if err != nil {
		installError(w, err)
		return
	}
	writeJSON(w, 200, plan)
}

func (s *Server) handleInstallFinish(w http.ResponseWriter, r *http.Request) {
	id, token, ok := installCredentials(w, r)
	if !ok {
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 24<<10)
	var identity nodecontroller.InstallIdentity
	if err := decodeOptionalJSON(r, &identity); err != nil {
		writeError(w, 400, "invalid installation identity")
		return
	}
	if err := s.nodeController.FinishInstall(r.Context(), id, token, identity); err != nil {
		installError(w, err)
		return
	}
	s.kickNodeOperationsSoon()
	w.WriteHeader(http.StatusNoContent)
}
