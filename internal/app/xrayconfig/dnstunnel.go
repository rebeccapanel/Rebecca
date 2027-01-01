package xrayconfig

import (
	"fmt"

	"github.com/rebeccapanel/rebecca/internal/app/jsonvalue"
)

func isDNSTunnelProtocol(protocol string) bool {
	protocol = normalizeProxyProtocol(protocol)
	return protocol == MasterDNSProtocol || protocol == VayDNSProtocol || protocol == DNSTTProtocol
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

func validateDNSTunnelPlacement(targetID string, config map[string]any) error {
	count := countDNSTunnelInbounds(config)
	if count == 0 {
		return nil
	}
	if targetID == MasterTargetID {
		return fmt.Errorf("invalid inbound: a DNS tunnel cannot be added to the default configuration, select a single node")
	}
	if count > 1 {
		return fmt.Errorf("invalid inbound: only one DNS tunnel inbound is allowed per node")
	}
	return nil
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
