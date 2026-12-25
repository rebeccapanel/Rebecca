package user

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/rebeccapanel/rebecca/internal/app/compositehost"
	"github.com/rebeccapanel/rebecca/internal/app/jsonvalue"
)

// Each route is one usable outbound. Multiple routes can belong to the same host.
type xrayCompositeRoute struct {
	hostID   int64
	outbound map[string]any
}

// Stable Xray ignores localOS. A rule limited to one OS could otherwise
// become an unconditional bypass or have no effective conditions at all.
func validateCompositeRoutingDialect(template map[string]any, current bool) error {
	if current {
		return nil
	}
	for i, rule := range listOfMaps(mapValue(template["routing"])["rules"]) {
		for key, value := range rule {
			if strings.EqualFold(key, "localOS") && len(stringList(value)) > 0 {
				return fmt.Errorf("template routing.rules[%d].localOS requires xray-json with Xray 26.9.8 or newer", i)
			}
		}
	}
	return nil
}

// The caller supplies a private template copy and routes in member order.
// Keep member outbounds first, so even Xray's default route remains a proxy.
func buildXrayCompositeProfileForDialect(template map[string]any, group compositehost.Group, routes []xrayCompositeRoute, current bool) (map[string]any, error) {
	if len(routes) < 2 {
		return nil, fmt.Errorf("Xray balancer requires at least two routes")
	}
	if group.ID == nil || *group.ID <= 0 {
		return nil, fmt.Errorf("missing composite host ID")
	}
	if err := validateCompositeRoutingDialect(template, current); err != nil {
		return nil, err
	}
	monitor, err := group.EffectiveMonitoring(len(routes))
	if err != nil {
		return nil, err
	}
	tag := fmt.Sprintf("rb-%d", *group.ID)
	prefix := tag + "-m-"
	balancer := map[string]any{
		"tag":      tag,
		"selector": []string{prefix},
		"strategy": map[string]any{"type": group.Strategy},
	}
	outbounds := make([]any, len(routes))
	var firstTag, fallbackTag string
	for i, route := range routes {
		if len(route.outbound) == 0 {
			return nil, fmt.Errorf("missing Xray outbound for route %d", i+1)
		}
		// Xray sorts selected tags lexically. Keep member order across 9 -> 10.
		memberTag := fmt.Sprintf("%s%06d", prefix, i+1)
		outbound := maps.Clone(route.outbound)
		outbound["tag"] = memberTag
		outbounds[i] = outbound
		if i == 0 {
			firstTag = memberTag
		}
		if fallbackTag == "" && group.FallbackHostID != nil && route.hostID == *group.FallbackHostID {
			fallbackTag = memberTag
		}
	}
	if err := mergeCompositeRouting(template, tag, prefix); err != nil {
		return nil, err
	}
	if *monitor.Enabled {
		// A filtered fallback host or no preference uses the first eligible route.
		balancer["fallbackTag"] = cmp.Or(fallbackTag, firstTag)
		interval := fmt.Sprintf("%ds", *monitor.IntervalSeconds)
		if group.Strategy == compositehost.StrategyLeastLoad {
			template["burstObservatory"] = map[string]any{
				"subjectSelector": []string{prefix},
				"pingConfig": map[string]any{
					"destination": monitor.URL,
					"interval":    interval,
					"sampling":    *monitor.Sampling,
					"timeout":     fmt.Sprintf("%ds", *monitor.TimeoutSeconds),
				},
			}
		} else {
			template["observatory"] = map[string]any{
				"subjectSelector":   []string{prefix},
				"probeURL":          monitor.URL,
				"probeInterval":     interval,
				"enableConcurrency": true,
			}
		}
	}
	template["remarks"] = group.Name
	template["outbounds"] = append(outbounds, jsonvalue.ListAny(template["outbounds"])...)
	routing := mapValue(template["routing"])
	routing["balancers"] = append(jsonvalue.ListAny(routing["balancers"]), balancer)
	return template, nil
}

// Preserve the template's exceptions in their original order. Only references
// to the ordinary generated proxy can be redirected to the new balancer.
func mergeCompositeRouting(template map[string]any, tag, prefix string) error {
	if template == nil {
		return fmt.Errorf("Xray template must be an object")
	}
	for _, key := range []string{"observatory", "burstObservatory"} {
		if template[key] != nil {
			return fmt.Errorf("template already defines %s", key)
		}
	}
	routing, ok := template["routing"].(map[string]any)
	if template["routing"] != nil && !ok {
		return fmt.Errorf("template routing must be an object")
	}
	if routing == nil {
		routing = make(map[string]any)
		template["routing"] = routing
	}
	if jsonvalue.String(routing["script"]) != "" {
		return fmt.Errorf("routing.script cannot be combined with balancer rules")
	}
	outbounds, err := compositeObjects(template["outbounds"], "outbounds")
	if err != nil {
		return err
	}
	balancers, err := compositeObjects(routing["balancers"], "routing.balancers")
	if err != nil {
		return err
	}
	rules, err := compositeObjects(routing["rules"], "routing.rules")
	if err != nil {
		return err
	}
	reserved := func(name string) bool { return name == tag || strings.HasPrefix(name, prefix) }
	for _, outbound := range outbounds {
		name := jsonvalue.String(outbound["tag"])
		if name == "proxy" || reserved(name) {
			return fmt.Errorf("template outbound tag %q conflicts with the generated profile", name)
		}
		proxyTag := jsonvalue.String(mapValue(outbound["proxySettings"])["tag"])
		dialerTag := jsonvalue.String(mapValue(mapValue(outbound["streamSettings"])["sockopt"])["dialerProxy"])
		if proxyTag == "proxy" || dialerTag == "proxy" || reserved(proxyTag) || reserved(dialerTag) {
			return fmt.Errorf("template outbound %q requires a single proxy", name)
		}
	}
	for _, b := range balancers {
		name := jsonvalue.String(b["tag"])
		if reserved(name) || b["fallbackTag"] == "proxy" || reserved(jsonvalue.String(b["fallbackTag"])) {
			return fmt.Errorf("template balancer %q conflicts with the generated profile", name)
		}
		selectors := stringList(b["selector"])
		if len(selectors) == 0 || len(selectors) < len(jsonvalue.ListAny(b["selector"])) {
			return fmt.Errorf("template balancer %q has an empty selector", name)
		}
		for _, selector := range selectors {
			if strings.HasPrefix(prefix, selector) || strings.HasPrefix(selector, prefix) || strings.HasPrefix("proxy", selector) {
				return fmt.Errorf("template balancer %q selector %q overlaps the generated profile", name, selector)
			}
		}
	}

	tcp, udp := compositePorts{{1, 65535}}, compositePorts{{1, 65535}}
	hasIPRule, usesBalancer := false, false
	for i, rule := range rules {
		out, bal := jsonvalue.String(rule["outboundTag"]), jsonvalue.String(rule["balancerTag"])
		if out == "" && bal == "" {
			return fmt.Errorf("template routing.rules[%d] is missing a target", i)
		}
		if reserved(out) || reserved(bal) || (out != "" && bal != "") {
			return fmt.Errorf("template routing.rules[%d] has conflicting routing targets", i)
		}
		if len(stringList(rule["ip"])) > 0 {
			hasIPRule = true
		}
		networks, ports, err := compositeDefaultPorts(rule)
		if err != nil {
			return fmt.Errorf("template routing.rules[%d]: %w", i, err)
		}
		// Xray stops at the first match. A default for both networks may
		// apply to only one network or a subset of ports after earlier rules.
		matchedTCP := networks&compositeTCP != 0 && tcp.take(ports)
		matchedUDP := networks&compositeUDP != 0 && udp.take(ports)
		if out == "proxy" {
			usesBalancer = usesBalancer || matchedTCP || matchedUDP
			delete(rule, "outboundTag")
			rule["balancerTag"] = tag
		} else if !usesBalancer && len(tcp)+len(udp) == 0 {
			return fmt.Errorf("template routing.rules[%d] completes a catch-all that bypasses the balancer", i)
		}
	}
	if len(tcp)+len(udp) == 0 {
		return nil
	}
	// In IPIfNonMatch, DNS resolution and a second pass only happen if
	// nothing matched the first pass. A new default would suppress that pass.
	if hasIPRule && strings.EqualFold(jsonvalue.String(routing["domainStrategy"]), "IPIfNonMatch") {
		return fmt.Errorf("a default balancer rule would bypass IPIfNonMatch DNS resolution")
	}
	routing["rules"] = append(jsonvalue.ListAny(routing["rules"]), map[string]any{
		"network": "tcp,udp", "balancerTag": tag,
	})
	return nil
}

// Do not silently drop malformed template entries when appending new objects.
func compositeObjects(raw any, field string) ([]map[string]any, error) {
	if raw == nil {
		return nil, nil
	}
	items := jsonvalue.ListAny(raw)
	if items == nil {
		return nil, fmt.Errorf("template %s must be an array", field)
	}
	result := make([]map[string]any, len(items))
	for i, item := range items {
		obj, ok := item.(map[string]any)
		if !ok || len(obj) == 0 {
			return nil, fmt.Errorf("template %s[%d] must be a non-empty object", field, i)
		}
		result[i] = obj
	}
	return result, nil
}

type compositeNetworks uint8

const (
	compositeTCP compositeNetworks = 1 << iota
	compositeUDP
	compositeAllNetworks = compositeTCP | compositeUDP
)

// Only rules without other restrictions can cover a whole destination port.
// Xray ignores unknown fields, metadata like ruleTag and empty condition lists.
func compositeDefaultPorts(rule map[string]any) (compositeNetworks, compositePorts, error) {
	networks := compositeAllNetworks
	ports := compositePorts{{1, 65535}}
	hasCondition, restricted := false, false
	for key, value := range rule {
		field := strings.ToLower(key)
		switch field {
		case "network":
			// Xray splits scalar network lists without trimming whitespace.
			// Array entries are literal network names, including any commas.
			var names []string
			switch v := value.(type) {
			case string:
				names = strings.Split(v, ",")
			case []string:
				names = v
			case []any:
				names = make([]string, len(v))
				for i, name := range v {
					names[i], _ = name.(string)
				}
			}
			if len(names) == 0 {
				continue
			}
			networks = 0
			for _, network := range names {
				switch strings.ToLower(network) {
				case "tcp":
					networks |= compositeTCP
				case "udp":
					networks |= compositeUDP
				}
			}
			hasCondition = true
		case "port", "sourceport", "localport", "vlessroute":
			if value == nil {
				continue
			}
			ranges, err := parseCompositePorts(jsonvalue.String(value))
			if err != nil {
				return 0, nil, err
			}
			hasCondition = true
			if field == "port" {
				ports = ranges
				continue
			}
			all := compositePorts{{1, 65535}}
			if field == "vlessroute" {
				all[0].first = 0 // Ordinary client traffic has no VLESS route.
			}
			all.take(ranges)
			restricted = restricted || len(all) > 0
		case "attrs":
			restricted = restricted || len(mapValue(value)) > 0
		case "ip", "domain", "domains", "source", "sourceip", "user", "inboundtag",
			"protocol", "localip", "process", "localos":
			restricted = restricted || len(stringList(value)) > 0
		}
	}
	if restricted {
		return 0, nil, nil
	}
	if !hasCondition {
		return 0, nil, fmt.Errorf("rule has no effective conditions")
	}
	return networks, ports, nil
}

type compositePortRange struct{ first, last int }
type compositePorts []compositePortRange

func parseCompositePorts(text string) (compositePorts, error) {
	var ports compositePorts
	for part := range strings.SplitSeq(text, ",") {
		first, last, ranged := strings.Cut(strings.TrimSpace(part), "-")
		if !ranged {
			last = first
		}
		lo, errLo := strconv.ParseUint(first, 10, 16)
		hi, errHi := strconv.ParseUint(last, 10, 16)
		if errLo != nil || errHi != nil || lo > hi {
			return nil, fmt.Errorf("invalid port range %q", part)
		}
		ports = append(ports, compositePortRange{int(lo), int(hi)})
	}
	slices.SortFunc(ports, func(a, b compositePortRange) int { return a.first - b.first })
	return ports, nil
}

// take removes the rule's sorted ranges from the remaining ports, reporting
// whether the rule matched any port that an earlier rule did not already take.
func (remaining *compositePorts) take(ports compositePorts) bool {
	matched := false
	var rest compositePorts
	for _, gap := range *remaining {
		for len(ports) > 0 && ports[0].first <= gap.last {
			p := ports[0]
			if p.last >= gap.first {
				matched = true
				if p.first > gap.first {
					rest = append(rest, compositePortRange{gap.first, p.first - 1})
				}
				gap.first = p.last + 1
			}
			if p.last > gap.last {
				break // The same range can extend across multiple gaps.
			}
			ports = ports[1:]
		}
		if gap.first <= gap.last {
			rest = append(rest, gap)
		}
	}
	*remaining = rest
	return matched
}
