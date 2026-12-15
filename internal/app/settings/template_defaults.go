package settings

import (
	"encoding/json"
	"path"
	"strings"

	"github.com/rebeccapanel/rebecca/templates"
)

var templateDefaultNames = map[string]string{
	"clash_subscription_template":   defaultClashSubscriptionTemplate,
	"clash_settings_template":       defaultClashSettingsTemplate,
	"subscription_page_template":    defaultSubscriptionPageTemplate,
	"home_page_template":            defaultHomePageTemplate,
	"v2ray_subscription_template":   defaultV2RaySubscriptionTemplate,
	"v2ray_settings_template":       defaultV2RaySettingsTemplate,
	"happ_subscription_template":    defaultHappSubscriptionTemplate,
	"incy_subscription_template":    defaultIncySubscriptionTemplate,
	"singbox_subscription_template": defaultSingBoxSubscriptionTemplate,
	"singbox_settings_template":     defaultSingBoxSettingsTemplate,
	"mux_template":                  defaultMuxTemplate,
}

const templateDefaultsKey = "template_defaults"

func decodeTemplateDefaults(raw string) map[string]bool {
	flags := map[string]bool{}
	if strings.TrimSpace(raw) == "" {
		return flags
	}
	var decoded map[string]any
	if json.Unmarshal([]byte(raw), &decoded) != nil {
		return flags
	}
	return templateDefaultsFromMap(decoded)
}

func templateDefaultsFromMap(values map[string]any) map[string]bool {
	flags := map[string]bool{}
	for key, value := range values {
		if !templateKeys[key] {
			continue
		}
		if flag, ok := value.(bool); ok {
			flags[key] = flag
		}
	}
	return flags
}

func completeTemplateDefaults(flags map[string]bool) map[string]bool {
	result := make(map[string]bool, len(templateKeys))
	for key := range templateKeys {
		value, ok := flags[key]
		result[key] = !ok || value
	}
	return result
}

func embeddedTemplateContent(names ...string) (string, string, bool) {
	for _, name := range names {
		cleaned := path.Clean(strings.ReplaceAll(strings.TrimSpace(name), "\\", "/"))
		if cleaned == "." || cleaned == ".." || strings.HasPrefix(cleaned, "../") || strings.HasPrefix(cleaned, "/") {
			continue
		}
		content, err := templates.FS.ReadFile(cleaned)
		if err != nil {
			continue
		}
		return cleaned, strings.ReplaceAll(string(content), "\r\n", "\n"), true
	}
	return "", "", false
}

func adminTemplateDefaults(overrides map[string]any) map[string]bool {
	nested, ok := overrides[templateDefaultsKey].(map[string]any)
	if !ok {
		return map[string]bool{}
	}
	return templateDefaultsFromMap(nested)
}
