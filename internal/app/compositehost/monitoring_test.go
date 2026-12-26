package compositehost

import (
	"reflect"
	"strconv"
	"strings"
	"testing"
)

func TestMonitoringDefaults(t *testing.T) {
	off := Monitoring{Enabled: new(false)}
	regular := Monitoring{
		Enabled: new(true), URL: "https://www.google.com/generate_204", IntervalSeconds: new(30),
	}
	burst := regular
	burst.Sampling, burst.TimeoutSeconds = new(3), new(5)
	for _, tc := range []struct {
		name     string
		strategy string
		fallback bool
		input    Monitoring
		want     Monitoring
	}{
		{"random", StrategyRandom, false, Monitoring{}, off},
		{"round robin", StrategyRoundRobin, false, Monitoring{}, off},
		{"least ping", StrategyLeastPing, false, Monitoring{}, regular},
		{"least load", StrategyLeastLoad, false, Monitoring{}, burst},
		{"random with fallback", StrategyRandom, true, Monitoring{}, regular},
		{"round robin with fallback", StrategyRoundRobin, true, Monitoring{}, regular},
		{"explicitly enabled", StrategyRandom, false, Monitoring{Enabled: new(true)}, regular},
		{"explicitly disabled", StrategyRoundRobin, false, off, off},
		{"custom probe implies enabled", StrategyRandom, false,
			Monitoring{URL: "  http://probe.example:8080/test?a=b  ", IntervalSeconds: new(1)},
			Monitoring{Enabled: new(true), URL: "http://probe.example:8080/test?a=b", IntervalSeconds: new(1)}},
		{"custom burst at limits", StrategyLeastLoad, true,
			Monitoring{URL: "https://[::1]:65535/", IntervalSeconds: new(10), Sampling: new(32), TimeoutSeconds: new(1)},
			Monitoring{Enabled: new(true), URL: "https://[::1]:65535/", IntervalSeconds: new(10), Sampling: new(32), TimeoutSeconds: new(1)}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := tc.input.normalize(tc.strategy, tc.fallback, 32)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("normalized monitoring = %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestMonitoringInvalidSettings(t *testing.T) {
	off := Monitoring{Enabled: new(false)}
	for _, tc := range []struct {
		name     string
		strategy string
		fallback bool
		input    Monitoring
		field    string
	}{
		{"missing strategy", "", false, Monitoring{}, "strategy"},
		{"unknown strategy", "fastest", false, Monitoring{}, "strategy"},
		{"disabled with fallback", StrategyRandom, true, off, "enabled"},
		{"disabled least ping", StrategyLeastPing, false, off, "enabled"},
		{"disabled least load", StrategyLeastLoad, false, off, "enabled"},
		{"disabled with settings", StrategyRoundRobin, false, Monitoring{Enabled: new(false), IntervalSeconds: new(10)}, "disabled"},
		{"sampling without burst", StrategyLeastPing, false, Monitoring{Sampling: new(1)}, "sampling"},
		{"timeout without burst", StrategyRandom, false, Monitoring{TimeoutSeconds: new(1)}, "timeout_seconds"},
		{"zero interval", StrategyRoundRobin, false, Monitoring{IntervalSeconds: new(0)}, "interval_seconds"},
		{"negative interval", StrategyLeastPing, false, Monitoring{IntervalSeconds: new(-1)}, "interval_seconds"},
		{"burst below 10s", StrategyLeastLoad, false, Monitoring{IntervalSeconds: new(9)}, "interval_seconds"},
		{"zero samples", StrategyLeastLoad, false, Monitoring{Sampling: new(0)}, "sampling"},
		{"zero timeout", StrategyLeastLoad, false, Monitoring{TimeoutSeconds: new(0)}, "timeout_seconds"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := tc.input.normalize(tc.strategy, tc.fallback, 32)
			if err == nil || !strings.Contains(err.Error(), tc.field) {
				t.Errorf("expected error mentioning %q, got %v", tc.field, err)
			}
		})
	}
}

func TestMonitoringBurstProbeBudget(t *testing.T) {
	for _, tc := range []struct {
		outbounds int
		samples   int
		wantErr   bool
	}{
		{2, 512, false},
		{2, 513, true},
		{3, 341, false},
		{3, 342, true},
		{32, 32, false},
		{32, 33, true},
	} {
		m := Monitoring{Sampling: new(tc.samples)}
		if _, err := m.normalize(StrategyLeastLoad, false, tc.outbounds); (err != nil) != tc.wantErr {
			t.Errorf("%d outbounds × %d samples: error = %v, wantErr %t", tc.outbounds, tc.samples, err, tc.wantErr)
		}
	}
}

func TestMonitoringInvalidProbeURL(t *testing.T) {
	for _, raw := range []string{
		" ", "/relative", "https:///missing-host", "ftp://example.org",
		"https://user:pass@example.org", "https://example.org/#fragment",
		"http://example.org/a b", "https://example.org/\npath", "https://example.org/%zz",
		"http://example.org:", "http://example.org:0", "http://example.org:65536", "http://example.org:bad",
	} {
		_, err := (Monitoring{URL: raw}).normalize(StrategyRandom, false, 2)
		if err == nil || !strings.Contains(err.Error(), "monitoring.url") {
			t.Errorf("expected monitoring.url error for %q, got %v", raw, err)
		}
	}
}

func TestMonitoringDurationBounds(t *testing.T) {
	if strconv.IntSize < 64 {
		t.Skip("duration limits exceed the platform int range")
	}
	seconds := maxSeconds
	limit := int(seconds)
	// Burst results expire after twice the sampling window.
	lastInterval := limit / (2 * 3)
	for _, tc := range []struct {
		name     string
		strategy string
		input    Monitoring
		wantErr  bool
	}{
		{"maximum interval", StrategyLeastPing, Monitoring{IntervalSeconds: new(limit)}, false},
		{"interval overflow", StrategyLeastPing, Monitoring{IntervalSeconds: new(limit + 1)}, true},
		{"maximum timeout", StrategyLeastLoad, Monitoring{TimeoutSeconds: new(limit)}, false},
		{"timeout overflow", StrategyLeastLoad, Monitoring{TimeoutSeconds: new(limit + 1)}, true},
		{"maximum burst window", StrategyLeastLoad, Monitoring{IntervalSeconds: new(lastInterval)}, false},
		{"burst window overflow", StrategyLeastLoad, Monitoring{IntervalSeconds: new(lastInterval + 1)}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := tc.input.normalize(tc.strategy, false, 2); (err != nil) != tc.wantErr {
				t.Errorf("normalize error = %v, wantErr %t", err, tc.wantErr)
			}
		})
	}
}
