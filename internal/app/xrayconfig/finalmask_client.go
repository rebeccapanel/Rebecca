package xrayconfig

// UpgradeXDNSClientSettings converts legacy names and resolvers independently.
// A host can supply current resolvers for an inbound still using domain strings.
func UpgradeXDNSClientSettings(settings map[string]any) {
	domains, _ := legacyXDNSStrings(settings["domains"])
	resolvers, _ := legacyXDNSStrings(settings["resolvers"])
	if len(domains) > 0 {
		if converted, ok := legacyXDNSServerDomains(domains, true); ok {
			settings["domains"] = converted
		}
	} else if settings["domains"] == nil && len(resolvers) > 0 {
		if converted, ok := legacyXDNSClientDomains(resolvers, true); ok {
			settings["domains"] = converted
		}
	}
	if len(resolvers) > 0 {
		if converted, ok := legacyXDNSResolvers(resolvers, true); ok {
			settings["resolvers"] = converted
		}
	}
}
