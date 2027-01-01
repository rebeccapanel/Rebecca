package xrayconfig

import (
	"errors"
	"fmt"
	"net"
	"regexp"
	"strconv"
	"strings"

	"github.com/rebeccapanel/rebecca/internal/app/jsonvalue"
)

const (
	DNSMethodSocks5 = "socks5"
	DNSMethodSSH    = "ssh"
	DNSMethodCustom = "custom"
	DNSMethodXray   = "xray"
)

var dnsLoginName = regexp.MustCompile(`^[a-z_][a-z0-9_-]{0,31}$`)

func DNSTunnelMethod(settings map[string]any) string {
	switch method := strings.ToLower(jsonvalue.String(settings["method"])); method {
	case DNSMethodSocks5, DNSMethodSSH, DNSMethodCustom, DNSMethodXray:
		return method
	}
	if jsonvalue.String(settings["upstream_mode"]) == "custom" {
		return DNSMethodCustom
	}
	return DNSMethodSocks5
}

func dnsTunnelLogins(settings map[string]any) ([][2]string, error) {
	var logins [][2]string
	if raw, ok := settings["users"]; ok {
		for _, item := range jsonvalue.ListAny(raw) {
			entry, _ := item.(map[string]any)
			logins = append(logins, [2]string{strings.TrimSpace(jsonvalue.String(entry["username"])), jsonvalue.String(entry["password"])})
		}
	} else if user := jsonvalue.String(settings["username"]); user != "" {
		logins = append(logins, [2]string{user, jsonvalue.String(settings["password"])})
	}
	seen := map[string]bool{}
	for _, login := range logins {
		if !dnsLoginName.MatchString(login[0]) {
			return nil, fmt.Errorf("username %q must be 1 to 32 lowercase letters, digits, underscores or hyphens, starting with a letter or underscore", login[0])
		}
		if login[1] == "" || len(login[1]) > 255 || strings.ContainsAny(login[1], "\r\n\x00") {
			return nil, fmt.Errorf("user %q needs a password of 1 to 255 characters on one line", login[0])
		}
		if seen[login[0]] {
			return nil, fmt.Errorf("user %q is listed twice", login[0])
		}
		seen[login[0]] = true
	}
	return logins, nil
}

func validateDNSMethod(settings map[string]any, builtinNeedsUsers bool) error {
	switch method := DNSTunnelMethod(settings); method {
	case DNSMethodSocks5, DNSMethodSSH:
		logins, err := dnsTunnelLogins(settings)
		if err != nil {
			return err
		}
		if len(logins) == 0 && (method == DNSMethodSSH || builtinNeedsUsers) {
			return errors.New("at least one user with a password is required")
		}
	case DNSMethodXray:
		if strings.TrimSpace(jsonvalue.String(settings["xray_inbound"])) == "" {
			return errors.New("choose the local Xray inbound")
		}
	}
	return nil
}

func dnsInboundConnectAddress(inbound map[string]any) string {
	host := strings.TrimSpace(jsonvalue.String(inbound["listen"]))
	if ip := net.ParseIP(host); ip == nil || ip.IsUnspecified() {
		host = "127.0.0.1"
	}
	return net.JoinHostPort(host, strconv.Itoa(jsonvalue.Int(inbound["port"])))
}

func FindLocalXrayInbound(inbounds []map[string]any, tag string) (map[string]any, bool) {
	for _, inbound := range inbounds {
		if jsonvalue.String(inbound["tag"]) != tag {
			continue
		}
		switch normalizeProxyProtocol(jsonvalue.String(inbound["protocol"])) {
		case "mixed", "socks":
			return inbound, true
		}
	}
	return nil, false
}

func ResolveDNSTunnelXray(protocol string, settings map[string]any, inbounds []map[string]any) map[string]any {
	if DNSTunnelMethod(settings) != DNSMethodXray {
		return settings
	}
	target, ok := FindLocalXrayInbound(inbounds, strings.TrimSpace(jsonvalue.String(settings["xray_inbound"])))
	if !ok {
		return settings
	}
	resolved := map[string]any{}
	for key, value := range settings {
		resolved[key] = value
	}
	address := dnsInboundConnectAddress(target)
	host, port, _ := net.SplitHostPort(address)
	if protocol == MasterDNSProtocol || protocol == CottenDNSProtocol {
		resolved["protocol_type"], resolved["external_socks5"] = "SOCKS5", true
		resolved["forward_ip"], resolved["forward_port"] = host, jsonvalue.Int(port)
		if accounts := jsonvalue.ListAny(mapValue(target["settings"])["accounts"]); len(accounts) > 0 {
			account, _ := accounts[0].(map[string]any)
			resolved["socks5_user"], resolved["socks5_pass"] = jsonvalue.String(account["user"]), jsonvalue.String(account["pass"])
		}
		return resolved
	}
	resolved["upstream"] = address
	return resolved
}

func validateDNSTunnelXrayInbounds(config map[string]any) error {
	inbounds := listOfMaps(config["inbounds"])
	for _, inbound := range inbounds {
		if !isDNSTunnelProtocol(jsonvalue.String(inbound["protocol"])) {
			continue
		}
		settings := mapValue(inbound["settings"])
		if DNSTunnelMethod(settings) != DNSMethodXray {
			continue
		}
		tag := strings.TrimSpace(jsonvalue.String(settings["xray_inbound"]))
		if _, ok := FindLocalXrayInbound(inbounds, tag); !ok {
			return fmt.Errorf("invalid inbound %q: the Xray inbound %q must exist on this node and be a SOCKS or Mixed inbound", jsonvalue.String(inbound["tag"]), tag)
		}
	}
	return nil
}
