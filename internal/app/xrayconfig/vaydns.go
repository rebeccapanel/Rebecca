package xrayconfig

import (
	"crypto/ecdh"
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/rebeccapanel/rebecca/internal/app/jsonvalue"
)

const (
	VayDNSProtocol = "vaydns"
	DNSTTProtocol  = "dnstt"
)

var (
	vayDNSOptionLine = regexp.MustCompile(`^([a-z][a-z0-9-]*)\s*=\s*([A-Za-z0-9]+)$`)
	vayDNSExtraFlags = []string{
		"clientid-size", "idle-timeout", "keepalive", "kcp-window-size",
		"max-silent-memory", "queue-overflow", "queue-size", "record-type",
	}
)

func validateDNSTTSettings(tag string, port int, settings map[string]any) error {
	if err := validateKeyTunnelSettings(tag, "dnstt", port, settings); err != nil {
		return err
	}
	if strings.Contains(jsonvalue.String(settings["domain"]), ",") {
		return fmt.Errorf("invalid inbound %q: dnstt supports a single domain", tag)
	}
	if mtu := jsonvalue.Int(settings["mtu"]); mtu != 0 && (mtu < 512 || mtu > 4096) {
		return fmt.Errorf("invalid inbound %q: dnstt MTU must be between 512 and 4096", tag)
	}
	return nil
}

func validateKeyTunnelSettings(tag, name string, port int, settings map[string]any) error {
	fail := func(reason string) error { return fmt.Errorf("invalid inbound %q: %s %s", tag, name, reason) }
	if port != MasterDNSPort {
		return fail("requires port 53")
	}
	if err := validateTunnelDomains(settings); err != nil {
		return fail(err.Error())
	}
	if err := validateTunnelKeys(settings); err != nil {
		return fail(err.Error())
	}
	if err := validateTunnelUpstream(settings); err != nil {
		return fail(err.Error())
	}
	return nil
}

func validateTunnelDomains(settings map[string]any) error {
	for _, domain := range strings.Split(strings.ToLower(jsonvalue.String(settings["domain"])), ",") {
		if !isValidPublicHostname(strings.TrimSpace(domain)) {
			return errors.New("requires a delegated domain name")
		}
	}
	return nil
}

func validateTunnelUpstream(settings map[string]any) error {
	if jsonvalue.String(settings["upstream_mode"]) == "custom" {
		host, port, err := net.SplitHostPort(strings.TrimSpace(jsonvalue.String(settings["upstream"])))
		if number, _ := strconv.Atoi(port); err != nil || host == "" || number < 1 || number > 65535 {
			return errors.New("upstream must be host:port")
		}
		return nil
	}
	user, password := jsonvalue.String(settings["username"]), jsonvalue.String(settings["password"])
	if user == "" || password == "" || len(user) > 255 || len(password) > 255 {
		return errors.New("built-in proxy requires a username and password")
	}
	return nil
}

func validateVayDNSSettings(tag string, port int, settings map[string]any) error {
	if err := validateKeyTunnelSettings(tag, "VayDNS", port, settings); err != nil {
		return err
	}
	fail := func(reason string) error { return fmt.Errorf("invalid inbound %q: %s", tag, reason) }
	if mtu := jsonvalue.Int(settings["mtu"]); mtu != 0 && (mtu < 377 || mtu > 4096) {
		return fail("VayDNS MTU must be between 377 and 4096")
	}
	if err := validateTunnelFallback(settings); err != nil {
		return fail("VayDNS " + err.Error())
	}
	if level := jsonvalue.String(settings["log_level"]); level != "" && !slices.Contains([]string{"debug", "info", "warning", "error"}, level) {
		return fail("VayDNS log level is not supported")
	}
	for _, line := range strings.Split(jsonvalue.String(settings["extra_options"]), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		match := vayDNSOptionLine.FindStringSubmatch(line)
		if match == nil || !slices.Contains(vayDNSExtraFlags, match[1]) {
			return fail(fmt.Sprintf("VayDNS extra option %q is not supported", line))
		}
	}
	return nil
}

func validateTunnelKeys(settings map[string]any) error {
	private, err := hex.DecodeString(jsonvalue.String(settings["private_key"]))
	if err != nil {
		return errors.New("private key must contain 64 hexadecimal characters")
	}
	key, err := ecdh.X25519().NewPrivateKey(private)
	if err != nil {
		return errors.New("private key must contain 64 hexadecimal characters")
	}
	if !strings.EqualFold(jsonvalue.String(settings["public_key"]), hex.EncodeToString(key.PublicKey().Bytes())) {
		return errors.New("public key does not match the private key")
	}
	return nil
}
