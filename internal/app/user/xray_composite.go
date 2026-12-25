package user

import (
	"cmp"
	"fmt"
	"maps"
	"strings"

	"github.com/rebeccapanel/rebecca/internal/app/compositehost"
	"github.com/rebeccapanel/rebecca/internal/app/jsonvalue"
)

// Each route is one usable outbound. Multiple routes can belong to the same host.
type xrayCompositeRoute struct {
	hostID   int64
	outbound map[string]any
}

// The caller supplies a private template copy and routes in member order.
// Keep member outbounds first, so even Xray's default route remains a proxy.
func buildXrayCompositeProfile(template map[string]any, group compositehost.Group, routes []xrayCompositeRoute) (map[string]any, error) {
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

	var covered, bypassed compositeNetworks
	hasIPRule := false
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
		networks, err := compositeDefaultNetworks(rule)
		if err != nil {
			return fmt.Errorf("template routing.rules[%d]: %w", i, err)
		}
		// Xray stops at the first match. A blanket rule for each network
		// can bypass the balancer just as a single tcp,udp rule can.
		if out != "proxy" {
			bypassed |= networks &^ covered
			if networks == compositeAllNetworks || bypassed == compositeAllNetworks {
				return fmt.Errorf("template routing.rules[%d] completes a catch-all that bypasses the balancer", i)
			}
		} else {
			delete(rule, "outboundTag")
			rule["balancerTag"] = tag
		}
		covered |= networks
	}
	if covered == compositeAllNetworks {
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

// Return the networks matched without further restrictions. Xray ignores
// unknown fields, metadata such as ruleTag, and empty condition lists.
func compositeDefaultNetworks(rule map[string]any) (compositeNetworks, error) {
	var networks compositeNetworks
	fullPortRange := false
	for key, value := range rule {
		switch strings.ToLower(key) {
		case "network":
			for _, network := range stringList(value) {
				switch strings.ToLower(network) {
				case "tcp":
					networks |= compositeTCP
				case "udp":
					networks |= compositeUDP
				}
			}
		case "port", "sourceport", "localport", "vlessroute":
			switch jsonvalue.String(value) {
			case "1-65535", "0-65535":
				fullPortRange = true
			case "":
				continue
			default:
				return 0, nil
			}
		case "attrs":
			if len(mapValue(value)) > 0 {
				return 0, nil
			}
		case "ip", "domain", "domains", "source", "sourceip", "user", "inboundtag",
			"protocol", "localip", "process", "localos":
			if len(stringList(value)) > 0 {
				return 0, nil
			}
		}
	}
	if networks != 0 {
		return networks, nil
	}
	if fullPortRange {
		return compositeAllNetworks, nil
	}
	return 0, fmt.Errorf("rule has no effective conditions")
}
