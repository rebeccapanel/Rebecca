package xrayconfig

import (
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"regexp"
	"slices"
	"strings"

	"github.com/rebeccapanel/rebecca/internal/app/jsonvalue"
)

const (
	MasterDNSProtocol = "masterdns"
	MasterDNSPort     = 53
)

func isMasterDNSInbound(inbound map[string]any) bool {
	return normalizeProxyProtocol(jsonvalue.String(inbound["protocol"])) == MasterDNSProtocol
}

func masterDNSKeyLength(method int) int {
	switch method {
	case 3:
		return 16
	case 4:
		return 24
	default:
		return 32
	}
}

func validateMasterDNSSettings(tag string, port int, settings map[string]any) error {
	if port != MasterDNSPort {
		return fmt.Errorf("invalid inbound %q: MasterDNS requires port %d", tag, MasterDNSPort)
	}
	for _, domain := range strings.Split(strings.ToLower(jsonvalue.String(settings["domain"])), ",") {
		if !isValidPublicHostname(strings.TrimSpace(domain)) {
			return fmt.Errorf("invalid inbound %q: MasterDNS requires a delegated domain name", tag)
		}
	}
	if err := validateMasterDNSOptions(settings); err != nil {
		return fmt.Errorf("invalid inbound %q: %w", tag, err)
	}
	method := jsonvalue.Int(settings["encryption_method"])
	if method < 1 || method > 5 {
		return fmt.Errorf("invalid inbound %q: MasterDNS encryption method must be between 1 and 5", tag)
	}
	key := strings.TrimSpace(jsonvalue.String(settings["encryption_key"]))
	length := masterDNSKeyLength(method)
	if _, err := hex.DecodeString(key); err != nil || len(key) != length {
		return fmt.Errorf("invalid inbound %q: MasterDNS key must contain %d hexadecimal characters", tag, length)
	}
	return nil
}

var (
	masterDNSOptionLine  = regexp.MustCompile(`^([A-Z][A-Z0-9_]*)\s*=\s*(\S.*)$`)
	masterDNSManagedKeys = []string{
		"CONFIG_VERSION", "DOMAIN", "PROTOCOL_TYPE", "UDP_HOST", "UDP_PORT", "DATA_ENCRYPTION_METHOD",
		"ENCRYPTION_KEY_FILE", "USE_EXTERNAL_SOCKS5", "SOCKS5_AUTH", "SOCKS5_USER", "SOCKS5_PASS",
		"FORWARD_IP", "FORWARD_PORT", "DNS_UPSTREAM_SERVERS", "SUPPORTED_UPLOAD_COMPRESSION_TYPES",
		"SUPPORTED_DOWNLOAD_COMPRESSION_TYPES", "MAX_ALLOWED_CLIENT_ACTIVE_SESSION",
		"MAX_ALLOWED_CLIENT_ACTIVE_STREAMS_PER_SESSION", "LOG_LEVEL",
	}
)

func validateMasterDNSOptions(settings map[string]any) error {
	mode := jsonvalue.String(settings["protocol_type"])
	if mode != "" && mode != "SOCKS5" && mode != "TCP" {
		return errors.New("MasterDNS mode must be SOCKS5 or TCP")
	}
	if mode == "TCP" || jsonvalue.Bool(settings["external_socks5"]) {
		port := jsonvalue.Int(settings["forward_port"])
		if strings.TrimSpace(jsonvalue.String(settings["forward_ip"])) == "" || port < 1 || port > 65535 {
			return errors.New("MasterDNS requires a forward address and port")
		}
	}
	for _, server := range jsonvalue.ListAny(settings["dns_upstreams"]) {
		host, _, err := net.SplitHostPort(jsonvalue.String(server))
		if err != nil || net.ParseIP(host) == nil {
			return errors.New("MasterDNS upstream DNS servers must be IP:port")
		}
	}
	for _, key := range []string{"upload_compression", "download_compression"} {
		for _, item := range jsonvalue.ListAny(settings[key]) {
			if value := jsonvalue.Int(item); value < 0 || value > 3 {
				return errors.New("MasterDNS compression types must be between 0 and 3")
			}
		}
	}
	if sessions := jsonvalue.Int(settings["max_sessions"]); sessions < 0 || sessions > 255 {
		return errors.New("MasterDNS sessions must be between 1 and 255")
	}
	if jsonvalue.Int(settings["max_streams"]) < 0 {
		return errors.New("MasterDNS streams per session must not be negative")
	}
	if level := jsonvalue.String(settings["log_level"]); level != "" && !slices.Contains([]string{"DEBUG", "INFO", "WARN", "ERROR"}, level) {
		return errors.New("MasterDNS log level is not supported")
	}
	seen := map[string]bool{}
	for _, line := range strings.Split(jsonvalue.String(settings["extra_options"]), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		match := masterDNSOptionLine.FindStringSubmatch(line)
		if match == nil || !json.Valid([]byte(match[2])) {
			return fmt.Errorf("MasterDNS extra option %q must look like KEY = value", line)
		}
		if seen[match[1]] || slices.Contains(masterDNSManagedKeys, match[1]) {
			return fmt.Errorf("MasterDNS extra option %s is duplicated or managed by another field", match[1])
		}
		seen[match[1]] = true
	}
	return nil
}

func countMasterDNSInbounds(config map[string]any) int {
	count := 0
	for _, inbound := range listOfMaps(config["inbounds"]) {
		if isMasterDNSInbound(inbound) {
			count++
		}
	}
	return count
}

func validateMasterDNSPlacement(targetID string, config map[string]any) error {
	count := countMasterDNSInbounds(config)
	if count == 0 {
		return nil
	}
	if targetID == MasterTargetID {
		return fmt.Errorf("invalid inbound: MasterDNS cannot be added to the default configuration, select a single node")
	}
	if count > 1 {
		return fmt.Errorf("invalid inbound: only one MasterDNS inbound is allowed per node")
	}
	return nil
}

func validateMasterDNSTargets(inbound map[string]any, targetIDs []string) error {
	if !isMasterDNSInbound(inbound) {
		return nil
	}
	if len(targetIDs) != 1 || targetIDs[0] == MasterTargetID {
		return fmt.Errorf("%w: MasterDNS must be assigned to exactly one node, not the default configuration", ErrInvalidInbound)
	}
	return nil
}
