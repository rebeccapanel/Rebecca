package xrayconfig

import (
	"fmt"
	"strings"

	"github.com/rebeccapanel/rebecca/internal/app/jsonvalue"
)

// The first releases accepting flat endpoints predate the removal of nested
// endpoints. Leave either representation alone during that overlap.
func adaptEndpointForVersion(out map[string]any, version string) {
	p := strings.ToLower(jsonvalue.String(out["protocol"]))
	s := mapValue(out["settings"])
	key := nestedOutboundKey(p)
	if key == "" {
		return
	}
	flat, known := xrayVersionAtLeast(version, 25, 10, 15)
	if p == "vless" {
		flat, known = xrayVersionAtLeast(version, 25, 9, 10)
	}
	if !known {
		return
	}
	if flat {
		if s["reverse"] != nil && p == "vless" {
			flattenOutboundSettings(p, s)
		}
		return
	}
	if s[key] != nil || s["address"] == nil {
		return
	}
	server, user := map[string]any{}, map[string]any{}
	move := func(target map[string]any, names ...string) {
		for _, name := range names {
			if val, ok := s[name]; ok {
				target[name] = val
				delete(s, name)
			}
		}
	}
	move(server, "address", "port")
	switch p {
	case "vmess", "vless":
		move(user, "id", "email", "level", "flow", "encryption", "security", "experiments", "seed", "testpre", "testseed")
	case "http", "socks":
		move(user, "user", "pass", "email", "level")
	default:
		move(server, "password", "method", "email", "level", "flow", "ivCheck", "uot", "uotVersion", "UoTVersion")
	}
	if len(user) > 0 {
		server["users"] = []any{user}
	}
	s[key] = []any{server}
}

func adaptOutboundForVersion(out map[string]any, version string) int {
	p := strings.ToLower(jsonvalue.String(out["protocol"]))
	s := mapValue(out["settings"])
	stream := mapValue(out["streamSettings"])
	flat := UsesFlatOutbounds(version)
	adaptEndpointForVersion(out, version)
	if !flat {
		if p == "dns" {
			for _, suffix := range []string{"Network", "Address", "Port"} {
				name := "rewrite" + suffix
				if v, ok := s[name]; ok && s[strings.ToLower(suffix)] == nil {
					s[strings.ToLower(suffix)] = v
				}
			}
		}
		reality := mapValue(stream["realitySettings"])
		if password := jsonvalue.String(reality["password"]); password != "" {
			reality["publicKey"] = password
		}
		if p == "freedom" || p == "direct" {
			if delay, known := xrayVersionAtLeast(version, 26, 11, 9); known && !delay {
				for _, name := range []string{"firewall", "finalRules"} {
					for _, rule := range listOfMaps(s[name]) {
						if v, ok := rule["delay"]; ok {
							rule["blockDelay"] = v
							delete(rule, "delay")
						}
					}
				}
			}
		}
	} else {
		if p == "wireguard" {
			delete(s, "workers")
			delete(s, "domainStrategy")
		}
	}
	result := adaptOutboundFormat(out, flat)
	// Older XDrive requires explicit Mux.Cool. Newer cores create a 128-stream
	// pool automatically when no multiplex configuration is supplied.
	if p == "vless" && strings.EqualFold(jsonvalue.FirstNonEmpty(stream["method"], stream["network"]), "xdrive") && !flat {
		if supported, _ := xrayVersionAtLeast(version, 26, 9, 30); supported {
			drive := mapValue(stream["xdriveSettings"])
			if modern, _ := xrayVersionAtLeast(version, 26, 10, 21); !modern && drive["service"] == "google-drive" {
				drive["service"] = "Google Drive"
			}
			if s["reverse"] == nil {
				mux := mapValue(out["mux"])
				mux["enabled"] = true
				if n, err := parseConfigInt32(mux["concurrency"]); err != nil || n < 0 {
					mux["concurrency"] = 128
				}
				if n, err := parseConfigInt32(mux["xudpConcurrency"]); err == nil && n < 0 {
					mux["xudpConcurrency"] = 0
				}
				out["mux"] = mux
			}
		}
	}
	if flat && p == "shadowsocks" {
		delete(s, "ivCheck")
		delete(s, "uot")
		delete(s, "uotVersion")
		delete(s, "UoTVersion")
	}
	return result
}

// Never substitute a direct or blocking route for an unsupported protocol.
func outboundVersionWarnings(out map[string]any, version, label string) []string {
	var warnings []string
	p := strings.ToLower(jsonvalue.String(out["protocol"]))
	s := mapValue(out["settings"])
	t := mapValue(out["streamSettings"])
	network := jsonvalue.FirstNonEmpty(t["method"], t["network"])
	require := func(feature string, y, m, d int) {
		if ok, known := xrayVersionAtLeast(version, y, m, d); known && !ok {
			warnings = append(warnings, fmt.Sprintf("Outbound %q uses %s, unavailable on Xray %s (requires %d.%d.%d+)", label, feature, version, y, m, d))
		}
	}
	if p == "masque" || network == "masque" {
		require("MASQUE", 26, 9, 30)
		masque := mapValue(t["masqueSettings"])
		if masque["warp"] != nil || masque["xmux"] != nil {
			require("MASQUE WARP / XMUX", 26, 10, 21)
		}
	}
	if network == "xdrive" {
		require("XDrive", 26, 9, 30)
		drive := mapValue(t["xdriveSettings"])
		if drive["service"] == "s3" {
			require("XDrive S3", 26, 10, 31)
		}
		if drive["xmux"] != nil {
			require("XDrive XMUX", 26, 10, 21)
		}
	}
	if p == "dns" && s["rules"] != nil {
		require("DNS rules", 26, 4, 25)
	}
	if (p == "freedom" || p == "direct") && (s["firewall"] != nil || s["finalRules"] != nil) {
		require("firewall rules", 26, 5, 3)
	}
	if p == "vless" && s["reverse"] != nil {
		require("flat VLESS reverse", 25, 9, 10)
	}
	return warnings
}
