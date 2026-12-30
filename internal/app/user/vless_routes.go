package user

import (
	"fmt"
	"maps"
	"strconv"
	"strings"

	"github.com/rebeccapanel/rebecca/internal/app/jsonvalue"
	"github.com/rebeccapanel/rebecca/internal/app/xrayconfig"
)

type hostVLESSRoute struct {
	id   int
	name string
}

func parseVLESSRoutes(value any) ([]hostVLESSRoute, error) {
	if value == nil {
		return nil, nil
	}
	items, ok := value.([]any)
	if !ok {
		return nil, fmt.Errorf("client_settings.vlessRoutes must be an array")
	}
	routes := make([]hostVLESSRoute, 0, len(items))
	seen := map[int]bool{}
	for i, item := range items {
		fields := mapValue(item)
		id := jsonvalue.Int(fields["id"])
		if !hostClientInteger(fields["id"], 0, 65535) || seen[id] {
			return nil, fmt.Errorf("vlessRoutes[%d] requires a unique integer id (0–65535)", i)
		}
		seen[id] = true
		for key, val := range fields {
			if key == "id" {
				continue
			}
			name, ok := val.(string)
			if key != "name" || !ok || strings.ContainsAny(name, "\r\n\x00") {
				return nil, fmt.Errorf("invalid vlessRoutes[%d].%s", i, key)
			}
		}
		routes = append(routes, hostVLESSRoute{id, jsonvalue.String(fields["name"])})
	}
	return routes, nil
}

type linkVariant struct {
	remark   string
	settings map[string]any
	routed   bool
}

// Resolve the host once. Each route owns its own client UUID, never the
// inbound's shared credentials or any of the server-side user settings.
func (s *hostLinkSource) vlessVariants(remark, address string) ([]linkVariant, error) {
	base := []linkVariant{{remark, s.settings, false}}
	if s.inbound["protocol"] != "vless" {
		return base, nil
	}
	routes, err := parseVLESSRoutes(s.host.ClientSettings["vlessRoutes"])
	if err != nil || len(routes) == 0 {
		return base, err
	}
	uuid, ok := normalizeUUIDHex(strings.ReplaceAll(jsonvalue.String(s.settings["id"]), "-", ""))
	if !ok {
		return nil, fmt.Errorf("host %d requires a valid UUID for VLESS routing", s.host.ID)
	}
	rules, _ := s.inbound["_vlessRoutes"].([]xrayconfig.VLESSRoute)
	result := make([]linkVariant, 0, len(routes))
	counts := map[string]int{}
	for _, r := range routes {
		id := strconv.Itoa(r.id)
		tag := xrayconfig.VLESSRouteTag(rules, r.id)
		name := jsonvalue.FirstNonEmpty(r.name, tag, "Route "+id)
		label := strings.NewReplacer("{ROUTE_ID}", id, "{ROUTE_NAME}", name, "{ROUTE_TAG}", tag).Replace(remark)
		if label == "" {
			label = address
		}
		settings := maps.Clone(s.settings)
		settings["id"] = fmt.Sprintf("%s%04x%s", uuid[:14], r.id, uuid[18:])
		result = append(result, linkVariant{label, settings, true})
		counts[label]++
	}
	for i, v := range result {
		if counts[v.remark] > 1 {
			result[i].remark += fmt.Sprintf(" [%d]", routes[i].id)
		}
	}
	return result, nil
}
