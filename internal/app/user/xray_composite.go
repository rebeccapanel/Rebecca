package user

import (
	"cmp"
	"fmt"
	"maps"
	"reflect"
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

// Xray decodes JSON into Go structs, matching names case-insensitively. Only
// normalize fields we inspect or write. Header names, attrs and other keys
// controlled by the template must keep their original spelling.
func compositeFields(obj map[string]any, paths ...string) error {
	for _, path := range paths {
		fields := obj
		for name := range strings.SplitSeq(path, ".") {
			for key, value := range fields {
				if key == name || !strings.EqualFold(key, name) {
					continue
				}
				if _, exists := fields[name]; exists {
					return fmt.Errorf("conflicting spellings for template field %q", path)
				}
				fields[name] = value
				delete(fields, key)
			}
			fields, _ = fields[name].(map[string]any)
		}
	}
	return nil
}

func compositeTemplateFields(template map[string]any) error {
	return compositeFields(template, "remarks", "outbounds", "observatory", "burstObservatory",
		"routing.rules", "routing.balancers", "routing.domainStrategy", "routing.script")
}

func prepareCompositeRouting(template map[string]any, current bool) error {
	if err := compositeTemplateFields(template); err != nil {
		return err
	}
	for i, rule := range listOfMaps(mapValue(template["routing"])["rules"]) {
		if err := compositeFields(rule, "outboundTag", "balancerTag", "network", "port", "sourcePort", "localPort",
			"vlessRoute", "attrs", "ip", "domain", "domains", "source", "sourceIP", "user", "inboundTag",
			"protocol", "localIP", "process", "localOS"); err != nil {
			return fmt.Errorf("template routing.rules[%d]: %w", i, err)
		}
		// Stable Xray ignores localOS. That could turn an OS-specific
		// exception into an unconditional bypass.
		if !current && len(stringList(rule["localOS"])) > 0 {
			return fmt.Errorf("template routing.rules[%d].localOS requires xray-json with Xray 26.9.8 or newer", i)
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
	if err := mergeCompositeRouting(template, tag, prefix, current); err != nil {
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
func mergeCompositeRouting(template map[string]any, tag, prefix string, current bool) error {
	if template == nil {
		return fmt.Errorf("Xray template must be an object")
	}
	if err := prepareCompositeRouting(template, current); err != nil {
		return err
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
		if err := compositeFields(outbound, "tag", "proxySettings.tag", "streamSettings.sockopt.dialerProxy"); err != nil {
			return err
		}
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
		if err := compositeFields(b, "tag", "selector", "fallbackTag"); err != nil {
			return err
		}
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
	var exceptions []compositeRule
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
		match, err := parseCompositeRule(rule, current)
		if err != nil {
			return fmt.Errorf("template routing.rules[%d]: %w", i, err)
		}
		// Only unconditional rules consume whole destination ports. A
		// conditional proxy may still be reachable before a direct default.
		switch {
		case len(match.conditions) == 0:
			if match.take(&tcp, &udp) && out == "proxy" {
				usesBalancer = true
			}
		case !usesBalancer && out == "proxy":
			usesBalancer = match.reachable(tcp, udp, exceptions)
		case !usesBalancer:
			exceptions = append(exceptions, match)
		}
		if out == "proxy" {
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

type compositeRule struct {
	networks   compositeNetworks
	ports      compositePorts
	conditions map[string]any
}

func (r compositeRule) take(tcp, udp *compositePorts) bool {
	matchedTCP := r.networks&compositeTCP != 0 && tcp.take(r.ports)
	matchedUDP := r.networks&compositeUDP != 0 && udp.take(r.ports)
	return matchedTCP || matchedUDP
}

// Check the remaining ports on a private copy. An earlier exception with
// the same conditions (or a subset) wins on the networks and ports it covers.
func (r compositeRule) reachable(tcp, udp compositePorts, exceptions []compositeRule) bool {
prior:
	for _, earlier := range exceptions {
		for key, value := range earlier.conditions {
			// A list of domains is an OR. Matching a subset of a previous
			// list cannot reach a new target on the same ports.
			if key == "domain" && r.conditions[key] != nil {
				for _, domain := range r.conditions[key].([]string) {
					if !slices.Contains(value.([]string), domain) {
						continue prior
					}
				}
				continue
			}
			if !reflect.DeepEqual(r.conditions[key], value) {
				continue prior
			}
		}
		earlier.take(&tcp, &udp)
	}
	return r.take(&tcp, &udp)
}

// Xray splits scalar lists without trimming whitespace. Array entries are
// literal values, including any commas.
func compositeStringList(value any) []string {
	switch v := value.(type) {
	case string:
		return strings.Split(v, ",")
	case []string:
		return v
	case []any:
		names := make([]string, len(v))
		for i, name := range v {
			names[i], _ = name.(string)
		}
		return names
	}
	return nil
}

// Xray ignores unknown fields, metadata like ruleTag and empty condition lists.
func parseCompositeRule(rule map[string]any, current bool) (compositeRule, error) {
	networks := compositeAllNetworks
	ports := compositePorts{{1, 65535}}
	hasCondition := false
	conditions := make(map[string]any)
	// Stable Xray combines domain and domains. Current Xray uses domains
	// instead of domain whenever the former is present.
	domains := compositeStringList(rule["domains"])
	if !current || rule["domains"] == nil {
		domains = slices.Concat(compositeStringList(rule["domain"]), domains)
	}
	if len(domains) > 0 {
		conditions["domain"] = domains
	}
	for field, value := range rule {
		switch field {
		case "network":
			names := compositeStringList(value)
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
		case "port", "sourcePort", "localPort", "vlessRoute":
			if value == nil {
				continue
			}
			ranges, err := parseCompositePorts(jsonvalue.String(value))
			if err != nil {
				return compositeRule{}, err
			}
			hasCondition = true
			if field == "port" {
				ports = ranges
				continue
			}
			all := compositePorts{{1, 65535}}
			if field == "vlessRoute" {
				all[0].first = 0 // Ordinary client traffic has no VLESS route.
			}
			all.take(ranges)
			if len(all) > 0 {
				conditions[field] = ranges
			}
		case "attrs":
			if len(mapValue(value)) > 0 {
				conditions[field] = value
			}
		case "source":
			if rule["sourceIP"] != nil {
				continue
			}
			field = "sourceIP"
			fallthrough
		case "ip", "sourceIP", "user", "inboundTag", "protocol", "localIP", "process", "localOS":
			if len(stringList(value)) > 0 {
				conditions[field] = value
			}
		}
	}
	if !hasCondition && len(conditions) == 0 {
		return compositeRule{}, fmt.Errorf("rule has no effective conditions")
	}
	return compositeRule{networks: networks, ports: ports, conditions: conditions}, nil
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
