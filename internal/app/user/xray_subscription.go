package user

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/rebeccapanel/rebecca/internal/app/jsonvalue"
	"github.com/rebeccapanel/rebecca/internal/app/xrayconfig"
)

type xraySubscriptionRenderer struct {
	templateName  string
	template      map[string]any
	muxTemplate   string
	muxReadFailed bool
	current       bool
}

func (s Service) xraySubscription(ctx context.Context, adminID *int64, client SubscriptionClientConfig, links ConfigLinksResponse) (string, error) {
	key := jsonvalue.FirstNonEmpty(client.TemplateKey, "v2ray_subscription_template")
	renderer := xraySubscriptionRenderer{
		templateName: key,
		current:      client.Format == "xray-json" || (client.AutoCurrent && configLinksRequireCurrentFinalMask(links)),
	}
	var content string
	if s.templates != nil {
		template, err := s.templates.ReadTemplateContent(ctx, key, adminID)
		if err != nil && len(links.composites) > 0 {
			// A default template could bypass the admin's routing exceptions.
			return "", fmt.Errorf("cannot read template %q for composite host %q", key, links.composites[0].group.Name)
		}
		if err == nil {
			content = template.Content
			renderer.templateName = jsonvalue.FirstNonEmpty(template.TemplateName, key)
		}
		mux, err := s.templates.ReadTemplateContent(ctx, "mux_template", adminID)
		renderer.muxReadFailed = err != nil
		if err == nil {
			renderer.muxTemplate = mux.Content
		}
	}
	// The service has already applied the display order, including reverse.
	return renderer.render(links, content, false)
}

func (r xraySubscriptionRenderer) render(links ConfigLinksResponse, content string, reverse bool) (string, error) {
	r.template = defaultV2RayClientConfig()
	if strings.TrimSpace(content) != "" {
		var custom map[string]any
		err := json.Unmarshal([]byte(content), &custom)
		if err == nil && custom == nil {
			err = fmt.Errorf("expected a JSON object")
		}
		// Resolve aliases before applying defaults, so e.g. Routing replaces
		// the default routing object just like its canonical spelling.
		if err == nil && len(links.composites) > 0 {
			err = compositeTemplateFields(custom)
		}
		if err != nil {
			if len(links.composites) > 0 {
				return "", fmt.Errorf("invalid template %q for composite host %q: %w", r.templateName, links.composites[0].group.Name, err)
			}
			return "", fmt.Errorf("invalid v2ray subscription template: %w", err)
		}
		maps.Copy(r.template, custom)
	}

	// Positions count visible links, including links not convertible to Xray.
	// The final position also serves groups with no standalone links.
	groups := links.composites
	configs := make([]map[string]any, 0, max(len(links.Links), len(groups)))
	for i := 0; i <= len(links.Links); i++ {
		for len(groups) > 0 && groups[0].before == i {
			profile, err := r.composite(groups[0])
			if err != nil {
				return "", fmt.Errorf("composite host %q with template %q: %w", groups[0].group.Name, r.templateName, err)
			}
			configs = append(configs, profile)
			groups = groups[1:]
		}
		if i == len(links.Links) {
			break
		}
		var metadata *ConfigLinkMetadata
		if i < len(links.Metadata) {
			metadata = &links.Metadata[i]
		}
		remark, outbound, err := r.outbound(i, links.Links[i], metadata)
		if err != nil {
			return "", err
		}
		if outbound != nil {
			configs = append(configs, singleXrayProfile(cloneJSONMap(r.template), remark, outbound))
		}
	}
	if r.current {
		for i, config := range configs {
			configs[i], _ = xrayconfig.NormalizePayloadForXrayVersion(config, "26.9.9")
		}
	}
	if reverse {
		slices.Reverse(configs)
	}
	return marshalPretty(configs)
}

func singleXrayProfile(config map[string]any, remark string, outbound map[string]any) map[string]any {
	config["remarks"] = remark
	config["outbounds"] = append([]any{outbound}, jsonvalue.ListAny(config["outbounds"])...)
	return config
}

func (r xraySubscriptionRenderer) composite(profile compositeConfigLinks) (map[string]any, error) {
	routes := make([]xrayCompositeRoute, 0, len(profile.routes))
	for i, route := range profile.routes {
		_, outbound, err := r.outbound(i, route.link, &route.metadata)
		if err != nil {
			return nil, fmt.Errorf("member %d: %w", route.metadata.hostID, err)
		}
		if outbound == nil {
			return nil, fmt.Errorf("member %d has no Xray outbound", route.metadata.hostID)
		}
		// Vision ignores the host's mux flag. Only fail if this member
		// actually needs the template, leaving standalone defaults intact.
		if r.muxReadFailed && route.metadata.usesMuxTemplate(outbound) {
			return nil, fmt.Errorf("member %d: cannot read mux_template", route.metadata.hostID)
		}
		routes = append(routes, xrayCompositeRoute{hostID: route.metadata.hostID, outbound: outbound})
	}
	config := cloneJSONMap(r.template)
	if len(routes) == 1 {
		if err := validateSingleCompositeRouting(config, r.current); err != nil {
			return nil, err
		}
		return singleXrayProfile(config, profile.group.Name, routes[0].outbound), nil
	}
	return buildXrayCompositeProfileForDialect(config, profile.group, routes, r.current)
}

// Use identical protocol, dialect and metadata checks for group members and
// standalone outbounds. Unknown standalone schemes belong to other clients.
func (r xraySubscriptionRenderer) outbound(i int, link string, metadata *ConfigLinkMetadata) (string, map[string]any, error) {
	current := r.current
	parsed, parseErr := parseSubscriptionShareURL(link)
	scheme, knownScheme := supportedSubscriptionScheme(link, parsed)
	if parseErr != nil && knownScheme {
		return "", nil, subscriptionLinkConversionError("Xray JSON", i, scheme, parseErr)
	}
	if parseErr == nil && (parsed.Scheme == "hysteria2" || parsed.Scheme == "hy2") {
		if obfs := parsed.Query().Get("obfs"); !current && strings.EqualFold(obfs, "gecko") {
			return "", nil, fmt.Errorf("generic Xray JSON targets stable v26.3.27 and cannot represent Hysteria 2 Gecko introduced in 26.6.1; use raw, Mihomo, sing-box, or xray-json output")
		} else if obfs != "" && ((!current && obfs != "salamander") || (current && !strings.EqualFold(obfs, "salamander") && !strings.EqualFold(obfs, "gecko"))) {
			return "", nil, fmt.Errorf("Xray JSON cannot safely represent Hysteria 2 obfs %q from a standard URI", obfs)
		}
	}
	if err := xrayJSONMKCPCompatibilityError(link, parsed, current); err != nil {
		return "", nil, err
	}
	if err := xrayJSONFinalMaskCompatibilityError(link, parsed, current); err != nil {
		return "", nil, err
	}
	if err := xrayJSONTLSCompatibilityError(link, parsed); err != nil {
		return "", nil, err
	}
	remark, outbound, ok := v2rayOutboundFromShareLinkForDialect(link, current)
	if !ok {
		if knownScheme {
			return "", nil, subscriptionLinkConversionError("Xray JSON", i, scheme, nil)
		}
		return "", nil, nil
	}
	if metadata != nil {
		if err := applyV2RayConfigLinkMetadata(outbound, *metadata, r.muxTemplate, parseErr == nil && shareLinkHasFinalMask(link, parsed), current); err != nil {
			return "", nil, err
		}
	}
	if err := prepareV2RayOutboundFinalMask(outbound, current); err != nil {
		return "", nil, err
	}
	return remark, outbound, nil
}
