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

type compositeRouting struct {
	routing   map[string]any
	outbounds []map[string]any
	balancers []map[string]any
	rules     []map[string]any
}

func prepareCompositeRouting(template map[string]any, current bool) (*compositeRouting, error) {
	if template == nil {
		return nil, fmt.Errorf("Xray template must be an object")
	}
	if err := compositeTemplateFields(template); err != nil {
		return nil, err
	}
	routing, ok := template["routing"].(map[string]any)
	if template["routing"] != nil && !ok {
		return nil, fmt.Errorf("template routing must be an object")
	}
	outbounds, err := compositeObjects(template["outbounds"], "outbounds")
	if err != nil {
		return nil, err
	}
	balancers, err := compositeObjects(routing["balancers"], "routing.balancers")
	if err != nil {
		return nil, err
	}
	rules, err := compositeObjects(routing["rules"], "routing.rules")
	if err != nil {
		return nil, err
	}
	for _, outbound := range outbounds {
		if err := compositeFields(outbound, "tag", "proxySettings.tag", "streamSettings.sockopt.dialerProxy"); err != nil {
			return nil, err
		}
		if name := jsonvalue.String(outbound["tag"]); name == "proxy" {
			return nil, fmt.Errorf("template outbound tag %q conflicts with the generated profile", name)
		}
	}
	for _, b := range balancers {
		if err := compositeFields(b, "tag", "selector", "fallbackTag"); err != nil {
			return nil, err
		}
	}
	for i, rule := range rules {
		if err := compositeFields(rule, "outboundTag", "balancerTag", "network", "port", "sourcePort", "localPort",
			"vlessRoute", "attrs", "ip", "domain", "domains", "source", "sourceIP", "user", "inboundTag",
			"protocol", "localIP", "process", "localOS"); err != nil {
			return nil, fmt.Errorf("template routing.rules[%d]: %w", i, err)
		}
		// Stable Xray ignores localOS. That could turn an OS-specific
		// exception into an unconditional bypass.
		if !current && len(stringList(rule["localOS"])) > 0 {
			return nil, fmt.Errorf("template routing.rules[%d].localOS requires xray-json with Xray 26.9.8 or newer", i)
		}
	}
	return &compositeRouting{routing: routing, outbounds: outbounds, balancers: balancers, rules: rules}, nil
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
	config, err := prepareCompositeRouting(template, current)
	if err != nil {
		return err
	}
	for _, key := range []string{"observatory", "burstObservatory"} {
		if template[key] != nil {
			return fmt.Errorf("template already defines %s", key)
		}
	}
	routing := config.routing
	if routing == nil {
		routing = make(map[string]any)
		template["routing"] = routing
	}
	if jsonvalue.String(routing["script"]) != "" {
		return fmt.Errorf("routing.script cannot be combined with balancer rules")
	}
	reserved := func(name string) bool { return name == tag || strings.HasPrefix(name, prefix) }
	for _, outbound := range config.outbounds {
		name := jsonvalue.String(outbound["tag"])
		if reserved(name) {
			return fmt.Errorf("template outbound tag %q conflicts with the generated profile", name)
		}
		proxyTag := jsonvalue.String(mapValue(outbound["proxySettings"])["tag"])
		dialerTag := jsonvalue.String(mapValue(mapValue(outbound["streamSettings"])["sockopt"])["dialerProxy"])
		if proxyTag == "proxy" || dialerTag == "proxy" || reserved(proxyTag) || reserved(dialerTag) {
			return fmt.Errorf("template outbound %q requires a single proxy", name)
		}
	}
	for _, b := range config.balancers {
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

	covered, err := config.checkRules(current, func(out, bal string) bool { return out == "proxy" })
	if err != nil {
		return err
	}
	hasIPRule := false
	for i, rule := range config.rules {
		out := jsonvalue.String(rule["outboundTag"])
		if reserved(out) || reserved(jsonvalue.String(rule["balancerTag"])) {
			return fmt.Errorf("template routing.rules[%d] has conflicting routing targets", i)
		}
		if len(stringList(rule["ip"])) > 0 {
			hasIPRule = true
		}
		if out == "proxy" {
			delete(rule, "outboundTag")
			rule["balancerTag"] = tag
		}
	}
	if covered {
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

// A single surviving route keeps the ordinary proxy tag. Existing template
// chains and balancers can still use it, and no new default rule is needed.
func validateSingleCompositeRouting(template map[string]any, current bool) error {
	config, err := prepareCompositeRouting(template, current)
	if err != nil {
		return err
	}
	chains := make(map[string][]string)
	for _, out := range config.outbounds {
		name := jsonvalue.String(out["tag"])
		via := jsonvalue.FirstNonEmpty(
			mapValue(out["proxySettings"])["tag"],
			mapValue(mapValue(out["streamSettings"])["sockopt"])["dialerProxy"],
		)
		if name != "" && via != "" {
			chains[via] = append(chains[via], name)
		}
	}
	proxies := map[string]bool{"proxy": true}
	for queue := []string{"proxy"}; len(queue) > 0; queue = queue[1:] {
		for _, name := range chains[queue[0]] {
			if !proxies[name] {
				proxies[name] = true
				queue = append(queue, name)
			}
		}
	}
	balancers := make(map[string]bool)
	for _, b := range config.balancers {
		name := jsonvalue.String(b["tag"])
		if name == "" {
			continue
		}
		balancers[name] = proxies[jsonvalue.String(b["fallbackTag"])]
		for _, prefix := range compositeStringList(b["selector"]) {
			for tag := range proxies {
				if strings.HasPrefix(tag, prefix) {
					balancers[name] = true
					break
				}
			}
		}
	}
	_, err = config.checkRules(current, func(out, bal string) bool { return proxies[out] || balancers[bal] })
	return err
}

// checkRules reports whether the template already covers both networks and
// rejects a catch-all that makes the generated proxy completely unreachable.
func (c *compositeRouting) checkRules(current bool, targetsProxy func(out, bal string) bool) (bool, error) {
	tcp, udp := compositePorts{{1, 65535}}, compositePorts{{1, 65535}}
	var exceptions compositeExceptions
	usesProxy := false
	for i, rule := range c.rules {
		out, bal := jsonvalue.String(rule["outboundTag"]), jsonvalue.String(rule["balancerTag"])
		if out == "" && bal == "" {
			return false, fmt.Errorf("template routing.rules[%d] is missing a target", i)
		}
		if out != "" && bal != "" {
			return false, fmt.Errorf("template routing.rules[%d] has conflicting routing targets", i)
		}
		match, err := parseCompositeRule(rule, current)
		if err != nil {
			return false, fmt.Errorf("template routing.rules[%d]: %w", i, err)
		}
		// Only unconditional rules consume whole destination ports. A
		// conditional proxy may still be reachable before a direct default.
		switch {
		case len(match.conditions) == 0 && len(match.domains) == 0 && len(match.inboundTags) == 0:
			if match.take(&tcp, &udp) && targetsProxy(out, bal) {
				usesProxy = true
			}
		case !usesProxy && targetsProxy(out, bal):
			usesProxy = exceptions.reachable(match, tcp, udp)
		case !usesProxy:
			exceptions.add(&match)
		}
		if !usesProxy && len(tcp)+len(udp) == 0 {
			return false, fmt.Errorf("template routing.rules[%d] completes a catch-all that bypasses the generated proxy", i)
		}
	}
	return len(tcp)+len(udp) == 0, nil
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
	networks    compositeNetworks
	ports       compositePorts
	domains     map[string]struct{}
	inboundTags map[string]struct{}
	conditions  map[string]any
}

func (r compositeRule) take(tcp, udp *compositePorts) bool {
	matchedTCP := r.networks&compositeTCP != 0 && tcp.take(r.ports)
	matchedUDP := r.networks&compositeUDP != 0 && udp.take(r.ports)
	return matchedTCP || matchedUDP
}

// Index literal selectors once instead of comparing every pair of domain
// lists. Regex and geodata selectors are compared by exact spelling only.
type compositeExceptions struct {
	general  []*compositeRule
	byDomain map[string][]*compositeRule
}

func (e *compositeExceptions) add(rule *compositeRule) {
	if len(rule.domains) == 0 {
		e.general = append(e.general, rule)
		return
	}
	if e.byDomain == nil {
		e.byDomain = make(map[string][]*compositeRule)
	}
	for domain := range rule.domains {
		e.byDomain[domain] = append(e.byDomain[domain], rule)
	}
}

// An earlier rule wins for the ports where all its conditions also apply
// to this rule. take replaces the slices, leaving the caller's gaps intact.
func (r compositeRule) remaining(tcp, udp compositePorts, earlier []*compositeRule, inbound string) (compositePorts, compositePorts) {
prior:
	for _, rule := range earlier {
		if len(rule.inboundTags) > 0 {
			if _, ok := rule.inboundTags[inbound]; !ok || len(r.inboundTags) == 0 {
				continue
			}
		}
		for key, value := range rule.conditions {
			if !reflect.DeepEqual(r.conditions[key], value) {
				continue prior
			}
		}
		rule.take(&tcp, &udp)
		if len(tcp)+len(udp) == 0 {
			break
		}
	}
	return tcp, udp
}

func (e *compositeExceptions) reachable(r compositeRule, tcp, udp compositePorts) bool {
	if len(r.inboundTags) == 0 {
		return e.reachableInbound(r, tcp, udp, "")
	}
	// Each tag is an alternative. Earlier rules can cover different tags,
	// but their domain and port restrictions only apply to matching tags.
	for inbound := range r.inboundTags {
		if e.reachableInbound(r, tcp, udp, inbound) {
			return true
		}
	}
	return false
}

func (e *compositeExceptions) reachableInbound(r compositeRule, tcp, udp compositePorts, inbound string) bool {
	tcp, udp = r.remaining(tcp, udp, e.general, inbound)
	if len(tcp)+len(udp) == 0 {
		return false
	}
	if len(r.domains) == 0 {
		return r.take(&tcp, &udp)
	}
	// A domain list is an OR. Each alternative must be shadowed independently
	// before we can conclude that none of the proxy's traffic can reach it.
	for domain := range r.domains {
		t, u := r.remaining(tcp, udp, e.byDomain[domain], inbound)
		if r.take(&t, &u) {
			return true
		}
	}
	return false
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
	var inboundTags map[string]struct{}
	// Stable Xray combines domain and domains. Current Xray uses domains
	// instead of domain whenever the former is present.
	domains := make(map[string]struct{})
	for _, name := range compositeStringList(rule["domains"]) {
		domains[name] = struct{}{}
	}
	if !current || rule["domains"] == nil {
		for _, name := range compositeStringList(rule["domain"]) {
			domains[name] = struct{}{}
		}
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
		case "inboundTag":
			tags := compositeStringList(value)
			inboundTags = make(map[string]struct{}, len(tags))
			for _, tag := range tags {
				inboundTags[tag] = struct{}{}
			}
		case "source":
			if rule["sourceIP"] != nil {
				continue
			}
			field = "sourceIP"
			fallthrough
		case "ip", "sourceIP", "user", "protocol", "localIP", "process", "localOS":
			if len(stringList(value)) > 0 {
				conditions[field] = value
			}
		}
	}
	if !hasCondition && len(conditions) == 0 && len(domains) == 0 && len(inboundTags) == 0 {
		return compositeRule{}, fmt.Errorf("rule has no effective conditions")
	}
	return compositeRule{networks: networks, ports: ports, domains: domains, inboundTags: inboundTags, conditions: conditions}, nil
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
