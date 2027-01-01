package xrayconfig

import (
	"encoding/hex"
	"fmt"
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
	domain := strings.ToLower(strings.TrimSpace(jsonvalue.String(settings["domain"])))
	if !isValidPublicHostname(domain) {
		return fmt.Errorf("invalid inbound %q: MasterDNS requires a delegated domain name", tag)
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
