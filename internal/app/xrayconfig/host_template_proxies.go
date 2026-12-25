package xrayconfig

import (
	"fmt"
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
			"publicKey":   nameField,
			"password":    nameField,
			"shortId":     textField,
			"spiderX":     textField,
			"show":        boolField,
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
		"listen": templateString("an IP address or socket path", func(s string) bool {
			return ipField("", s) == nil || strings.HasPrefix(s, "/") || strings.HasPrefix(s, "@")
		}),
		"port": templatePorts, "settings": objectField, "sniffing": sniffingField, "streamSettings": streamField,
	}, "protocol")
	objectField     = templateValue("an object", func(v any) bool { _, ok := v.(map[string]any); return ok })
	inboundSettings = map[string]templateCheck{
		"socks": localProxySettings, "mixed": localProxySettings, "http": localProxySettings,
		"dokodemo-door": tunnelSettings, "tunnel": tunnelSettings,
		"tun":         templateObject(templateFields{"name": nameField, "MTU": uintField, "mtu": uintField, "userLevel": uintField}),
		"vless":       templateObject(templateFields{"decryption": nameField, "clients": templateList(templateObject(templateFields{"id": nameField, "email": textField, "level": uintField, "flow": textField}, "id"))}, "decryption"),
		"vmess":       templateObject(templateFields{"clients": templateList(templateObject(templateFields{"id": nameField, "email": textField, "level": uintField}, "id"))}, "clients"),
		"trojan":      templateObject(templateFields{"clients": templateList(templateObject(templateFields{"password": nameField, "email": textField, "level": uintField}, "password"))}, "clients"),
		"shadowsocks": templateObject(templateFields{"method": nameField, "password": nameField, "network": networkField, "level": uintField}, "method", "password"),
	}
	outboundFields = templateObject(templateFields{
		"tag":            nameField,
		"protocol":       nameField,
		"settings":       objectField,
		"streamSettings": streamField,
		"sendThrough":    nameField,
		"targetStrategy": targetStrategy,
		"proxySettings":  templateObject(templateFields{"tag": nameField, "transportLayer": boolField}, "tag"),
		"mux": templateObject(templateFields{
			"enabled":         boolField,
			"concurrency":     uintField,
			"xudpConcurrency": uintField,
			"xudpProxyUDP443": templateEnum("reject", "allow", "skip"),
		}),
	}, "protocol")
	remoteProxy      = templateObject(templateFields{"servers": templateList(templateObject(templateFields{"address": hostAddress, "port": portField, "users": accountsField}, "address", "port"))}, "servers")
	outboundSettings = map[string]templateCheck{
		"freedom": templateObject(templateFields{
			"domainStrategy": targetStrategy,
			"targetStrategy": targetStrategy,
			"redirect":       nameField,
			"userLevel":      uintField,
			"proxyProtocol":  uintField,
			"fragment":       templateObject(templateFields{"packets": nameField, "length": nameField, "interval": nameField, "maxSplit": nameField}, "length", "interval"),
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
		"trojan": templateObject(templateFields{"servers": templateList(templateObject(templateFields{
			"address": hostAddress, "port": portField, "password": nameField, "email": textField, "level": uintField,
		}, "address", "port", "password"))}, "servers"),
		"shadowsocks": templateObject(templateFields{"servers": templateList(templateObject(templateFields{
			"address": hostAddress, "port": portField, "password": nameField, "method": nameField, "level": uintField,
		}, "address", "port", "method", "password"))}, "servers"),
		"vless": templateObject(templateFields{"vnext": templateList(templateObject(templateFields{
			"address": hostAddress, "port": portField, "users": templateList(templateObject(templateFields{
				"id": nameField, "encryption": nameField, "flow": textField, "email": textField, "level": uintField,
			}, "id", "encryption")),
		}, "address", "port", "users"))}, "vnext"),
		"vmess": templateObject(templateFields{"vnext": templateList(templateObject(templateFields{
			"address": hostAddress, "port": portField, "users": templateList(templateObject(templateFields{
				"id": nameField, "security": nameField, "alterId": uintField, "email": textField, "level": uintField,
			}, "id")),
		}, "address", "port", "users"))}, "vnext"),
	}
)

func templateInbound(path string, v any) error {
	if err := inboundFields(path, v); err != nil {
		return err
	}
	obj := mapValue(v)
	listen, _ := obj["listen"].(string)
	if obj["protocol"] != "tun" && obj["port"] == nil && !strings.HasPrefix(listen, "/") && !strings.HasPrefix(listen, "@") {
		return fmt.Errorf("%s.port is required", path)
	}
	return templateProxySettings(path, obj, inboundSettings)
}

func templateOutbound(path string, v any) error {
	if err := outboundFields(path, v); err != nil {
		return err
	}
	return templateProxySettings(path, mapValue(v), outboundSettings)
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
			if len(servers) == 0 {
				return fmt.Errorf("%s.settings.%s cannot be empty", path, key)
			}
			for i, server := range servers {
				if users, ok := mapValue(server)["users"].([]any); ok && len(users) == 0 {
					return fmt.Errorf("%s.settings.%s[%d].users cannot be empty", path, key, i)
				}
			}
		}
	}
	return nil
}
