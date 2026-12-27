package user

import (
	"fmt"
	"maps"
	"net/netip"
	"reflect"
	"regexp"
	"slices"
	"strings"

	"github.com/google/uuid"

	"github.com/rebeccapanel/rebecca/internal/app/jsonvalue"
	"github.com/rebeccapanel/rebecca/internal/app/xrayconfig"
)

func finalMaskType(layer map[string]any) string {
	return strings.ToLower(strings.TrimSpace(jsonvalue.String(layer["type"])))
}

func finalMaskFirstUDP(kind string) bool {
	return kind == "udphop" || kind == "xicmp" || kind == "realm"
}

func finalMaskFields(source map[string]any, keys ...string) map[string]any {
	result := make(map[string]any)
	for _, key := range keys {
		if value, ok := source[key]; ok {
			result[key] = value
		}
	}
	return result
}

// SanitizeInboundFinalMask returns only the facts the host form needs to
// identify inherited layers. Passwords, signed profiles and rendezvous URLs
// are resolved for the outbound separately.
func SanitizeInboundFinalMask(mask map[string]any) map[string]any {
	result := map[string]any{}
	for _, family := range []string{"tcp", "udp"} {
		var layers []any
		for _, layer := range listOfMaps(mask[family]) {
			kind := finalMaskType(layer)
			if kind == "filter" || kind == "proxy-protocol" || kind == "turn" {
				continue
			}
			layers = append(layers, map[string]any{"type": kind})
		}
		if len(layers) > 0 {
			result[family] = layers
		}
	}
	return result
}

// sanitizeInboundFinalMask is the client projection for subscriptions, never
// the inbound editor or the host form. Deep-copy before removing server data.
func sanitizeInboundFinalMask(mask map[string]any) map[string]any {
	result := finalMaskFields(cloneJSONMap(mask), "tcp", "udp", "quicParams")
	for _, family := range []string{"tcp", "udp"} {
		var layers []any
		for _, layer := range listOfMaps(result[family]) {
			kind := finalMaskType(layer)
			settings := mapValue(layer["settings"])
			switch kind {
			case "filter", "proxy-protocol", "turn":
				continue
			case "xmc":
				settings = clientXMCSettings(settings)
			case "header-custom":
				settings = finalMaskFields(settings, "clients", "servers", "mode", "client", "server")
			case "noise":
				settings = finalMaskFields(settings, "reset", "noise")
			case "salamander":
				settings = finalMaskFields(settings, "password", "packetSize")
			case "udphop":
				settings = finalMaskFields(settings, "mode", "interval", "remoteIPs", "remotePorts")
			case "xdns":
				settings = finalMaskFields(settings, "domains", "resolvers", "extraPoll")
				xrayconfig.UpgradeXDNSClientSettings(settings)
			case "realm":
				settings = finalMaskFields(settings, "url", "stunServers", "tlsConfig", "ipMode", "portMapping")
			case "xicmp":
				settings = finalMaskFields(settings, "dgram", "ips")
			}
			clean := map[string]any{"type": kind}
			if layer["settings"] != nil {
				clean["settings"] = settings
			}
			layers = append(layers, clean)
		}
		if len(layers) > 0 {
			result[family] = layers
		} else {
			delete(result, family)
		}
	}
	stripFinalMaskServerSecrets(result)
	return result
}

func clientXMCSettings(settings map[string]any) map[string]any {
	result := finalMaskFields(settings, "hostname", "dataChannel", "paddingChannel", "noPadding", "protocolVersion")
	if settings["paddings"] != nil {
		paddings := []any{}
		for _, turn := range listOfMaps(settings["paddings"]) {
			paddings = append(paddings, finalMaskFields(turn, "length", "direction", "delay"))
		}
		result["paddings"] = paddings
	}
	// The panel has no source of a user's external account credentials. Never
	// export the server's account or its ignored password in Yggdrasil mode.
	for key, value := range settings {
		if strings.EqualFold(key, "yggdrasil") && value != nil {
			return result
		}
	}
	if password, ok := settings["password"].(string); ok {
		result["password"] = password
	}
	var profiles []any
	for _, profile := range listOfMaps(settings["profiles"]) {
		profiles = append(profiles, finalMaskFields(profile, "username", "uuid", "texturesValue", "texturesSignature"))
	}
	if len(profiles) > 0 {
		result["profiles"] = profiles
	}
	return result
}

func stripFinalMaskServerSecrets(value any) {
	switch item := value.(type) {
	case map[string]any:
		for key, child := range item {
			switch strings.ToLower(key) {
			case "tlsconfig":
				// Do not pass server paths, key material, extension objects or
				// credentials through nested Realm and XDNS TLS settings.
				tls := finalMaskFields(mapValue(child), "serverName", "alpn", "verifyPeerCertByName", "pinnedPeerCertSha256",
					"minVersion", "maxVersion", "cipherSuites", "fingerprint", "echConfigList", "curvePreferences",
					"disableSystemRoot", "enableSessionResumption", "useSystemCA", "allowInsecure", "certificates")
				if certs, exists := tls["certificates"]; exists {
					var public []any
					for _, cert := range listOfMaps(certs) {
						if cert["certificate"] != nil {
							public = append(public, finalMaskFields(cert, "certificate", "usage"))
						}
					}
					if len(public) > 0 {
						tls["certificates"] = public
					} else {
						delete(tls, "certificates")
					}
				}
				item[key] = tls
			case "echserverkeys", "keyfile", "key", "certificatefile", "masterkeylog", "rejectunknownsni",
				"disablestatelessreset", "blockedsourceips", "allowedsourceips", "rsaprivatekey", "privatekey", "yggdrasil":
				delete(item, key)
			default:
				stripFinalMaskServerSecrets(child)
			}
		}
	case []any:
		for _, child := range item {
			stripFinalMaskServerSecrets(child)
		}
	}
}

// A host can supply these settings on top of a matching layer. The order and
// wire format of the inherited layers always come from the inbound.
var hostLayerFields = map[string][]string{
	"xmc":   {"hostname"},
	"xdns":  {"resolvers", "extraPoll"},
	"realm": {"stunServers", "tlsConfig", "ipMode", "portMapping"},
	"xicmp": {"ips", "dgram"},
}

func mergeHostFinalMask(inherited any, override map[string]any) map[string]any {
	merged, _ := combineFinalMasks(mapValue(inherited), override)
	return merged
}

func combineFinalMasks(inherited, override map[string]any) (map[string]any, error) {
	merged := sanitizeInboundFinalMask(inherited)
	host := sanitizeInboundFinalMask(override)
	var invalid error
	if quic := mapValue(host["quicParams"]); len(quic) > 0 {
		params := mapValue(merged["quicParams"])
		maps.Copy(params, quic)
		merged["quicParams"] = params
	}
	for _, family := range []string{"tcp", "udp"} {
		layers := jsonvalue.ListAny(merged[family])
		indexes := map[string][]int{}
		for i, item := range layers {
			kind := finalMaskType(mapValue(item))
			indexes[kind] = append(indexes[kind], i)
		}
		var leading, extra []any
		lastShared := -1
		for _, item := range listOfMaps(host[family]) {
			kind := finalMaskType(item)
			if positions, exists := indexes[kind]; exists {
				if len(positions) == 0 {
					invalid = fmt.Errorf("FinalMask %s cannot duplicate an inherited layer", kind)
					continue
				}
				indexes[kind] = positions[1:]
				base := mapValue(layers[positions[0]])
				if kind == "fragment" || kind == "noise" || kind == "udphop" {
					layers[positions[0]] = item
					continue
				}
				if positions[0] < lastShared {
					invalid = fmt.Errorf("FinalMask %s layer order must match the inbound", family)
				}
				lastShared = positions[0]
				settings := mapValue(base["settings"])
				for key, value := range mapValue(item["settings"]) {
					if slices.Contains(hostLayerFields[kind], key) {
						settings[key] = value
					} else if !reflect.DeepEqual(settings[key], value) {
						invalid = fmt.Errorf("FinalMask %s.%s must be inherited from the inbound", kind, key)
					}
				}
				base["settings"] = settings
				continue
			}
			if kind == "xmc" {
				invalid = fmt.Errorf("FinalMask xmc requires a matching inbound layer")
				continue
			}
			if family == "udp" && finalMaskFirstUDP(kind) {
				if len(leading) > 0 || (len(layers) > 0 && finalMaskFirstUDP(finalMaskType(mapValue(layers[0])))) {
					invalid = fmt.Errorf("FinalMask %s conflicts with another first UDP layer", kind)
					continue
				}
				leading = append(leading, item)
			} else {
				extra = append(extra, item)
			}
		}
		index := len(layers)
		if family == "udp" && index > 0 && finalMaskType(mapValue(layers[index-1])) == "sudoku" {
			index--
		}
		layers = slices.Insert(layers, index, extra...)
		layers = append(leading, layers...)
		if len(layers) > 0 {
			merged[family] = layers
		}
	}
	for i, layer := range listOfMaps(merged["udp"]) {
		kind := finalMaskType(layer)
		if !finalMaskFirstUDP(kind) {
			continue
		}
		params := mapValue(merged["quicParams"])
		if i != 0 || (kind != "udphop" && jsonvalue.String(mapValue(params["udpHop"])["ports"]) != "") {
			invalid = fmt.Errorf("FinalMask %s requires the first UDP layer and cannot share it with another socket layer", kind)
		}
		if kind == "udphop" {
			delete(params, "udpHop")
			if len(params) == 0 {
				delete(merged, "quicParams")
			}
		}
	}
	return merged, invalid
}

var xmcUsername = regexp.MustCompile("^[A-Za-z0-9_]{3,16}$")

func validateClientXMC(settings map[string]any) error {
	password, _ := settings["password"].(string)
	profiles := listOfMaps(settings["profiles"])
	if len(password) == 0 || len(password) > 113 || len(profiles) == 0 {
		return fmt.Errorf("FinalMask xmc requires shared password authentication and signed inbound profiles")
	}
	for _, profile := range profiles {
		username, _ := profile["username"].(string)
		id, _ := profile["uuid"].(string)
		texture, _ := profile["texturesValue"].(string)
		signature, _ := profile["texturesSignature"].(string)
		if _, err := uuid.Parse(id); err != nil || !xmcUsername.MatchString(username) || texture == "" || signature == "" {
			return fmt.Errorf("FinalMask xmc has an invalid inbound profile")
		}
	}
	return nil
}

// ValidateHostFinalMaskForInbound validates the effective stack, including
// dependencies that cannot be checked using the host payload in isolation.
func ValidateHostFinalMaskForInbound(inbound ResolvedInbound, host Host) error {
	inherited := mapValue(inbound["finalmask"])
	if len(inherited) == 0 && len(host.FinalMask) == 0 {
		return nil
	}
	if len(host.FinalMask) > 0 {
		clean := cloneJSONMap(host.FinalMask)
		stripFinalMaskServerSecrets(clean)
		if !reflect.DeepEqual(clean, cloneJSONMap(host.FinalMask)) {
			return fmt.Errorf("FinalMask contains server-only or unsupported settings")
		}
	}
	merged, err := combineFinalMasks(inherited, host.FinalMask)
	if err != nil {
		return err
	}
	if err := validateFinalMaskTransport(inbound, host); err != nil {
		return err
	}
	for _, family := range []string{"tcp", "udp"} {
		for _, layer := range listOfMaps(merged[family]) {
			settings := mapValue(layer["settings"])
			switch finalMaskType(layer) {
			case "xmc":
				if err := validateClientXMC(settings); err != nil {
					return err
				}
			case "xdns":
				if len(listOfMaps(settings["domains"])) == 0 || len(listOfMaps(settings["resolvers"])) == 0 {
					return fmt.Errorf("FinalMask xdns requires domains and client resolvers")
				}
			case "realm":
				if settings["url"] == nil || settings["stunServers"] == nil {
					return fmt.Errorf("FinalMask realm requires a URL and STUN servers")
				}
			case "xicmp":
				for _, address := range append([]string{host.Address}, host.AddressOptions...) {
					if _, err := netip.ParseAddr(strings.Trim(address, "[]")); address != "" && err != nil && len(jsonvalue.ListAny(settings["ips"])) == 0 {
						return fmt.Errorf("FinalMask xicmp requires ips for a domain destination")
					}
				}
			}
		}
	}
	return nil
}

func finalMaskUsesQUIC(network, security, alpn string) bool {
	protocols := strings.FieldsFunc(alpn, func(r rune) bool { return r == ',' || r == ' ' })
	switch network {
	case "masque":
		return !slices.Contains(protocols, "h2") || slices.Contains(protocols, "h3")
	case "hysteria":
		return true
	case "xhttp", "splithttp":
		return security == "tls" && len(protocols) == 1 && protocols[0] == "h3"
	}
	return false
}

// A server QUIC tuning field is not necessarily read by the matching dialer.
func projectClientQUIC(inbound ResolvedInbound) {
	mask := mapValue(inbound["finalmask"])
	params := mapValue(mask["quicParams"])
	network := normalizeNetwork(jsonvalue.String(inbound["network"]))
	switch network {
	case "masque", "xhttp", "splithttp":
		if !finalMaskUsesQUIC(network, jsonvalue.String(inbound["tls"]), joinStringList(inbound["alpn"])) {
			delete(mask, "quicParams")
			return
		}
		delete(params, "brutalDown")
		if network == "masque" {
			delete(params, "disableChromeParrot")
			delete(params, "maxIncomingStreams")
		}
	case "hysteria":
		delete(params, "maxIncomingStreams")
	}
	if len(params) == 0 {
		delete(mask, "quicParams")
	}
}

func validateFinalMaskTransport(inbound ResolvedInbound, host Host) error {
	network := normalizeNetwork(jsonvalue.String(inbound["network"]))
	security := jsonvalue.FirstNonEmpty(normalizedHostSecurity(host.Security), inbound["tls"])
	alpn := jsonvalue.FirstNonEmpty(nonDefaultHostText(host.ALPN), joinStringList(inbound["alpn"]))
	quic := finalMaskUsesQUIC(network, security, alpn)
	udpTransport := quic || network == "kcp" || network == "mkcp"
	native := strings.ToLower(jsonvalue.String(mapValue(inbound["settings"])["network"]))
	shadowsocks := normalizeProxyProtocol(jsonvalue.String(inbound["protocol"])) == "shadowsocks"
	udp := udpTransport || (shadowsocks && strings.Contains(native, "udp"))
	tcp := !udpTransport && !(shadowsocks && native == "udp")
	if (!tcp && len(listOfMaps(host.FinalMask["tcp"])) > 0) || (!udp && len(listOfMaps(host.FinalMask["udp"])) > 0) {
		return fmt.Errorf("FinalMask layers are incompatible with the selected transport")
	}
	params := mapValue(host.FinalMask["quicParams"])
	if len(params) > 0 && !quic {
		return fmt.Errorf("FinalMask quicParams require a QUIC transport")
	}
	if network != "hysteria" && (strings.EqualFold(jsonvalue.String(params["congestion"]), "brutal") || params["brutalDown"] != nil) {
		return fmt.Errorf("FinalMask negotiated brutal and brutalDown require Hysteria")
	}
	if network == "masque" && params["disableChromeParrot"] != nil {
		return fmt.Errorf("FinalMask disableChromeParrot is not supported on MASQUE")
	}
	if network != "xhttp" && network != "splithttp" && params["maxIncomingStreams"] != nil {
		return fmt.Errorf("FinalMask maxIncomingStreams requires XHTTP over HTTP/3")
	}
	return nil
}
