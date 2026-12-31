package user

import (
	"fmt"
	"strings"

	"github.com/rebeccapanel/rebecca/internal/app/compositehost"
	"github.com/rebeccapanel/rebecca/internal/app/jsonvalue"
)

// A source exists only after service, admin, inbound and credential filtering.
// It is local to this request. All groups share the same ordinary selection.
type hostLinkSource struct {
	target       configLinkTarget
	host         Host
	inbound      ResolvedInbound
	settings     map[string]any
	variables    map[string]string
	wildcardSalt string
	inherited    []configRoute
}

func (s *hostLinkSource) build(selection *compositehost.Pair) ([]configRoute, error) {
	host := s.host
	if selection != nil {
		// Pin the raw options on a copy before variable/wildcard expansion.
		// Leave the Host header options intact for SNI pairing and overrides.
		host.Address, host.AddressOptions = selection.Address, nil
		if selection.SNI != "" {
			host.SNI, host.SNIOptions = &selection.SNI, nil
		}
	}
	remark, address, effective, ok := effectiveInboundForHost(s.wildcardSalt, s.variables, s.inbound, host)
	if !ok {
		return nil, nil
	}
	// VMess encodes the address inside its payload. Remember the resolved
	// value's placeholder status without rotating again or changing the link.
	placeholder := strings.EqualFold(address, "x")
	ports := inboundLinkPorts(effective)
	routes := make([]configRoute, 0, len(ports))
	variants, err := s.vlessVariants(remark, address)
	if err != nil {
		return nil, err
	}
	for _, v := range variants {
		for _, port := range ports {
			remark := v.remark
			if v.routed && len(ports) > 1 {
				remark += fmt.Sprint(" :", port)
			}
			variant := copyInbound(effective)
			variant["port"] = port
			link, err := buildShareLink(s.target, remark, address, variant, v.settings)
			if err != nil {
				return nil, err
			}
			if link != "" {
				metadata := configLinkMetadata(variant)
				metadata.hostID = host.ID
				metadata.routedVLESS = v.routed
				// A hopping URI can start with a different port than this variant.
				if strings.HasPrefix(link, "hysteria2://") {
					metadata.hysteriaPort = jsonvalue.Int(port)
				}
				routes = append(routes, configRoute{link: link, metadata: metadata, placeholder: placeholder})
			}
		}
	}
	return routes, nil
}

func (s *hostLinkSource) memberRoutes(member compositehost.Member, remaining int) ([]configRoute, error) {
	options, err := CompositeHostOptions(s.host, s.inbound)
	if err != nil {
		return nil, err
	}
	selections, err := member.Selections(options)
	if err != nil {
		return nil, err
	}
	// Inherit uses one selection. Check the budget before expanding any ports.
	if options.OutputsPerSelection() > remaining/max(1, len(selections)) {
		return nil, fmt.Errorf("more than %d outbounds after expanding host options", compositehost.MaxOutbounds)
	}
	if member.Mode == compositehost.ModeInherit {
		// A later template can customize one outbound without changing a
		// standalone link or the same host in a different group.
		routes := make([]configRoute, len(s.inherited))
		for i, route := range s.inherited {
			route.metadata.ClientSettings = cloneJSONMap(route.metadata.ClientSettings)
			route.metadata.FinalMask = cloneJSONMap(route.metadata.FinalMask)
			routes[i] = route
		}
		return routes, nil
	}
	routes := make([]configRoute, 0, len(selections))
	for i := range selections {
		variants, err := s.build(&selections[i])
		if err != nil {
			return nil, err
		}
		routes = append(routes, variants...)
	}
	return routes, nil
}

func buildCompositeLinks(groups []compositehost.Group, sources map[int64]*hostLinkSource) ([]compositeConfigLinks, error) {
	result := make([]compositeConfigLinks, 0, len(groups))
	for _, g := range groups {
		profile := compositeConfigLinks{group: g}
		// Display order (including reverse) never changes outbound order.
		for _, member := range g.Members {
			source := sources[member.HostID]
			if source == nil {
				continue
			}
			routes, err := source.memberRoutes(member, compositehost.MaxOutbounds-len(profile.routes))
			if err != nil {
				return nil, fmt.Errorf("%w: group %q host %d: %w", compositehost.ErrInvalid, g.Name, member.HostID, err)
			}
			for _, route := range routes {
				if !route.placeholder && connectableConfigLink(route.link) {
					profile.routes = append(profile.routes, route)
				}
			}
		}
		// An empty profile still controls whether its ordinary links are visible.
		result = append(result, profile)
	}
	return result, nil
}

// A shared host is visible if any of its groups requests it.
type memberVisibility map[int64]bool

func (v memberVisibility) include(group compositehost.Group, xray bool) {
	show := group.OtherClients == compositehost.OtherExpand
	if xray {
		show = group.ShowMembersInXray
	}
	for _, member := range group.Members {
		v[member.HostID] = v[member.HostID] || show
	}
}

func (v memberVisibility) hidden(id int64) bool {
	show, member := v[id]
	return member && !show
}

// forClient selects ordinary links once, in display order. Explicit routes
// stay inside their profile and never replace the host's normal address or SNI.
func (r ConfigLinksResponse) forClient(xray bool) ConfigLinksResponse {
	if len(r.composites) == 0 {
		return connectableConfigLinks(r)
	}
	visible := make(memberVisibility)
	byHost := make(map[int64][]int)
	for i, profile := range r.composites {
		visible.include(profile.group, xray)
		if xray {
			for _, member := range profile.group.Members {
				id := member.HostID
				byHost[id] = append(byHost[id], i)
			}
		}
	}
	result := ConfigLinksResponse{Links: []string{}, Metadata: []ConfigLinkMetadata{}, hasGroups: r.hasGroups}
	placed := make([]bool, len(r.composites))
	place := func(i int) {
		if !placed[i] && len(r.composites[i].routes) > 0 {
			profile := r.composites[i]
			profile.before = len(result.Links)
			result.composites = append(result.composites, profile)
			placed[i] = true
		}
	}
	for i, link := range r.Links {
		metadata := r.Metadata[i]
		// An explicit route can be usable even when the ordinary address
		// rotated to "x". Place its profile at the host's original position.
		for _, index := range byHost[metadata.hostID] {
			place(index)
		}
		if visible.hidden(metadata.hostID) || !connectableConfigLink(link) {
			continue
		}
		result.Links = append(result.Links, link)
		result.Metadata = append(result.Metadata, metadata)
	}
	// A host whose address expanded to an empty value has no ordinary link.
	if xray {
		for i := range r.composites {
			place(i)
		}
	}
	return result
}
