package xrayconfig

import (
	"encoding/json"
	"fmt"
	"math"
	"net/netip"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

// ParseHostXrayJSONTemplate validates a client template before the generated
// proxy exists. Server config parsing would normalize or inject panel settings.
func ParseHostXrayJSONTemplate(raw []byte) (map[string]any, error) {
	const root = "xray_json_template"
	var config map[string]any
	if err := json.Unmarshal(raw, &config); err != nil || len(config) == 0 {
		return nil, fmt.Errorf("%s must be a non-empty JSON object", root)
	}
	if err := clientTemplate(root, config); err != nil {
		return nil, err
	}
	if err := checkTemplateTags(config); err != nil {
		return nil, fmt.Errorf("%s.%w", root, err)
	}
	return config, nil
}

type templateCheck func(string, any) error
type templateFields map[string]templateCheck

func templateObject(fields templateFields, required ...string) templateCheck {
	return func(path string, v any) error {
		obj, ok := v.(map[string]any)
		if !ok {
			return fmt.Errorf("%s must be an object", path)
		}
		for _, key := range required {
			if _, ok := obj[key]; !ok {
				return fmt.Errorf("%s.%s is required", path, key)
			}
		}
		for key, value := range obj {
			check, ok := fields[key]
			if !ok {
				return fmt.Errorf("%s.%s is unsupported", path, key)
			}
			if err := check(path+"."+key, value); err != nil {
				return err
			}
		}
		return nil
	}
}

func templateList(check templateCheck) templateCheck {
	return func(path string, v any) error {
		items, ok := v.([]any)
		if !ok {
			return fmt.Errorf("%s must be an array", path)
		}
		for i, item := range items {
			if err := check(fmt.Sprintf("%s[%d]", path, i), item); err != nil {
				return err
			}
		}
		return nil
	}
}

func templateValue(kind string, valid func(any) bool) templateCheck {
	return func(path string, v any) error {
		if !valid(v) {
			return fmt.Errorf("%s must be %s", path, kind)
		}
		return nil
	}
}

func templateEnum(values ...string) templateCheck {
	return templateValue("one of "+strings.Join(values, ", "), func(v any) bool {
		s, ok := v.(string)
		return ok && slices.Contains(values, s)
	})
}

func templateString(kind string, valid func(string) bool) templateCheck {
	return templateValue(kind, func(v any) bool { s, ok := v.(string); return ok && valid(s) })
}

var (
	textField  = templateValue("a string", func(v any) bool { _, ok := v.(string); return ok })
	nameField  = templateString("a non-empty string", func(s string) bool { return strings.TrimSpace(s) != "" })
	namesField = templateList(nameField)
	boolField  = templateValue("a boolean", func(v any) bool { _, ok := v.(bool); return ok })
	uintField  = templateValue("an unsigned integer", func(v any) bool {
		n, ok := v.(float64)
		return ok && n >= 0 && n <= math.MaxUint32 && math.Trunc(n) == n
	})
	portField      = templateValue("a port between 1 and 65535", func(v any) bool { n, ok := v.(float64); return ok && n >= 1 && n <= 65535 && math.Trunc(n) == n })
	ipField        = templateString("an IP address", func(s string) bool { _, err := netip.ParseAddr(s); return err == nil })
	durationField  = templateString("a duration", func(s string) bool { d, err := time.ParseDuration(s); return err == nil && d > 0 })
	queryStrategy  = templateEnum("UseIP", "UseIPv4", "UseIPv6", "UseSystem")
	targetStrategy = templateEnum("AsIs", "UseIP", "UseIPv4", "UseIPv6", "UseIPv4v6", "UseIPv6v4", "ForceIP", "ForceIPv4", "ForceIPv6", "ForceIPv4v6", "ForceIPv6v4")
	networkField   = templateEnum("tcp", "udp", "tcp,udp", "udp,tcp")
)

var clientTemplate = templateObject(templateFields{
	"remarks":   textField,
	"dns":       templateDNS,
	"routing":   templateRouting,
	"inbounds":  templateList(templateInbound),
	"outbounds": templateList(templateOutbound),
	"log": templateObject(templateFields{
		"access":      textField,
		"error":       textField,
		"loglevel":    templateEnum("debug", "info", "warning", "error", "none"),
		"dnsLog":      boolField,
		"maskAddress": templateEnum("", "quarter", "half", "full"),
	}),
	"stats": templateObject(templateFields{}),
	"policy": templateObject(templateFields{
		"levels": templateLevels,
		"system": templateObject(templateFields{
			"statsInboundUplink":    boolField,
			"statsInboundDownlink":  boolField,
			"statsOutboundUplink":   boolField,
			"statsOutboundDownlink": boolField,
		}),
	}),
	"fakedns": templateFakeDNS,
	"observatory": templateObject(templateFields{
		"subjectSelector":   namesField,
		"probeURL":          nameField,
		"probeInterval":     durationField,
		"enableConcurrency": boolField,
	}),
	"burstObservatory": templateObject(templateFields{"subjectSelector": namesField, "pingConfig": templateObject(templateFields{
		"destination":  nameField,
		"connectivity": nameField,
		"interval":     durationField,
		"sampling":     uintField,
		"timeout":      durationField,
		"httpMethod":   nameField,
	})}, "pingConfig"),
	"api":     templateObject(templateFields{"tag": nameField, "listen": nameField, "services": namesField}),
	"metrics": templateObject(templateFields{"tag": nameField, "listen": nameField}),
})

func templateLevels(path string, v any) error {
	levels, ok := v.(map[string]any)
	if !ok {
		return fmt.Errorf("%s must be an object", path)
	}
	check := templateObject(templateFields{
		"handshake":         uintField,
		"connIdle":          uintField,
		"uplinkOnly":        uintField,
		"downlinkOnly":      uintField,
		"statsUserUplink":   boolField,
		"statsUserDownlink": boolField,
		"statsUserOnline":   boolField,
		"bufferSize":        templateValue("an integer >= -1", func(v any) bool { return v == float64(-1) || uintField("", v) == nil }),
	})
	for k, level := range levels {
		if _, err := strconv.ParseUint(k, 10, 32); err != nil {
			return fmt.Errorf("%s.%s must be a numeric level", path, k)
		}
		if err := check(path+"."+k, level); err != nil {
			return err
		}
	}
	return nil
}

func templateFakeDNS(path string, v any) error {
	check := templateObject(templateFields{"ipPool": templateString("an IP prefix", func(s string) bool { _, err := netip.ParsePrefix(s); return err == nil }), "poolSize": uintField}, "ipPool", "poolSize")
	if _, ok := v.([]any); ok {
		return templateList(check)(path, v)
	}
	return check(path, v)
}

var templateDNS = templateObject(templateFields{
	"hosts":                  templateHosts,
	"servers":                templateList(templateDNSServer),
	"clientIp":               ipField,
	"clientIP":               ipField,
	"queryStrategy":          queryStrategy,
	"tag":                    nameField,
	"disableCache":           boolField,
	"disableFallback":        boolField,
	"disableFallbackIfMatch": boolField,
	"serveStale":             boolField,
	"serveExpiredTTL":        uintField,
	"enableParallelQuery":    boolField,
})

func templateHosts(path string, v any) error {
	hosts, ok := v.(map[string]any)
	if !ok {
		return fmt.Errorf("%s must be an object", path)
	}
	for k, value := range hosts {
		if err := templateDomain(path+"."+k, k); err != nil {
			return err
		}
		if _, ok := value.(string); ok {
			value = []any{value}
		}
		if err := templateList(hostAddress)(path+"."+k, value); err != nil {
			return err
		}
	}
	return nil
}

var domainLabel = regexp.MustCompile(`^[a-zA-Z0-9_](?:[a-zA-Z0-9_-]{0,61}[a-zA-Z0-9_])?$`)
var hostAddress = templateString("an IP address or hostname", func(s string) bool {
	if _, err := netip.ParseAddr(s); err == nil {
		return true
	}
	if len(s) > 253 || strings.Trim(s, "0123456789.") == "" {
		return false
	}
	for _, label := range strings.Split(strings.TrimSuffix(s, "."), ".") {
		if !domainLabel.MatchString(label) {
			return false
		}
	}
	return true
})

var dnsAddress = templateString("a DNS server address", func(s string) bool {
	if hostAddress("", s) == nil {
		return true
	}
	u, err := url.Parse(s)
	if err != nil || hostAddress("", u.Hostname()) != nil {
		return false
	}
	if p := u.Port(); p != "" {
		n, err := strconv.ParseUint(p, 10, 16)
		if err != nil || n == 0 {
			return false
		}
	}
	switch u.Scheme {
	case "udp", "udp+local", "quic", "tcp", "tcp+local", "https", "https+local", "quic+local", "tls", "tls+local", "h3", "h3+local":
		return true
	}
	return false
})

func templateDNSServer(path string, v any) error {
	if _, ok := v.(string); ok {
		return dnsAddress(path, v)
	}
	return templateObject(templateFields{
		"address":       dnsAddress,
		"port":          portField,
		"domains":       templateDomains,
		"expectedIPs":   templateIPs,
		"expectIPs":     templateIPs,
		"unexpectedIPs": templateIPs,
		"skipFallback":  boolField,
		"finalQuery":    boolField,
		"tag":           nameField,
		"clientIP":      ipField,
		"clientIp":      ipField,
		"queryStrategy": queryStrategy,
		"disableCache":  boolField,
	}, "address")(path, v)
}

func templatePorts(path string, v any) error {
	s, ok := v.(string)
	if !ok {
		return portField(path, v)
	}
	for _, part := range strings.Split(s, ",") {
		var last uint64
		bounds := strings.Split(strings.TrimSpace(part), "-")
		if len(bounds) > 2 {
			return fmt.Errorf("%s has an invalid port range", path)
		}
		for _, b := range bounds {
			n, err := strconv.ParseUint(b, 10, 16)
			if err != nil || n == 0 || n < last {
				return fmt.Errorf("%s has an invalid port or range", path)
			}
			last = n
		}
	}
	return nil
}

var templateRouting = templateObject(templateFields{
	"domainStrategy": templateEnum("AsIs", "IPIfNonMatch", "IPOnDemand"),
	"domainMatcher":  templateEnum("hybrid", "linear"),
	"rules":          templateList(templateRule),
	"balancers": templateList(templateObject(templateFields{
		"tag": nameField, "selector": namesField, "fallbackTag": nameField,
		"strategy": templateObject(templateFields{
			"type":     templateEnum("random", "roundRobin", "leastPing", "leastLoad"),
			"settings": templateObject(templateFields{"expected": uintField, "maxRTT": durationField, "baselines": templateList(durationField)}),
		}, "type"),
	}, "tag", "selector")),
})

var templateIPs = templateList(templateString("an IP address, CIDR or GeoIP reference", func(s string) bool {
	if _, err := netip.ParseAddr(s); err == nil {
		return true
	}
	if _, err := netip.ParsePrefix(s); err == nil {
		return true
	}
	switch prefix, rest, _ := strings.Cut(s, ":"); strings.ToLower(prefix) {
	case "geoip":
		return strings.TrimSpace(strings.TrimPrefix(rest, "!")) != ""
	case "ext", "ext-ip":
		file, code, _ := strings.Cut(rest, ":")
		return file != "" && code != ""
	}
	return false
}))

var templateDomains = templateList(templateDomain)

var templateDomain = templateString("a valid domain matcher", func(s string) bool {
	if strings.TrimSpace(s) == "" {
		return false
	}
	prefix, value, hasPrefix := strings.Cut(s, ":")
	if !hasPrefix {
		return true
	}
	if value == "" {
		return false
	}
	if prefix == "regexp" {
		_, err := regexp.Compile(value)
		return err == nil
	}
	return true
})

var ruleFields = templateFields{
	"type": templateEnum("field"), "ruleTag": nameField, "outboundTag": nameField, "balancerTag": nameField,
	"domain":     templateDomains,
	"ip":         templateIPs,
	"port":       templatePorts,
	"sourcePort": templatePorts,
	"network":    networkField,
	"source":     templateIPs,
	"sourceIP":   templateIPs,
	"user":       namesField,
	"inboundTag": namesField,
	"protocol":   namesField,
	"localIP":    templateIPs,
	"localPort":  templatePorts,
	"attrs": templateValue("a map of regular expressions", func(v any) bool {
		attrs, ok := v.(map[string]any)
		if !ok {
			return false
		}
		for _, value := range attrs {
			s, ok := value.(string)
			if !ok {
				return false
			}
			if _, err := regexp.Compile(s); err != nil {
				return false
			}
		}
		return true
	}),
}

func templateRule(path string, v any) error {
	if err := templateObject(ruleFields)(path, v); err != nil {
		return err
	}
	rule := mapValue(v)
	if (rule["outboundTag"] == nil) == (rule["balancerTag"] == nil) {
		return fmt.Errorf("%s needs exactly one outboundTag or balancerTag", path)
	}
	for k, value := range rule {
		switch k {
		case "type", "ruleTag", "outboundTag", "balancerTag":
			continue
		}
		switch val := value.(type) {
		case []any:
			if len(val) == 0 {
				continue
			}
		case map[string]any:
			if len(val) == 0 {
				continue
			}
		}
		return nil
	}
	return fmt.Errorf("%s requires a routing condition", path)
}

func checkTemplateTags(config map[string]any) error {
	out := map[string]bool{"proxy": true}
	in := map[string]bool{}
	balancers := map[string]bool{}
	routing := mapValue(config["routing"])
	for _, group := range []struct {
		path  string
		items any
		tags  map[string]bool
	}{
		{"inbounds", config["inbounds"], in}, {"outbounds", config["outbounds"], out}, {"routing.balancers", routing["balancers"], balancers},
	} {
		for i, item := range listOfMaps(group.items) {
			tag, _ := item["tag"].(string)
			if tag == "" {
				continue
			}
			if in[tag] || out[tag] || balancers[tag] {
				return fmt.Errorf("%s[%d].tag is duplicate or reserved: %s", group.path, i, tag)
			}
			group.tags[tag] = true
		}
	}
	for _, key := range []string{"api", "metrics"} {
		if tag, ok := mapValue(config[key])["tag"].(string); ok {
			if in[tag] || out[tag] || balancers[tag] {
				return fmt.Errorf("%s.tag is duplicate or reserved", key)
			}
			out[tag] = true
		}
	}
	dns := mapValue(config["dns"])
	for _, server := range append(listOfMaps(dns["servers"]), dns) {
		if tag, ok := server["tag"].(string); ok {
			in[tag] = true
		}
	}
	for _, item := range listOfMaps(config["outbounds"]) {
		if item["protocol"] == "loopback" {
			if tag, ok := mapValue(item["settings"])["inboundTag"].(string); ok {
				in[tag] = true
			}
		}
	}
	for i, rule := range listOfMaps(routing["rules"]) {
		if tag, ok := rule["outboundTag"].(string); ok && !out[tag] {
			return fmt.Errorf("routing.rules[%d].outboundTag references unknown outbound: %s", i, tag)
		}
		if tag, ok := rule["balancerTag"].(string); ok && !balancers[tag] {
			return fmt.Errorf("routing.rules[%d].balancerTag references unknown balancer: %s", i, tag)
		}
		tags, _ := rule["inboundTag"].([]any)
		for j, tag := range tags {
			if !in[tag.(string)] {
				return fmt.Errorf("routing.rules[%d].inboundTag[%d] references unknown inbound: %s", i, j, tag)
			}
		}
	}
	for i, b := range listOfMaps(routing["balancers"]) {
		if tag, ok := b["fallbackTag"].(string); ok && !out[tag] {
			return fmt.Errorf("routing.balancers[%d].fallbackTag references unknown outbound", i)
		}
		strategy := mapValue(b["strategy"])["type"]
		if (b["fallbackTag"] != nil || strategy == "leastPing" || strategy == "leastLoad") && config["observatory"] == nil && config["burstObservatory"] == nil {
			return fmt.Errorf("routing.balancers[%d] requires observatory or burstObservatory", i)
		}
		selectors := b["selector"].([]any)
		if len(selectors) == 0 {
			return fmt.Errorf("routing.balancers[%d].selector cannot be empty", i)
		}
		for j, selector := range selectors {
			matched := false
			for tag := range out {
				if strings.HasPrefix(tag, selector.(string)) {
					matched = true
					break
				}
			}
			if !matched {
				return fmt.Errorf("routing.balancers[%d].selector[%d] matches no outbound", i, j)
			}
		}
	}
	for i, item := range listOfMaps(config["outbounds"]) {
		sockopt := mapValue(mapValue(item["streamSettings"])["sockopt"])
		if tag, ok := sockopt["dialerProxy"].(string); ok && (!out[tag] || tag == item["tag"]) {
			return fmt.Errorf("outbounds[%d].streamSettings.sockopt.dialerProxy must reference another outbound", i)
		}
		if tag, ok := mapValue(item["proxySettings"])["tag"].(string); ok && (!out[tag] || tag == item["tag"]) {
			return fmt.Errorf("outbounds[%d].proxySettings.tag must reference another outbound", i)
		}
	}
	return nil
}
