package api

import (
	"context"
	"strings"

	"github.com/rebeccapanel/rebecca/internal/app/nodecontroller"
	userapp "github.com/rebeccapanel/rebecca/internal/app/user"
)

type liveUserSpeed struct {
	UploadSpeed   uint64 `json:"upload_speed"`
	DownloadSpeed uint64 `json:"download_speed"`
	AdminID       *int64 `json:"-"`
	ServiceID     *int64 `json:"-"`
}

type liveUserSpeedScope struct {
	AdminID    int64
	ServiceID  int64
	HasService bool
}

type liveUserSpeedTotal struct {
	Upload   uint64
	Download uint64
}

func (s *Server) setLiveUserSpeeds(speeds []nodecontroller.UserTrafficSpeed) {
	next := make(map[int64]liveUserSpeed, len(speeds))
	totals := make(map[liveUserSpeedScope]liveUserSpeedTotal)
	var global liveUserSpeedTotal
	for _, speed := range speeds {
		if speed.UserID <= 0 {
			continue
		}
		next[speed.UserID] = liveUserSpeed{
			UploadSpeed:   speed.UploadSpeed,
			DownloadSpeed: speed.DownloadSpeed,
			AdminID:       speed.AdminID,
			ServiceID:     speed.ServiceID,
		}
		global.Upload += speed.UploadSpeed
		global.Download += speed.DownloadSpeed
		if speed.AdminID != nil {
			scope := liveUserSpeedScope{AdminID: *speed.AdminID}
			if speed.ServiceID != nil {
				scope.ServiceID = *speed.ServiceID
				scope.HasService = true
			}
			total := totals[scope]
			total.Upload += speed.UploadSpeed
			total.Download += speed.DownloadSpeed
			totals[scope] = total
		}
	}
	s.liveUserSpeedsMu.Lock()
	s.liveUserSpeeds = next
	s.liveUserSpeedTotals = totals
	s.liveUserGlobalSpeed = global
	s.liveUserSpeedsMu.Unlock()
}

func (s *Server) liveUserSpeedsFor(users []userapp.UserTarget) map[int64]liveUserSpeed {
	s.liveUserSpeedsMu.RLock()
	defer s.liveUserSpeedsMu.RUnlock()
	result := make(map[int64]liveUserSpeed, len(users))
	for _, user := range users {
		if speed, ok := s.liveUserSpeeds[user.ID]; ok {
			result[user.ID] = speed
		}
	}
	return result
}

func (s *Server) liveUserSpeedTotalFor(principal adminPrincipal) liveUserSpeedTotal {
	s.liveUserSpeedsMu.RLock()
	defer s.liveUserSpeedsMu.RUnlock()
	if principal.Context.Admin.Role.IsGlobal() {
		return s.liveUserGlobalSpeed
	}
	var result liveUserSpeedTotal
	for scope, total := range s.liveUserSpeedTotals {
		if scope.AdminID != principal.ID {
			continue
		}
		var serviceID *int64
		if scope.HasService {
			value := scope.ServiceID
			serviceID = &value
		}
		if !canViewUserTraffic(principal.Context.Admin, serviceID) {
			continue
		}
		result.Upload += total.Upload
		result.Download += total.Download
	}
	return result
}

type liveAdminSpeed struct {
	UploadSpeed   uint64 `json:"upload_speed"`
	DownloadSpeed uint64 `json:"download_speed"`
}

func (s *Server) liveAdminSpeedsFor(principal adminPrincipal) map[int64]liveAdminSpeed {
	s.liveUserSpeedsMu.RLock()
	defer s.liveUserSpeedsMu.RUnlock()
	result := make(map[int64]liveAdminSpeed)
	for scope, total := range s.liveUserSpeedTotals {
		if !principal.Context.Admin.Role.IsGlobal() {
			var serviceID *int64
			if scope.HasService {
				value := scope.ServiceID
				serviceID = &value
			}
			if !canViewUserTraffic(principal.Context.Admin, serviceID) {
				continue
			}
		}
		speed := result[scope.AdminID]
		speed.UploadSpeed += total.Upload
		speed.DownloadSpeed += total.Download
		result[scope.AdminID] = speed
	}
	return result
}

func hasAdvancedUserFilter(filters []string, target string) bool {
	for _, filter := range filters {
		if strings.EqualFold(strings.TrimSpace(filter), target) {
			return true
		}
	}
	return false
}

func (s *Server) applyTopSpeedUserFilter(ctx context.Context, principal adminPrincipal, req userapp.UsersListRequest) (userapp.UsersListRequest, error) {
	filtered := req.AdvancedFilters[:0]
	for _, filter := range req.AdvancedFilters {
		if !strings.EqualFold(strings.TrimSpace(filter), "top_speed") {
			filtered = append(filtered, filter)
		}
	}
	req.AdvancedFilters = filtered
	onlineUsers, err := s.userService.OnlineUsers(ctx, req)
	if err != nil {
		return req, err
	}
	speeds := s.liveUserSpeedsFor(onlineUsers)
	var bestID int64
	var bestSpeed uint64
	// Online users come in username order, preserving tie behavior.
	for _, user := range onlineUsers {
		speed, ok := speeds[user.ID]
		if !ok || !canViewUserTraffic(principal.Context.Admin, speed.ServiceID) {
			continue
		}
		if total := speed.UploadSpeed + speed.DownloadSpeed; total > bestSpeed {
			bestID = user.ID
			bestSpeed = total
		}
	}
	req.UserIDs = []int64{bestID}
	return req, nil
}
