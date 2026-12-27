package compositehost

import (
	"errors"
	"fmt"
	"math"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode"
)

const (
	StrategyRandom     = "random"
	StrategyRoundRobin = "roundRobin"
	StrategyLeastPing  = "leastPing"
	StrategyLeastLoad  = "leastLoad"

	// A burst window schedules one timer per outbound per sample. Bound
	// pending work even when a small group requests very large sampling.
	maxBurstProbes = 1024
	maxSeconds     = math.MaxInt64 / int64(time.Second)
)

// Pointers distinguish an omitted option from explicitly disabling monitoring
// or setting a duration or sample count to zero.
type Monitoring struct {
	Enabled         *bool  `json:"enabled,omitempty"`
	URL             string `json:"url,omitempty"`
	IntervalSeconds *int   `json:"interval_seconds,omitempty"`
	Sampling        *int   `json:"sampling,omitempty"`
	TimeoutSeconds  *int   `json:"timeout_seconds,omitempty"`
}

// EffectiveMonitoring applies the same defaults and checks at render time,
// after unavailable members have been filtered out.
func (g Group) EffectiveMonitoring(outbounds int) (Monitoring, error) {
	if outbounds < 1 {
		return Monitoring{}, errors.New("monitoring requires at least one outbound")
	}
	return g.Monitoring.normalize(g.Strategy, g.FallbackHostID != nil, outbounds)
}

func (m Monitoring) normalize(strategy string, fallback bool, outbounds int) (Monitoring, error) {
	required := fallback
	switch strategy {
	case StrategyLeastPing, StrategyLeastLoad:
		required = true
	case StrategyRandom, StrategyRoundRobin:
	default:
		return Monitoring{}, errors.New("strategy must be random, roundRobin, leastPing or leastLoad")
	}
	configured := m.URL != "" || m.IntervalSeconds != nil || m.Sampling != nil || m.TimeoutSeconds != nil
	if m.Enabled == nil {
		m.Enabled = new(required || configured)
	}
	if !*m.Enabled {
		if required {
			return Monitoring{}, errors.New("monitoring.enabled is required for this strategy or fallback_host_id")
		}
		if configured {
			return Monitoring{}, errors.New("disabled monitoring cannot specify probe settings")
		}
		return m, nil
	}
	if m.URL == "" {
		m.URL = "https://www.google.com/generate_204"
	}
	m.URL = strings.TrimSpace(m.URL)
	if !validProbeURL(m.URL) {
		return Monitoring{}, errors.New("monitoring.url must be an HTTP or HTTPS URL without credentials or fragment")
	}
	if m.IntervalSeconds == nil {
		m.IntervalSeconds = new(30)
	}
	interval := int64(*m.IntervalSeconds)
	if interval < 1 || interval > maxSeconds {
		return Monitoring{}, errors.New("monitoring.interval_seconds must be a positive duration")
	}
	if strategy != StrategyLeastLoad {
		if m.Sampling != nil || m.TimeoutSeconds != nil {
			return Monitoring{}, errors.New("monitoring.sampling and timeout_seconds are only supported by leastLoad")
		}
		return m, nil
	}
	if interval < 10 {
		return Monitoring{}, errors.New("leastLoad requires monitoring.interval_seconds of at least 10")
	}
	if m.Sampling == nil {
		m.Sampling = new(3)
	}
	if m.TimeoutSeconds == nil {
		m.TimeoutSeconds = new(5)
	}
	if *m.Sampling < 1 || *m.Sampling > maxBurstProbes/outbounds {
		return Monitoring{}, fmt.Errorf("monitoring.sampling must be between 1 and %d for %d outbounds", maxBurstProbes/outbounds, outbounds)
	}
	// Xray uses twice the sampling window to expire old results.
	if interval > maxSeconds/2/int64(*m.Sampling) {
		return Monitoring{}, errors.New("monitoring.interval_seconds and sampling exceed the maximum duration")
	}
	if *m.TimeoutSeconds < 1 || int64(*m.TimeoutSeconds) > maxSeconds {
		return Monitoring{}, errors.New("monitoring.timeout_seconds must be a positive duration")
	}
	return m, nil
}

func validProbeURL(raw string) bool {
	u, err := url.ParseRequestURI(raw)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Hostname() == "" || u.User != nil ||
		strings.Contains(raw, "#") || strings.HasSuffix(u.Host, ":") || strings.IndexFunc(raw, unicode.IsSpace) >= 0 {
		return false
	}
	if port := u.Port(); port != "" {
		n, err := strconv.ParseUint(port, 10, 16)
		return err == nil && n != 0
	}
	return true
}
