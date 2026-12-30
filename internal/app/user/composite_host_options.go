package user

import (
	"fmt"
	"strings"

	"github.com/rebeccapanel/rebecca/internal/app/compositehost"
	"github.com/rebeccapanel/rebecca/internal/app/jsonvalue"
	"github.com/rebeccapanel/rebecca/internal/app/xrayconfig"
)

// CompositeHostOptions reads the same raw choices as effectiveInboundForHost,
// without rotating them or expanding variables. The resolved inbound already
// includes any public port override. Hysteria port hopping stays within a link.
func CompositeHostOptions(host Host, inbound ResolvedInbound) (compositehost.HostOptions, error) {
	if strings.EqualFold(strings.TrimSpace(host.InboundTag), "info") {
		return compositehost.HostOptions{}, fmt.Errorf("host %d: inbound tag %q is reserved for information", host.ID, host.InboundTag)
	}
	protocol := normalizeProxyProtocol(jsonvalue.String(inbound["protocol"]))
	switch protocol {
	case "vless", "vmess", "trojan", "shadowsocks", "hysteria":
	default:
		return compositehost.HostOptions{}, fmt.Errorf("host %d: protocol %q is unsupported for composite hosts", host.ID, protocol)
	}
	value := inbound["port"]
	if host.Port != nil {
		value = *host.Port
	}
	ports, err := xrayconfig.ParseConfigPortList(value)
	if err != nil {
		return compositehost.HostOptions{}, fmt.Errorf("host %d: %w", host.ID, err)
	}
	options := compositehost.HostOptions{
		Addresses: normalizeHostOptionList(append([]string{host.Address}, host.AddressOptions...)),
		PortCount: len(ports),
	}
	if protocol == "vless" {
		routes, err := parseVLESSRoutes(host.ClientSettings["vlessRoutes"])
		if err != nil {
			return options, err
		}
		options.RouteCount = len(routes)
	}
	security := jsonvalue.FirstNonEmpty(normalizedHostSecurity(host.Security), inbound["tls"])
	if security == "tls" || security == "reality" || protocol == "hysteria" {
		base := hostOverrideList(host.SNI, joinStringList(inbound["sni"]))
		options.SNIs = normalizeHostOptionList(append([]string{base}, host.SNIOptions...))
	}
	return options, nil
}
