package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	adminapp "github.com/rebeccapanel/rebecca/internal/app/admin"
	"github.com/rebeccapanel/rebecca/internal/app/logging"
	mcpapp "github.com/rebeccapanel/rebecca/internal/app/mcp"
)

const (
	mcpPrincipalKey contextKey = "mcp_principal"
	maxMCPBodyBytes            = 1 << 20
)

var mcpCatalog = sync.OnceValues(func() (mcpapp.Catalog, error) {
	return mcpapp.NewCatalog(openAPIJSON, mcpExtraEndpoints)
})

func (s *Server) mcpStore() mcpapp.Store { return mcpapp.Store{DB: s.db} }

func canUseMCP(admin adminapp.Admin) bool {
	return admin.Role == adminapp.RoleFullAccess || (admin.Role == adminapp.RoleSudo && admin.Permissions.Sudo.Settings)
}

// handleMCP serves the Model Context Protocol over streamable HTTP. It only
// accepts MCP tokens, which are useless against the rest of the API.
func (s *Server) handleMCP(dispatch http.Handler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", http.MethodPost)
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		if origin := r.Header.Get("Origin"); origin != "" {
			if parsed, err := url.Parse(origin); err != nil || !strings.EqualFold(parsed.Host, r.Host) {
				writeError(w, http.StatusForbidden, "Invalid request origin")
				return
			}
		}
		principal, err := s.mcpPrincipal(r.Context(), bearerToken(r))
		if err != nil {
			writeAuthError(w, err)
			return
		}
		settings, err := s.mcpStore().Settings(r.Context())
		if err != nil {
			writeError(w, http.StatusInternalServerError, "failed to load MCP settings")
			return
		}
		if !settings.Enabled {
			writeError(w, http.StatusForbidden, "MCP is disabled in the panel")
			return
		}
		raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxMCPBodyBytes))
		if err != nil {
			writeError(w, http.StatusRequestEntityTooLarge, "request body is too large")
			return
		}
		var message mcpapp.Request
		if err := json.Unmarshal(raw, &message); err != nil || message.JSONRPC != "2.0" {
			writeJSON(w, http.StatusBadRequest, mcpapp.ErrorResponse(nil, -32700, "expected one JSON-RPC 2.0 message"))
			return
		}
		catalog, err := mcpCatalog()
		if err != nil {
			writeError(w, http.StatusInternalServerError, "failed to load the endpoint catalog")
			return
		}
		server := mcpapp.Server{Store: s.mcpStore(), Catalog: catalog, Call: s.mcpCall(dispatch, principal, r)}
		response := server.Handle(r.Context(), settings, message)
		if response == nil {
			w.WriteHeader(http.StatusAccepted)
			return
		}
		writeJSON(w, http.StatusOK, response)
	}
}

func (s *Server) mcpPrincipal(ctx context.Context, token string) (adminPrincipal, error) {
	adminID, err := s.mcpStore().TokenOwner(ctx, token)
	if err != nil {
		return adminPrincipal{}, err
	}
	dbadmin, found, err := s.adminRepo.AdminByID(ctx, adminID)
	if err != nil {
		return adminPrincipal{}, err
	}
	if !found {
		return adminPrincipal{}, adminapp.ErrAdminNotFound
	}
	if err := dbadmin.ValidateNotDeleted(); err != nil {
		return adminPrincipal{}, err
	}
	if err := dbadmin.ValidateAuthAllowed(time.Now().UTC()); err != nil {
		return adminPrincipal{}, err
	}
	if !canUseMCP(dbadmin) {
		return adminPrincipal{}, adminapp.ErrPermissionDenied
	}
	return principalFromContext(adminapp.EffectiveAdminContext{Admin: dbadmin, Source: adminapp.AuthSourceAPIKey}), nil
}

type mcpRecorder struct {
	header http.Header
	status int
	body   bytes.Buffer
}

func (r *mcpRecorder) Header() http.Header { return r.header }

func (r *mcpRecorder) WriteHeader(status int) {
	if r.status == 0 {
		r.status = status
	}
}

func (r *mcpRecorder) Write(p []byte) (int, error) {
	r.WriteHeader(http.StatusOK)
	// Keep a bounded prefix; the tool result is truncated far below this anyway.
	if room := maxMCPBodyBytes - r.body.Len(); room > 0 {
		r.body.Write(p[:min(room, len(p))])
	}
	return len(p), nil
}

func (s *Server) mcpCall(dispatch http.Handler, principal adminPrincipal, outer *http.Request) func(context.Context, string, string, url.Values, []byte) (int, []byte, error) {
	return func(parent context.Context, method, path string, query url.Values, body []byte) (int, []byte, error) {
		// A fresh context keeps the outer router's state out of the inner request.
		ctx, cancel := context.WithCancel(context.WithValue(context.Background(), mcpPrincipalKey, principal))
		defer cancel()
		defer context.AfterFunc(parent, cancel)()
		target := url.URL{Path: path, RawQuery: query.Encode()}
		request, err := http.NewRequestWithContext(ctx, method, target.String(), bytes.NewReader(body))
		if err != nil {
			return 0, nil, errors.New("invalid request")
		}
		request.Host = outer.Host
		request.RemoteAddr = outer.RemoteAddr
		request.TLS = outer.TLS
		request.Header.Set("User-Agent", "Rebecca-MCP")
		if len(body) > 0 {
			request.Header.Set("Content-Type", "application/json")
		}
		recorder := &mcpRecorder{header: http.Header{}}
		dispatch.ServeHTTP(recorder, request)
		if method != http.MethodGet {
			logging.Infof(logging.ComponentAdmin, "mcp call admin=%q method=%s path=%q status=%d", principal.Username, method, path, recorder.status)
		}
		if recorder.status == 0 {
			recorder.status = http.StatusOK
		}
		return recorder.status, recorder.body.Bytes(), nil
	}
}

// requireMCPManager guards the MCP page. Only a browser session may change what
// MCP clients are allowed to do, so no API key or MCP token can widen itself.
func (s *Server) requireMCPManager(next http.HandlerFunc) http.HandlerFunc {
	return s.requireAdmin(func(w http.ResponseWriter, r *http.Request) {
		principal := principalOf(r)
		if principal.Context.Source != adminapp.AuthSourceSession || !canUseMCP(principal.Context.Admin) {
			writeError(w, http.StatusForbidden, "You're not allowed")
			return
		}
		next(w, r)
	})
}

func writeMCPError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, mcpapp.ErrNotFound):
		writeError(w, http.StatusNotFound, "not found")
	case errors.Is(err, mcpapp.ErrInvalid):
		writeError(w, http.StatusBadRequest, strings.ReplaceAll(err.Error(), "\n", ": "))
	default:
		logging.Errorf(logging.ComponentAdmin, "mcp management error=%v", err)
		writeError(w, http.StatusInternalServerError, "MCP request failed")
	}
}

func readMCPBody(w http.ResponseWriter, r *http.Request, target any) bool {
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxMCPBodyBytes)).Decode(target); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return false
	}
	return true
}

func (s *Server) handleMCPSettings(w http.ResponseWriter, r *http.Request) {
	var settings mcpapp.Settings
	var err error
	switch r.Method {
	case http.MethodGet:
		settings, err = s.mcpStore().Settings(r.Context())
	case http.MethodPut:
		if !readMCPBody(w, r, &settings) {
			return
		}
		settings, err = s.mcpStore().SaveSettings(r.Context(), settings)
	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if err != nil {
		writeMCPError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"settings": settings, "defaults": mcpapp.DefaultSettings()})
}

func (s *Server) handleMCPMemory(w http.ResponseWriter, r *http.Request) {
	id, hasID, ok := mcpPathID(w, r, "/api/mcp/memory")
	if !ok {
		return
	}
	switch {
	case r.Method == http.MethodGet && !hasID:
		items, err := s.mcpStore().Memories(r.Context())
		if err != nil {
			writeMCPError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, items)
	case (r.Method == http.MethodPost && !hasID) || (r.Method == http.MethodPut && hasID):
		var payload struct {
			Title   string `json:"title"`
			Content string `json:"content"`
		}
		if !readMCPBody(w, r, &payload) {
			return
		}
		item, err := s.mcpStore().SaveMemory(r.Context(), id, payload.Title, payload.Content)
		if err != nil {
			writeMCPError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, item)
	case r.Method == http.MethodDelete && hasID:
		if err := s.mcpStore().DeleteMemory(r.Context(), id); err != nil {
			writeMCPError(w, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func (s *Server) handleMCPTokens(w http.ResponseWriter, r *http.Request) {
	id, hasID, ok := mcpPathID(w, r, "/api/mcp/tokens")
	if !ok {
		return
	}
	principal := principalOf(r)
	// Full access admins manage every token, others only their own.
	scope := principal.ID
	if principal.Context.Admin.Role == adminapp.RoleFullAccess {
		scope = 0
	}
	switch {
	case r.Method == http.MethodGet && !hasID:
		items, err := s.mcpStore().Tokens(r.Context(), scope)
		if err != nil {
			writeMCPError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, items)
	case r.Method == http.MethodPost && !hasID:
		var payload struct {
			Name string `json:"name"`
			Days int    `json:"days"`
		}
		if !readMCPBody(w, r, &payload) {
			return
		}
		item, secret, err := s.mcpStore().CreateToken(r.Context(), principal.ID, payload.Name, payload.Days)
		if err != nil {
			writeMCPError(w, err)
			return
		}
		item.Admin = principal.Username
		w.Header().Set("Cache-Control", "no-store")
		writeJSON(w, http.StatusCreated, map[string]any{"token": item, "secret": secret})
	case r.Method == http.MethodDelete && hasID:
		if err := s.mcpStore().DeleteToken(r.Context(), id, scope); err != nil {
			writeMCPError(w, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func mcpPathID(w http.ResponseWriter, r *http.Request, base string) (int64, bool, bool) {
	rest := strings.TrimPrefix(strings.TrimPrefix(r.URL.Path, base), "/")
	if rest == "" {
		return 0, false, true
	}
	id, err := strconv.ParseInt(rest, 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusNotFound, "not found")
		return 0, false, false
	}
	return id, true, true
}
