// Package compositehost validates ordered groups of existing service hosts.
// It operates on the final service assignment, before per-user filtering.
package compositehost

import (
	"errors"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	ModeInherit = "inherit"
	ModePairs   = "pairs"
	ModeProduct = "product"

	OtherExpand = "expand"
	OtherOmit   = "omit"

	// At 32 outbounds, a 10s burst interval with three samples starts 32
	// probes and schedules another 96 during the first 30s on each client.
	MaxOutbounds = 32
)

var ErrInvalid = errors.New("invalid composite host")

type Group struct {
	ID                *int64     `json:"id,omitempty"`
	Name              string     `json:"name"`
	Members           []Member   `json:"members"`
	Strategy          string     `json:"strategy"`
	FallbackHostID    *int64     `json:"fallback_host_id,omitempty"`
	Monitoring        Monitoring `json:"monitoring"`
	ShowMembersInXray bool       `json:"show_members_in_xray"`
	OtherClients      string     `json:"other_clients"`
}

type Member struct {
	HostID    int64    `json:"host_id"`
	Mode      string   `json:"mode"`
	Pairs     []Pair   `json:"pairs,omitempty"`
	Addresses []string `json:"addresses,omitempty"`
	SNIs      []string `json:"snis,omitempty"`
}

type Pair struct {
	Address string `json:"address"`
	SNI     string `json:"sni,omitempty"`
}

// HostOptions contains raw choices before wildcard or variable substitution.
// No SNIs means that explicit routes select only an address.
type HostOptions struct {
	Addresses  []string
	SNIs       []string
	PortCount  int
	RouteCount int
}

// Normalize validates an explicit replacement list in input order. An omitted
// composite_hosts field must skip replacement. Only [] clears existing groups.
// Scope hosts and existingIDs to the service, including temporarily disabled
// hosts. An omitted ID creates a group. Pass no existing IDs for a new service.
func Normalize(groups []Group, hosts map[int64]HostOptions, existingIDs map[int64]struct{}) ([]Group, error) {
	if groups == nil {
		return nil, fmt.Errorf("%w: composite_hosts must be an array", ErrInvalid)
	}
	result := make([]Group, len(groups))
	seen := make(map[int64]struct{})
	for i, g := range groups {
		g.Name = strings.TrimSpace(g.Name)
		if g.ID != nil {
			if _, ok := existingIDs[*g.ID]; *g.ID <= 0 || !ok {
				return nil, fmt.Errorf("%w: composite_hosts[%d] %q: id does not belong to this service", ErrInvalid, i, g.Name)
			}
			if _, duplicate := seen[*g.ID]; duplicate {
				return nil, fmt.Errorf("%w: composite_hosts[%d] %q: duplicate id %d", ErrInvalid, i, g.Name, *g.ID)
			}
			seen[*g.ID] = struct{}{}
		}
		normalized, err := g.normalize(hosts)
		if err != nil {
			return nil, fmt.Errorf("%w: composite_hosts[%d] %q: %w", ErrInvalid, i, g.Name, err)
		}
		result[i] = normalized
	}
	return result, nil
}

func (g Group) normalize(hosts map[int64]HostOptions) (Group, error) {
	if g.Name == "" || utf8.RuneCountInString(g.Name) > 256 || strings.IndexFunc(g.Name, unicode.IsControl) >= 0 {
		return Group{}, errors.New("name must contain 1 to 256 characters without control characters")
	}
	if g.OtherClients == "" {
		g.OtherClients = OtherExpand
	}
	if g.OtherClients != OtherExpand && g.OtherClients != OtherOmit {
		return Group{}, errors.New("other_clients must be expand or omit")
	}
	if len(g.Members) < 2 {
		return Group{}, errors.New("members must contain at least two distinct hosts")
	}
	if len(g.Members) > MaxOutbounds {
		return Group{}, errTooManyOutbounds
	}
	members := make([]Member, len(g.Members))
	seen := make(map[int64]struct{}, len(g.Members))
	total := 0
	for i, m := range g.Members {
		h, ok := hosts[m.HostID]
		if m.HostID <= 0 || !ok {
			return Group{}, fmt.Errorf("members[%d]: host_id %d is not assigned to this service", i, m.HostID)
		}
		if _, duplicate := seen[m.HostID]; duplicate {
			return Group{}, fmt.Errorf("members[%d]: duplicate host_id %d", i, m.HostID)
		}
		seen[m.HostID] = struct{}{}
		member, count, err := m.normalize(h)
		if err != nil {
			return Group{}, fmt.Errorf("members[%d] (host %d): %w", i, m.HostID, err)
		}
		total += count
		if total > MaxOutbounds {
			return Group{}, errTooManyOutbounds
		}
		members[i] = member
	}
	if g.FallbackHostID != nil {
		if _, ok := seen[*g.FallbackHostID]; !ok {
			return Group{}, errors.New("fallback_host_id must refer to a member of this group")
		}
	}
	monitoring, err := g.Monitoring.normalize(g.Strategy, g.FallbackHostID != nil, total)
	if err != nil {
		return Group{}, err
	}
	g.Members = members
	g.Monitoring = monitoring
	return g, nil
}
