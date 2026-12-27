package api

import (
	"fmt"
	"math"
	"net/netip"
	"net/url"
	"strings"

	"golang.org/x/net/idna"
)

func validateFinalMaskUDPHopLayer(settings map[string]any) error {
	if err := validateFinalMaskKeys(settings, "udphop settings", "mode", "interval", "remoteIPs", "remotePorts"); err != nil {
		return err
	}
	mode, _ := settings["mode"].(string)
	for _, item := range strings.Split(strings.ToLower(mode), ",") {
		switch item {
		case "intervallocal", "intervalremote", "perconnremote":
		default:
			return fmt.Errorf("invalid udphop mode")
		}
	}
	if raw, exists := settings["remoteIPs"]; exists {
		ips, err := finalMaskStringList(raw, "udphop remoteIPs")
		if err != nil {
			return err
		}
		for _, ip := range ips {
			if _, err := netip.ParseAddr(ip); err != nil {
				if _, err := netip.ParsePrefix(ip); err != nil {
					return fmt.Errorf("invalid udphop IP address or prefix")
				}
			}
		}
	}
	hop := map[string]any{}
	if ports, exists := settings["remotePorts"]; exists {
		hop["ports"] = ports
	}
	if interval, exists := settings["interval"]; exists {
		hop["interval"] = interval
	}
	return validateFinalMaskUDPHop(hop)
}

func validateFinalMaskRealmOptions(settings map[string]any) error {
	if raw, exists := settings["ipMode"]; exists {
		mode, ok := raw.(string)
		mode = strings.ToLower(mode)
		if !ok || (mode != "" && mode != "dual" && mode != "v4" && mode != "v6") {
			return fmt.Errorf("realm ipMode must be dual, v4 or v6")
		}
	}
	raw, exists := settings["portMapping"]
	if !exists {
		return nil
	}
	mapping, ok := raw.(map[string]any)
	if !ok {
		return fmt.Errorf("realm portMapping must be an object")
	}
	if err := validateFinalMaskKeys(mapping, "realm portMapping", "enabled", "timeout", "lifetime"); err != nil {
		return err
	}
	if raw, exists := mapping["enabled"]; exists {
		if _, ok := raw.(bool); !ok {
			return fmt.Errorf("realm portMapping.enabled must be a boolean")
		}
	}
	for _, key := range []string{"timeout", "lifetime"} {
		if raw, exists := mapping[key]; exists {
			if n, ok := finalMaskInt64(raw); !ok || n < 0 || n > math.MaxInt64/1_000_000_000 {
				return fmt.Errorf("realm portMapping.%s must be a non-negative number of whole seconds", key)
			}
		}
	}
	return nil
}

func validateFinalMaskXDNSObjects(settings map[string]any) error {
	if raw, exists := settings["domains"]; exists {
		domains, ok := finalMaskList(raw)
		if !ok || len(domains) == 0 {
			return fmt.Errorf("xdns domains must be a non-empty array")
		}
		for _, item := range domains {
			domain, ok := item.(map[string]any)
			if !ok {
				return fmt.Errorf("xdns domains must contain objects")
			}
			if err := validateFinalMaskXDNSDomain(domain); err != nil {
				return err
			}
		}
	}
	resolvers, ok := finalMaskList(settings["resolvers"])
	if !ok || len(resolvers) == 0 {
		return fmt.Errorf("xdns requires resolvers in host client configs")
	}
	for _, item := range resolvers {
		resolver, ok := item.(map[string]any)
		if !ok {
			return fmt.Errorf("xdns resolvers must contain objects")
		}
		if err := validateFinalMaskKeys(resolver, "xdns resolver", "addrs", "worker", "tlsConfig", "quicConfig"); err != nil {
			return err
		}
		addrs, err := finalMaskStringList(resolver["addrs"], "xdns resolver addrs")
		if err != nil || len(addrs) == 0 {
			return fmt.Errorf("xdns resolver requires addrs")
		}
		for _, addr := range addrs {
			if !strings.Contains(addr, "://") {
				addr = "udp://" + addr
			}
			parsed, err := url.Parse(addr)
			if err != nil || parsed.Hostname() == "" || (parsed.Port() != "" && !validFinalMaskPort(parsed.Port())) ||
				(parsed.Scheme != "udp" && parsed.Scheme != "tcp" && parsed.Scheme != "https") {
				return fmt.Errorf("invalid xdns resolver address")
			}
			if parsed.Scheme == "https" && resolver["tlsConfig"] == nil {
				return fmt.Errorf("xdns HTTPS resolvers require tlsConfig")
			}
		}
		if raw, exists := resolver["worker"]; exists {
			if n, ok := finalMaskInt64(raw); !ok || n < 0 || n > math.MaxInt32 {
				return fmt.Errorf("xdns worker must be a non-negative int32")
			}
		}
		if err := validateRealmTLSSettings(resolver); err != nil {
			return fmt.Errorf("xdns resolver: %w", err)
		}
		if raw, exists := resolver["quicConfig"]; exists {
			config, ok := raw.(map[string]any)
			if !ok {
				return fmt.Errorf("xdns quicConfig must be an object")
			}
			congestion, _ := config["congestion"].(string)
			if _, hop := config["udpHop"]; hop || strings.EqualFold(congestion, "brutal") {
				return fmt.Errorf("xdns quicConfig does not support UDP hop or negotiated brutal")
			}
			if err := validateHostFinalMaskQUIC(config); err != nil {
				return fmt.Errorf("xdns quicConfig: %w", err)
			}
		}
	}
	return nil
}

func validateFinalMaskXDNSDomain(domain map[string]any) error {
	if err := validateFinalMaskKeys(domain, "xdns domain", "names", "types", "lenLimit", "labelLimit", "edns0", "alphabet"); err != nil {
		return err
	}
	names, err := finalMaskStringList(domain["names"], "xdns domain names")
	if err != nil || len(names) == 0 {
		return fmt.Errorf("xdns domain requires names")
	}
	limits := map[string]int64{"lenLimit": 255, "labelLimit": 63, "edns0": 4096}
	for key, maxValue := range limits {
		if raw, exists := domain[key]; exists {
			n, ok := finalMaskInt64(raw)
			if !ok || n < 0 || n > maxValue || (key == "edns0" && n != 0 && n < 512) {
				return fmt.Errorf("invalid xdns %s", key)
			}
			if n != 0 {
				limits[key] = n
			}
		}
	}
	for _, name := range names {
		ascii, err := idna.ToASCII(name)
		if err != nil || strings.Contains(ascii, ":") || validateFinalMaskDomainSpec(ascii, false) != nil {
			return fmt.Errorf("invalid xdns domain name")
		}
		// NewDomain needs enough space for at least 17 bytes of unpadded base32 data.
		free := limits["lenLimit"] - int64(len(strings.TrimSuffix(ascii, "."))) - 2
		label := limits["labelLimit"]
		space := free / (label + 1) * label
		if rest := free % (label + 1); rest > 1 {
			space += rest - 1
		}
		if space < 28 {
			return fmt.Errorf("xdns domain exceeds available label space")
		}
	}
	if raw, exists := domain["types"]; exists {
		types, ok := finalMaskList(raw)
		if !ok {
			return fmt.Errorf("xdns types must be an array")
		}
		for _, item := range types {
			n, ok := finalMaskInt64(item)
			if !ok || (n != 1 && n != 5 && n != 16 && n != 28) {
				return fmt.Errorf("invalid xdns record type")
			}
		}
	}
	if raw, exists := domain["alphabet"]; exists {
		alphabet, ok := raw.(string)
		if !ok || (alphabet != "" && len(alphabet) != 32) {
			return fmt.Errorf("xdns alphabet must be 32 unique letters or digits")
		}
		alphabet = strings.ToLower(alphabet)
		for index, c := range alphabet {
			if !((c >= 'a' && c <= 'z') || (c >= '0' && c <= '9')) || strings.ContainsRune(alphabet[:index], c) {
				return fmt.Errorf("invalid xdns alphabet")
			}
		}
	}
	return nil
}
