package nodecontroller

import "time"

type Request struct {
	OperationID             string        `json:"-"`
	MetricsMaxAge           time.Duration `json:"-"`
	NodeID                  int64         `json:"node_id"`
	ConfigJSON              string        `json:"config_json,omitempty"`
	Force                   bool          `json:"force,omitempty"`
	IncludeMetrics          bool          `json:"include_metrics,omitempty"`
	MaxLines                int           `json:"max_lines,omitempty"`
	Version                 string        `json:"version,omitempty"`
	Channel                 string        `json:"channel,omitempty"`
	Files                   []File        `json:"files,omitempty"`
	OutboundTag             string        `json:"outbound_tag,omitempty"`
	OutboundProtocol        string        `json:"outbound_protocol,omitempty"`
	AllOutboundsJSON        string        `json:"all_outbounds_json,omitempty"`
	OutboundTestURL         string        `json:"test_url,omitempty"`
	OutboundTestType        string        `json:"test_type,omitempty"`
	RouteInboundTag         string        `json:"route_inbound_tag,omitempty"`
	RouteDomain             string        `json:"route_domain,omitempty"`
	RouteIP                 string        `json:"route_ip,omitempty"`
	RoutePort               uint32        `json:"route_port,omitempty"`
	RouteNetwork            string        `json:"route_network,omitempty"`
	RouteProtocol           string        `json:"route_protocol,omitempty"`
	RouteEmail              string        `json:"route_email,omitempty"`
	RouteConfigJSON         string        `json:"route_config_json,omitempty"`
	RouteTestURL            string        `json:"route_test_url,omitempty"`
	TorSocksPort            uint32        `json:"tor_socks_port,omitempty"`
	TorExitCountry          string        `json:"tor_exit_country,omitempty"`
	TorStrictExit           bool          `json:"tor_strict_exit,omitempty"`
	WindscribeAction        string        `json:"windscribe_action,omitempty"`
	WindscribeUsername      string        `json:"windscribe_username,omitempty"`
	WindscribePassword      string        `json:"windscribe_password,omitempty"`
	WindscribeLocation      string        `json:"windscribe_location,omitempty"`
	WindscribeSocksPort     uint32        `json:"windscribe_socks_port,omitempty"`
	WindscribeProxyUsername string        `json:"windscribe_proxy_username,omitempty"`
	WindscribeProxyPassword string        `json:"windscribe_proxy_password,omitempty"`
	PsiphonConfigJSON       string        `json:"psiphon_config_json,omitempty"`
	PsiphonAction           string        `json:"psiphon_action,omitempty"`
	PsiphonLocations        []string      `json:"psiphon_locations,omitempty"`
	PsiphonSocksPort        uint32        `json:"psiphon_socks_port,omitempty"`
}

type File struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

type ProcessOperationsRequest struct {
	NodeID     int64 `json:"node_id,omitempty"`
	Limit      int   `json:"limit,omitempty"`
	ConfigOnly bool  `json:"config_only,omitempty"`
	GlobalOnly bool  `json:"global_only,omitempty"`
}

type ProcessOperationsResult struct {
	Processed int `json:"processed"`
	Done      int `json:"done"`
	Retrying  int `json:"retrying"`
	Failed    int `json:"failed"`
}

type RecoverNodesRequest struct {
	Limit int `json:"limit,omitempty"`
}

type RecoverNodesResult struct {
	Checked   int      `json:"checked"`
	Recovered int      `json:"recovered"`
	Errors    []string `json:"errors,omitempty"`
}

type HealthCheckNodesResult struct {
	Checked int      `json:"checked"`
	Errors  []string `json:"errors,omitempty"`
}

type CollectUsageRequest struct {
	NodeID                   int64 `json:"node_id,omitempty"`
	Limit                    int   `json:"limit,omitempty"`
	Users                    bool  `json:"users,omitempty"`
	Outbound                 bool  `json:"outbound,omitempty"`
	Reset                    bool  `json:"reset,omitempty"`
	NoReset                  bool  `json:"no_reset,omitempty"`
	SkipNodeUsageHistory     bool  `json:"skip_node_usage_history,omitempty"`
	SkipNodeUserUsageHistory bool  `json:"skip_node_user_usage_history,omitempty"`
}

type CollectUsageResult struct {
	Nodes           int                `json:"nodes"`
	UserBatches     int                `json:"user_batches"`
	OutboundBatches int                `json:"outbound_batches"`
	UserSamples     int                `json:"user_samples"`
	OutboundSamples int                `json:"outbound_samples"`
	InboundSamples  int                `json:"inbound_samples"`
	UserAcked       int                `json:"user_acked"`
	OutboundAcked   int                `json:"outbound_acked"`
	Errors          []string           `json:"errors,omitempty"`
	Speeds          []UserTrafficSpeed `json:"-"`
}

type UserTrafficSpeed struct {
	UserID        int64
	Username      string
	AdminID       *int64
	ServiceID     *int64
	UploadSpeed   uint64
	DownloadSpeed uint64
}

type RuntimeResult struct {
	NodeID             int64            `json:"node_id"`
	Name               string           `json:"name"`
	Status             string           `json:"status"`
	Message            string           `json:"message,omitempty"`
	XrayVersion        string           `json:"xray_version,omitempty"`
	NodeServiceVersion string           `json:"node_service_version,omitempty"`
	InstallMode        string           `json:"node_install_mode,omitempty"`
	UpdateChannel      string           `json:"node_update_channel,omitempty"`
	Connected          bool             `json:"connected"`
	Started            bool             `json:"started"`
	AgentStatus        string           `json:"agent_status"`
	XrayStatus         string           `json:"xray_status"`
	DesiredRevision    uint64           `json:"desired_revision"`
	AppliedRevision    uint64           `json:"applied_revision"`
	Capabilities       []string         `json:"capabilities,omitempty"`
	ProtocolStatuses   []ProtocolStatus `json:"protocol_statuses,omitempty"`
	CPU                CPUInfo          `json:"cpu"`
	Memory             MemInfo          `json:"memory"`
	Transfer           NetInfo          `json:"transfer"`
	UptimeSeconds      uint64           `json:"uptime_seconds"`
	XrayMetrics        XrayMetrics      `json:"xray_metrics"`
	Logs               []string         `json:"logs,omitempty"`
}

type WindscribeLocation struct {
	Name      string `json:"name"`
	Available bool   `json:"available"`
}

type WindscribeResult struct {
	Runtime   RuntimeResult        `json:"runtime"`
	Locations []WindscribeLocation `json:"locations,omitempty"`
}

type PsiphonInstance struct {
	Location  string `json:"location"`
	SocksPort uint32 `json:"socks_port"`
}

type PsiphonResult struct {
	Runtime   RuntimeResult     `json:"runtime"`
	Instances []PsiphonInstance `json:"instances,omitempty"`
	Locations []string          `json:"locations,omitempty"`
}

type StreamLogsRequest struct {
	NodeID   int64 `json:"node_id,omitempty"`
	MaxLines int   `json:"max_lines,omitempty"`
}

type PublicIPsResult struct {
	IPv4 string `json:"ipv4"`
	IPv6 string `json:"ipv6"`
}

type OutboundTestResult struct {
	Success    bool   `json:"success"`
	Delay      int64  `json:"delay,omitempty"`
	StatusCode int32  `json:"statusCode,omitempty"`
	Error      string `json:"error,omitempty"`
	TestType   string `json:"test_type,omitempty"`
	Address    string `json:"address,omitempty"`
	Port       int32  `json:"port,omitempty"`
	Output     string `json:"output,omitempty"`
}

type RouteTestResult struct {
	Matched         bool              `json:"matched"`
	OutboundTag     string            `json:"outboundTag,omitempty"`
	GroupTags       []string          `json:"groupTags,omitempty"`
	Success         bool              `json:"success"`
	Delay           int64             `json:"delay,omitempty"`
	StatusCode      int32             `json:"statusCode,omitempty"`
	OutboundTraffic []OutboundTraffic `json:"outboundTraffic,omitempty"`
	Error           string            `json:"error,omitempty"`
}

type OutboundTraffic struct {
	Tag  string `json:"tag"`
	Up   int64  `json:"up"`
	Down int64  `json:"down"`
}

type NodeListResult struct {
	Nodes []NodeListItem `json:"nodes"`
}

type NodeListItem struct {
	ID                     int64            `json:"id"`
	Name                   string           `json:"name"`
	Note                   *string          `json:"note"`
	Address                string           `json:"address"`
	Port                   int              `json:"port"`
	APIPort                int              `json:"api_port"`
	UsageCoefficient       float64          `json:"usage_coefficient"`
	DataLimit              *int64           `json:"data_limit"`
	ProxyEnabled           bool             `json:"proxy_enabled"`
	ProxyType              *string          `json:"proxy_type"`
	ProxyHost              *string          `json:"proxy_host"`
	ProxyPort              *int64           `json:"proxy_port"`
	ProxyUsername          *string          `json:"proxy_username"`
	ProxyHasPassword       bool             `json:"proxy_has_password"`
	Status                 string           `json:"status"`
	AgentStatus            string           `json:"agent_status"`
	XrayStatus             string           `json:"xray_status"`
	DesiredRevision        uint64           `json:"desired_revision"`
	AppliedRevision        uint64           `json:"applied_revision"`
	Capabilities           []string         `json:"capabilities,omitempty"`
	ProtocolStatuses       []ProtocolStatus `json:"protocol_statuses,omitempty"`
	Message                *string          `json:"message"`
	SyncError              *string          `json:"sync_error"`
	SyncErrorDetail        *string          `json:"sync_error_detail"`
	SyncErrorAttempts      int              `json:"sync_error_attempts"`
	XrayVersion            *string          `json:"xray_version"`
	NodeServiceVersion     *string          `json:"node_service_version"`
	NodeInstallMode        *string          `json:"node_install_mode"`
	NodeUpdateChannel      *string          `json:"node_update_channel"`
	CPU                    CPUInfo          `json:"cpu"`
	Memory                 MemInfo          `json:"memory"`
	Transfer               NetInfo          `json:"transfer"`
	UptimeSeconds          uint64           `json:"uptime_seconds"`
	XrayMetrics            XrayMetrics      `json:"xray_metrics"`
	GeoMode                string           `json:"geo_mode"`
	XrayConfigMode         string           `json:"xray_config_mode"`
	Uplink                 int64            `json:"uplink"`
	Downlink               int64            `json:"downlink"`
	HasCustomCertificate   bool             `json:"has_custom_certificate"`
	UsesDefaultCertificate bool             `json:"uses_default_certificate"`
	CertificatePublicKey   *string          `json:"certificate_public_key"`
	NodeCertificate        *string          `json:"node_certificate"`
	NodeCertificateKey     *string          `json:"node_certificate_key,omitempty"`
}

type ProtocolStatus struct {
	Protocol string `json:"protocol"`
	State    string `json:"state"`
	Detail   string `json:"detail,omitempty"`
	Inbounds uint32 `json:"inbounds"`
	Version  string `json:"version,omitempty"`
}

type XrayMetrics struct {
	PID           int32   `json:"pid"`
	CPUPercent    float64 `json:"cpu_usage_percent"`
	MemoryUsed    uint64  `json:"memory_used"`
	UptimeSeconds uint64  `json:"uptime_seconds"`
}

type CPUInfo struct {
	Cores        int32   `json:"cores"`
	FrequencyHz  float64 `json:"frequency_hz"`
	UsagePercent float64 `json:"usage_percent"`
}

type MemInfo struct {
	UsedBytes    uint64  `json:"used_bytes"`
	TotalBytes   uint64  `json:"total_bytes"`
	UsagePercent float64 `json:"usage_percent"`
}

type NetInfo struct {
	UploadSpeed   uint64 `json:"upload_bytes_per_second"`
	DownloadSpeed uint64 `json:"download_bytes_per_second"`
}
