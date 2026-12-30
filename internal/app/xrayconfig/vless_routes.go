package xrayconfig

import (
	"slices"
	"strconv"
	"strings"

	"github.com/rebeccapanel/rebecca/internal/app/jsonvalue"
)

// Keep intervals compact: a single rule can cover the full uint16 space.
type VLESSRoute struct {
	First       int    `json:"first"`
	Last        int    `json:"last"`
	Rule        int    `json:"rule"`
	Destination string `json:"destination,omitempty"`
	Balancer    bool   `json:"balancer,omitempty"`
	Conditional bool   `json:"conditional,omitempty"`
	Target      string `json:"target,omitempty"`
}

func VLESSRoutes(raw map[string]any, tag string) []VLESSRoute {
	var routes []VLESSRoute
	for i, rule := range listOfMaps(mapValue(raw["routing"])["rules"]) {
		if rule["vlessRoute"] == nil {
			continue
		}
		tags := stringList(rule["inboundTag"])
		if len(tags) > 0 && !slices.Contains(tags, tag) {
			continue
		}
		row := VLESSRoute{Rule: i + 1, Destination: jsonvalue.String(rule["outboundTag"])}
		if b := jsonvalue.String(rule["balancerTag"]); b != "" {
			row.Destination = b
			row.Balancer = true
		}
		for k := range rule {
			switch k {
			case "type", "ruleTag", "inboundTag", "vlessRoute", "outboundTag", "balancerTag":
			default:
				row.Conditional = true
			}
		}
		for _, part := range strings.Split(jsonvalue.String(rule["vlessRoute"]), ",") {
			start, end, interval := strings.Cut(strings.TrimSpace(part), "-")
			if !interval {
				end = start
			}
			a, e1 := strconv.ParseUint(strings.TrimSpace(start), 10, 16)
			b, e2 := strconv.ParseUint(strings.TrimSpace(end), 10, 16)
			if e1 != nil || e2 != nil || a > b {
				continue
			}
			row.First, row.Last = int(a), int(b)
			routes = append(routes, row)
		}
	}
	return routes
}

func VLESSRouteTag(routes []VLESSRoute, id int) string {
	tag := ""
	for _, r := range routes {
		if id < r.First || id > r.Last {
			continue
		}
		if r.Destination == "" || tag != "" && tag != r.Destination {
			return ""
		}
		tag = r.Destination
	}
	return tag
}

// VLESSInboundTags scopes global rules to listeners on the current target.
func VLESSInboundTags(raw map[string]any) []string {
	var tags []string
	for _, in := range listOfMaps(raw["inbounds"]) {
		if in["protocol"] == "vless" {
			tags = append(tags, jsonvalue.String(in["tag"]))
		}
	}
	return tags
}

// Preview the same changes as ApplyPropagation, without mutating stored data.
func PreviewVLESSConfig(target StoredConfig, ops []PropagationOp) map[string]any {
	next := deepCopyMap(target.Config)
	for _, op := range ops {
		if !validPropagationSection(op.Section) || target.TargetID == op.Source || target.TargetID == MasterTargetID {
			continue
		}
		for _, id := range op.Targets {
			if id == target.TargetID && propagationStatus(next, op) == PropagationOK {
				_ = applyPropagation(next, op)
				break
			}
		}
	}
	return next
}
