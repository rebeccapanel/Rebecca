package templates

import "embed"

//go:embed clash home mux singbox subscription user_agent v2ray
var FS embed.FS
