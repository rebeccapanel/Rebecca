package xrayconfig

import (
	"fmt"
	"strings"

	"github.com/rebeccapanel/rebecca/internal/app/jsonvalue"
)

func IsDNSTunnelProtocol(protocol string) bool { return isDNSTunnelProtocol(protocol) }

func isDNSTunnelProtocol(protocol string) bool {
	switch normalizeProxyProtocol(protocol) {
	case MasterDNSProtocol, CottenDNSProtocol, VayDNSProtocol, DNSTTProtocol, SlipstreamProtocol, SoarProtocol:
		return true
	}
	return false
}

func countDNSTunnelInbounds(config map[string]any) int {
	count := 0
	for _, inbound := range listOfMaps(config["inbounds"]) {
		if isDNSTunnelProtocol(jsonvalue.String(inbound["protocol"])) {
			count++
		}
	}
	return count
}

func validateDNSTunnelConflicts(config map[string]any) error {
	domains := map[string]string{}
	fallback := ""
	for _, inbound := range listOfMaps(config["inbounds"]) {
		protocol := normalizeProxyProtocol(jsonvalue.String(inbound["protocol"]))
		if !isDNSTunnelProtocol(protocol) {
			continue
		}
		tag := jsonvalue.String(inbound["tag"])
		settings := mapValue(inbound["settings"])
		for _, domain := range strings.Split(strings.ToLower(jsonvalue.String(settings["domain"])), ",") {
			domain = strings.TrimSuffix(strings.TrimSpace(domain), ".")
			if domain == "" {
				continue
			}
			if owner, exists := domains[domain]; exists {
				return fmt.Errorf("invalid inbound %q: domain %s is already used by DNS tunnel %q on this node", tag, domain, owner)
			}
			domains[domain] = tag
		}
		if (protocol == VayDNSProtocol || protocol == SlipstreamProtocol) && strings.TrimSpace(jsonvalue.String(settings["fallback"])) != "" {
			if fallback != "" {
				return fmt.Errorf("invalid inbound %q: only one DNS tunnel per node can set a fallback, %q already does", tag, fallback)
			}
			fallback = tag
		}
	}
	return nil
}

func validateDNSTunnelPlacement(targetID string, config map[string]any) error {
	if countDNSTunnelInbounds(config) == 0 {
		return nil
	}
	if targetID == MasterTargetID {
		return fmt.Errorf("invalid inbound: a DNS tunnel cannot be added to the default configuration, select a single node")
	}
	if err := validateDNSTunnelXrayInbounds(config); err != nil {
		return err
	}
	return validateDNSTunnelConflicts(config)
}

func validateDNSTunnelTargets(inbound map[string]any, targetIDs []string) error {
	if !isDNSTunnelProtocol(jsonvalue.String(inbound["protocol"])) {
		return nil
	}
	if len(targetIDs) != 1 || targetIDs[0] == MasterTargetID {
		return fmt.Errorf("%w: a DNS tunnel must be assigned to exactly one node, not the default configuration", ErrInvalidInbound)
	}
	return nil
}
