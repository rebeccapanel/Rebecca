package abuseblock

import (
	"context"
	"database/sql"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"net/netip"
	"regexp"
	"strings"
	"time"
)

const (
	OutboundTag = "RB_ABUSE_BLOCK"
	maxEntries  = 20000
)

//go:embed default_ips.txt
var defaultIPs string

//go:embed default_domains.txt
var defaultDomains string

var domainPattern = regexp.MustCompile(`^([a-z0-9_]([a-z0-9_-]*[a-z0-9_])?\.)+[a-z0-9-]{2,}$`)

var ErrInvalid = errors.New("invalid blocklist entry")

type Settings struct {
	Enabled bool     `json:"enabled"`
	IPs     []string `json:"ips"`
	Domains []string `json:"domains"`
}

type querier interface {
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

func Defaults() Settings {
	return Settings{IPs: strings.Fields(defaultIPs), Domains: strings.Fields(defaultDomains)}
}

func Load(ctx context.Context, db querier) (Settings, error) {
	var data string
	err := db.QueryRowContext(ctx, `SELECT data FROM abuse_blocker WHERE id = 1`).Scan(&data)
	if errors.Is(err, sql.ErrNoRows) {
		return Defaults(), nil
	}
	if err != nil {
		return Settings{}, err
	}
	var settings Settings
	if err := json.Unmarshal([]byte(data), &settings); err != nil {
		return Settings{}, err
	}
	return settings, nil
}

func Save(ctx context.Context, tx *sql.Tx, settings Settings) error {
	data, err := json.Marshal(settings)
	if err != nil {
		return err
	}
	now := time.Now().UTC().Format(time.RFC3339)
	if _, err := tx.ExecContext(ctx, `DELETE FROM abuse_blocker WHERE id = 1`); err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO abuse_blocker (id, data, updated_at) VALUES (1, ?, ?)`, string(data), now)
	return err
}

func Normalize(input Settings) (Settings, error) {
	if len(input.IPs) > maxEntries || len(input.Domains) > maxEntries {
		return Settings{}, fmt.Errorf("%w: more than %d entries", ErrInvalid, maxEntries)
	}
	result := Settings{Enabled: input.Enabled, IPs: []string{}, Domains: []string{}}
	seen := map[string]bool{}
	for _, raw := range input.IPs {
		value := strings.TrimSpace(raw)
		if value == "" {
			continue
		}
		prefix, err := parsePrefix(value)
		if err != nil {
			return Settings{}, fmt.Errorf("%w: %s", ErrInvalid, value)
		}
		if text := prefix.String(); !seen[text] {
			seen[text] = true
			result.IPs = append(result.IPs, text)
		}
	}
	for _, raw := range input.Domains {
		value := strings.ToLower(strings.TrimSuffix(strings.TrimSpace(raw), "."))
		if value == "" {
			continue
		}
		if !domainPattern.MatchString(value) {
			return Settings{}, fmt.Errorf("%w: %s", ErrInvalid, value)
		}
		if !seen[value] {
			seen[value] = true
			result.Domains = append(result.Domains, value)
		}
	}
	return result, nil
}

func parsePrefix(value string) (netip.Prefix, error) {
	var prefix netip.Prefix
	if strings.Contains(value, "/") {
		parsed, err := netip.ParsePrefix(value)
		if err != nil {
			return netip.Prefix{}, err
		}
		prefix = parsed.Masked()
	} else {
		addr, err := netip.ParseAddr(value)
		if err != nil || addr.Zone() != "" {
			return netip.Prefix{}, ErrInvalid
		}
		prefix = netip.PrefixFrom(addr, addr.BitLen())
	}
	if prefix.Bits() == 0 || prefix.Addr().Is4In6() {
		return netip.Prefix{}, ErrInvalid
	}
	if prefix.Addr().IsLoopback() || prefix.Contains(netip.AddrFrom4([4]byte{127, 0, 0, 1})) {
		return netip.Prefix{}, ErrInvalid
	}
	return prefix, nil
}

func Apply(config map[string]any, settings Settings) {
	if !settings.Enabled || len(settings.IPs)+len(settings.Domains) == 0 {
		return
	}
	outbounds := anyList(config["outbounds"])
	if len(outbounds) == 0 {
		outbounds = append(outbounds, map[string]any{"protocol": "freedom", "tag": "DIRECT"})
	}
	config["outbounds"] = append(outbounds, map[string]any{"protocol": "blackhole", "tag": OutboundTag})

	routing, _ := config["routing"].(map[string]any)
	if routing == nil {
		routing = map[string]any{}
		config["routing"] = routing
	}
	rules := []any{}
	if len(settings.IPs) > 0 {
		rules = append(rules, map[string]any{"type": "field", "ip": settings.IPs, "outboundTag": OutboundTag})
	}
	if len(settings.Domains) > 0 {
		domains := make([]string, 0, len(settings.Domains))
		for _, domain := range settings.Domains {
			domains = append(domains, "domain:"+domain)
		}
		rules = append(rules, map[string]any{"type": "field", "domain": domains, "outboundTag": OutboundTag})
	}
	routing["rules"] = append(rules, anyList(routing["rules"])...)
}

func anyList(value any) []any {
	switch list := value.(type) {
	case []any:
		return list
	case []map[string]any:
		result := make([]any, 0, len(list))
		for _, item := range list {
			result = append(result, item)
		}
		return result
	}
	return nil
}
