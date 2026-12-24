package user

import (
	"fmt"
	"maps"
	"time"
)

// Each route is one usable outbound. Multiple routes can belong to the same host.
type xrayCompositeRoute struct {
	hostID   int64
	outbound map[string]any
}

type xrayCompositeProfile struct {
	id             int64
	name           string
	fallbackHostID int64
	probeURL       string
	probeInterval  time.Duration
}

// roundRobin builds a monitored profile from routes in member order. The
// caller has already filtered out hosts unavailable to this subscriber.
func (p xrayCompositeProfile) roundRobin(routes []xrayCompositeRoute) (map[string]any, error) {
	if len(routes) < 2 {
		return nil, fmt.Errorf("Xray balancer requires at least two routes")
	}
	if p.probeURL == "" || p.probeInterval <= 0 {
		return nil, fmt.Errorf("Xray balancer with fallback requires a probe URL and interval")
	}

	balancerTag := fmt.Sprintf("rb-%d", p.id)
	prefix := balancerTag + "-m-"
	outbounds := make([]map[string]any, len(routes))
	// If the selected host was filtered out, fall back to the first allowed route.
	fallback := 0
	for i, route := range routes {
		if route.hostID == p.fallbackHostID {
			fallback = i
			break
		}
	}
	for i, route := range routes {
		if len(route.outbound) == 0 {
			return nil, fmt.Errorf("missing Xray outbound for route %d", i+1)
		}
		// Xray sorts selected tags lexically. Keep member order across 9 -> 10.
		outbounds[i] = maps.Clone(route.outbound)
		outbounds[i]["tag"] = fmt.Sprintf("%s%06d", prefix, i+1)
	}

	config := defaultV2RayClientConfig()
	config["remarks"] = p.name
	config["outbounds"] = outbounds
	routing := mapValue(config["routing"])
	routing["balancers"] = []any{map[string]any{
		"tag":         balancerTag,
		"selector":    []string{prefix},
		"strategy":    map[string]any{"type": "roundRobin"},
		"fallbackTag": outbounds[fallback]["tag"],
	}}
	routing["rules"] = []any{map[string]any{"network": "tcp,udp", "balancerTag": balancerTag}}
	config["observatory"] = map[string]any{
		"subjectSelector":   []string{prefix},
		"probeURL":          p.probeURL,
		"probeInterval":     p.probeInterval.String(),
		"enableConcurrency": true,
	}
	return config, nil
}
