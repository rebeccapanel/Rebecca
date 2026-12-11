package node

import (
	"strings"

	"github.com/rebeccapanel/rebecca/internal/controltransport"
)

func forwardProxy(kind string, host *string, port *int64, username, password *string) controltransport.Proxy {
	profile := controltransport.Proxy{
		Type: strings.ToLower(strings.TrimSpace(kind)),
		Host: stringPtrValue(host),
	}
	if port != nil {
		profile.Port = int(*port)
	}
	if username != nil {
		profile.Username = *username
	}
	if password != nil {
		profile.Password = *password
	}
	return profile
}

func validateForwardProxy(profile controltransport.Proxy) error {
	switch {
	case profile.Type == "":
		return wrapInvalid("proxy_type is required when proxy is enabled")
	case profile.Host == "":
		return wrapInvalid("proxy_host is required when proxy is enabled")
	case profile.Port < 1 || profile.Port > 65535:
		return wrapInvalid("proxy_port must be between 1 and 65535")
	}
	if err := profile.Validate(); err != nil {
		return wrapInvalid("%s", err)
	}
	return nil
}

func (payload NodeModify) HasForwardProxyUpdate() bool {
	return payload.ProxyEnabled != nil || payload.ProxyType != nil || payload.ProxyHost != nil ||
		payload.ProxyPort != nil || payload.ProxyUsername != nil || payload.ProxyPassword != nil
}

func (current NodeResponse) ForwardProxyChange(payload NodeModify) (controltransport.Proxy, bool, error) {
	return updateForwardProxy(current, payload, func(string, any) {}, func(string) {})
}

func updateForwardProxy(current NodeResponse, payload NodeModify, set func(string, any), setPassword func(string)) (controltransport.Proxy, bool, error) {
	enabled := current.ProxyEnabled
	if payload.ProxyEnabled != nil {
		enabled = *payload.ProxyEnabled
		set("proxy_enabled", boolInt(enabled))
		if !enabled {
			set("proxy_type", nil)
			set("proxy_host", nil)
			set("proxy_port", nil)
			set("proxy_username", nil)
			setPassword("")
			return controltransport.Proxy{}, current.ProxyEnabled, nil
		}
	}
	before := forwardProxy(stringPtrValue(current.ProxyType), current.ProxyHost, current.ProxyPort, current.ProxyUsername, current.proxyPassword)
	profile := before
	if payload.ProxyType != nil {
		profile.Type = strings.ToLower(strings.TrimSpace(string(*payload.ProxyType)))
		set("proxy_type", emptyStringAsNil(profile.Type))
	}
	if payload.ProxyHost != nil {
		profile.Host = stringPtrValue(payload.ProxyHost)
		set("proxy_host", emptyStringAsNil(profile.Host))
	}
	if payload.ProxyPort != nil {
		profile.Port = int(*payload.ProxyPort)
		set("proxy_port", nullableInt64Ptr(payload.ProxyPort))
	}
	if payload.ProxyUsername != nil {
		profile.Username = *payload.ProxyUsername
		set("proxy_username", nullableProxyCredential(payload.ProxyUsername, true))
	}
	if payload.ProxyPassword != nil {
		profile.Password = *payload.ProxyPassword
	}
	if payload.ProxyPassword == nil && payload.ProxyUsername != nil && profile.Username == "" {
		profile.Password = ""
	}
	if profile.Password != before.Password {
		setPassword(profile.Password)
	}
	if enabled {
		if err := validateForwardProxy(profile); err != nil {
			return controltransport.Proxy{}, false, err
		}
		return profile, !current.ProxyEnabled || profile != before, nil
	}
	return controltransport.Proxy{}, false, nil
}

func nullableProxyCredential(value *string, enabled bool) any {
	if !enabled || value == nil || *value == "" {
		return nil
	}
	return *value
}
