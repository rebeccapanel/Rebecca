package xrayconfig

import (
	"encoding/base64"
	"fmt"
	"math"
	"net"
	"net/netip"
	"strconv"
	"strings"
)

// These are client-side protocols. Keep settings separate from the server
// inbound validators, which assume panel-managed users and listening ports.
var (
	accountsField      = templateList(templateObject(templateFields{"user": nameField, "pass": textField}, "user", "pass"))
	localProxySettings = templateObject(templateFields{
		"auth":             templateEnum("noauth", "password"),
		"accounts":         accountsField,
		"udp":              boolField,
		"ip":               ipField,
		"userLevel":        uintField,
		"allowTransparent": boolField,
		"timeout":          uintField,
	})
	tunnelSettings = templateObject(templateFields{
		"address":        hostAddress,
		"port":           portField,
		"network":        networkField,
		"followRedirect": boolField,
		"userLevel":      uintField,
		"rewriteAddress": hostAddress,
		"rewritePort":    portField,
		"allowedNetwork": networkField,
	})
	sniffingField = templateObject(templateFields{
		"enabled":         boolField,
		"destOverride":    templateList(templateEnum("http", "tls", "quic", "fakedns", "fakedns+others")),
		"metadataOnly":    boolField,
		"routeOnly":       boolField,
		"domainsExcluded": namesField,
		"ipsExcluded":     namesField,
	})
	streamField = templateObject(templateFields{
		"network":  templateEnum("tcp", "raw", "ws", "grpc", "kcp", "xhttp", "httpupgrade", "splithttp"),
		"security": templateEnum("none", "tls", "reality"),
		"tlsSettings": templateObject(templateFields{
			"serverName":              nameField,
			"alpn":                    namesField,
			"fingerprint":             nameField,
			"minVersion":              nameField,
			"maxVersion":              nameField,
			"rejectUnknownSni":        boolField,
			"enableSessionResumption": boolField,
			"verifyPeerCertByName":    nameField,
			"pinnedPeerCertSha256":    nameField,
		}),
		"realitySettings": templateObject(templateFields{
			"serverName":  nameField,
			"fingerprint": nameField,
			"publicKey":   realityKeyField,
			"password":    realityKeyField,
			"shortId": templateString("up to 8 bytes of hexadecimal", func(s string) bool {
				return s == "" || (len(s)%2 == 0 && realityShortIDPattern.MatchString(s))
			}),
			"spiderX": templateString("a path starting with /", func(s string) bool {
				return s == "" || strings.HasPrefix(s, "/")
			}),
			"show": boolField,
		}),
		"wsSettings": templateObject(templateFields{
			"path": textField, "host": textField, "acceptProxyProtocol": boolField, "heartbeatPeriod": uintField,
		}),
		"grpcSettings": templateObject(templateFields{"serviceName": textField, "authority": textField, "multiMode": boolField}),
		"tcpSettings":  templateObject(templateFields{"acceptProxyProtocol": boolField}),
		"rawSettings":  templateObject(templateFields{"acceptProxyProtocol": boolField}),
		"sockopt": templateObject(templateFields{
			"tcpFastOpen":    boolField,
			"tcpNoDelay":     boolField,
			"tcpMptcp":       boolField,
			"domainStrategy": targetStrategy,
			"interface":      textField,
			"mark":           uintField,
			"dialerProxy":    nameField,
		}),
	})
	inboundFields = templateObject(templateFields{
		"tag":      nameField,
		"protocol": nameField,
		"listen": templateString("localhost, an IP address or a socket path", func(s string) bool {
			return s == "localhost" || templateIPLiteral(s) || strings.HasPrefix(s, "/") || strings.HasPrefix(s, "@")
		}),
		"port": templatePorts, "settings": objectField, "sniffing": sniffingField, "streamSettings": streamField,
	}, "protocol")
	objectField     = templateValue("an object", func(v any) bool { _, ok := v.(map[string]any); return ok })
	inboundSettings = map[string]templateCheck{
		"socks": localProxySettings, "mixed": localProxySettings, "http": localProxySettings,
		"dokodemo-door": tunnelSettings, "tunnel": tunnelSettings,
		"tun":         templateObject(templateFields{"name": nameField, "MTU": uintField, "mtu": uintField, "userLevel": uintField}),
		"vless":       templateObject(templateFields{"decryption": templateVLESSDecryption, "clients": templateList(templateObject(templateFields{"id": nameField, "email": textField, "level": uintField, "flow": textField}, "id"))}, "decryption"),
		"vmess":       templateObject(templateFields{"clients": templateList(templateObject(templateFields{"id": nameField, "email": textField, "level": uintField}, "id"))}, "clients"),
		"trojan":      templateObject(templateFields{"clients": templateList(templateObject(templateFields{"password": nameField, "email": textField, "level": uintField}, "password"))}, "clients"),
		"shadowsocks": templateObject(templateFields{"method": nameField, "password": nameField, "network": networkField, "level": uintField}, "method", "password"),
	}
	outboundFields = templateObject(templateFields{
		"tag":            nameField,
		"protocol":       nameField,
		"settings":       objectField,
		"streamSettings": streamField,
		"sendThrough": templateString("an IP address, CIDR, origin or srcip", func(s string) bool {
			_, err := netip.ParsePrefix(s)
			return err == nil || templateIPLiteral(s) || s == "origin" || s == "srcip"
		}),
		"targetStrategy": targetStrategy,
		"proxySettings":  templateObject(templateFields{"tag": nameField, "transportLayer": boolField}, "tag"),
		"mux": templateObject(templateFields{
			"enabled":         boolField,
			"concurrency":     muxConcurrencyField,
			"xudpConcurrency": muxConcurrencyField,
			"xudpProxyUDP443": templateEnum("reject", "allow", "skip"),
		}),
	}, "protocol")
	remoteProxy      = templateObject(templateFields{"servers": templateList(templateObject(templateFields{"address": hostAddress, "port": portField, "users": accountsField}, "address", "port"))}, "servers")
	outboundSettings = map[string]templateCheck{
		"freedom": templateObject(templateFields{
			"domainStrategy": targetStrategy,
			"targetStrategy": targetStrategy,
			"redirect": templateString("a host:port or :port destination", func(s string) bool {
				// Freedom preserves the original host when omitted, and the original port for 0.
				host, port, err := net.SplitHostPort(s)
				if err != nil || (host != "" && hostAddress("", host) != nil) {
					return false
				}
				_, err = strconv.ParseUint(port, 10, 16)
				return err == nil
			}),
			"userLevel":     uintField,
			"proxyProtocol": uintField,
			"fragment": templateObject(templateFields{
				"packets": templateString("tlshello or a positive packet range", func(s string) bool {
					return s == "" || s == "tlshello" || fragmentRange(true)("", s) == nil
				}),
				"length":   fragmentRange(true),
				"interval": fragmentRange(false),
				"maxSplit": fragmentRange(false),
			}, "length", "interval"),
			"noises": templateList(templateObject(templateFields{
				"type":    templateEnum("rand", "str", "base64", "hex"),
				"packet":  nameField,
				"delay":   textField,
				"applyTo": nameField,
			}, "type", "packet")),
		}),
		"blackhole": templateObject(templateFields{"response": templateObject(templateFields{"type": templateEnum("none", "http")}, "type")}),
		"dns": templateObject(templateFields{
			"network":    templateEnum("tcp", "udp"),
			"address":    hostAddress,
			"port":       portField,
			"nonIPQuery": templateEnum("drop", "skip", "reject"),
			"blockTypes": templateList(uintField),
		}),
		"loopback": templateObject(templateFields{"inboundTag": nameField}, "inboundTag"),
		"socks":    remoteProxy, "http": remoteProxy,
		"trojan": nestedOrFlat(templateObject(templateFields{"servers": templateList(templateObject(templateFields{
			"address": hostAddress, "port": portField, "password": nameField, "email": textField, "level": uintField,
		}, "address", "port", "password"))}, "servers"), flatTrojanSettings),
		"shadowsocks": nestedOrFlat(templateObject(templateFields{"servers": templateList(templateObject(templateFields{
			"address": hostAddress, "port": portField, "password": nameField, "method": nameField, "level": uintField,
		}, "address", "port", "method", "password"))}, "servers"), flatShadowsocksSettings),
		"vless": nestedOrFlat(templateObject(templateFields{"vnext": templateList(templateObject(templateFields{
			"address": hostAddress, "port": portField, "users": templateList(templateObject(templateFields{
				"id": nameField, "encryption": nameField, "flow": textField, "email": textField, "level": uintField,
			}, "id", "encryption")),
		}, "address", "port", "users"))}, "vnext"), flatVlessSettings),
		"vmess": nestedOrFlat(templateObject(templateFields{"vnext": templateList(templateObject(templateFields{
			"address": hostAddress, "port": portField, "users": templateList(templateObject(templateFields{
				"id": nameField, "security": nameField, "alterId": uintField, "email": textField, "level": uintField,
			}, "id")),
		}, "address", "port", "users"))}, "vnext"), flatVmessSettings),
	}
)

func nestedOrFlat(nested, flat templateCheck) templateCheck {
	return func(path string, v any) error {
		if _, ok := mapValue(v)["address"]; ok {
			return flat(path, v)
		}
		return nested(path, v)
	}
}

var (
	multiplexField = templateObject(templateFields{
		"maxInnerConns":     muxConcurrencyField,
		"xudpMaxInnerConns": muxConcurrencyField,
		"xudpProxyUDP443":   templateEnum("reject", "allow", "skip"),
	})
	flatVlessSettings = templateObject(templateFields{
		"address": hostAddress, "port": portField, "id": nameField, "encryption": nameField, "flow": textField, "email": textField, "level": uintField, "multiplex": multiplexField,
	}, "address", "port", "id", "encryption")
	flatVmessSettings = templateObject(templateFields{
		"address": hostAddress, "port": portField, "id": nameField, "security": nameField, "email": textField, "level": uintField, "multiplex": multiplexField,
	}, "address", "port", "id")
	flatTrojanSettings = templateObject(templateFields{
		"address": hostAddress, "port": portField, "password": nameField, "email": textField, "level": uintField,
	}, "address", "port", "password")
	flatShadowsocksSettings = templateObject(templateFields{
		"address": hostAddress, "port": portField, "password": nameField, "method": nameField, "email": textField, "level": uintField,
	}, "address", "port", "method", "password")
)

var muxConcurrencyField = templateValue("an integer between -1 and 32767", func(v any) bool {
	n, ok := v.(float64)
	return ok && n >= -1 && n <= math.MaxInt16 && math.Trunc(n) == n
})

var realityKeyField = templateString("a base64url-encoded 32-byte key", func(s string) bool {
	key, err := base64.RawURLEncoding.DecodeString(s)
	return err == nil && len(key) == 32
})

func templateIPLiteral(s string) bool {
	if strings.HasPrefix(s, "[") && strings.HasSuffix(s, "]") {
		s = s[1 : len(s)-1]
	}
	_, err := netip.ParseAddr(s)
	return err == nil
}

func fragmentRange(positive bool) templateCheck {
	return templateValue("a valid integer or integer range", func(v any) bool {
		switch n := v.(type) {
		case float64:
			return n >= 0 && n <= math.MaxInt32 && math.Trunc(n) == n && (!positive || n > 0)
		case string:
			return n != "" && n == strings.TrimSpace(n) && validateInt32RangeSetting("", "", n, positive) == nil
		default:
			return false
		}
	})
}

var templateVLESSDecryption = templateString("none or a supported VLESS decryption value", func(s string) bool {
	if s == "none" {
		return true
	}
	parts := strings.SplitN(s, ".", 4)
	return len(parts) == 4 && parts[0] == "mlkem768x25519plus" && parts[1] != "" && parts[2] != "" && parts[3] != ""
})

func templateInbound(path string, v any) error {
	if err := inboundFields(path, v); err != nil {
		return err
	}
	obj := mapValue(v)
	listen, _ := obj["listen"].(string)
	if obj["protocol"] != "tun" && obj["port"] == nil && !strings.HasPrefix(listen, "/") && !strings.HasPrefix(listen, "@") {
		return fmt.Errorf("%s.port is required", path)
	}
	// Only client-side REALITY fields are supported. An inbound requires server-side settings.
	if mapValue(obj["streamSettings"])["security"] == "reality" {
		return fmt.Errorf("%s.streamSettings.security does not support server-side REALITY in client templates", path)
	}
	return templateProxySettings(path, obj, inboundSettings)
}

func templateOutbound(path string, v any) error {
	if err := outboundFields(path, v); err != nil {
		return err
	}
	obj := mapValue(v)
	stream := mapValue(obj["streamSettings"])
	if stream["security"] == "reality" {
		switch stream["network"] {
		case nil, "tcp", "raw", "grpc", "xhttp", "splithttp":
		default:
			return fmt.Errorf("%s.streamSettings.network must support REALITY", path)
		}
		reality := mapValue(stream["realitySettings"])
		if reality["password"] == nil && reality["publicKey"] == nil {
			return fmt.Errorf("%s.streamSettings.realitySettings requires password or publicKey", path)
		}
	}
	return templateProxySettings(path, obj, outboundSettings)
}

func templateProxySettings(path string, obj map[string]any, protocols map[string]templateCheck) error {
	protocol := obj["protocol"].(string)
	check, ok := protocols[protocol]
	if !ok {
		return fmt.Errorf("%s.protocol is unsupported: %s", path, protocol)
	}
	settings := mapValue(obj["settings"])
	if err := check(path+".settings", settings); err != nil {
		return err
	}
	if settings["auth"] == "password" && len(listOfMaps(settings["accounts"])) == 0 {
		return fmt.Errorf("%s.settings.accounts is required for password authentication", path)
	}
	for _, key := range []string{"servers", "vnext"} {
		if servers, ok := settings[key].([]any); ok {
			if len(servers) != 1 {
				return fmt.Errorf("%s.settings.%s requires exactly one server", path, key)
			}
			users, _ := mapValue(servers[0])["users"].([]any)
			if len(users) > 1 || (key == "vnext" && len(users) == 0) {
				return fmt.Errorf("%s.settings.%s[0].users has an invalid number of users", path, key)
			}
		}
	}
	return nil
}
