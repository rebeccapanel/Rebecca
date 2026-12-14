package api

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"unicode/utf8"

	adminapp "github.com/rebeccapanel/rebecca/internal/app/admin"
)

type myHost struct {
	ID            int64  `json:"id"`
	Remark        string `json:"remark"`
	DefaultRemark string `json:"default_remark"`
	InboundTag    string `json:"inbound_tag"`
	Address       string `json:"address"`
	Enabled       bool   `json:"enabled"`
	Customized    bool   `json:"customized"`
}

type myHostUpdate struct {
	ID      int64   `json:"id"`
	Remark  *string `json:"remark"`
	Enabled bool    `json:"enabled"`
}

var errMyHostsChanged = statusError{status: http.StatusConflict, detail: "Hosts have changed, reload the page and try again"}

func (s *Server) handleMyHosts(w http.ResponseWriter, r *http.Request) {
	principal, _ := r.Context().Value(adminContextKey).(adminPrincipal)
	admin := principal.Context.Admin
	if !admin.CanUseMyHosts() {
		writeError(w, http.StatusForbidden, "You're not allowed")
		return
	}
	switch r.Method {
	case http.MethodGet:
	case http.MethodPut:
		var payload struct {
			Hosts []myHostUpdate `json:"hosts"`
		}
		if err := decodeOptionalJSON(r, &payload); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		if err := s.saveMyHosts(r.Context(), admin, payload.Hosts); err != nil {
			writeStatusError(w, err)
			return
		}
	case http.MethodDelete:
		if _, err := s.db.ExecContext(r.Context(), `DELETE FROM admin_host_preferences WHERE admin_id = ?`, admin.ID); err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	hosts, customized, err := s.myHosts(r.Context(), admin)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"hosts": hosts, "customized": customized})
}

func (s *Server) myServiceHosts(ctx context.Context, serviceIDs []int64) ([]myHost, error) {
	hosts := []myHost{}
	if len(serviceIDs) == 0 {
		return hosts, nil
	}
	args := make([]any, len(serviceIDs))
	for i, id := range serviceIDs {
		args[i] = id
	}
	rows, err := s.db.QueryContext(ctx, fmt.Sprintf(`SELECT h.id, COALESCE(h.remark, ''), h.inbound_tag, COALESCE(h.address, '')
		FROM hosts h JOIN service_hosts sh ON sh.host_id = h.id
		WHERE sh.service_id IN (%s) AND COALESCE(h.is_disabled, 0) = 0 AND LOWER(h.inbound_tag) <> 'info'
		GROUP BY h.id, h.remark, h.inbound_tag, h.address
		ORDER BY MIN(sh.sort), h.id`, strings.TrimSuffix(strings.Repeat("?,", len(args)), ",")), args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		item := myHost{Enabled: true}
		if err := rows.Scan(&item.ID, &item.DefaultRemark, &item.InboundTag, &item.Address); err != nil {
			return nil, err
		}
		item.Remark = item.DefaultRemark
		hosts = append(hosts, item)
	}
	return hosts, rows.Err()
}

func (s *Server) myHosts(ctx context.Context, admin adminapp.Admin) ([]myHost, bool, error) {
	hosts, err := s.myServiceHosts(ctx, admin.Services)
	if err != nil || len(hosts) == 0 {
		return hosts, false, err
	}
	rows, err := s.db.QueryContext(ctx, `SELECT host_id, COALESCE(remark, ''), sort, enabled FROM admin_host_preferences WHERE admin_id = ?`, admin.ID)
	if err != nil {
		return nil, false, err
	}
	defer rows.Close()
	index := make(map[int64]int, len(hosts))
	for i, host := range hosts {
		index[host.ID] = i
	}
	order := map[int64]int64{}
	for rows.Next() {
		var hostID, position int64
		var remark string
		var enabled bool
		if err := rows.Scan(&hostID, &remark, &position, &enabled); err != nil {
			return nil, false, err
		}
		i, ok := index[hostID]
		if !ok {
			continue
		}
		order[hostID] = position
		hosts[i].Enabled = enabled
		if remark != "" {
			hosts[i].Remark = remark
			hosts[i].Customized = true
		}
	}
	if err := rows.Err(); err != nil {
		return nil, false, err
	}
	sort.SliceStable(hosts, func(i, j int) bool {
		left, leftOK := order[hosts[i].ID]
		right, rightOK := order[hosts[j].ID]
		if leftOK != rightOK {
			return leftOK
		}
		return leftOK && left < right
	})
	return hosts, len(order) > 0, nil
}

func (s *Server) saveMyHosts(ctx context.Context, admin adminapp.Admin, updates []myHostUpdate) error {
	defaults, err := s.myServiceHosts(ctx, admin.Services)
	if err != nil {
		return err
	}
	if len(updates) != len(defaults) {
		return errMyHostsChanged
	}
	byID := make(map[int64]myHost, len(defaults))
	for _, host := range defaults {
		byID[host.ID] = host
	}
	untouched := true
	remarks := make([]*string, len(updates))
	for i, item := range updates {
		host, ok := byID[item.ID]
		if !ok {
			return errMyHostsChanged
		}
		delete(byID, item.ID)
		if item.Remark != nil {
			remark := strings.TrimSpace(*item.Remark)
			if utf8.RuneCountInString(remark) > 256 {
				return statusError{status: http.StatusBadRequest, detail: "Host name is too long"}
			}
			if err := validateFormatString(remark); err != nil {
				return statusError{status: http.StatusBadRequest, detail: "Invalid formatting variables"}
			}
			if remark != "" && remark != host.DefaultRemark {
				remarks[i] = &remark
			}
		}
		if remarks[i] != nil || !item.Enabled || defaults[i].ID != item.ID {
			untouched = false
		}
	}

	return s.withTx(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `DELETE FROM admin_host_preferences WHERE admin_id = ?`, admin.ID); err != nil {
			return err
		}
		if untouched {
			return nil
		}
		for i, item := range updates {
			if _, err := tx.ExecContext(ctx, `INSERT INTO admin_host_preferences (admin_id, host_id, remark, sort, enabled) VALUES (?, ?, ?, ?, ?)`,
				admin.ID, item.ID, remarks[i], i, boolToInt(item.Enabled)); err != nil {
				return err
			}
		}
		return nil
	})
}
