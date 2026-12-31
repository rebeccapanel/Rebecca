package xrayconfig

import (
	"fmt"
	"net/netip"
	"strings"

	"github.com/rebeccapanel/rebecca/internal/app/jsonvalue"
)

// Check version-independent invariants before saving. Version-dependent
// restrictions (legacy endpoints, plaintext, removed features) are evaluated
// per node in NormalizePayloadForXrayVersion.
func ValidateExecutableOutbounds(payload map[string]any) error {
	outbounds, _ := payload["outbounds"].([]any)
	for _, item := range outbounds {
		if outbound, ok := item.(map[string]any); ok {
			if err := validateExecutableOutbound(outbound); err != nil {
				return err
			}
		}
	}
	return nil
}

func validateExecutableOutbound(out map[string]any) error {
	p := strings.ToLower(jsonvalue.String(out["protocol"]))
	s, t := mapValue(out["settings"]), mapValue(out["streamSettings"])
	network := strings.ToLower(jsonvalue.FirstNonEmpty(t["method"], t["network"]))
	bad := func(reason string) error {
		return fmt.Errorf("invalid outbound %q: %s", jsonvalue.String(out["tag"]), reason)
	}
	if network == "masque" && p != "masque" {
		return bad("masque transport requires MASQUE")
	}
	if network == "xdrive" {
		user := OutboundUserSettings(out)
		if p != "vless" || oneOf(jsonvalue.String(user["encryption"]), "", "none") || jsonvalue.String(user["flow"]) != "" || !oneOf(jsonvalue.String(s["testpre"]), "", "0") {
			return bad("xdrive requires encrypted VLESS without flow or testpre")
		}
		if s["reverse"] == nil && mapValue(s["multiplex"])["xudpProxyUDP443"] == "skip" {
			return bad("xdrive does not support xudpProxyUDP443 skip")
		}
		drive := mapValue(t["xdriveSettings"])
		switch jsonvalue.String(drive["service"]) {
		case "local":
		case "google-drive", "Google Drive":
			if len(stringList(drive["secrets"])) != 3 {
				return bad("Google Drive needs three secrets")
			}
		case "template", "s3":
			if drive[jsonvalue.String(drive["service"])] == nil {
				return bad("missing xdrive service settings")
			}
		default:
			return bad("unknown xdrive service")
		}
	}
	if s["multiplex"] != nil {
		if !oneOf(p, "vless", "vmess") {
			return bad("multiplex requires VLESS or VMess")
		}
		mux := mapValue(s["multiplex"])
		for _, key := range []string{"maxInnerConns", "xudpMaxInnerConns", "maxReuseTimes", "xudpMaxReuseTimes"} {
			if mux[key] == nil {
				continue
			}
			n, err := parseConfigInt32(mux[key])
			if err != nil || n < 0 || (strings.HasSuffix(key, "Conns") && n > 32767) {
				return bad("invalid multiplex." + key)
			}
		}
		if !oneOf(jsonvalue.String(mux["xudpProxyUDP443"]), "", "allow", "skip", "reject") {
			return bad("invalid multiplex.xudpProxyUDP443")
		}
	}
	switch p {
	case "masque":
		if port, err := parseConfigPort(s["port"]); err != nil || port < 1 || port > 65535 {
			return bad("invalid MASQUE port")
		}
		for _, ip := range stringList(s["remoteDNS"]) {
			if _, err := netip.ParseAddr(ip); err != nil {
				return bad("MASQUE remoteDNS requires IP addresses")
			}
		}
		c := mapValue(t["masqueSettings"])
		if c["warp"] != nil && jsonvalue.FirstNonEmpty(c["user"], c["pass"]) != "" {
			return bad("MASQUE warp conflicts with user/pass")
		}
	case "dns":
		if s["rules"] != nil && (s["nonIPQuery"] != nil || s["blockTypes"] != nil) {
			return bad("DNS rules conflict with nonIPQuery or blockTypes")
		}
	case "vless":
		if s["reverse"] != nil && jsonvalue.String(mapValue(s["reverse"])["tag"]) == "" {
			return bad("reverse.tag is required")
		}
	}
	for _, key := range []string{"rules", "firewall", "finalRules"} {
		if s[key] == nil || !(p == "dns" && key == "rules" || oneOf(p, "direct", "freedom") && key != "rules") {
			continue
		}
		rules := listOfMaps(s[key])
		switch a := s[key].(type) {
		case []any:
			if len(a) != len(rules) {
				return bad(key + " must contain objects")
			}
		case []map[string]any:
		default:
			return bad(key + " must be an array")
		}
		for _, rule := range rules {
			action := strings.ToLower(jsonvalue.String(rule["action"]))
			if key == "rules" {
				if !oneOf(action, "direct", "return", "drop", "hijack") {
					return bad("unknown DNS rule action")
				}
				if rule["rCode"] != nil {
					code, err := parseConfigInt32(rule["rCode"])
					if err != nil || code < 0 || code > 65535 {
						return bad("invalid DNS rCode")
					}
				}
			} else {
				if !oneOf(action, "allow", "block") {
					return bad("unknown firewall action")
				}
				if action != "block" && (rule["delay"] != nil || rule["blockDelay"] != nil || rule["reply"] != nil || jsonvalue.String(rule["logLevel"]) != "") {
					return bad("firewall delay, logLevel and reply require block")
				}
			}
		}
	}
	return nil
}
