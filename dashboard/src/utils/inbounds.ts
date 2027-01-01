import { ALPN_OPTION, UTLS_FINGERPRINT } from "utils/outbound";
import { sniffingDestinationsFor, supportsSniffing } from "./inboundCapabilities";
import { generateWireguardKeypair } from "./wireguard";
import { pruneNulls } from "./xrayRawFields";
import {
	upgradeFinalMaskLayers,
	finalMaskValidationError,
	getFinalMaskCapabilities,
} from "./finalmask";
import {
	awgExtraFromSettings,
	awgExtraToSettings,
	awgHeaderValue,
	isAwgHeader,
} from "./awgFields";
import {
	buildXhttpDownload,
	createDefaultXhttpDownload,
	flattenXhttpExtra,
	validateXhttpDownload,
	type XhttpDownloadErrorKey,
	type XhttpDownloadForm,
	xhttpDownloadFromRaw,
} from "./xhttpDownload";

export type Protocol =
	| "vmess"
	| "vless"
	| "trojan"
	| "shadowsocks"
	| "hysteria"
	| "masque"
	| "ssh"
	| "mtproto"
	| "web"
	| "masterdns"
	| "cottendns"
	| "vaydns"
	| "dnstt"
	| "slipstream"
	| "soar"
	| "openvpn"
	| "wireguard"
	| "amneziawg"
	| "sstp"
	| "gre"
	| "l2tp"
	| "pptp"
	| "ikev2"
	| "anyconnect"
	| "http"
	| "mixed"
	| "tunnel"
	| "tun"
	| "wireguard-xray";
export type StreamNetwork =
	| "tcp"
	| "ws"
	| "grpc"
	| "kcp"
	| "quic"
	| "http"
	| "httpupgrade"
	| "splithttp"
	| "xhttp"
	| "hysteria"
	| "masque"
	| "xdrive";
export type StreamSecurity = "none" | "tls" | "reality";

export type RawInbound = {
	tag: string;
	listen?: string;
	port: number | string;
	protocol: string;
	settings: Record<string, any>;
	streamSettings?: Record<string, any>;
	sniffing?: Record<string, any>;
	targets?: string[];
	effective_targets?: string[];
	uplink?: number;
	downlink?: number;
	usage_coefficient?: number;
	validation_error?: string;
	compatibility_warning?: string;
};

export const getInboundTraffic = (inbound: RawInbound) => {
	const normalize = (value: unknown) => {
		const number = Number(value);
		return Number.isFinite(number) && number > 0 ? number : 0;
	};
	const upload = normalize(inbound.uplink);
	const download = normalize(inbound.downlink);
	return { upload, download, total: upload + download };
};

type BuildInboundOptions = {
	initial?: RawInbound | null;
};

export type FallbackForm = {
	dest: string;
	path: string;
	type: string;
	alpn: string;
	xver: string;
};

export type TlsCertificateForm = {
	useFile: boolean;
	certFile: string;
	keyFile: string;
	cert: string;
	key: string;
	ocspStapling: string;
	oneTimeLoading: boolean;
	usage: string;
	buildChain: boolean;
};

export type WireguardPeerForm = {
	publicKey: string;
	privateKey: string;
	preSharedKey: string;
	allowedIPs: string;
	keepAlive: string;
	comment: string;
};

export type ProxyAccountForm = {
	user: string;
	pass: string;
};

export type HeaderForm = {
	name: string;
	value: string;
};

export type HysteriaUdpMaskForm = {
	type: "salamander";
	mode: "salamander" | "gecko";
	password: string;
	packetSize: string;
};

export type HysteriaQuicParamsForm = {
	enabled: boolean;
	congestion: "" | "reno" | "bbr" | "brutal" | "force-brutal";
	bbrProfile: "" | "conservative" | "standard" | "aggressive";
	debug: boolean;
	brutalUp: string;
	brutalDown: string;
	udpHopEnabled: boolean;
	udpHopPorts: string;
	udpHopInterval: string;
	maxIdleTimeout: string;
	keepAlivePeriod: string;
	disablePathMTUDiscovery: boolean;
	maxIncomingStreams: string;
	initStreamReceiveWindow: string;
	maxStreamReceiveWindow: string;
	initConnectionReceiveWindow: string;
	maxConnectionReceiveWindow: string;
};

export type SockoptFormValues = {
	acceptProxyProtocol: boolean;
	tcpFastOpen: boolean;
	mark: string;
	tproxy: "" | "off" | "redirect" | "tproxy";
	tcpMptcp: boolean;
	penetrate: boolean;
	domainStrategy: string;
	tcpMaxSeg: string;
	dialerProxy: string;
	tcpKeepAliveInterval: string;
	tcpKeepAliveIdle: string;
	tcpUserTimeout: string;
	tcpcongestion: string;
	V6Only: boolean;
	tcpWindowClamp: string;
	interfaceName: string;
	trustedXForwardedFor: string;
};

export type InboundFormValues = {
	tag: string;
	note?: string;
	tags?: string[];
	listen: string;
	port: string;
	protocol: Protocol;
	usageCoefficient: string;

	// proxy protocol
	tcpAcceptProxyProtocol: boolean;
	wsAcceptProxyProtocol: boolean;
	httpupgradeAcceptProxyProtocol: boolean;

	// vmess/vless
	disableInsecureEncryption: boolean;
	vlessDecryption: string;
	vlessEncryption: string;
	vlessFlow: "" | "xtls-rprx-vision";
	fallbacks: FallbackForm[];

	// shadowsocks
	shadowsocksNetwork: "tcp" | "udp" | "tcp,udp";
	shadowsocksMethod: string;
	shadowsocksPassword: string;
	shadowsocksIvCheck: boolean;

	// Hysteria
	hysteriaVersion: string;
	hysteriaUdpIdleTimeout: string;
	hysteriaMasqueradeEnabled: boolean;
	hysteriaMasqueradeType: "" | "proxy" | "file" | "string";
	hysteriaMasqueradeDir: string;
	hysteriaMasqueradeUrl: string;
	hysteriaMasqueradeRewriteHost: boolean;
	hysteriaMasqueradeInsecure: boolean;
	hysteriaMasqueradeContent: string;
	hysteriaMasqueradeStatusCode: string;
	hysteriaMasqueradeHeaders: HeaderForm[];
	hysteriaUdpMasks: HysteriaUdpMaskForm[];
	hysteriaQuicParams: HysteriaQuicParamsForm;

	// Standalone proxy runtimes
	sshUserLimit: string;
	sshIdleTimeout: string;
	mtSecret: string;
	mtSponsorTag: string;
	mtPublicHost: string;
	mtModeClassic: boolean;
	mtModeSecure: boolean;
	mtModeTLS: boolean;
	mtTLSDomain: string;
	mtUserLimit: string;
	mtMaxConnections: string;
	webHostname: string;
	webACMEEmail: string;
	webSecret: string;
	webSiteUpstream: string;
	masterDNSDomain: string;
	masterDNSEncryption: string;
	masterDNSKey: string;
	masterDNSMode: string;
	masterDNSForwardIP: string;
	masterDNSForwardPort: string;
	masterDNSExternalSocks: boolean;
	masterDNSSocksUser: string;
	masterDNSSocksPass: string;
	masterDNSUpstreams: string;
	masterDNSUpload: string[];
	masterDNSDownload: string[];
	masterDNSMaxSessions: string;
	masterDNSMaxStreams: string;
	masterDNSLogLevel: string;
	masterDNSExtra: string;
	vayDNSDomain: string;
	vayDNSPrivateKey: string;
	vayDNSPublicKey: string;
	dnsMethod: string;
	dnsUsers: { username: string; password: string }[];
	dnsXrayInbound: string;
	vayDNSUpstream: string;
	vayDNSMTU: string;
	vayDNSLogLevel: string;
	vayDNSDnsttCompat: boolean;
	vayDNSIdleTimeout: string;
	vayDNSKeepalive: string;
	vayDNSMaxSilentMemory: string;
	vayDNSQueueSize: string;
	vayDNSKCPWindow: string;
	vayDNSQueueOverflow: string;
	vayDNSClientIDSize: string;
	vayDNSRecordType: string;
	vayDNSFallback: string;
	vayDNSTCP: boolean;
	cottenAdvertiseDomains: string;
	cottenZoneNS: string;
	cottenFECDownload: boolean;
	cottenTCP: boolean;
	slipstreamCertificate: string;
	slipstreamCertificateKey: string;
	slipstreamMaxConnections: string;
	slipstreamIdleTimeout: string;
	soarPrivateKey: string;
	soarPublicKey: string;
	soarAllowPorts: string;
	soarMaxSessions: string;
	soarMemoryLimit: string;
	soarAccess: string;
	soarTCP: boolean;
	soarVerbose: boolean;

	// sniffing
	sniffingEnabled: boolean;
	sniffingDestinations: string[];
	sniffingRouteOnly: boolean;
	sniffingMetadataOnly: boolean;
	sniffingIpsExcluded: string;
	sniffingDomainsExcluded: string;

	// stream
	streamNetwork: StreamNetwork;
	streamSecurity: StreamSecurity;

	// TLS
	tlsServerName: string;
	tlsMinVersion: string;
	tlsMaxVersion: string;
	tlsCipherSuites: string;
	tlsRejectUnknownSni: boolean;
	tlsVerifyPeerCertByName: string;
	tlsPinnedPeerCertSha256: string;
	tlsCurvePreferences: string;
	tlsDisableSystemRoot: boolean;
	tlsEnableSessionResumption: boolean;
	tlsCertificates: TlsCertificateForm[];
	tlsAlpn: string[];
	tlsEchServerKeys: string;
	tlsAllowInsecure: boolean;
	tlsFingerprint: string;
	tlsEchConfigList: string;
	tlsRawSettings: Record<string, any>;

	// REALITY
	realityShow: boolean;
	realityXver: string;
	realityFingerprint: string;
	realityTarget: string;
	realityPrivateKey: string;
	realityServerNames: string; // multi-line / comma-separated
	realityShortIds: string; // multi-line / comma-separated
	realityMaxTimediff: string;
	realityMinClientVer: string;
	realityMaxClientVer: string;
	realitySpiderX: string;
	realityServerName: string;
	realityPublicKey: string;
	realityMldsa65Seed: string;
	realityMldsa65Verify: string;
	realityLimitFallbackUploadAfterBytes: string;
	realityLimitFallbackUploadBytesPerSec: string;
	realityLimitFallbackUploadBurstBytesPerSec: string;
	realityLimitFallbackDownloadAfterBytes: string;
	realityLimitFallbackDownloadBytesPerSec: string;
	realityLimitFallbackDownloadBurstBytesPerSec: string;
	realityRawSettings: Record<string, any>;

	// WS
	wsPath: string;
	wsHost: string; // mapped to wsSettings.host
	wsHeaders: HeaderForm[];
	wsHeartbeatPeriod: string;

	// TCP header
	tcpHeaderType: "none" | "http";
	tcpHttpHosts: string;
	tcpHttpPath: string;

	// gRPC
	grpcServiceName: string;
	grpcAuthority: string;
	grpcMultiMode: boolean;
	grpcIdleTimeout: string;
	grpcHealthCheckTimeout: string;
	grpcPermitWithoutStream: boolean;
	grpcInitialWindowsSize: string;
	grpcUserAgent: string;

	// KCP
	kcpHeaderType: string;
	kcpSeed: string;
	kcpMtu: string;
	kcpTti: string;
	kcpUplinkCapacity: string;
	kcpDownlinkCapacity: string;
	kcpCwndMultiplier: string;
	kcpMaxSendingWindow: string;
	kcpCongestion: boolean;
	kcpReadBufferSize: string;
	kcpWriteBufferSize: string;

	// QUIC
	quicSecurity: string;
	quicKey: string;
	quicHeaderType: string;

	// HTTP (h2/h1.1 transport, نه پروتکل HTTP inbound)
	httpPath: string;
	httpHost: string;

	// HTTPUpgrade
	httpupgradePath: string;
	httpupgradeHost: string;
	httpupgradeHeaders: HeaderForm[];

	// SplitHTTP
	splithttpPath: string;
	splithttpHost: string;
	splithttpScMaxConcurrentPosts: string;
	splithttpScMaxEachPostBytes: string;
	splithttpScMinPostsIntervalMs: string;
	splithttpNoSSEHeader: boolean;
	splithttpXPaddingBytes: string;
	splithttpXmuxMaxConcurrency: string;
	splithttpXmuxMaxConnections: string;
	splithttpXmuxCMaxReuseTimes: string;
	splithttpXmuxCMaxLifetimeMs: string;
	splithttpMode: "auto" | "packet-up" | "stream-up";
	splithttpNoGRPCHeader: boolean;
	splithttpHeaders: HeaderForm[];

	// XHTTP
	xhttpHost: string;
	xhttpPath: string;
	xhttpHeaders: HeaderForm[];
	xhttpMode: "" | "auto" | "packet-up" | "stream-up" | "stream-one";
	xhttpScMaxBufferedPosts: string;
	xhttpScMaxEachPostBytes: string;
	xhttpScMinPostsIntervalMs: string;
	xhttpScStreamUpServerSecs: string;
	xhttpPaddingBytes: string;
	xhttpNoSSEHeader: boolean;
	xhttpNoGRPCHeader: boolean;
	xhttpPaddingObfsMode: boolean;
	xhttpPaddingKey: string;
	xhttpPaddingHeader: string;
	xhttpPaddingPlacement: "" | "queryInHeader" | "query" | "header" | "cookie";
	xhttpPaddingMethod: "" | "repeat-x" | "tokenish";
	xhttpUplinkHTTPMethod: string;
	xhttpSessionPlacement: "" | "path" | "query" | "header" | "cookie";
	xhttpSessionKey: string;
	xhttpSessionIDTable: string;
	xhttpSessionIDLength: string;
	xhttpSeqPlacement: "" | "path" | "query" | "header" | "cookie";
	xhttpSeqKey: string;
	xhttpUplinkDataPlacement: "" | "auto" | "body" | "header" | "cookie";
	xhttpUplinkDataKey: string;
	xhttpUplinkChunkSize: string;
	xhttpServerMaxHeaderBytes: string;
	xhttpXmuxMaxConcurrency: string;
	xhttpXmuxMaxConnections: string;
	xhttpXmuxCMaxReuseTimes: string;
	xhttpXmuxHMaxRequestTimes: string;
	xhttpXmuxHMaxReusableSecs: string;
	xhttpXmuxHKeepAlivePeriod: string;
	xhttpDownload: XhttpDownloadForm;
	xhttpRawSettings: Record<string, any>;
	xhttpH2Params: string;
	finalmaskRaw: Record<string, any>;
	streamRaw: Record<string, any>;
	hysteriaMasqueradeXForwarded: boolean;
	vlessTestseed: string;

	// vless extras
	vlessSelectedAuth: string;

	// sockopt
	sockoptEnabled: boolean;
	sockopt: SockoptFormValues;
	sockoptRawSettings: Record<string, any>;

	// HTTP inbound
	httpAccounts: ProxyAccountForm[];
	httpAllowTransparent: boolean;

	// Mixed (SOCKS/HTTP) inbound
	socksAuth: "password" | "noauth";
	socksAccounts: ProxyAccountForm[];
	socksUdpEnabled: boolean;
	socksUdpIp: string;

	// MASQUE inbound
	masqueAddress: string;
	masqueMtu: string;
	masquePath: string;

	// Tunnel inbound
	tunnelRewriteAddress: string;
	tunnelRewritePort: string;
	tunnelPortMap: string;
	tunnelAllowedNetwork: "tcp" | "udp" | "tcp,udp";
	tunnelFollowRedirect: boolean;

	// TUN inbound
	tunName: string;
	tunDesc: string;
	tunMtu: string;
	tunGateway: string;
	tunDns: string;
	tunUserLevel: string;
	tunAutoRoutingTable: string;
	tunAutoOutboundsInterface: string;
	tunAutoSystemDnsToGateway: "" | "true" | "false";
	tunWfpBlockLeak: string;

	// WireGuard (Xray) inbound
	wgxSecretKey: string;
	wgxMtu: string;
	wgxNoKernelTun: boolean;
	wgxDns: string;
	wgxPeers: WireguardPeerForm[];

	// OpenVPN virtual inbound
	ovTransport: "udp" | "tcp";
	ovTunnelPort: string;
	ovIPv4Pool: string;
	ovDNSServers: string;
	ovRedirectGateway: boolean;
	ovTproxyEnabled: boolean;
	ovRequireDCO: boolean;
	ovAccountingEnabled: boolean;
	ovManagementPort: string;
	ovCipher: string;
	ovAuth: string;
	ovInlineCA: boolean;
	ovSetClientCertNone: boolean;
	ovAuthNoCache: boolean;
	ovEmbedCredentials: boolean;
	ovRouteNoPull: boolean;
	ovBlockOutsideDNS: boolean;
	ovCA: string;
	ovServerCertificate: string;
	ovServerKey: string;
	ovDH: string;
	ovTlsCrypt: string;
	ovTlsAuth: string;
	ovExtraClientConfig: string;

	// WireGuard virtual inbound
	wgTunnelPort: string;
	wgIPv4Pool: string;
	wgServerAddress: string;
	wgPrivateKey: string;
	wgPublicKey: string;
	wgMTU: string;
	wgPersistentKeepalive: string;
	wgTproxyEnabled: boolean;
	wgNatEnabled: boolean;
	wgAccountingEnabled: boolean;
	awgJc: string;
	awgJmin: string;
	awgJmax: string;
	awgS1: string;
	awgS2: string;
	awgH1: string;
	awgH2: string;
	awgH3: string;
	awgH4: string;
	awgExtra: Record<string, any>;

	greLocalAddress: string;
	greMTU: string;
	greTTL: string;

	l2tpTunnelPort: string;
	l2tpIPv4Pool: string;
	l2tpDNSServers: string;
	l2tpIPSecPSK: string;
	l2tpRedirectGateway: boolean;
	l2tpTproxyEnabled: boolean;
	l2tpAccountingEnabled: boolean;
	l2tpMTU: string;
	l2tpMRU: string;
	l2tpLcpEchoInterval: string;
	l2tpLcpEchoFailure: string;

	// IKEv2 and Cisco AnyConnect remote-access inbounds
	raAuthMode: "password" | "certificate" | "password+certificate";
	raTunnelPort: string;
	raIPv4Pool: string;
	raDNSServers: string;
	raTproxyEnabled: boolean;
	raAccountingEnabled: boolean;
	raRedirectGateway: boolean;
	raCA: string;
	raServerCertificate: string;
	raServerKey: string;
	raCertificateNames: string;
	raServerIdentity: string;
	raMTU: string;
	ikeProposals: string;
	ikeEspProposals: string;
	ikeMobike: boolean;
	ikeFragmentation: "yes" | "accept" | "no";
	ikeReauth: boolean;
	ikeSendCert: boolean;
	ikeLifetime: string;
	ikeChildLifetime: string;
	ikeRekeyTime: string;
	ikeDpdDelay: string;
	ikeRoutes: string;
	acUDPEnabled: boolean;
	acUDPPort: string;
	acListenHost: string;
	acUDPListenHost: string;
	acListenHostIsDynDNS: boolean;
	acMaxClients: string;
	acMaxSameClients: string;
	acCookieTimeout: string;
	acIdleTimeout: string;
	acMobileIdleTimeout: string;
	acSessionTimeout: string;
	acKeepalive: string;
	acDPD: string;
	acMobileDPD: string;
	acAuthTimeout: string;
	acMinReauthTime: string;
	acMaxBanScore: string;
	acBanResetTime: string;
	acRekeyTime: string;
	acRekeyMethod: "ssl" | "new-tunnel";
	acSwitchToTCPTimeout: string;
	acStatsReportTime: string;
	acRateLimitMs: string;
	acRXDataPerSec: string;
	acTXDataPerSec: string;
	acOutputBuffer: string;
	acNetPriority: string;
	acNoCompressLimit: string;
	acCompression: boolean;
	acCiscoCompat: boolean;
	acDTLSPSK: boolean;
	acDTLSLegacy: boolean;
	acCiscoSVCCompat: boolean;
	acClientBypassProtocol: boolean;
	acMatchTLSDTLSCiphers: boolean;
	acDenyRoaming: boolean;
	acPersistentCookies: boolean;
	acTryMTUDiscovery: boolean;
	acPingLeases: boolean;
	acTunnelAllDNS: boolean;
	acRestrictToRoutes: boolean;
	acRestrictToPorts: string;
	acRoutes: string;
	acNoRoutes: string;
	acNBNS: string;
	acSplitDNS: string;
	acBanner: string;
	acPreLoginBanner: string;
	acDefaultDomain: string;
	acTLSPriorities: string;
	acCertUserOID: string;

	targetIds: string[];
};

export const sniffingOptions = [
	{ value: "http", label: "HTTP" },
	{ value: "tls", label: "TLS" },
	{ value: "quic", label: "QUIC" },
	{ value: "fakedns", label: "FakeDNS" },
] as const;

export const tlsAlpnOptions = Object.values(ALPN_OPTION);
export const tlsFingerprintOptions = Object.values(UTLS_FINGERPRINT);
export const tlsVersionOptions = ["1.0", "1.1", "1.2", "1.3"];
export const tlsCipherOptions = [
	"TLS_ECDHE_ECDSA_WITH_AES_128_CBC_SHA",
	"TLS_ECDHE_ECDSA_WITH_AES_128_CBC_SHA256",
	"TLS_ECDHE_ECDSA_WITH_AES_256_CBC_SHA",
	"TLS_ECDHE_RSA_WITH_AES_128_CBC_SHA",
	"TLS_ECDHE_RSA_WITH_AES_128_CBC_SHA256",
	"TLS_ECDHE_RSA_WITH_AES_256_CBC_SHA",
	"TLS_ECDHE_ECDSA_WITH_AES_128_GCM_SHA256",
	"TLS_ECDHE_ECDSA_WITH_AES_256_GCM_SHA384",
	"TLS_ECDHE_RSA_WITH_AES_128_GCM_SHA256",
	"TLS_ECDHE_RSA_WITH_AES_256_GCM_SHA384",
	"TLS_ECDHE_ECDSA_WITH_CHACHA20_POLY1305_SHA256",
	"TLS_ECDHE_RSA_WITH_CHACHA20_POLY1305_SHA256",
];
export const tlsUsageOptions = ["encipherment", "verify", "issue"];

export const protocolOptions: Protocol[] = [
	"vmess",
	"vless",
	"trojan",
	"shadowsocks",
	"hysteria",
	"masque",
	"ssh",
	"mtproto",
	"web",
	"masterdns",
	"cottendns",
	"vaydns",
	"dnstt",
	"slipstream",
	"soar",
	"openvpn",
	"wireguard",
	"amneziawg",
	"sstp",
	"gre",
	"l2tp",
	"pptp",
	"ikev2",
	"anyconnect",
	"http",
	"mixed",
	"tunnel",
	"tun",
	"wireguard-xray",
];

export const protocolLabel = (protocol: string): string =>
	protocol === "wireguard-xray" ? "WIREGUARD(XRAY)" : protocol.toUpperCase();

export const HOSTLESS_PROTOCOLS: Protocol[] = [
	"http",
	"mixed",
	"tunnel",
	"tun",
	"wireguard-xray",
];

export const protocolSupportsHosts = (protocol: string): boolean =>
	!HOSTLESS_PROTOCOLS.includes(protocol as Protocol) &&
	protocol !== "mtproto" &&
	protocol !== "web" &&
	!isDNSTunnel(protocol);
export const shadowsocksNetworkOptions: InboundFormValues["shadowsocksNetwork"][] =
	["tcp,udp", "tcp", "udp"];
export const streamNetworks: StreamNetwork[] = [
	"tcp",
	"ws",
	"grpc",
	"kcp",
	"quic",
	"http",
	"httpupgrade",
	"splithttp",
	"xhttp",
	"hysteria",
	"xdrive",
];
export const streamSecurityOptions: StreamSecurity[] = [
	"none",
	"tls",
	"reality",
];

const splitLines = (value: string): string[] =>
	value
		.split(/[\n,]/)
		.map((entry) => entry.trim())
		.filter(Boolean);

const joinLines = (values: string[] | undefined): string =>
	values?.length ? values.join("\n") : "";

const joinComma = (values: string[] | undefined): string =>
	values?.length ? values.join(",") : "";

const parseStringList = (value: unknown): string[] => {
	if (Array.isArray(value)) {
		return value.map((entry) => String(entry).trim()).filter(Boolean);
	}
	if (typeof value === "string") {
		return splitLines(value);
	}
	return [];
};

const toInputValue = (value: unknown): string => {
	if (typeof value === "number" && Number.isFinite(value)) {
		return String(value);
	}
	if (typeof value === "string") {
		return value;
	}
	return "";
};

export const newDNSUser = (): { username: string; password: string } => ({
	username: `rb${randomLowerAndNum(8)}`,
	password: randomLowerAndNum(24),
});

const randomLowerAndNum = (length: number): string => {
	const alphabet = "abcdefghijklmnopqrstuvwxyz0123456789";
	const bytes = new Uint8Array(length);
	if (globalThis.crypto?.getRandomValues) {
		globalThis.crypto.getRandomValues(bytes);
	} else {
		for (let i = 0; i < bytes.length; i += 1) {
			bytes[i] = Math.floor(Math.random() * 256);
		}
	}
	return Array.from(bytes, (byte) => alphabet[byte % alphabet.length]).join("");
};

const randomHex = (bytesLength = 16): string => {
	const bytes = new Uint8Array(bytesLength);
	if (globalThis.crypto?.getRandomValues) {
		globalThis.crypto.getRandomValues(bytes);
	} else {
		for (let i = 0; i < bytes.length; i += 1) {
			bytes[i] = Math.floor(Math.random() * 256);
		}
	}
	return Array.from(bytes, (byte) => byte.toString(16).padStart(2, "0")).join(
		"",
	);
};

const randomPortText = (): string => {
	const blocked = new Set([
		21, 22, 23, 25, 53, 67, 68, 110, 111, 123, 137, 143, 161, 162, 993,
	]);
	for (let i = 0; i < 12; i += 1) {
		const candidate = Math.floor(Math.random() * 55000) + 10000;
		if (candidate <= 65535 && !blocked.has(candidate)) {
			return String(candidate);
		}
	}
	return "443";
};

const masterDNSKeyLength = (method: string): number => {
	if (method === "3") return 16;
	if (method === "4") return 24;
	return 32;
};

export const generateMasterDNSKey = (method: string): string =>
	randomHex(masterDNSKeyLength(method) / 2);

export const isKeyTunnel = (protocol: string): boolean =>
	protocol === "vaydns" || protocol === "dnstt";

export const isMasterDNSCore = (protocol: string): boolean =>
	protocol === "masterdns" || protocol === "cottendns";

export const isForwardTunnel = (protocol: string): boolean =>
	isKeyTunnel(protocol) || protocol === "slipstream";

export const DNS_TUNNEL_PROTOCOLS = [
	"masterdns",
	"cottendns",
	"vaydns",
	"dnstt",
	"slipstream",
	"soar",
];

export const isDNSTunnel = (protocol: string): boolean =>
	DNS_TUNNEL_PROTOCOLS.includes(protocol);

const applyDNSMethod = (
	base: Record<string, unknown>,
	values: InboundFormValues,
) => {
	const master = isMasterDNSCore(values.protocol);
	base.method = values.dnsMethod;
	if (values.dnsMethod === "ssh" || (values.dnsMethod === "socks5" && !master)) {
		base.users = values.dnsUsers.map((user) => ({
			username: user.username.trim(),
			password: user.password,
		}));
	} else if (values.dnsMethod === "xray") {
		base.xray_inbound = values.dnsXrayInbound;
	} else if (values.dnsMethod === "custom" && !master) {
		base.upstream = values.vayDNSUpstream.trim();
	}
};

const splitList = (value: string): string[] =>
	value
		.split(",")
		.map((item) => item.trim().toLowerCase())
		.filter(Boolean);

const isHostname = (value: string): boolean =>
	/^[a-z0-9](?:[a-z0-9.-]*[a-z0-9])?\.[a-z0-9-]+$/i.test(value.trim());

const base64ToHex = (value: string): string =>
	Array.from(atob(value), (char) =>
		char.charCodeAt(0).toString(16).padStart(2, "0"),
	).join("");

const VAYDNS_FLAGS = [
	["idle-timeout", "vayDNSIdleTimeout"],
	["keepalive", "vayDNSKeepalive"],
	["max-silent-memory", "vayDNSMaxSilentMemory"],
	["queue-size", "vayDNSQueueSize"],
	["kcp-window-size", "vayDNSKCPWindow"],
	["queue-overflow", "vayDNSQueueOverflow"],
	["clientid-size", "vayDNSClientIDSize"],
	["record-type", "vayDNSRecordType"],
] as const;

type VayDNSFlagValues = Record<(typeof VAYDNS_FLAGS)[number][1], string>;

const parseVayDNSFlags = (options: unknown): VayDNSFlagValues => {
	const lines = new Map(
		String(options ?? "")
			.split("\n")
			.map((line) => line.split("=").map((part) => part.trim()))
			.map(([name, value]) => [name, value ?? ""]),
	);
	return Object.fromEntries(
		VAYDNS_FLAGS.map(([name, field]) => [field, lines.get(name) ?? ""]),
	) as VayDNSFlagValues;
};

const buildVayDNSFlags = (values: VayDNSFlagValues): string | undefined =>
	VAYDNS_FLAGS.filter(([, field]) => values[field].trim())
		.map(([name, field]) => `${name} = ${values[field].trim()}`)
		.join("\n") || undefined;

export const vayDNSKeys = () => {
	const pair = generateWireguardKeypair();
	return {
		vayDNSPrivateKey: base64ToHex(pair.privateKey),
		vayDNSPublicKey: base64ToHex(pair.publicKey),
	};
};

const defaultPortText = (protocol: Protocol): string => {
	if (protocol === "l2tp") return "1701";
	if (protocol === "pptp") return "1723";
	if (protocol === "ikev2") return "500";
	if (protocol === "anyconnect") return "443";
	if (protocol === "sstp") return "443";
	if (protocol === "amneziawg") return "51820";
	if (protocol === "gre") return "47";
	if (protocol === "web") return "443";
	if (isDNSTunnel(protocol)) return "53";
	return randomPortText();
};

const defaultL2TPPSK = (): string => `rb-l2tp-${randomLowerAndNum(24)}`;

export const createDefaultHysteriaUdpMask = (): HysteriaUdpMaskForm => ({
	type: "salamander",
	mode: "salamander",
	password: randomLowerAndNum(16),
	packetSize: "",
});

const createDefaultHysteriaQuicParams = (): HysteriaQuicParamsForm => ({
	enabled: false,
	congestion: "bbr",
	bbrProfile: "",
	debug: false,
	brutalUp: "",
	brutalDown: "",
	udpHopEnabled: false,
	udpHopPorts: "20000-50000",
	udpHopInterval: "5-10",
	maxIdleTimeout: "30",
	keepAlivePeriod: "10",
	disablePathMTUDiscovery: false,
	maxIncomingStreams: "1024",
	initStreamReceiveWindow: "8388608",
	maxStreamReceiveWindow: "8388608",
	initConnectionReceiveWindow: "20971520",
	maxConnectionReceiveWindow: "20971520",
});

const createDefaultSockopt = (): SockoptFormValues => ({
	acceptProxyProtocol: false,
	tcpFastOpen: false,
	mark: "",
	tproxy: "off",
	tcpMptcp: false,
	penetrate: false,
	domainStrategy: "",
	tcpMaxSeg: "",
	dialerProxy: "",
	tcpKeepAliveInterval: "",
	tcpKeepAliveIdle: "",
	tcpUserTimeout: "",
	tcpcongestion: "",
	V6Only: false,
	tcpWindowClamp: "",
	interfaceName: "",
	trustedXForwardedFor: "",
});

const parsePort = (value: string): number | string => {
	if (!value) return 0;
	const normalized = value
		.split(",")
		.map((part) => part.trim())
		.filter(Boolean)
		.join(",");
	const numeric = Number(normalized);
	if (!Number.isNaN(numeric) && numeric > 0) {
		return numeric;
	}
	return normalized;
};

const isValidPortText = (value: string): boolean => {
	const cleaned = value.trim();
	if (!/^\d+$/.test(cleaned)) return false;
	const port = Number(cleaned);
	return Number.isInteger(port) && port >= 1 && port <= 65535;
};

const MULTI_PORT_PROTOCOLS = new Set([
	"vmess",
	"vless",
	"trojan",
	"shadowsocks",
	"hysteria",
]);

export const supportsMultiplePorts = (protocol: string): boolean =>
	MULTI_PORT_PROTOCOLS.has(protocol);

const ASCII_TAG_PROTOCOLS = new Set([
	"ssh",
	"mtproto",
	"web",
	"masterdns",
	"cottendns",
	"vaydns",
	"dnstt",
	"slipstream",
	"soar",
	"openvpn",
	"wireguard",
	"amneziawg",
	"sstp",
	"gre",
	"l2tp",
	"pptp",
	"ikev2",
	"anyconnect",
]);

export const inboundTagAllowsEmoji = (protocol: string): boolean =>
	!ASCII_TAG_PROTOCOLS.has(protocol);

const isValidPortList = (value: string): boolean => {
	const parts = value.split(",").map((part) => part.trim());
	if (!parts.every((part) => isValidPortText(part))) return false;
	const ports = parts.map(Number);
	return new Set(ports).size === ports.length;
};

export const inboundPortNumbers = (value: string): number[] =>
	value
		.split(",")
		.map((part) => Number(part.trim()))
		.filter((port) => Number.isInteger(port) && port > 0);

const isHostPortTarget = (value: string): boolean => {
	const cleaned = value.trim();
	if (!cleaned || cleaned.includes("://") || cleaned.includes("/")) {
		return false;
	}
	if (cleaned.startsWith("[")) {
		const match = cleaned.match(/^\[[^\]]+\]:(\d+)$/);
		return !!match && isValidPortText(match[1]);
	}
	const colon = cleaned.lastIndexOf(":");
	if (colon <= 0 || colon === cleaned.length - 1) {
		return false;
	}
	const host = cleaned.slice(0, colon).trim();
	const port = cleaned.slice(colon + 1).trim();
	return !!host && !host.includes(":") && isValidPortText(port);
};

const hasSchemePathOrPort = (value: string): boolean => {
	const cleaned = value.trim();
	if (!cleaned) return false;
	if (cleaned.includes("://") || cleaned.includes("/")) return true;
	if (cleaned.startsWith("[")) return /^\[[^\]]+\]:\d+$/.test(cleaned);
	return /^[^:]+:\d+$/.test(cleaned);
};

const validatePath = (value: string, label: string): string | null => {
	const cleaned = value.trim();
	if (cleaned && !cleaned.startsWith("/")) {
		return `${label} must start with /.`;
	}
	return null;
};

const validateXPadding = (
	value: string,
	label: string,
	requirePositive = false,
): string | null => {
	const cleaned = value.trim();
	if (!cleaned) return null;
	const match = cleaned.match(/^(\d+)(?:-(\d+))?$/);
	if (!match) {
		return `${label} must look like 100 or 100-1000.`;
	}
	if (match[2] && Number(match[1]) > Number(match[2])) {
		return `${label} range start must be less than or equal to end.`;
	}
	const bounds = match.slice(1).filter(Boolean).map(Number);
	if (
		bounds.some((bound) => !Number.isSafeInteger(bound) || bound > 2147483647)
	) {
		return `${label} must use 32-bit integer values.`;
	}
	if (requirePositive && bounds.some((bound) => bound <= 0)) {
		return `${label} values must be greater than zero.`;
	}
	return null;
};

const validateHTTPToken = (value: string, label: string): string | null => {
	const cleaned = value.trim();
	if (!cleaned) return null;
	if (!/^[!#$%&'*+\-.^_`|~0-9A-Za-z]+$/.test(cleaned)) {
		return `${label} must be a valid HTTP token without spaces or line breaks.`;
	}
	return null;
};

const validateNonNegativeInt32 = (
	value: string,
	label: string,
): string | null => {
	const cleaned = value.trim();
	if (!cleaned) return null;
	if (!/^\d+$/.test(cleaned)) {
		return `${label} must be a non-negative integer.`;
	}
	const parsed = Number(cleaned);
	if (!Number.isSafeInteger(parsed) || parsed > 2147483647) {
		return `${label} must be a 32-bit integer.`;
	}
	return null;
};

const validateIntegerRange = (
	value: string,
	label: string,
	minimum: number,
	maximum = Number.MAX_SAFE_INTEGER,
): string | null => {
	const cleaned = value.trim();
	if (!cleaned) return null;
	const parsed = Number(cleaned);
	if (!/^\d+$/.test(cleaned) || !Number.isSafeInteger(parsed)) {
		return `${label} must be an integer.`;
	}
	if (parsed < minimum || parsed > maximum) {
		return `${label} must be between ${minimum} and ${maximum}.`;
	}
	return null;
};

const validateSignedIntegerRange = (
	value: string,
	label: string,
	minimum: number,
	maximum = Number.MAX_SAFE_INTEGER,
): string | null => {
	const cleaned = value.trim();
	if (!cleaned) return null;
	const parsed = Number(cleaned);
	if (!/^-?\d+$/.test(cleaned) || !Number.isSafeInteger(parsed)) {
		return `${label} must be an integer.`;
	}
	if (parsed < minimum || parsed > maximum) {
		return `${label} must be between ${minimum} and ${maximum}.`;
	}
	return null;
};

const validatePacketSizeRange = (value: string): boolean => {
	const cleaned = value.trim();
	const match = cleaned.match(/^(\d+)-(\d+)$/);
	if (!match) return false;
	const min = Number(match[1]);
	const max = Number(match[2]);
	return (
		Number.isSafeInteger(min) &&
		Number.isSafeInteger(max) &&
		min >= 1 &&
		max >= min &&
		max <= 2048
	);
};

export type InboundFormValidationErrors = Partial<
	Record<keyof InboundFormValues | XhttpDownloadErrorKey, string>
>;

export const inboundFinalMaskCapabilities = (values: InboundFormValues) =>
	getFinalMaskCapabilities({
		protocol: values.protocol,
		network: values.streamNetwork,
		alpn: (values.tlsAlpn ?? []).join(","),
		security: values.streamSecurity,
		flow: values.vlessFlow,
		proxyNetwork: values.shadowsocksNetwork,
	});

export const validateInboundFormFields = (
	values: InboundFormValues,
): InboundFormValidationErrors => {
	const errors: InboundFormValidationErrors = {};
	if (values.protocol === "vless" && values.vlessTestseed.trim()) {
		const seed = values.vlessTestseed.split(/[\s,]+/).filter(Boolean);
		if (seed.length !== 4 || !seed.every((item) => /^\d+$/.test(item))) {
			errors.vlessTestseed = "testseed needs exactly four whole numbers.";
		}
	}
	if (values.protocol !== "hysteria") {
		const maskError = finalMaskValidationError(
			pruneNulls(values.finalmaskRaw ?? {}),
			inboundFinalMaskCapabilities(values),
		);
		if (maskError) errors.finalmaskRaw = maskError;
	}
	if (!values.tag?.trim()) {
		errors.tag = "Inbound tag is required.";
	}
	const portText = values.port ?? "";
	if (values.protocol === "tun") {
		// TUN has no listener, so there is no port to validate.
	} else if (supportsMultiplePorts(values.protocol)) {
		if (!isValidPortList(portText)) {
			errors.port =
				"Enter one port, or several separated by commas such as 443,8443. Each must be between 1 and 65535, without repeats.";
		}
	} else if (!isValidPortText(portText)) {
		errors.port = "Port must be a number between 1 and 65535.";
	}
	const usageCoefficient = Number(values.usageCoefficient);
	if (
		!Number.isFinite(usageCoefficient) ||
		usageCoefficient < 0.01 ||
		usageCoefficient > 100
	) {
		errors.usageCoefficient = "Usage coefficient must be between 0.01 and 100.";
	}
	if (values.protocol === "http" || values.protocol === "mixed") {
		const accounts =
			values.protocol === "http" ? values.httpAccounts : values.socksAccounts;
		const needsAccounts =
			values.protocol === "mixed" && values.socksAuth === "password";
		const incomplete = accounts.some(
			(account) => !!account.user.trim() !== !!account.pass.trim(),
		);
		const filled = accounts.filter(
			(account) => account.user.trim() && account.pass.trim(),
		);
		if (incomplete) {
			errors[values.protocol === "http" ? "httpAccounts" : "socksAccounts"] =
				"Every account needs a user and a password.";
		} else if (needsAccounts && !filled.length) {
			errors.socksAccounts = "Password authentication needs at least one account.";
		}
	}
	if (values.protocol === "tunnel") {
		const hasPortMap = Object.keys(textToPortMap(values.tunnelPortMap)).length > 0;
		if (
			!values.tunnelRewriteAddress.trim() &&
			!hasPortMap &&
			!values.tunnelFollowRedirect
		) {
			errors.tunnelRewriteAddress =
				"Set a target address, a port map entry or follow redirect.";
		}
		if (
			values.tunnelRewritePort.trim() &&
			!isValidPortText(values.tunnelRewritePort)
		) {
			errors.tunnelRewritePort = "Port must be a number between 1 and 65535.";
		}
	}
	if (values.protocol === "masque") {
		const mtu = values.masqueMtu.trim();
		if (mtu && (!/^\d+$/.test(mtu) || Number(mtu) < 1280 || Number(mtu) > 65535)) {
			errors.masqueMtu = "MTU must be between 1280 and 65535.";
		}
		const prefixes = splitLines(values.masqueAddress);
		const isPrefix = (entry: string) => /^[0-9a-fA-F:.]+\/\d{1,3}$/.test(entry);
		const v6 = prefixes.filter((entry) => entry.includes(":")).length;
		if (!prefixes.every(isPrefix) || prefixes.length - v6 > 1 || v6 > 1) {
			errors.masqueAddress =
				"Use at most one IPv4 and one IPv6 prefix, such as 10.14.0.1/24.";
		}
	}
	if (values.protocol === "tun") {
		const mtu = Number(values.tunMtu);
		if (!Number.isInteger(mtu) || mtu < 0) {
			errors.tunMtu = "MTU must be a non-negative integer.";
		}
	}
	if (values.protocol === "wireguard-xray") {
		if (!isWireguardKeyText(values.wgxSecretKey)) {
			errors.wgxSecretKey = "Secret key must be a 32-byte WireGuard key.";
		}
		if (values.wgxPeers.some((peer) => !isWireguardKeyText(peer.publicKey))) {
			errors.wgxPeers = "Every peer needs a 32-byte public key.";
		}
	}
	if (values.protocol === "pptp" && values.port.trim() !== "1723") {
		errors.port = "PPTP port must be 1723.";
	}
	if (values.protocol === "l2tp" && values.port.trim() !== "1701") {
		errors.port = "L2TP/IPsec port must be 1701.";
	}
	if (values.protocol === "ikev2" && values.port.trim() !== "500") {
		errors.port = "IKEv2 port must be 500.";
	}
	if (values.protocol === "shadowsocks") {
		const keyBytes =
			values.shadowsocksMethod === "2022-blake3-aes-128-gcm" ? 16 : 32;
		if (values.shadowsocksMethod.startsWith("2022-")) {
			try {
				const decoded = atob(values.shadowsocksPassword.trim());
				if (decoded.length !== keyBytes) throw new Error("invalid key length");
			} catch {
				errors.shadowsocksPassword = `Shadowsocks 2022 server password must be a base64-encoded ${keyBytes}-byte key.`;
			}
		}
	}
	if (values.protocol === "ssh") {
		const limitError = validateIntegerRange(
			values.sshUserLimit,
			"SSH user limit",
			0,
			64,
		);
		if (limitError) errors.sshUserLimit = limitError;
		const idleError = validateIntegerRange(
			values.sshIdleTimeout,
			"SSH idle timeout",
			30,
			86400,
		);
		if (idleError) errors.sshIdleTimeout = idleError;
	}
	if (values.protocol === "mtproto" || values.protocol === "web") {
		const field = values.protocol === "web" ? "webSecret" : "mtSecret";
		const pattern =
			values.protocol === "web" ? /^(?:dd)?[0-9a-f]{32}$/i : /^[0-9a-f]{32}$/i;
		if (!pattern.test(values[field].trim())) {
			errors[field] = "Proxy secret must contain 32 hexadecimal characters.";
		}
	}
	if (values.protocol === "mtproto") {
		if (!values.mtPublicHost.trim()) {
			errors.mtPublicHost =
				"Public hostname or IP is required for the Telegram link.";
		}
		if (
			values.mtSponsorTag.trim() &&
			!/^[0-9a-f]{32}$/i.test(values.mtSponsorTag.trim())
		) {
			errors.mtSponsorTag =
				"Sponsor tag must contain 32 hexadecimal characters.";
		}
		if (!values.mtModeClassic && !values.mtModeSecure && !values.mtModeTLS) {
			errors.mtModeClassic = "Enable at least one MTProxy connection mode.";
		}
		if (
			values.mtModeTLS &&
			!/^[a-z0-9](?:[a-z0-9.-]*[a-z0-9])?\.[a-z0-9-]+$/i.test(
				values.mtTLSDomain.trim(),
			)
		) {
			errors.mtTLSDomain = "A public FakeTLS hostname is required.";
		}
		const userLimitError = validateIntegerRange(
			values.mtUserLimit,
			"MTProxy IP limit",
			0,
			64,
		);
		if (userLimitError) errors.mtUserLimit = userLimitError;
		const maxConnectionsError = validateIntegerRange(
			values.mtMaxConnections,
			"MTProxy maximum connections",
			0,
			1_000_000,
		);
		if (maxConnectionsError) errors.mtMaxConnections = maxConnectionsError;
	}
	if (isDNSTunnel(values.protocol) && values.port !== "53") {
		errors.port = "DNS tunnels require port 53.";
	}
	if (isMasterDNSCore(values.protocol)) {
		const cotten = values.protocol === "cottendns";
		if (
			!values.masterDNSDomain
				.split(",")
				.every((domain) =>
					/^[a-z0-9](?:[a-z0-9.-]*[a-z0-9])?\.[a-z0-9-]+$/i.test(
						domain.trim(),
					),
				)
		) {
			errors.masterDNSDomain = "A delegated DNS domain is required.";
		}
		const keyLength = masterDNSKeyLength(values.masterDNSEncryption);
		const key = values.masterDNSKey.trim();
		if (key.length !== keyLength || !/^[0-9a-f]+$/i.test(key)) {
			errors.masterDNSKey = `Key must contain ${keyLength} hexadecimal characters.`;
		}
		const usesForward =
			values.dnsMethod === "custom" &&
			(values.masterDNSMode === "TCP" || values.masterDNSExternalSocks);
		if (usesForward && !values.masterDNSForwardIP.trim()) {
			errors.masterDNSForwardIP = "Forward address is required.";
		}
		const forwardPort = Number(values.masterDNSForwardPort);
		if (usesForward && !(forwardPort >= 1 && forwardPort <= 65535)) {
			errors.masterDNSForwardPort = "Forward port is required.";
		}
		const sessionsError = validateIntegerRange(
			values.masterDNSMaxSessions,
			"Maximum sessions",
			1,
			cotten ? 65535 : 255,
		);
		if (sessionsError) errors.masterDNSMaxSessions = sessionsError;
		const streamsError = validateIntegerRange(
			values.masterDNSMaxStreams,
			"Streams per session",
			cotten ? 16 : 1,
			cotten ? 65535 : 1_000_000,
		);
		if (streamsError) errors.masterDNSMaxStreams = streamsError;
		if (cotten) {
			for (const field of ["cottenAdvertiseDomains", "cottenZoneNS"] as const) {
				if (!splitList(values[field]).every(isHostname)) {
					errors[field] = "Use domain names separated by commas.";
				}
			}
		}
	}
	if (values.protocol === "soar") {
		if (!isHostname(values.vayDNSDomain)) {
			errors.vayDNSDomain = "A delegated DNS domain is required.";
		}
		if (!values.soarPrivateKey) {
			errors.soarPublicKey = "Generate a key pair.";
		}
		const ports = values.soarAllowPorts.replace(/\s/g, "");
		if (
			ports &&
			ports !== "any" &&
			!ports.split(",").every((port) => Number(port) >= 1 && Number(port) <= 65535)
		) {
			errors.soarAllowPorts = "Use any or a list of ports.";
		}
		if (values.soarMaxSessions.trim()) {
			const error = validateIntegerRange(
				values.soarMaxSessions,
				"Maximum sessions",
				1,
				32768,
			);
			if (error) errors.soarMaxSessions = error;
		}
		if (values.soarMemoryLimit.trim() && !(Number(values.soarMemoryLimit) >= 64)) {
			errors.soarMemoryLimit = "Use at least 64 MB or leave empty.";
		}
	}
	if (isDNSTunnel(values.protocol) && values.protocol !== "soar") {
		const master = isMasterDNSCore(values.protocol);
		const needsUsers =
			values.dnsMethod === "ssh" || (values.dnsMethod === "socks5" && !master);
		if (needsUsers) {
			const names = new Set<string>();
			if (!values.dnsUsers.length) {
				errors.dnsUsers = "Add at least one user.";
			}
			for (const user of values.dnsUsers) {
				if (!/^[a-z_][a-z0-9_-]{0,31}$/.test(user.username.trim())) {
					errors.dnsUsers =
						"Usernames use lowercase letters, digits, _ and -, up to 32 characters.";
				} else if (names.has(user.username.trim())) {
					errors.dnsUsers = "A username is listed twice.";
				}
				names.add(user.username.trim());
				if (!user.password || /[\r\n]/.test(user.password)) {
					errors.dnsUsers = "Every user needs a password on one line.";
				}
			}
		}
		if (values.dnsMethod === "xray" && !values.dnsXrayInbound) {
			errors.dnsXrayInbound = "Choose the local Xray inbound.";
		}
	}
	if (isForwardTunnel(values.protocol)) {
		if (
			!values.vayDNSDomain.split(",").every(isHostname) ||
			(values.protocol === "dnstt" && values.vayDNSDomain.includes(","))
		) {
			errors.vayDNSDomain = "A delegated DNS domain is required.";
		}
		if (values.dnsMethod === "custom") {
			if (!/^(?:\[[0-9a-f:]+\]|[a-z0-9.-]+):\d{1,5}$/i.test(values.vayDNSUpstream.trim())) {
				errors.vayDNSUpstream = "Proxy address must be host:port.";
			}
		}
		const mtuError = isKeyTunnel(values.protocol)
			? validateIntegerRange(
					values.vayDNSMTU,
					"MTU",
					values.protocol === "dnstt" ? 512 : 377,
					4096,
				)
			: undefined;
		if (mtuError) errors.vayDNSMTU = mtuError;
	}
	if (values.protocol === "slipstream") {
		if (
			Boolean(values.slipstreamCertificate.trim()) !==
			Boolean(values.slipstreamCertificateKey.trim())
		) {
			errors.slipstreamCertificateKey = "Set both certificate and key or neither.";
		}
		for (const field of ["slipstreamMaxConnections", "slipstreamIdleTimeout"] as const) {
			if (values[field].trim() && !/^\d+$/.test(values[field].trim())) {
				errors[field] = "Use a whole number.";
			}
		}
	}
	if (values.protocol === "vaydns" || values.protocol === "slipstream") {
		const fallback = values.vayDNSFallback.trim();
		if (
			fallback &&
			!/^(?:\[[0-9a-f:]+\]|[a-z0-9.-]+):\d{1,5}$/i.test(fallback)
		) {
			errors.vayDNSFallback = "Fallback address must be host:port.";
		}
	}
	if (values.protocol === "vaydns") {
		for (const field of ["vayDNSIdleTimeout", "vayDNSKeepalive"] as const) {
			const value = values[field].trim();
			if (value && !/^(\d+(ms|s|m|h))+$/.test(value)) {
				errors[field] = "Use a duration such as 10s or 2m.";
			}
		}
		const memory = values.vayDNSMaxSilentMemory.trim();
		if (memory && !/^(auto|none|\d+)$/.test(memory)) {
			errors.vayDNSMaxSilentMemory = "Use auto, none or a size in MB.";
		}
		const queue = values.vayDNSQueueSize.trim();
		if (queue && !(/^\d+$/.test(queue) && Number(queue) >= 32)) {
			errors.vayDNSQueueSize = "Queue size must be at least 32.";
		}
		const window = values.vayDNSKCPWindow.trim();
		if (
			window &&
			!(/^\d+$/.test(window) && Number(window) <= Number(queue || 512))
		) {
			errors.vayDNSKCPWindow = "KCP window must not exceed the queue size.";
		}
		const idSize = values.vayDNSClientIDSize.trim();
		if (idSize && !/^[1-9]\d*$/.test(idSize)) {
			errors.vayDNSClientIDSize = "Client ID size must be a positive number.";
		}
	}
	if (values.protocol === "web") {
		if (values.port !== "443") {
			errors.port = "Telegram WEB proxy requires public port 443.";
		}
		if (
			!/^[a-z0-9](?:[a-z0-9.-]*[a-z0-9])?\.[a-z0-9-]+$/i.test(
				values.webHostname.trim(),
			)
		) {
			errors.webHostname = "A public DNS hostname is required.";
		}
		if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(values.webACMEEmail.trim())) {
			errors.webACMEEmail = "A valid ACME email is required.";
		}
		if (
			values.webSiteUpstream.trim() &&
			!/^http:\/\/(?:127(?:\.\d{1,3}){3}|\[::1\]):\d{1,5}$/.test(
				values.webSiteUpstream.trim(),
			)
		) {
			errors.webSiteUpstream =
				"Use a numeric loopback HTTP URL, for example http://127.0.0.1:3000.";
		}
	}
	if (values.tlsPinnedPeerCertSha256.trim()) {
		const invalidPin = values.tlsPinnedPeerCertSha256
			.split(",")
			.some((pin) => !/^[0-9a-f]{64}$/i.test(pin.trim().replaceAll(":", "")));
		if (invalidPin) {
			errors.tlsPinnedPeerCertSha256 =
				"Certificate pins must be comma-separated SHA-256 fingerprints.";
		}
	}
	if (values.streamNetwork === "ws") {
		const error = validatePath(values.wsPath ?? "", "WebSocket path");
		if (error) errors.wsPath = error;
		const heartbeatError = validateNonNegativeInt32(
			values.wsHeartbeatPeriod,
			"WebSocket heartbeat period",
		);
		if (heartbeatError) errors.wsHeartbeatPeriod = heartbeatError;
	}
	if (values.streamNetwork === "kcp") {
		for (const [field, label, minimum, maximum] of [
			["kcpMtu", "mKCP MTU", 21, 4294967295],
			["kcpTti", "mKCP TTI", 10, 1000],
			["kcpUplinkCapacity", "mKCP uplink capacity", 0, 4294967295],
			["kcpDownlinkCapacity", "mKCP downlink capacity", 0, 4294967295],
			["kcpCwndMultiplier", "mKCP congestion window multiplier", 1, 4294967295],
			["kcpMaxSendingWindow", "mKCP maximum sending window", 21, 4294967295],
			["kcpReadBufferSize", "mKCP read buffer size", 0, 4294967295],
			["kcpWriteBufferSize", "mKCP write buffer size", 0, 4294967295],
		] as const) {
			const error = validateIntegerRange(
				values[field],
				label,
				minimum,
				maximum,
			);
			if (error) errors[field] = error;
		}
		const mtu = Number(values.kcpMtu.trim() || 1350);
		const maxSendingWindow = Number(values.kcpMaxSendingWindow.trim());
		if (maxSendingWindow && maxSendingWindow < mtu) {
			errors.kcpMaxSendingWindow =
				"mKCP maximum sending window must be at least the MTU.";
		}
	}
	if (values.streamNetwork === "grpc") {
		for (const [field, label] of [
			["grpcIdleTimeout", "gRPC idle timeout"],
			["grpcHealthCheckTimeout", "gRPC health-check timeout"],
			["grpcInitialWindowsSize", "gRPC initial window size"],
		] as const) {
			const error = validateNonNegativeInt32(values[field], label);
			if (error) errors[field] = error;
		}
	}
	if (values.streamNetwork === "httpupgrade") {
		const error = validatePath(
			values.httpupgradePath ?? "",
			"HTTPUpgrade path",
		);
		if (error) errors.httpupgradePath = error;
	}
	if (values.streamNetwork === "splithttp") {
		const pathError = validatePath(
			values.splithttpPath ?? "",
			"SplitHTTP path",
		);
		if (pathError) errors.splithttpPath = pathError;
		const paddingError = validateXPadding(
			values.splithttpXPaddingBytes ?? "",
			"SplitHTTP xPaddingBytes",
			true,
		);
		if (paddingError) errors.splithttpXPaddingBytes = paddingError;
	}
	if (values.streamNetwork === "xhttp") {
		const pathError = validatePath(values.xhttpPath ?? "", "XHTTP path");
		if (pathError) errors.xhttpPath = pathError;
		const paddingError = validateXPadding(
			values.xhttpPaddingBytes ?? "",
			"XHTTP xPaddingBytes",
			true,
		);
		if (paddingError) errors.xhttpPaddingBytes = paddingError;

		const mode = values.xhttpMode || "auto";
		if (!["auto", "packet-up", "stream-up", "stream-one"].includes(mode)) {
			errors.xhttpMode = "Unsupported XHTTP mode.";
		}
		if (
			values.xhttpPaddingPlacement &&
			!["queryInHeader", "query", "header", "cookie"].includes(
				values.xhttpPaddingPlacement,
			)
		) {
			errors.xhttpPaddingPlacement = "Unsupported padding placement.";
		}
		if (
			values.xhttpPaddingMethod &&
			!["repeat-x", "tokenish"].includes(values.xhttpPaddingMethod)
		) {
			errors.xhttpPaddingMethod = "Unsupported padding method.";
		}
		for (const [field, value, label] of [
			["xhttpPaddingKey", values.xhttpPaddingKey, "Padding key"],
			["xhttpPaddingHeader", values.xhttpPaddingHeader, "Padding header"],
			[
				"xhttpUplinkHTTPMethod",
				values.xhttpUplinkHTTPMethod,
				"Uplink HTTP method",
			],
			["xhttpSessionKey", values.xhttpSessionKey, "Session ID key"],
			["xhttpSeqKey", values.xhttpSeqKey, "Sequence key"],
			["xhttpUplinkDataKey", values.xhttpUplinkDataKey, "Uplink data key"],
		] as const) {
			const error = validateHTTPToken(value ?? "", label);
			if (error) errors[field] = error;
		}
		if (
			values.xhttpSessionPlacement &&
			!["path", "query", "header", "cookie"].includes(
				values.xhttpSessionPlacement,
			)
		) {
			errors.xhttpSessionPlacement = "Unsupported session ID placement.";
		}
		if (
			values.xhttpSeqPlacement &&
			!["path", "query", "header", "cookie"].includes(values.xhttpSeqPlacement)
		) {
			errors.xhttpSeqPlacement = "Unsupported sequence placement.";
		}
		if (
			values.xhttpUplinkDataPlacement &&
			!["auto", "body", "header", "cookie"].includes(
				values.xhttpUplinkDataPlacement,
			)
		) {
			errors.xhttpUplinkDataPlacement = "Unsupported uplink data placement.";
		}
		if (
			["header", "cookie"].includes(values.xhttpUplinkDataPlacement) &&
			mode !== "packet-up"
		) {
			errors.xhttpUplinkDataPlacement =
				"Header and cookie uplink data placement require packet-up mode.";
		}
		if (
			values.xhttpUplinkHTTPMethod.trim().toUpperCase() === "GET" &&
			mode !== "packet-up"
		) {
			errors.xhttpUplinkHTTPMethod = "GET requires packet-up mode.";
		}
		const chunkError = validateXPadding(
			values.xhttpUplinkChunkSize ?? "",
			"XHTTP uplinkChunkSize",
		);
		if (chunkError) errors.xhttpUplinkChunkSize = chunkError;
		const maxHeaderError = validateNonNegativeInt32(
			values.xhttpServerMaxHeaderBytes ?? "",
			"XHTTP serverMaxHeaderBytes",
		);
		if (maxHeaderError) errors.xhttpServerMaxHeaderBytes = maxHeaderError;
		if (values.xhttpSessionIDTable.trim()) {
			const table = values.xhttpSessionIDTable.trim();
			if (!/^[\x20-\x7e]+$/.test(table)) {
				errors.xhttpSessionIDTable =
					"Session ID table must be a predefined name or printable ASCII.";
			}
			const lengthError = validateXPadding(
				values.xhttpSessionIDLength,
				"XHTTP session ID length",
				true,
			);
			if (lengthError) errors.xhttpSessionIDLength = lengthError;
		}
		const keepAliveError = validateSignedIntegerRange(
			values.xhttpXmuxHKeepAlivePeriod,
			"XHTTP XMUX keep-alive period",
			-1,
		);
		if (keepAliveError) errors.xhttpXmuxHKeepAlivePeriod = keepAliveError;
		for (const [field, label] of [
			["xhttpXmuxMaxConcurrency", "XHTTP XMUX max concurrency"],
			["xhttpXmuxMaxConnections", "XHTTP XMUX max connections"],
			["xhttpXmuxCMaxReuseTimes", "XHTTP XMUX connection reuse times"],
			["xhttpXmuxHMaxRequestTimes", "XHTTP XMUX request times"],
			["xhttpXmuxHMaxReusableSecs", "XHTTP XMUX reusable seconds"],
		] as const) {
			const error = validateXPadding(values[field], label);
			if (error) errors[field] = error;
		}
		const rangeCanBePositive = (value: string) =>
			value
				.trim()
				.split("-")
				.some((part) => Number(part) > 0);
		if (
			rangeCanBePositive(values.xhttpXmuxMaxConcurrency) &&
			rangeCanBePositive(values.xhttpXmuxMaxConnections)
		) {
			errors.xhttpXmuxMaxConnections =
				"Max connections cannot be combined with max concurrency.";
		}
		if (
			values.xhttpH2Params.trim() &&
			!parseJsonObject(values.xhttpH2Params)
		) {
			errors.xhttpH2Params = "h2Params must be a JSON object.";
		}
		Object.assign(
			errors,
			validateXhttpDownload(values.xhttpDownload, values.xhttpMode),
		);
	}
	if (values.protocol === "hysteria") {
		if (values.streamNetwork !== "hysteria") {
			errors.streamNetwork = "Hysteria requires the hysteria transport.";
		}
		if (values.streamSecurity !== "tls") {
			errors.streamSecurity = "Hysteria requires TLS security.";
		}
		const idle = Number(values.hysteriaUdpIdleTimeout || "60");
		if (!Number.isInteger(idle) || idle < 2 || idle > 600) {
			errors.hysteriaUdpIdleTimeout =
				"UDP idle timeout must be between 2 and 600 seconds.";
		}
		if (values.hysteriaMasqueradeEnabled) {
			if (
				values.hysteriaMasqueradeType === "proxy" &&
				!/^https?:\/\//i.test(values.hysteriaMasqueradeUrl.trim())
			) {
				errors.hysteriaMasqueradeUrl =
					"Proxy masquerade URL must start with http:// or https://.";
			}
			if (
				values.hysteriaMasqueradeType === "file" &&
				!values.hysteriaMasqueradeDir.trim()
			) {
				errors.hysteriaMasqueradeDir = "File masquerade directory is required.";
			}
		}
		for (const mask of values.hysteriaUdpMasks ?? []) {
			if (!mask.password.trim()) {
				errors.hysteriaUdpMasks = "Salamander UDP mask password is required.";
				break;
			}
			if (mask.mode === "gecko" && !validatePacketSizeRange(mask.packetSize)) {
				errors.hysteriaUdpMasks =
					"Gecko packet size must look like 512-1200 with max <= 2048.";
				break;
			}
		}
	}
	if (
		values.streamSecurity === "tls" &&
		values.protocol !== "hysteria" &&
		values.tlsCipherSuites.trim() &&
		values.tlsFingerprint !== UTLS_FINGERPRINT.UTLS_UNSAFE
	) {
		errors.tlsFingerprint =
			"Custom TLS cipher suites require the unsafe fingerprint (native Go TLS).";
	}
	if (values.protocol === "openvpn") {
		if (!["udp", "tcp"].includes(values.ovTransport)) {
			errors.ovTransport = "OpenVPN transport must be udp or tcp.";
		}
		if (!/^\d{1,3}(\.\d{1,3}){3}\/\d{1,2}$/.test(values.ovIPv4Pool.trim())) {
			errors.ovIPv4Pool = "IPv4 pool must be a CIDR, for example 10.66.0.0/16.";
		}
		if (values.ovTproxyEnabled && !values.ovTunnelPort.trim()) {
			errors.ovTunnelPort = "Tunnel port is required.";
		}
		if (values.ovTunnelPort.trim() && !isValidPortText(values.ovTunnelPort)) {
			errors.ovTunnelPort = "Tunnel port must be a number between 1 and 65535.";
		}
		if (
			values.ovTunnelPort.trim() &&
			isValidPortText(values.ovTunnelPort) &&
			values.ovTunnelPort.trim() === values.port.trim()
		) {
			errors.ovTunnelPort =
				"Tunnel port must be different from the OpenVPN port.";
		}
		if (
			values.ovManagementPort.trim() &&
			!isValidPortText(values.ovManagementPort)
		) {
			errors.ovManagementPort =
				"Management port must be a number between 1 and 65535.";
		}
		if (values.ovRequireDCO) {
			const cipher = values.ovCipher.trim().toUpperCase();
			if (
				cipher &&
				!["AES-256-GCM", "AES-128-GCM", "CHACHA20-POLY1305"].includes(cipher)
			) {
				errors.ovCipher =
					"Require DCO only supports AES-256-GCM, AES-128-GCM, or CHACHA20-POLY1305.";
			}
		}
		if (!values.ovCA.trim()) {
			errors.ovCA = "CA certificate is required.";
		}
		if (!values.ovServerCertificate.trim()) {
			errors.ovServerCertificate = "Server certificate is required.";
		}
		if (!values.ovServerKey.trim()) {
			errors.ovServerKey = "Server key is required.";
		}
	}
	if (values.protocol === "wireguard" || values.protocol === "amneziawg") {
		if (!/^\d{1,3}(\.\d{1,3}){3}\/\d{1,2}$/.test(values.wgIPv4Pool.trim())) {
			errors.wgIPv4Pool = "IPv4 pool must be a CIDR, for example 10.69.0.0/16.";
		}
		if (
			!/^\d{1,3}(\.\d{1,3}){3}\/\d{1,2}$/.test(values.wgServerAddress.trim())
		) {
			errors.wgServerAddress =
				"Server address must be a CIDR, for example 10.69.0.1/16.";
		}
		if (values.wgTproxyEnabled && !values.wgTunnelPort.trim()) {
			errors.wgTunnelPort = "Tunnel port is required.";
		}
		if (values.wgTunnelPort.trim() && !isValidPortText(values.wgTunnelPort)) {
			errors.wgTunnelPort = "Tunnel port must be a number between 1 and 65535.";
		}
		if (
			values.wgTunnelPort.trim() &&
			isValidPortText(values.wgTunnelPort) &&
			values.wgTunnelPort.trim() === values.port.trim()
		) {
			errors.wgTunnelPort =
				"Tunnel port must be different from the WireGuard port.";
		}
		if (!values.wgPrivateKey.trim()) {
			errors.wgPrivateKey = "WireGuard private key is required.";
		}
		const validateWGNumber = (
			key: "wgMTU" | "wgPersistentKeepalive",
			label: string,
			min: number,
			max: number,
		) => {
			const raw = values[key].trim();
			if (!raw) return;
			const parsed = Number(raw);
			if (!Number.isInteger(parsed) || parsed < min || parsed > max) {
				errors[key] = `${label} must be a number between ${min} and ${max}.`;
			}
		};
		validateWGNumber("wgMTU", "MTU", 576, 1500);
		validateWGNumber("wgPersistentKeepalive", "Persistent keepalive", 0, 3600);
		if (values.protocol === "amneziawg") {
			for (const [key, label, min, max] of [
				["awgJc", "Jc", 0, 128],
				["awgJmin", "Jmin", 0, 65535],
				["awgJmax", "Jmax", 0, 65535],
				["awgS1", "S1", 0, 1552],
				["awgS2", "S2", 0, 1608],
			] as const) {
				const error = validateIntegerRange(values[key], label, min, max);
				if (error) errors[key] = error;
			}
			for (const key of ["awgH1", "awgH2", "awgH3", "awgH4"] as const) {
				if (values[key].trim() && !isAwgHeader(values[key])) {
					errors[key] = "Use a number or a low-high range.";
				}
			}
			if (Number(values.awgJmin) > Number(values.awgJmax)) {
				errors.awgJmax = "Jmax must be greater than or equal to Jmin.";
			}
		}
	}
	if (values.protocol === "sstp" || values.protocol === "gre") {
		if (!/^\d{1,3}(\.\d{1,3}){3}\/\d{1,2}$/.test(values.raIPv4Pool.trim())) {
			errors.raIPv4Pool = "IPv4 pool must be a valid CIDR.";
		}
		if (values.raTproxyEnabled && !isValidPortText(values.raTunnelPort)) {
			errors.raTunnelPort = "Tunnel port must be between 1 and 65535.";
		}
		if (values.protocol === "sstp") {
			if (!values.raServerCertificate.trim())
				errors.raServerCertificate = "Server certificate is required.";
			if (!values.raServerKey.trim())
				errors.raServerKey = "Server key is required.";
		}
		if (values.protocol === "gre") {
			if (values.port.trim() !== "47")
				errors.port = "GRE protocol number must be 47.";
			const mtuError = validateIntegerRange(
				values.greMTU,
				"GRE MTU",
				576,
				1500,
			);
			const ttlError = validateIntegerRange(values.greTTL, "GRE TTL", 1, 255);
			if (mtuError) errors.greMTU = mtuError;
			if (ttlError) errors.greTTL = ttlError;
			if (
				values.greLocalAddress.trim() &&
				!/^\d{1,3}(\.\d{1,3}){3}$/.test(values.greLocalAddress.trim())
			) {
				errors.greLocalAddress = "Local address must be an IPv4 address.";
			}
		}
	}
	if (values.protocol === "l2tp" || values.protocol === "pptp") {
		if (!/^\d{1,3}(\.\d{1,3}){3}\/\d{1,2}$/.test(values.l2tpIPv4Pool.trim())) {
			errors.l2tpIPv4Pool =
				"IPv4 pool must be a CIDR, for example 10.67.0.0/16.";
		}
		if (values.l2tpTproxyEnabled && !values.l2tpTunnelPort.trim()) {
			errors.l2tpTunnelPort = "Tunnel port is required.";
		}
		if (
			values.l2tpTunnelPort.trim() &&
			!isValidPortText(values.l2tpTunnelPort)
		) {
			errors.l2tpTunnelPort =
				"Tunnel port must be a number between 1 and 65535.";
		}
		if (
			values.protocol === "l2tp" &&
			values.l2tpTproxyEnabled &&
			values.l2tpTunnelPort.trim() !== "1702"
		) {
			errors.l2tpTunnelPort = "L2TP tunnel port must be 1702.";
		}
		if (
			values.l2tpTunnelPort.trim() &&
			isValidPortText(values.l2tpTunnelPort) &&
			values.l2tpTunnelPort.trim() === values.port.trim()
		) {
			errors.l2tpTunnelPort =
				"Tunnel port must be different from the VPN port.";
		}
		if (values.protocol === "l2tp" && !values.l2tpIPSecPSK.trim()) {
			errors.l2tpIPSecPSK = "IPsec pre-shared key is required.";
		}
		const validateL2TPNumber = (
			key: "l2tpMTU" | "l2tpMRU" | "l2tpLcpEchoInterval" | "l2tpLcpEchoFailure",
			label: string,
			min: number,
			max: number,
		) => {
			const raw = values[key].trim();
			if (!raw) return;
			const parsed = Number(raw);
			if (!Number.isInteger(parsed) || parsed < min || parsed > max) {
				errors[key] = `${label} must be a number between ${min} and ${max}.`;
			}
		};
		validateL2TPNumber("l2tpMTU", "MTU", 576, 1500);
		validateL2TPNumber("l2tpMRU", "MRU", 576, 1500);
		validateL2TPNumber("l2tpLcpEchoInterval", "LCP echo interval", 1, 3600);
		validateL2TPNumber("l2tpLcpEchoFailure", "LCP echo failure", 1, 20);
	}
	if (values.protocol === "ikev2" || values.protocol === "anyconnect") {
		if (!/^\d{1,3}(\.\d{1,3}){3}\/\d{1,2}$/.test(values.raIPv4Pool.trim())) {
			errors.raIPv4Pool = "IPv4 pool must be a valid CIDR.";
		}
		if (values.raTproxyEnabled && !isValidPortText(values.raTunnelPort)) {
			errors.raTunnelPort = "Tunnel port must be between 1 and 65535.";
		}
		if (values.raTunnelPort.trim() === values.port.trim()) {
			errors.raTunnelPort = "Tunnel port must differ from the public port.";
		}
		if (!values.raServerCertificate.trim())
			errors.raServerCertificate = "Server certificate is required.";
		if (!values.raServerKey.trim())
			errors.raServerKey = "Server key is required.";
		if (values.protocol === "ikev2" || values.raAuthMode !== "password") {
			if (!values.raCA.trim()) errors.raCA = "CA certificate is required.";
		}
		if (values.protocol === "ikev2" && !values.raServerIdentity.trim()) {
			errors.raServerIdentity = "Server identity is required.";
		}
		const validateRemoteNumber = (
			key: keyof Pick<
				InboundFormValues,
				| "raMTU"
				| "ikeLifetime"
				| "ikeChildLifetime"
				| "ikeRekeyTime"
				| "ikeDpdDelay"
				| "acMaxClients"
				| "acMaxSameClients"
				| "acCookieTimeout"
				| "acIdleTimeout"
				| "acMobileIdleTimeout"
				| "acSessionTimeout"
				| "acKeepalive"
				| "acDPD"
				| "acMobileDPD"
				| "acAuthTimeout"
				| "acMinReauthTime"
				| "acMaxBanScore"
				| "acBanResetTime"
				| "acRekeyTime"
				| "acSwitchToTCPTimeout"
				| "acStatsReportTime"
				| "acRateLimitMs"
				| "acRXDataPerSec"
				| "acTXDataPerSec"
				| "acOutputBuffer"
				| "acNetPriority"
				| "acNoCompressLimit"
			>,
			label: string,
			min: number,
			max: number,
		) => {
			const raw = values[key].trim();
			if (!raw) return;
			const parsed = Number(raw);
			if (!Number.isInteger(parsed) || parsed < min || parsed > max) {
				errors[key] = `${label} must be between ${min} and ${max}.`;
			}
		};
		if (values.protocol === "anyconnect")
			validateRemoteNumber("raMTU", "MTU", 576, 1500);
		if (values.protocol === "ikev2") {
			if (
				!values.raRedirectGateway &&
				splitLines(values.ikeRoutes).length === 0
			) {
				errors.ikeRoutes =
					"At least one route is required when Redirect gateway is disabled.";
			}
			validateRemoteNumber("ikeLifetime", "IKE lifetime", 60, 2592000);
			validateRemoteNumber("ikeChildLifetime", "Child lifetime", 60, 2592000);
			validateRemoteNumber("ikeRekeyTime", "Rekey time", 0, 2592000);
			validateRemoteNumber("ikeDpdDelay", "DPD delay", 0, 86400);
		} else {
			if (values.acUDPEnabled && !isValidPortText(values.acUDPPort)) {
				errors.acUDPPort = "UDP port must be between 1 and 65535.";
			}
			validateRemoteNumber("acMaxClients", "Max clients", 1, 1000000);
			validateRemoteNumber("acMaxSameClients", "Max same clients", 0, 1000000);
			for (const [key, label] of [
				["acCookieTimeout", "Cookie timeout"],
				["acIdleTimeout", "Idle timeout"],
				["acMobileIdleTimeout", "Mobile idle timeout"],
				["acSessionTimeout", "Session timeout"],
				["acKeepalive", "Keepalive"],
				["acDPD", "DPD"],
				["acMobileDPD", "Mobile DPD"],
			] as const) {
				validateRemoteNumber(key, label, 0, 2592000);
			}
			validateRemoteNumber("acAuthTimeout", "Auth timeout", 1, 86400);
			validateRemoteNumber("acMinReauthTime", "Min reauth time", 0, 2592000);
			validateRemoteNumber("acMaxBanScore", "Max ban score", 0, 1000000);
			validateRemoteNumber("acBanResetTime", "Ban reset time", 0, 2592000);
			validateRemoteNumber("acRekeyTime", "Rekey time", 0, 2592000);
			validateRemoteNumber(
				"acSwitchToTCPTimeout",
				"Switch to TCP timeout",
				0,
				86400,
			);
			validateRemoteNumber("acStatsReportTime", "Stats report time", 0, 86400);
			validateRemoteNumber("acRateLimitMs", "Rate limit", 0, 60000);
			validateRemoteNumber(
				"acRXDataPerSec",
				"RX bytes per second",
				0,
				2147483647,
			);
			validateRemoteNumber(
				"acTXDataPerSec",
				"TX bytes per second",
				0,
				2147483647,
			);
			validateRemoteNumber("acOutputBuffer", "Output buffer", 0, 100000);
			validateRemoteNumber("acNetPriority", "Network priority", 0, 6);
			validateRemoteNumber("acNoCompressLimit", "No-compress limit", 0, 65535);
			if (!/^\d+(\.\d+)+$/.test(values.acCertUserOID.trim())) {
				errors.acCertUserOID = "Certificate user OID is invalid.";
			}
			if (/\r|\n/.test(values.acTLSPriorities)) {
				errors.acTLSPriorities = "TLS priorities must stay on one line.";
			}
			if (
				values.acRestrictToPorts.trim() &&
				!/^[a-zA-Z0-9!(),\- \t]+$/.test(values.acRestrictToPorts.trim())
			) {
				errors.acRestrictToPorts = "Restricted ports expression is invalid.";
			}
			if (
				splitLines(values.acNBNS).some(
					(value) => !/^\d{1,3}(\.\d{1,3}){3}$/.test(value),
				)
			) {
				errors.acNBNS = "NBNS servers must be IPv4 addresses.";
			}
			if (splitLines(values.acSplitDNS).some((value) => /\s/.test(value))) {
				errors.acSplitDNS = "Split DNS entries must be domain names.";
			}
		}
	}
	if (values.streamSecurity === "reality") {
		if (!isHostPortTarget(values.realityTarget ?? "")) {
			errors.realityTarget =
				"REALITY target must be host:port, for example google.com:443.";
		}
		if (!values.realityPrivateKey?.trim()) {
			errors.realityPrivateKey = "REALITY private key is required.";
		}
		const serverNames = splitLines(values.realityServerNames ?? "");
		if (!serverNames.length) {
			errors.realityServerNames = "REALITY server names are required.";
		}
		for (const serverName of serverNames) {
			if (hasSchemePathOrPort(serverName)) {
				errors.realityServerNames =
					"REALITY server names must not include scheme, path, or port.";
				break;
			}
		}
		const shortIds = splitLines(values.realityShortIds ?? "");
		if (!shortIds.length) {
			errors.realityShortIds = "REALITY short IDs are required.";
		}
		for (const shortId of shortIds) {
			if (!/^[0-9a-fA-F]{2,16}$/.test(shortId) || shortId.length % 2 !== 0) {
				errors.realityShortIds =
					"REALITY short IDs must be even-length hex with 2-16 characters.";
				break;
			}
		}
		for (const [field, label] of [
			["realityLimitFallbackUploadAfterBytes", "Upload fallback after bytes"],
			[
				"realityLimitFallbackUploadBytesPerSec",
				"Upload fallback bytes per second",
			],
			[
				"realityLimitFallbackUploadBurstBytesPerSec",
				"Upload fallback burst bytes per second",
			],
			[
				"realityLimitFallbackDownloadAfterBytes",
				"Download fallback after bytes",
			],
			[
				"realityLimitFallbackDownloadBytesPerSec",
				"Download fallback bytes per second",
			],
			[
				"realityLimitFallbackDownloadBurstBytesPerSec",
				"Download fallback burst bytes per second",
			],
		] as const) {
			const error = validateIntegerRange(values[field], label, 0);
			if (error) errors[field] = error;
		}
	}
	return errors;
};

export const validateInboundFormValues = (
	values: InboundFormValues,
): string[] => Object.values(validateInboundFormFields(values));

const cleanObject = (value: Record<string, any>) => {
	Object.keys(value).forEach((key) => {
		const current = value[key];
		if (
			current === undefined ||
			current === null ||
			(typeof current === "string" && current.trim() === "") ||
			(Array.isArray(current) && current.length === 0)
		) {
			delete value[key];
		}
	});
	return value;
};

const parseJsonObject = (text: string) => {
	try {
		const parsed = JSON.parse(text);
		return parsed && typeof parsed === "object" && !Array.isArray(parsed)
			? parsed
			: undefined;
	} catch {
		return undefined;
	}
};

const cleanOptionalObject = (value: Record<string, any>) => {
	const cleaned = cleanObject(value);
	return Object.keys(cleaned).length ? cleaned : undefined;
};

const hasInitialField = (
	initial: RawInbound | null | undefined,
	path: Array<string>,
): boolean => {
	if (!initial || !path.length) return false;
	let current: any = initial;
	for (const key of path) {
		if (!current || typeof current !== "object") {
			return false;
		}
		if (!Object.hasOwn(current, key)) {
			return false;
		}
		current = current[key];
	}
	return true;
};

const normalizeComparable = (value: unknown): unknown => {
	if (value === null || typeof value === "undefined") {
		return null;
	}
	if (typeof value === "string") {
		return value.trim();
	}
	if (typeof value === "number" && Number.isFinite(value)) {
		return value;
	}
	if (typeof value === "boolean") {
		return value;
	}
	return value;
};

const shouldIncludeValue = (
	value: unknown,
	defaultValue: unknown,
	initial: RawInbound | null | undefined,
	path?: Array<string>,
): boolean => {
	if (path && hasInitialField(initial, path)) {
		return true;
	}
	const normalizedValue = normalizeComparable(value);
	if (normalizedValue === null || normalizedValue === "") {
		return false;
	}
	const normalizedDefault = normalizeComparable(defaultValue);
	if (
		typeof normalizedDefault !== "undefined" &&
		normalizedDefault !== null &&
		normalizedValue === normalizedDefault
	) {
		return false;
	}
	return true;
};

const createDefaultProxyAccount = (): ProxyAccountForm => ({
	user: "",
	pass: "",
});

export const createDefaultTlsCertificate = (): TlsCertificateForm => ({
	useFile: true,
	certFile: "",
	keyFile: "",
	cert: "",
	key: "",
	ocspStapling: "",
	oneTimeLoading: false,
	usage: "encipherment",
	buildChain: false,
});

const createDefaultHeader = (): HeaderForm => ({
	name: "",
	value: "",
});

export const createDefaultWireguardPeer = (): WireguardPeerForm => {
	const keys = generateWireguardKeypair();
	return {
		publicKey: keys.publicKey,
		privateKey: keys.privateKey,
		preSharedKey: "",
		allowedIPs: "",
		keepAlive: "",
		comment: "",
	};
};

const createRandomProxyAccount = (): ProxyAccountForm => ({
	user: randomLowerAndNum(8),
	pass: randomLowerAndNum(12),
});

const portMapToText = (value: unknown): string =>
	value && typeof value === "object" && !Array.isArray(value)
		? Object.entries(value as Record<string, unknown>)
				.map(([port, target]) => `${port}=${target}`)
				.join("\n")
		: "";

const textToPortMap = (value: string): Record<string, string> => {
	const map: Record<string, string> = {};
	for (const line of value.split("\n")) {
		const index = line.indexOf("=");
		if (index < 1) continue;
		const port = line.slice(0, index).trim();
		const target = line.slice(index + 1).trim();
		if (port && target) map[port] = target;
	}
	return map;
};

const isWireguardKeyText = (value: string): boolean => {
	const text = value.trim();
	if (/^[0-9a-fA-F]{64}$/.test(text)) return true;
	try {
		const normalized = text.replace(/-/g, "+").replace(/_/g, "/");
		return atob(normalized.padEnd(Math.ceil(normalized.length / 4) * 4, "=")).length === 32;
	} catch {
		return false;
	}
};

const accountToForm = (
	account: Record<string, any> | undefined,
): ProxyAccountForm => ({
	user: account?.user ?? "",
	pass: account?.pass ?? "",
});

const formToAccount = (account: ProxyAccountForm) =>
	cleanObject({
		user: account.user?.trim(),
		pass: account.pass?.trim(),
	});

const parseOptionalNumber = (value: unknown): number | undefined => {
	if (value === "" || value === null || typeof value === "undefined") {
		return undefined;
	}
	const parsed = Number(value);
	return Number.isFinite(parsed) ? parsed : undefined;
};

const certificateToForm = (
	certificate: Record<string, any>,
): TlsCertificateForm => {
	const hasFile =
		typeof certificate?.certificateFile === "string" ||
		typeof certificate?.keyFile === "string";
	const certContent = Array.isArray(certificate?.certificate)
		? certificate.certificate.join("\n")
		: (certificate?.certificate ?? "");
	const keyContent = Array.isArray(certificate?.key)
		? certificate.key.join("\n")
		: (certificate?.key ?? "");
	return {
		useFile: hasFile || (!certContent && !keyContent),
		certFile: certificate?.certificateFile ?? "",
		keyFile: certificate?.keyFile ?? "",
		cert: certContent ?? "",
		key: keyContent ?? "",
		ocspStapling: toInputValue(certificate?.ocspStapling),
		oneTimeLoading: Boolean(certificate?.oneTimeLoading),
		usage: certificate?.usage ?? "encipherment",
		buildChain: Boolean(certificate?.buildChain),
	};
};

const certificateFromForm = (
	certificate: TlsCertificateForm,
): Record<string, any> => {
	if (certificate.useFile) {
		return cleanObject({
			certificateFile: certificate.certFile?.trim(),
			keyFile: certificate.keyFile?.trim(),
			ocspStapling: parseOptionalNumber(certificate.ocspStapling),
			oneTimeLoading: certificate.oneTimeLoading,
			usage: certificate.usage || undefined,
			buildChain:
				certificate.usage === "issue" ? certificate.buildChain : undefined,
		});
	}
	return cleanObject({
		certificate: certificate.cert ? certificate.cert.split("\n") : [],
		key: certificate.key ? certificate.key.split("\n") : [],
		ocspStapling: parseOptionalNumber(certificate.ocspStapling),
		oneTimeLoading: certificate.oneTimeLoading,
		usage: certificate.usage || undefined,
		buildChain:
			certificate.usage === "issue" ? certificate.buildChain : undefined,
	});
};

const buildSockoptSettings = (values: InboundFormValues) => {
	if (!values.sockoptEnabled) {
		return undefined;
	}
	const sockopt = values.sockopt;
	const payload = {
		...(values.sockoptRawSettings &&
		typeof values.sockoptRawSettings === "object"
			? values.sockoptRawSettings
			: {}),
		acceptProxyProtocol: sockopt.acceptProxyProtocol,
		tcpFastOpen: sockopt.tcpFastOpen,
		mark: parseOptionalNumber(sockopt.mark),
		tproxy: sockopt.tproxy || undefined,
		tcpMptcp: sockopt.tcpMptcp,
		penetrate: sockopt.penetrate,
		domainStrategy: sockopt.domainStrategy || undefined,
		tcpMaxSeg: parseOptionalNumber(sockopt.tcpMaxSeg),
		dialerProxy: sockopt.dialerProxy || undefined,
		tcpKeepAliveInterval: parseOptionalNumber(sockopt.tcpKeepAliveInterval),
		tcpKeepAliveIdle: parseOptionalNumber(sockopt.tcpKeepAliveIdle),
		tcpUserTimeout: parseOptionalNumber(sockopt.tcpUserTimeout),
		tcpcongestion: sockopt.tcpcongestion || undefined,
		V6Only: sockopt.V6Only,
		tcpWindowClamp: parseOptionalNumber(sockopt.tcpWindowClamp),
		interface: sockopt.interfaceName || undefined,
		trustedXForwardedFor: splitLines(sockopt.trustedXForwardedFor),
	};
	return cleanObject(payload);
};

export const createDefaultInboundForm = (
	protocol: Protocol = "vless",
): InboundFormValues => ({
	tag: "",
	listen: "",
	port: defaultPortText(protocol),
	protocol,
	usageCoefficient: "1",
	tcpAcceptProxyProtocol: false,
	wsAcceptProxyProtocol: false,
	httpupgradeAcceptProxyProtocol: false,
	disableInsecureEncryption: true,
	vlessDecryption: "none",
	vlessEncryption: "",
	vlessFlow: "",
	fallbacks: [],
	shadowsocksNetwork: "tcp,udp",
	shadowsocksMethod: "chacha20-ietf-poly1305",
	shadowsocksPassword: "",
	shadowsocksIvCheck: false,
	hysteriaVersion: "2",
	hysteriaUdpIdleTimeout: "60",
	hysteriaMasqueradeEnabled: false,
	hysteriaMasqueradeType: "",
	hysteriaMasqueradeDir: "",
	hysteriaMasqueradeUrl: "",
	hysteriaMasqueradeRewriteHost: false,
	hysteriaMasqueradeInsecure: false,
	hysteriaMasqueradeContent: "",
	hysteriaMasqueradeStatusCode: "",
	hysteriaMasqueradeHeaders: [],
	hysteriaUdpMasks:
		protocol === "hysteria" ? [createDefaultHysteriaUdpMask()] : [],
	hysteriaQuicParams: createDefaultHysteriaQuicParams(),
	sshUserLimit: "0",
	sshIdleTimeout: "300",
	mtSecret: randomHex(),
	mtSponsorTag: "",
	mtPublicHost: "",
	mtModeClassic: true,
	mtModeSecure: true,
	mtModeTLS: true,
	mtTLSDomain: "www.google.com",
	mtUserLimit: "0",
	mtMaxConnections: "0",
	webHostname: "",
	webACMEEmail: "",
	webSecret: randomHex(),
	webSiteUpstream: "",
	masterDNSDomain: "",
	masterDNSEncryption: "5",
	masterDNSKey: generateMasterDNSKey("5"),
	masterDNSMode: "SOCKS5",
	masterDNSForwardIP: "",
	masterDNSForwardPort: "",
	masterDNSExternalSocks: false,
	masterDNSSocksUser: "",
	masterDNSSocksPass: "",
	masterDNSUpstreams: "1.1.1.1:53, 1.0.0.1:53",
	masterDNSUpload: ["0", "1", "2", "3"],
	masterDNSDownload: ["0", "1", "2", "3"],
	masterDNSMaxSessions: "255",
	masterDNSMaxStreams: "2000",
	masterDNSLogLevel: "WARN",
	masterDNSExtra: "",
	vayDNSDomain: "",
	...vayDNSKeys(),
	dnsMethod: "socks5",
	dnsUsers: [newDNSUser()],
	dnsXrayInbound: "",
	vayDNSUpstream: "",
	vayDNSMTU: "1232",
	vayDNSLogLevel: "warning",
	vayDNSDnsttCompat: false,
	vayDNSIdleTimeout: "",
	vayDNSKeepalive: "",
	vayDNSMaxSilentMemory: "",
	vayDNSQueueSize: "",
	vayDNSKCPWindow: "",
	vayDNSQueueOverflow: "",
	vayDNSClientIDSize: "",
	vayDNSRecordType: "",
	vayDNSFallback: "",
	vayDNSTCP: true,
	cottenAdvertiseDomains: "",
	cottenZoneNS: "",
	cottenFECDownload: false,
	cottenTCP: true,
	slipstreamCertificate: "",
	slipstreamCertificateKey: "",
	slipstreamMaxConnections: "",
	slipstreamIdleTimeout: "",
	soarPrivateKey: "",
	soarPublicKey: "",
	soarAllowPorts: "80,443",
	soarMaxSessions: "",
	soarMemoryLimit: "",
	soarAccess: "",
	soarTCP: true,
	soarVerbose: false,
	sniffingEnabled: supportsSniffing(protocol),
	sniffingDestinations: ["http", "tls"],
	sniffingRouteOnly: false,
	sniffingMetadataOnly: false,
	sniffingIpsExcluded: "",
	sniffingDomainsExcluded: "",
	streamNetwork: protocol === "hysteria" ? "hysteria" : "tcp",
	streamSecurity: protocol === "hysteria" ? "tls" : "none",
	tlsServerName: "",
	tlsMinVersion: "1.2",
	tlsMaxVersion: "1.3",
	tlsCipherSuites: "",
	tlsRejectUnknownSni: false,
	tlsVerifyPeerCertByName: "",
	tlsPinnedPeerCertSha256: "",
	tlsCurvePreferences: "",
	tlsDisableSystemRoot: false,
	tlsEnableSessionResumption: false,
	tlsCertificates: [createDefaultTlsCertificate()],
	tlsAlpn:
		protocol === "hysteria"
			? [ALPN_OPTION.H3]
			: [ALPN_OPTION.H2, ALPN_OPTION.HTTP1],
	tlsEchServerKeys: "",
	tlsAllowInsecure: false,
	tlsFingerprint: protocol === "hysteria" ? "" : UTLS_FINGERPRINT.UTLS_CHROME,
	tlsEchConfigList: "",
	tlsRawSettings: {},
	realityShow: false,
	realityXver: "0",
	realityFingerprint: UTLS_FINGERPRINT.UTLS_CHROME,
	realityTarget: "",
	realityPrivateKey: "",
	realityServerNames: "",
	realityShortIds: "",
	realityMaxTimediff: "0",
	realityMinClientVer: "",
	realityMaxClientVer: "",
	realitySpiderX: "/",
	realityServerName: "",
	realityPublicKey: "",
	realityMldsa65Seed: "",
	realityMldsa65Verify: "",
	realityLimitFallbackUploadAfterBytes: "",
	realityLimitFallbackUploadBytesPerSec: "",
	realityLimitFallbackUploadBurstBytesPerSec: "",
	realityLimitFallbackDownloadAfterBytes: "",
	realityLimitFallbackDownloadBytesPerSec: "",
	realityLimitFallbackDownloadBurstBytesPerSec: "",
	realityRawSettings: {},
	wsPath: "/",
	wsHost: "",
	wsHeaders: [],
	wsHeartbeatPeriod: "",
	tcpHeaderType: "none",
	tcpHttpHosts: "",
	tcpHttpPath: "/",
	grpcServiceName: "",
	grpcAuthority: "",
	grpcMultiMode: false,
	grpcIdleTimeout: "",
	grpcHealthCheckTimeout: "",
	grpcPermitWithoutStream: false,
	grpcInitialWindowsSize: "",
	grpcUserAgent: "",
	kcpHeaderType: "none",
	kcpSeed: "",
	kcpMtu: "",
	kcpTti: "",
	kcpUplinkCapacity: "",
	kcpDownlinkCapacity: "",
	kcpCwndMultiplier: "",
	kcpMaxSendingWindow: "",
	kcpCongestion: false,
	kcpReadBufferSize: "",
	kcpWriteBufferSize: "",
	quicSecurity: "",
	quicKey: "",
	quicHeaderType: "none",
	httpPath: "/",
	httpHost: "",
	httpupgradePath: "/",
	httpupgradeHost: "",
	httpupgradeHeaders: [createDefaultHeader()],
	splithttpPath: "/",
	splithttpHost: "",
	splithttpScMaxConcurrentPosts: "100-200",
	splithttpScMaxEachPostBytes: "1000000-2000000",
	splithttpScMinPostsIntervalMs: "10-50",
	splithttpNoSSEHeader: false,
	splithttpXPaddingBytes: "100-1000",
	splithttpXmuxMaxConcurrency: "16-32",
	splithttpXmuxMaxConnections: "0",
	splithttpXmuxCMaxReuseTimes: "64-128",
	splithttpXmuxCMaxLifetimeMs: "0",
	splithttpMode: "auto",
	splithttpNoGRPCHeader: false,
	splithttpHeaders: [createDefaultHeader()],
	xhttpHost: "",
	xhttpPath: "",
	xhttpHeaders: [],
	xhttpMode: "",
	xhttpScMaxBufferedPosts: "",
	xhttpScMaxEachPostBytes: "",
	xhttpScMinPostsIntervalMs: "",
	xhttpScStreamUpServerSecs: "",
	xhttpPaddingBytes: "",
	xhttpNoSSEHeader: false,
	xhttpNoGRPCHeader: false,
	xhttpPaddingObfsMode: false,
	xhttpPaddingKey: "",
	xhttpPaddingHeader: "",
	xhttpPaddingPlacement: "",
	xhttpPaddingMethod: "",
	xhttpUplinkHTTPMethod: "",
	xhttpSessionPlacement: "",
	xhttpSessionKey: "",
	xhttpSessionIDTable: "",
	xhttpSessionIDLength: "",
	xhttpSeqPlacement: "",
	xhttpSeqKey: "",
	xhttpUplinkDataPlacement: "",
	xhttpUplinkDataKey: "",
	xhttpUplinkChunkSize: "",
	xhttpServerMaxHeaderBytes: "",
	xhttpXmuxMaxConcurrency: "",
	xhttpXmuxMaxConnections: "",
	xhttpXmuxCMaxReuseTimes: "",
	xhttpXmuxHMaxRequestTimes: "",
	xhttpXmuxHMaxReusableSecs: "",
	xhttpXmuxHKeepAlivePeriod: "",
	xhttpDownload: createDefaultXhttpDownload(),
	xhttpRawSettings: {},
	xhttpH2Params: "",
	finalmaskRaw: {},
	streamRaw: {},
	hysteriaMasqueradeXForwarded: false,
	vlessTestseed: "",
	vlessSelectedAuth: "",
	sockoptEnabled: false,
	sockopt: createDefaultSockopt(),
	sockoptRawSettings: {},
	httpAccounts: [createRandomProxyAccount()],
	httpAllowTransparent: false,
	socksAuth: protocol === "mixed" ? "password" : "noauth",
	socksAccounts: [createRandomProxyAccount()],
	socksUdpEnabled: false,
	socksUdpIp: "127.0.0.1",
	masqueAddress: "10.14.0.1/24\nfd14::1/64",
	masqueMtu: "",
	masquePath: "/.well-known/masque/ip/*/*/",
	tunnelRewriteAddress: "",
	tunnelRewritePort: "",
	tunnelPortMap: "",
	tunnelAllowedNetwork: "tcp,udp",
	tunnelFollowRedirect: false,
	tunName: "xray0",
	tunDesc: "",
	tunMtu: "1500",
	tunGateway: "",
	tunDns: "",
	tunUserLevel: "0",
	tunAutoRoutingTable: "",
	tunAutoOutboundsInterface: "auto",
	tunAutoSystemDnsToGateway: "",
	tunWfpBlockLeak: "",
	wgxSecretKey:
		protocol === "wireguard-xray" ? generateWireguardKeypair().privateKey : "",
	wgxMtu: "1420",
	wgxNoKernelTun: false,
	wgxDns: "",
	wgxPeers: [],
	ovTransport: "udp",
	ovTunnelPort: "",
	ovIPv4Pool: "10.66.0.0/16",
	ovDNSServers: "1.1.1.1\n8.8.8.8",
	ovRedirectGateway: true,
	ovTproxyEnabled: true,
	ovRequireDCO: false,
	ovAccountingEnabled: true,
	ovManagementPort: "",
	ovCipher: "AES-256-GCM",
	ovAuth: "SHA256",
	ovInlineCA: true,
	ovSetClientCertNone: true,
	ovAuthNoCache: true,
	ovEmbedCredentials: true,
	ovRouteNoPull: false,
	ovBlockOutsideDNS: false,
	ovCA: "",
	ovServerCertificate: "",
	ovServerKey: "",
	ovDH: "",
	ovTlsCrypt: "",
	ovTlsAuth: "",
	ovExtraClientConfig: "",
	wgTunnelPort: "",
	wgIPv4Pool: protocol === "amneziawg" ? "10.73.0.0/16" : "10.69.0.0/16",
	wgServerAddress: protocol === "amneziawg" ? "10.73.0.1/16" : "10.69.0.1/16",
	wgPrivateKey: "",
	wgPublicKey: "",
	wgMTU: "1420",
	wgPersistentKeepalive: "25",
	wgTproxyEnabled: true,
	wgNatEnabled: false,
	wgAccountingEnabled: true,
	awgJc: "4",
	awgJmin: "8",
	awgJmax: "80",
	awgS1: "77",
	awgS2: "90",
	awgH1: "123456789",
	awgH2: "234567891",
	awgH3: "345678912",
	awgH4: "456789123",
	awgExtra: awgExtraFromSettings({}),
	greLocalAddress: "",
	greMTU: "1476",
	greTTL: "64",
	l2tpTunnelPort:
		protocol === "l2tp" ? "1702" : protocol === "pptp" ? "41942" : "",
	l2tpIPv4Pool: "10.67.0.0/16",
	l2tpDNSServers: "1.1.1.1\n8.8.8.8",
	l2tpIPSecPSK: protocol === "l2tp" ? defaultL2TPPSK() : "",
	l2tpRedirectGateway: true,
	l2tpTproxyEnabled: true,
	l2tpAccountingEnabled: true,
	l2tpMTU: "1410",
	l2tpMRU: "1410",
	l2tpLcpEchoInterval: "30",
	l2tpLcpEchoFailure: "4",
	raAuthMode: "password",
	raTunnelPort:
		protocol === "sstp" ? "41945" : protocol === "gre" ? "41946" : "",
	raIPv4Pool:
		protocol === "ikev2"
			? "10.70.0.0/16"
			: protocol === "sstp"
				? "10.72.0.0/16"
				: protocol === "gre"
					? "10.74.0.0/16"
					: "10.71.0.0/16",
	raDNSServers: "1.1.1.1\n8.8.8.8",
	raTproxyEnabled: true,
	raAccountingEnabled: true,
	raRedirectGateway: true,
	raCA: "",
	raServerCertificate: "",
	raServerKey: "",
	raCertificateNames: "",
	raServerIdentity: "",
	raMTU: "1400",
	ikeProposals:
		"aes256-sha256-modp2048,aes256-sha384-modp3072,aes256gcm16-prfsha384-ecp384",
	ikeEspProposals: "aes256-sha256,aes256gcm16-ecp384",
	ikeMobike: true,
	ikeFragmentation: "yes",
	ikeReauth: false,
	ikeSendCert: true,
	ikeLifetime: "10800",
	ikeChildLifetime: "3600",
	ikeRekeyTime: "3000",
	ikeDpdDelay: "30",
	ikeRoutes: "",
	acUDPEnabled: true,
	acUDPPort: protocol === "anyconnect" ? "443" : "",
	acListenHost: "",
	acUDPListenHost: "",
	acListenHostIsDynDNS: false,
	acMaxClients: "1024",
	acMaxSameClients: "0",
	acCookieTimeout: "300",
	acIdleTimeout: "1200",
	acMobileIdleTimeout: "2400",
	acSessionTimeout: "0",
	acKeepalive: "300",
	acDPD: "60",
	acMobileDPD: "300",
	acAuthTimeout: "240",
	acMinReauthTime: "300",
	acMaxBanScore: "80",
	acBanResetTime: "1200",
	acRekeyTime: "172800",
	acRekeyMethod: "ssl",
	acSwitchToTCPTimeout: "25",
	acStatsReportTime: "0",
	acRateLimitMs: "100",
	acRXDataPerSec: "0",
	acTXDataPerSec: "0",
	acOutputBuffer: "0",
	acNetPriority: "0",
	acNoCompressLimit: "256",
	acCompression: false,
	acCiscoCompat: true,
	acDTLSPSK: true,
	acDTLSLegacy: true,
	acCiscoSVCCompat: false,
	acClientBypassProtocol: false,
	acMatchTLSDTLSCiphers: false,
	acDenyRoaming: false,
	acPersistentCookies: false,
	acTryMTUDiscovery: false,
	acPingLeases: false,
	acTunnelAllDNS: true,
	acRestrictToRoutes: false,
	acRestrictToPorts: "",
	acRoutes: "",
	acNoRoutes: "",
	acNBNS: "",
	acSplitDNS: "",
	acBanner: "",
	acPreLoginBanner: "",
	acDefaultDomain: "",
	acTLSPriorities:
		"NORMAL:%SERVER_PRECEDENCE:%COMPAT:-VERS-SSL3.0:-VERS-TLS1.0:-VERS-TLS1.1",
	acCertUserOID: "2.5.4.3",
	targetIds: ["master"],
});

const fallbackToForm = (fallback: Record<string, any>): FallbackForm => ({
	dest: fallback?.dest?.toString() ?? "",
	path: fallback?.path ?? "",
	type: fallback?.type ?? "",
	alpn: Array.isArray(fallback?.alpn)
		? fallback.alpn.join(",")
		: (fallback?.alpn ?? ""),
	xver: fallback?.xver?.toString() ?? "",
});

const formToFallback = (fallback: FallbackForm) => {
	const payload: Record<string, any> = {
		dest: fallback.dest?.trim(),
		path: fallback.path?.trim(),
		type: fallback.type?.trim(),
		xver: fallback.xver ? Number(fallback.xver) : undefined,
	};
	if (fallback.alpn) {
		payload.alpn = fallback.alpn
			.split(",")
			.map((item) => item.trim())
			.filter(Boolean);
	}
	return cleanObject(payload);
};

const PASSTHROUGH_NETWORKS = ["xdrive"];

export const rawInboundToFormValues = (raw: RawInbound): InboundFormValues => {
	const protocol = protocolOptions.includes(raw.protocol as Protocol)
		? (raw.protocol as Protocol)
		: "vless";
	const base = createDefaultInboundForm(protocol);
	const settings = raw.settings ?? {};
	const wireguardLike = protocol === "wireguard" || protocol === "amneziawg";
	const remoteAccessLike =
		protocol === "ikev2" ||
		protocol === "anyconnect" ||
		protocol === "sstp" ||
		protocol === "gre";
	const sniffing = raw.sniffing ?? {};
	const stream = raw.streamSettings?.xhttpSettings
		? {
				...raw.streamSettings,
				xhttpSettings: flattenXhttpExtra(raw.streamSettings.xhttpSettings),
			}
		: (raw.streamSettings ?? {});
	const tlsSettings = stream.tlsSettings ?? {};
	const tlsSettingsMeta =
		tlsSettings && typeof tlsSettings.settings === "object"
			? tlsSettings.settings
			: {};
	const rawTlsSettings =
		stream.tlsSettings !== undefined && stream.tlsSettings !== null
			? JSON.parse(JSON.stringify(stream.tlsSettings))
			: {};
	const realitySettings = stream.realitySettings ?? {};
	const hysteriaSettings = stream.hysteriaSettings ?? {};
	const hysteriaMasquerade =
		hysteriaSettings && typeof hysteriaSettings.masquerade === "object"
			? hysteriaSettings.masquerade
			: {};
	const finalmask =
		stream.finalmask && typeof stream.finalmask === "object"
			? stream.finalmask
			: {};
	const hysteriaUdpMasks = Array.isArray(finalmask.udp)
		? finalmask.udp
				.filter((mask: Record<string, any>) => mask?.type === "salamander")
				.map((mask: Record<string, any>) => {
					const settings =
						mask.settings && typeof mask.settings === "object"
							? mask.settings
							: {};
					const packetSize = toInputValue(settings.packetSize);
					return {
						type: "salamander" as const,
						mode: packetSize ? ("gecko" as const) : ("salamander" as const),
						password: settings.password?.toString() ?? "",
						packetSize,
					};
				})
		: [];
	const hysteriaQuicSettings =
		finalmask.quicParams && typeof finalmask.quicParams === "object"
			? finalmask.quicParams
			: null;
	const hysteriaUdpHop =
		hysteriaQuicSettings?.udpHop &&
		typeof hysteriaQuicSettings.udpHop === "object"
			? hysteriaQuicSettings.udpHop
			: null;
	const realitySettingsMeta =
		realitySettings && typeof realitySettings.settings === "object"
			? realitySettings.settings
			: {};
	const rawRealitySettings =
		stream.realitySettings !== undefined && stream.realitySettings !== null
			? JSON.parse(JSON.stringify(stream.realitySettings))
			: {};
	const tlsCertificates = Array.isArray(tlsSettings.certificates)
		? tlsSettings.certificates.map((cert: Record<string, any>) =>
				certificateToForm(cert),
			)
		: base.tlsCertificates;
	const tlsAlpn = parseStringList(tlsSettings.alpn);
	const realityServerNames = parseStringList(realitySettings.serverNames);
	if (!realityServerNames.length) {
		realityServerNames.push(
			...parseStringList(
				realitySettings.serverName ??
					realitySettingsMeta.serverName ??
					realitySettingsMeta.sni,
			),
		);
	}
	const realityShortIds = parseStringList(realitySettings.shortIds);
	if (!realityShortIds.length) {
		realityShortIds.push(
			...parseStringList(
				realitySettings.shortId ??
					realitySettingsMeta.shortIds ??
					realitySettingsMeta.shortId,
			),
		);
	}

	return {
		...base,
		tag: raw.tag ?? "",
		listen: raw.listen ?? "",
		port: raw.port?.toString() ?? "",
		disableInsecureEncryption: Boolean(
			settings.disableInsecureEncryption ?? base.disableInsecureEncryption,
		),
		vlessDecryption: settings.decryption ?? base.vlessDecryption,
		vlessEncryption: settings.encryption ?? base.vlessEncryption,
		fallbacks: Array.isArray(settings.fallbacks)
			? settings.fallbacks.map((item: Record<string, any>) =>
					fallbackToForm(item),
				)
			: base.fallbacks,
		vlessFlow:
			settings.flow === "xtls-rprx-vision" ? settings.flow : base.vlessFlow,
		shadowsocksNetwork:
			settings.network && ["tcp", "udp", "tcp,udp"].includes(settings.network)
				? (settings.network as InboundFormValues["shadowsocksNetwork"])
				: base.shadowsocksNetwork,
		shadowsocksMethod: settings.method ?? base.shadowsocksMethod,
		shadowsocksPassword: settings.password ?? base.shadowsocksPassword,
		shadowsocksIvCheck: Boolean(settings.ivCheck ?? base.shadowsocksIvCheck),
		hysteriaVersion: toInputValue(
			settings.version ?? hysteriaSettings.version ?? base.hysteriaVersion,
		),
		hysteriaUdpIdleTimeout: toInputValue(
			hysteriaSettings.udpIdleTimeout ?? base.hysteriaUdpIdleTimeout,
		),
		hysteriaMasqueradeEnabled: Boolean(hysteriaMasquerade.type),
		hysteriaMasqueradeType:
			(hysteriaMasquerade.type as InboundFormValues["hysteriaMasqueradeType"]) ??
			base.hysteriaMasqueradeType,
		hysteriaMasqueradeDir: hysteriaMasquerade.dir ?? base.hysteriaMasqueradeDir,
		hysteriaMasqueradeUrl: hysteriaMasquerade.url ?? base.hysteriaMasqueradeUrl,
		hysteriaMasqueradeRewriteHost: Boolean(
			hysteriaMasquerade.rewriteHost ?? base.hysteriaMasqueradeRewriteHost,
		),
		hysteriaMasqueradeInsecure: Boolean(
			hysteriaMasquerade.insecure ?? base.hysteriaMasqueradeInsecure,
		),
		hysteriaMasqueradeContent:
			hysteriaMasquerade.content ?? base.hysteriaMasqueradeContent,
		hysteriaMasqueradeStatusCode: toInputValue(
			hysteriaMasquerade.statusCode ?? base.hysteriaMasqueradeStatusCode,
		),
		hysteriaMasqueradeHeaders: hysteriaMasquerade.headers
			? headersToForm(hysteriaMasquerade.headers)
			: base.hysteriaMasqueradeHeaders,
		hysteriaUdpMasks: hysteriaUdpMasks.length
			? hysteriaUdpMasks
			: base.hysteriaUdpMasks,
		hysteriaQuicParams: hysteriaQuicSettings
			? {
					...base.hysteriaQuicParams,
					enabled: true,
					congestion:
						hysteriaQuicSettings.congestion ??
						base.hysteriaQuicParams.congestion,
					bbrProfile:
						hysteriaQuicSettings.bbrProfile ??
						base.hysteriaQuicParams.bbrProfile,
					debug: Boolean(
						hysteriaQuicSettings.debug ?? base.hysteriaQuicParams.debug,
					),
					brutalUp:
						hysteriaQuicSettings.brutalUp ?? base.hysteriaQuicParams.brutalUp,
					brutalDown:
						hysteriaQuicSettings.brutalDown ??
						base.hysteriaQuicParams.brutalDown,
					udpHopEnabled: Boolean(hysteriaUdpHop),
					udpHopPorts:
						hysteriaUdpHop?.ports ?? base.hysteriaQuicParams.udpHopPorts,
					udpHopInterval:
						hysteriaUdpHop?.interval ?? base.hysteriaQuicParams.udpHopInterval,
					maxIdleTimeout: toInputValue(
						hysteriaQuicSettings.maxIdleTimeout ??
							base.hysteriaQuicParams.maxIdleTimeout,
					),
					keepAlivePeriod: toInputValue(
						hysteriaQuicSettings.keepAlivePeriod ??
							base.hysteriaQuicParams.keepAlivePeriod,
					),
					disablePathMTUDiscovery: Boolean(
						hysteriaQuicSettings.disablePathMTUDiscovery ??
							base.hysteriaQuicParams.disablePathMTUDiscovery,
					),
					maxIncomingStreams: toInputValue(
						hysteriaQuicSettings.maxIncomingStreams ??
							base.hysteriaQuicParams.maxIncomingStreams,
					),
					initStreamReceiveWindow: toInputValue(
						hysteriaQuicSettings.initStreamReceiveWindow ??
							base.hysteriaQuicParams.initStreamReceiveWindow,
					),
					maxStreamReceiveWindow: toInputValue(
						hysteriaQuicSettings.maxStreamReceiveWindow ??
							base.hysteriaQuicParams.maxStreamReceiveWindow,
					),
					initConnectionReceiveWindow: toInputValue(
						hysteriaQuicSettings.initConnectionReceiveWindow ??
							base.hysteriaQuicParams.initConnectionReceiveWindow,
					),
					maxConnectionReceiveWindow: toInputValue(
						hysteriaQuicSettings.maxConnectionReceiveWindow ??
							base.hysteriaQuicParams.maxConnectionReceiveWindow,
					),
				}
			: base.hysteriaQuicParams,
		sshUserLimit: toInputValue(settings.user_limit ?? base.sshUserLimit),
		sshIdleTimeout: toInputValue(settings.idle_timeout ?? base.sshIdleTimeout),
		mtSecret: settings.secret ?? base.mtSecret,
		mtSponsorTag: settings.sponsor_tag ?? base.mtSponsorTag,
		mtPublicHost: settings.public_host ?? base.mtPublicHost,
		mtModeClassic: Boolean(settings.mode_classic ?? base.mtModeClassic),
		mtModeSecure: Boolean(settings.mode_secure ?? base.mtModeSecure),
		mtModeTLS: Boolean(settings.mode_tls ?? base.mtModeTLS),
		mtTLSDomain: settings.tls_domain ?? base.mtTLSDomain,
		mtUserLimit: toInputValue(settings.user_limit ?? base.mtUserLimit),
		mtMaxConnections: toInputValue(
			settings.max_connections ?? base.mtMaxConnections,
		),
		webHostname: settings.hostname ?? base.webHostname,
		webACMEEmail: settings.acme_email ?? base.webACMEEmail,
		webSecret: settings.secret ?? base.webSecret,
		webSiteUpstream: settings.site_upstream ?? base.webSiteUpstream,
		masterDNSDomain: settings.domain ?? base.masterDNSDomain,
		masterDNSEncryption: toInputValue(
			settings.encryption_method ?? base.masterDNSEncryption,
		),
		masterDNSKey: settings.encryption_key ?? base.masterDNSKey,
		masterDNSMode: settings.protocol_type ?? base.masterDNSMode,
		masterDNSForwardIP: settings.forward_ip ?? base.masterDNSForwardIP,
		masterDNSForwardPort: toInputValue(
			settings.forward_port ?? base.masterDNSForwardPort,
		),
		masterDNSExternalSocks: Boolean(
			settings.external_socks5 ?? base.masterDNSExternalSocks,
		),
		masterDNSSocksUser: settings.socks5_user ?? base.masterDNSSocksUser,
		masterDNSSocksPass: settings.socks5_pass ?? base.masterDNSSocksPass,
		masterDNSUpstreams:
			settings.dns_upstreams?.join(", ") ?? base.masterDNSUpstreams,
		masterDNSUpload:
			settings.upload_compression?.map(String) ?? base.masterDNSUpload,
		masterDNSDownload:
			settings.download_compression?.map(String) ?? base.masterDNSDownload,
		masterDNSMaxSessions: toInputValue(
			settings.max_sessions ?? base.masterDNSMaxSessions,
		),
		masterDNSMaxStreams: toInputValue(
			settings.max_streams ?? base.masterDNSMaxStreams,
		),
		masterDNSLogLevel: settings.log_level ?? base.masterDNSLogLevel,
		masterDNSExtra: settings.extra_options ?? base.masterDNSExtra,
		vayDNSDomain: settings.domain ?? base.vayDNSDomain,
		vayDNSPrivateKey: settings.private_key ?? base.vayDNSPrivateKey,
		vayDNSPublicKey: settings.public_key ?? base.vayDNSPublicKey,
		dnsMethod:
			settings.method ??
			(settings.upstream_mode === "custom" ||
			settings.protocol_type === "TCP" ||
			settings.external_socks5
				? "custom"
				: "socks5"),
		dnsUsers: Array.isArray(settings.users)
			? settings.users.map((user: { username?: string; password?: string }) => ({
					username: user.username ?? "",
					password: user.password ?? "",
				}))
			: settings.username
				? [{ username: settings.username, password: settings.password ?? "" }]
				: base.dnsUsers,
		dnsXrayInbound: settings.xray_inbound ?? base.dnsXrayInbound,
		vayDNSUpstream: settings.upstream ?? base.vayDNSUpstream,
		vayDNSMTU: toInputValue(settings.mtu ?? base.vayDNSMTU),
		vayDNSLogLevel: settings.log_level ?? base.vayDNSLogLevel,
		vayDNSDnsttCompat: Boolean(settings.dnstt_compat ?? base.vayDNSDnsttCompat),
		...parseVayDNSFlags(settings.extra_options),
		vayDNSFallback: settings.fallback ?? base.vayDNSFallback,
		vayDNSTCP: !settings.disable_tcp,
		cottenAdvertiseDomains:
			settings.advertise_domains?.join(", ") ?? base.cottenAdvertiseDomains,
		cottenZoneNS: settings.zone_ns?.join(", ") ?? base.cottenZoneNS,
		cottenFECDownload: Boolean(settings.fec_download),
		cottenTCP: !settings.disable_tcp,
		slipstreamCertificate: settings.certificate ?? base.slipstreamCertificate,
		slipstreamCertificateKey:
			settings.certificate_key ?? base.slipstreamCertificateKey,
		slipstreamMaxConnections: toInputValue(
			settings.max_connections ?? base.slipstreamMaxConnections,
		),
		slipstreamIdleTimeout: toInputValue(
			settings.idle_timeout_seconds ?? base.slipstreamIdleTimeout,
		),
		soarPrivateKey:
			raw.protocol === "soar" ? (settings.private_key ?? "") : base.soarPrivateKey,
		soarPublicKey:
			raw.protocol === "soar" ? (settings.public_key ?? "") : base.soarPublicKey,
		soarAllowPorts: settings.allow_ports ?? base.soarAllowPorts,
		soarMaxSessions: toInputValue(
			settings.max_sessions ?? base.soarMaxSessions,
		),
		soarMemoryLimit: toInputValue(
			settings.memory_limit_mb ?? base.soarMemoryLimit,
		),
		soarAccess: settings.access ?? base.soarAccess,
		soarTCP: !settings.disable_tcp,
		soarVerbose: Boolean(settings.verbose),
		sniffingEnabled: Boolean(sniffing.enabled ?? base.sniffingEnabled),
		sniffingDestinations:
			Array.isArray(sniffing.destOverride) && sniffing.destOverride.length
				? sniffing.destOverride
				: base.sniffingDestinations,
		sniffingRouteOnly: Boolean(sniffing.routeOnly ?? base.sniffingRouteOnly),
		sniffingMetadataOnly: Boolean(
			sniffing.metadataOnly ?? base.sniffingMetadataOnly,
		),
		sniffingIpsExcluded: joinLines(parseStringList(sniffing.ipsExcluded)),
		sniffingDomainsExcluded: joinLines(
			parseStringList(sniffing.domainsExcluded),
		),
		streamNetwork: stream.method ?? stream.network ?? base.streamNetwork,
		streamSecurity: stream.security ?? base.streamSecurity,
		tcpAcceptProxyProtocol: Boolean(
			stream?.tcpSettings?.acceptProxyProtocol ?? base.tcpAcceptProxyProtocol,
		),
		wsAcceptProxyProtocol: Boolean(
			stream?.wsSettings?.acceptProxyProtocol ?? base.wsAcceptProxyProtocol,
		),
		httpupgradeAcceptProxyProtocol: Boolean(
			stream?.httpupgradeSettings?.acceptProxyProtocol ??
				base.httpupgradeAcceptProxyProtocol,
		),
		tlsServerName:
			tlsSettings.serverName ?? tlsSettings.sni ?? base.tlsServerName,
		tlsMinVersion: tlsSettings.minVersion ?? base.tlsMinVersion,
		tlsMaxVersion: tlsSettings.maxVersion ?? base.tlsMaxVersion,
		tlsCipherSuites: tlsSettings.cipherSuites ?? base.tlsCipherSuites,
		tlsRejectUnknownSni: Boolean(
			tlsSettings.rejectUnknownSni ?? base.tlsRejectUnknownSni,
		),
		tlsVerifyPeerCertByName: (() => {
			// Try new format first
			const newValue = tlsSettings.verifyPeerCertByName;
			if (newValue) {
				return newValue;
			}
			// Fall back to old format (array)
			const oldValue = tlsSettings.verifyPeerCertInNames;
			if (Array.isArray(oldValue) && oldValue.length > 0) {
				const firstDomain = String(oldValue[0]).trim();
				return firstDomain || base.tlsVerifyPeerCertByName;
			}
			return base.tlsVerifyPeerCertByName;
		})(),
		tlsPinnedPeerCertSha256:
			(Array.isArray(tlsSettings.pinnedPeerCertSha256)
				? tlsSettings.pinnedPeerCertSha256.join(",")
				: tlsSettings.pinnedPeerCertSha256) ??
			(Array.isArray(tlsSettingsMeta.pinnedPeerCertSha256)
				? tlsSettingsMeta.pinnedPeerCertSha256.join(",")
				: tlsSettingsMeta.pinnedPeerCertSha256) ??
			base.tlsPinnedPeerCertSha256,
		tlsCurvePreferences: joinLines(
			parseStringList(tlsSettings.curvePreferences),
		),
		tlsDisableSystemRoot: Boolean(
			tlsSettings.disableSystemRoot ?? base.tlsDisableSystemRoot,
		),
		tlsEnableSessionResumption: Boolean(
			tlsSettings.enableSessionResumption ?? base.tlsEnableSessionResumption,
		),
		tlsCertificates: tlsCertificates,
		tlsAlpn: tlsAlpn.length ? tlsAlpn : base.tlsAlpn,
		tlsEchServerKeys: tlsSettings.echServerKeys ?? base.tlsEchServerKeys,
		tlsAllowInsecure: Boolean(
			tlsSettingsMeta.allowInsecure ??
				tlsSettings.allowInsecure ??
				base.tlsAllowInsecure,
		),
		tlsFingerprint:
			tlsSettingsMeta.fingerprint ??
			tlsSettings.fingerprint ??
			base.tlsFingerprint,
		tlsEchConfigList:
			tlsSettingsMeta.echConfigList ??
			tlsSettings.echConfigList ??
			base.tlsEchConfigList,
		tlsRawSettings: rawTlsSettings,
		realityShow: Boolean(realitySettings.show ?? base.realityShow),
		realityXver: toInputValue(realitySettings.xver ?? base.realityXver),
		realityFingerprint:
			realitySettingsMeta.fingerprint ?? base.realityFingerprint,
		realityTarget:
			realitySettings.target ??
			realitySettings.dest ??
			realitySettingsMeta.target ??
			realitySettingsMeta.dest ??
			base.realityTarget,
		realityPrivateKey:
			realitySettings.privateKey ??
			realitySettingsMeta.privateKey ??
			base.realityPrivateKey,
		realityServerNames: realityServerNames.length
			? joinComma(realityServerNames)
			: base.realityServerNames,
		realityShortIds: realityShortIds.length
			? joinComma(realityShortIds)
			: base.realityShortIds,
		realityMaxTimediff: toInputValue(
			realitySettings.maxTimediff ??
				realitySettings.maxTimeDiff ??
				base.realityMaxTimediff,
		),
		realityMinClientVer:
			realitySettings.minClientVer ?? base.realityMinClientVer,
		realityMaxClientVer:
			realitySettings.maxClientVer ?? base.realityMaxClientVer,
		realitySpiderX:
			realitySettingsMeta.spiderX ??
			realitySettings.spiderX ??
			base.realitySpiderX,
		realityServerName: realitySettingsMeta.serverName ?? base.realityServerName,
		realityPublicKey:
			realitySettingsMeta.publicKey ??
			realitySettings.publicKey ??
			base.realityPublicKey,
		realityMldsa65Seed: realitySettings.mldsa65Seed ?? base.realityMldsa65Seed,
		realityMldsa65Verify:
			realitySettingsMeta.mldsa65Verify ??
			realitySettings.mldsa65Verify ??
			base.realityMldsa65Verify,
		realityLimitFallbackUploadAfterBytes: toInputValue(
			realitySettings.limitFallbackUpload?.afterBytes,
		),
		realityLimitFallbackUploadBytesPerSec: toInputValue(
			realitySettings.limitFallbackUpload?.bytesPerSec,
		),
		realityLimitFallbackUploadBurstBytesPerSec: toInputValue(
			realitySettings.limitFallbackUpload?.burstBytesPerSec,
		),
		realityLimitFallbackDownloadAfterBytes: toInputValue(
			realitySettings.limitFallbackDownload?.afterBytes,
		),
		realityLimitFallbackDownloadBytesPerSec: toInputValue(
			realitySettings.limitFallbackDownload?.bytesPerSec,
		),
		realityLimitFallbackDownloadBurstBytesPerSec: toInputValue(
			realitySettings.limitFallbackDownload?.burstBytesPerSec,
		),
		realityRawSettings: rawRealitySettings,
		wsPath: stream?.wsSettings?.path ?? base.wsPath,
		wsHost:
			(() => {
				const hostValue = stream?.wsSettings?.host;
				if (typeof hostValue === "string" && hostValue.trim().length) {
					return hostValue;
				}
				if (Array.isArray(hostValue) && hostValue.length) {
					return hostValue.join(",");
				}
				return getHeaderValue(stream?.wsSettings?.headers, "Host");
			})() ?? base.wsHost,
		wsHeaders: stream?.wsSettings?.headers
			? headersToForm(omitHeader(stream.wsSettings.headers, "Host"))
			: base.wsHeaders,
		wsHeartbeatPeriod: toInputValue(stream?.wsSettings?.heartbeatPeriod),
		tcpHeaderType: stream?.tcpSettings?.header?.type ?? base.tcpHeaderType,
		tcpHttpHosts: joinLines(
			stream?.tcpSettings?.header?.request?.headers?.Host,
		),
		tcpHttpPath: Array.isArray(stream?.tcpSettings?.header?.request?.path)
			? (stream.tcpSettings.header.request.path[0] ?? "")
			: base.tcpHttpPath,
		grpcServiceName: stream?.grpcSettings?.serviceName ?? base.grpcServiceName,
		grpcAuthority: stream?.grpcSettings?.authority ?? base.grpcAuthority,
		grpcMultiMode: Boolean(
			stream?.grpcSettings?.multiMode ?? base.grpcMultiMode,
		),
		grpcIdleTimeout: toInputValue(stream?.grpcSettings?.idle_timeout),
		grpcHealthCheckTimeout: toInputValue(
			stream?.grpcSettings?.health_check_timeout,
		),
		grpcPermitWithoutStream: Boolean(
			stream?.grpcSettings?.permit_without_stream,
		),
		grpcInitialWindowsSize: toInputValue(
			stream?.grpcSettings?.initial_windows_size,
		),
		grpcUserAgent: stream?.grpcSettings?.user_agent ?? base.grpcUserAgent,
		kcpHeaderType: stream?.kcpSettings?.header?.type ?? base.kcpHeaderType,
		kcpSeed: stream?.kcpSettings?.seed ?? base.kcpSeed,
		kcpMtu: toInputValue(stream?.kcpSettings?.mtu),
		kcpTti: toInputValue(stream?.kcpSettings?.tti),
		kcpUplinkCapacity: toInputValue(stream?.kcpSettings?.uplinkCapacity),
		kcpDownlinkCapacity: toInputValue(stream?.kcpSettings?.downlinkCapacity),
		kcpCwndMultiplier: toInputValue(stream?.kcpSettings?.cwndMultiplier),
		kcpMaxSendingWindow: toInputValue(stream?.kcpSettings?.maxSendingWindow),
		kcpCongestion: Boolean(stream?.kcpSettings?.congestion),
		kcpReadBufferSize: toInputValue(stream?.kcpSettings?.readBufferSize),
		kcpWriteBufferSize: toInputValue(stream?.kcpSettings?.writeBufferSize),
		quicSecurity: stream?.quicSettings?.security ?? base.quicSecurity,
		quicKey: stream?.quicSettings?.key ?? base.quicKey,
		quicHeaderType: stream?.quicSettings?.header?.type ?? base.quicHeaderType,
		httpPath: stream?.httpSettings?.path ?? base.httpPath,
		httpHost: joinLines(stream?.httpSettings?.host),
		httpupgradePath: stream?.httpupgradeSettings?.path ?? base.httpupgradePath,
		httpupgradeHost: stream?.httpupgradeSettings?.host ?? base.httpupgradeHost,
		httpupgradeHeaders: stream?.httpupgradeSettings?.headers
			? headersToForm(stream.httpupgradeSettings.headers)
			: base.httpupgradeHeaders,
		splithttpPath: stream?.splithttpSettings?.path ?? base.splithttpPath,
		splithttpHost: stream?.splithttpSettings?.host ?? base.splithttpHost,
		splithttpScMaxConcurrentPosts:
			stream?.splithttpSettings?.scMaxConcurrentPosts?.toString() ??
			base.splithttpScMaxConcurrentPosts,
		splithttpScMaxEachPostBytes:
			stream?.splithttpSettings?.scMaxEachPostBytes?.toString() ??
			base.splithttpScMaxEachPostBytes,
		splithttpScMinPostsIntervalMs:
			stream?.splithttpSettings?.scMinPostsIntervalMs?.toString() ??
			base.splithttpScMinPostsIntervalMs,
		splithttpNoSSEHeader: Boolean(
			stream?.splithttpSettings?.noSSEHeader ?? base.splithttpNoSSEHeader,
		),
		splithttpXPaddingBytes:
			stream?.splithttpSettings?.xPaddingBytes?.toString() ??
			base.splithttpXPaddingBytes,
		splithttpXmuxMaxConcurrency:
			stream?.splithttpSettings?.xmux?.maxConcurrency?.toString() ??
			base.splithttpXmuxMaxConcurrency,
		splithttpXmuxMaxConnections:
			stream?.splithttpSettings?.xmux?.maxConnections?.toString() ??
			base.splithttpXmuxMaxConnections,
		splithttpXmuxCMaxReuseTimes:
			stream?.splithttpSettings?.xmux?.cMaxReuseTimes?.toString() ??
			base.splithttpXmuxCMaxReuseTimes,
		splithttpXmuxCMaxLifetimeMs:
			stream?.splithttpSettings?.xmux?.cMaxLifetimeMs?.toString() ??
			base.splithttpXmuxCMaxLifetimeMs,
		splithttpMode: stream?.splithttpSettings?.mode ?? base.splithttpMode,
		splithttpNoGRPCHeader: Boolean(
			stream?.splithttpSettings?.noGRPCHeader ?? base.splithttpNoGRPCHeader,
		),
		splithttpHeaders: stream?.splithttpSettings?.headers
			? headersToForm(stream.splithttpSettings.headers)
			: base.splithttpHeaders,
		xhttpHost: stream?.xhttpSettings?.host ?? base.xhttpHost,
		xhttpPath: stream?.xhttpSettings?.path ?? base.xhttpPath,
		xhttpHeaders: stream?.xhttpSettings?.headers
			? headersToForm(stream.xhttpSettings.headers)
			: base.xhttpHeaders,
		xhttpMode: stream?.xhttpSettings?.mode ?? base.xhttpMode,
		xhttpScMaxBufferedPosts:
			stream?.xhttpSettings?.scMaxBufferedPosts?.toString() ??
			base.xhttpScMaxBufferedPosts,
		xhttpScMaxEachPostBytes:
			stream?.xhttpSettings?.scMaxEachPostBytes?.toString() ??
			base.xhttpScMaxEachPostBytes,
		xhttpScMinPostsIntervalMs:
			stream?.xhttpSettings?.scMinPostsIntervalMs?.toString() ??
			base.xhttpScMinPostsIntervalMs,
		xhttpScStreamUpServerSecs:
			stream?.xhttpSettings?.scStreamUpServerSecs?.toString() ??
			base.xhttpScStreamUpServerSecs,
		xhttpPaddingBytes:
			stream?.xhttpSettings?.xPaddingBytes ?? base.xhttpPaddingBytes,
		xhttpNoSSEHeader: Boolean(
			stream?.xhttpSettings?.noSSEHeader ?? base.xhttpNoSSEHeader,
		),
		xhttpNoGRPCHeader: Boolean(
			stream?.xhttpSettings?.noGRPCHeader ?? base.xhttpNoGRPCHeader,
		),
		xhttpPaddingObfsMode: Boolean(
			stream?.xhttpSettings?.xPaddingObfsMode ?? base.xhttpPaddingObfsMode,
		),
		xhttpPaddingKey: stream?.xhttpSettings?.xPaddingKey ?? base.xhttpPaddingKey,
		xhttpPaddingHeader:
			stream?.xhttpSettings?.xPaddingHeader ?? base.xhttpPaddingHeader,
		xhttpPaddingPlacement:
			stream?.xhttpSettings?.xPaddingPlacement ?? base.xhttpPaddingPlacement,
		xhttpPaddingMethod:
			stream?.xhttpSettings?.xPaddingMethod ?? base.xhttpPaddingMethod,
		xhttpUplinkHTTPMethod:
			stream?.xhttpSettings?.uplinkHTTPMethod ?? base.xhttpUplinkHTTPMethod,
		xhttpSessionPlacement:
			stream?.xhttpSettings?.sessionIDPlacement ??
			stream?.xhttpSettings?.sessionPlacement ??
			base.xhttpSessionPlacement,
		xhttpSessionKey:
			stream?.xhttpSettings?.sessionIDKey ??
			stream?.xhttpSettings?.sessionKey ??
			base.xhttpSessionKey,
		xhttpSessionIDTable:
			stream?.xhttpSettings?.sessionIDTable ??
			stream?.xhttpSettings?.sessionTable ??
			base.xhttpSessionIDTable,
		xhttpSessionIDLength: toInputValue(
			stream?.xhttpSettings?.sessionIDLength ??
				stream?.xhttpSettings?.sessionLength,
		),
		xhttpSeqPlacement:
			stream?.xhttpSettings?.seqPlacement ?? base.xhttpSeqPlacement,
		xhttpSeqKey: stream?.xhttpSettings?.seqKey ?? base.xhttpSeqKey,
		xhttpUplinkDataPlacement:
			stream?.xhttpSettings?.uplinkDataPlacement ??
			base.xhttpUplinkDataPlacement,
		xhttpUplinkDataKey:
			stream?.xhttpSettings?.uplinkDataKey ?? base.xhttpUplinkDataKey,
		xhttpUplinkChunkSize:
			stream?.xhttpSettings?.uplinkChunkSize?.toString() ??
			base.xhttpUplinkChunkSize,
		xhttpServerMaxHeaderBytes:
			stream?.xhttpSettings?.serverMaxHeaderBytes?.toString() ??
			base.xhttpServerMaxHeaderBytes,
		xhttpXmuxMaxConcurrency: toInputValue(
			stream?.xhttpSettings?.xmux?.maxConcurrency,
		),
		xhttpXmuxMaxConnections: toInputValue(
			stream?.xhttpSettings?.xmux?.maxConnections,
		),
		xhttpXmuxCMaxReuseTimes: toInputValue(
			stream?.xhttpSettings?.xmux?.cMaxReuseTimes,
		),
		xhttpXmuxHMaxRequestTimes: toInputValue(
			stream?.xhttpSettings?.xmux?.hMaxRequestTimes,
		),
		xhttpXmuxHMaxReusableSecs: toInputValue(
			stream?.xhttpSettings?.xmux?.hMaxReusableSecs,
		),
		xhttpXmuxHKeepAlivePeriod: toInputValue(
			stream?.xhttpSettings?.xmux?.hKeepAlivePeriod,
		),
		xhttpDownload: xhttpDownloadFromRaw(
			stream?.xhttpSettings?.downloadSettings,
		),
		xhttpRawSettings: stream.xhttpSettings ?? {},
		finalmaskRaw: upgradeFinalMaskLayers(
			JSON.parse(JSON.stringify(stream.finalmask ?? {})),
		),
		streamRaw: PASSTHROUGH_NETWORKS.includes(stream.network ?? "")
			? JSON.parse(JSON.stringify(stream))
			: {},
		hysteriaMasqueradeXForwarded: Boolean(
			stream.hysteriaSettings?.masquerade?.xForwarded,
		),
		vlessTestseed: Array.isArray(settings.testseed)
			? settings.testseed.join(", ")
			: "",
		xhttpH2Params: stream.xhttpSettings?.h2Params
			? JSON.stringify(stream.xhttpSettings.h2Params, null, 2)
			: "",
		vlessSelectedAuth: settings.selectedAuth ?? base.vlessSelectedAuth,
		sockoptEnabled: Boolean(stream?.sockopt),
		sockopt: (() => {
			const defaults = createDefaultSockopt();
			const sockopt = stream?.sockopt ?? {};
			defaults.acceptProxyProtocol = Boolean(sockopt.acceptProxyProtocol);
			defaults.tcpFastOpen = Boolean(sockopt.tcpFastOpen);
			defaults.mark = toInputValue(sockopt.mark);
			defaults.tproxy =
				(sockopt.tproxy as SockoptFormValues["tproxy"]) ?? defaults.tproxy;
			defaults.tcpMptcp = Boolean(sockopt.tcpMptcp);
			defaults.penetrate = Boolean(sockopt.penetrate);
			defaults.domainStrategy =
				sockopt.domainStrategy ?? defaults.domainStrategy;
			defaults.tcpMaxSeg = toInputValue(sockopt.tcpMaxSeg);
			defaults.dialerProxy = sockopt.dialerProxy ?? defaults.dialerProxy;
			defaults.tcpKeepAliveInterval = toInputValue(
				sockopt.tcpKeepAliveInterval,
			);
			defaults.tcpKeepAliveIdle = toInputValue(sockopt.tcpKeepAliveIdle);
			defaults.tcpUserTimeout = toInputValue(sockopt.tcpUserTimeout);
			defaults.tcpcongestion = sockopt.tcpcongestion ?? defaults.tcpcongestion;
			defaults.V6Only = Boolean(sockopt.V6Only);
			defaults.tcpWindowClamp = toInputValue(sockopt.tcpWindowClamp);
			defaults.interfaceName = sockopt.interface ?? defaults.interfaceName;
			defaults.trustedXForwardedFor = joinLines(
				parseStringList(sockopt.trustedXForwardedFor),
			);
			return defaults;
		})(),
		sockoptRawSettings:
			stream.sockopt && typeof stream.sockopt === "object"
				? JSON.parse(JSON.stringify(stream.sockopt))
				: {},
		httpAccounts:
			protocol === "http" && Array.isArray(settings.accounts)
				? settings.accounts.map((item: Record<string, any>) =>
						accountToForm(item),
					)
				: base.httpAccounts,
		httpAllowTransparent:
			protocol === "http" && typeof settings.allowTransparent === "boolean"
				? settings.allowTransparent
				: base.httpAllowTransparent,
		socksAuth:
			protocol === "mixed" && settings.auth === "password"
				? "password"
				: protocol === "mixed" && settings.auth === "noauth"
					? "noauth"
					: base.socksAuth,
		socksAccounts:
			protocol === "mixed" && Array.isArray(settings.accounts)
				? settings.accounts.map((item: Record<string, any>) =>
						accountToForm(item),
					)
				: base.socksAccounts,
		socksUdpEnabled:
			protocol === "mixed" && typeof settings.udp === "boolean"
				? settings.udp
				: base.socksUdpEnabled,
		socksUdpIp:
			protocol === "mixed" && settings.ip !== undefined && settings.ip !== null
				? String(settings.ip)
				: base.socksUdpIp,
		masqueAddress:
			protocol === "masque" && parseStringList(settings.address).length
				? joinLines(parseStringList(settings.address))
				: base.masqueAddress,
		masqueMtu: protocol === "masque" ? toInputValue(settings.mtu) : base.masqueMtu,
		masquePath:
			protocol === "masque" && stream.masqueSettings?.path
				? String(stream.masqueSettings.path)
				: base.masquePath,
		tunnelRewriteAddress:
			protocol === "tunnel" ? String(settings.rewriteAddress ?? "") : base.tunnelRewriteAddress,
		tunnelRewritePort:
			protocol === "tunnel" ? toInputValue(settings.rewritePort) : base.tunnelRewritePort,
		tunnelPortMap:
			protocol === "tunnel" ? portMapToText(settings.portMap) : base.tunnelPortMap,
		tunnelAllowedNetwork:
			protocol === "tunnel" && ["tcp", "udp", "tcp,udp"].includes(settings.allowedNetwork)
				? settings.allowedNetwork
				: base.tunnelAllowedNetwork,
		tunnelFollowRedirect:
			protocol === "tunnel" ? Boolean(settings.followRedirect) : base.tunnelFollowRedirect,
		tunName: protocol === "tun" ? String(settings.name ?? base.tunName) : base.tunName,
		tunDesc: protocol === "tun" ? String(settings.desc ?? "") : base.tunDesc,
		tunMtu: protocol === "tun" ? toInputValue(settings.mtu) || base.tunMtu : base.tunMtu,
		tunGateway: protocol === "tun" ? joinLines(parseStringList(settings.gateway)) : base.tunGateway,
		tunDns: protocol === "tun" ? joinLines(parseStringList(settings.dns)) : base.tunDns,
		tunUserLevel: protocol === "tun" ? toInputValue(settings.userLevel) || base.tunUserLevel : base.tunUserLevel,
		tunAutoRoutingTable:
			protocol === "tun" ? joinLines(parseStringList(settings.autoSystemRoutingTable)) : base.tunAutoRoutingTable,
		tunAutoOutboundsInterface:
			protocol === "tun"
				? String(settings.autoOutboundsInterface ?? base.tunAutoOutboundsInterface)
				: base.tunAutoOutboundsInterface,
		tunAutoSystemDnsToGateway:
			protocol === "tun" && typeof settings.autoSystemDnsToGateway === "boolean"
				? settings.autoSystemDnsToGateway
					? "true"
					: "false"
				: base.tunAutoSystemDnsToGateway,
		tunWfpBlockLeak:
			protocol === "tun" ? joinLines(parseStringList(settings.autoSystemWfpBlockLeak)) : base.tunWfpBlockLeak,
		wgxSecretKey:
			protocol === "wireguard-xray" ? String(settings.secretKey ?? "") : base.wgxSecretKey,
		wgxMtu: protocol === "wireguard-xray" ? toInputValue(settings.mtu) || base.wgxMtu : base.wgxMtu,
		wgxNoKernelTun:
			protocol === "wireguard-xray" ? Boolean(settings.noKernelTun) : base.wgxNoKernelTun,
		wgxDns: protocol === "wireguard-xray" ? String(settings.dns ?? "") : base.wgxDns,
		wgxPeers:
			protocol === "wireguard-xray" && Array.isArray(settings.peers)
				? settings.peers.map((peer: Record<string, any>) => ({
						publicKey: String(peer.publicKey ?? ""),
						privateKey: String(peer.privateKey ?? ""),
						preSharedKey: String(peer.preSharedKey ?? ""),
						allowedIPs: joinLines(parseStringList(peer.allowedIPs)),
						keepAlive: toInputValue(peer.keepAlive),
						comment: String(peer.comment ?? ""),
					}))
				: base.wgxPeers,
		ovTransport:
			protocol === "openvpn" && settings.transport === "tcp"
				? "tcp"
				: base.ovTransport,
		ovTunnelPort:
			protocol === "openvpn"
				? toInputValue(
						settings.tunnel_port ??
							settings.xray_tunnel_port ??
							settings.tproxy_port,
					)
				: base.ovTunnelPort,
		ovIPv4Pool:
			protocol === "openvpn"
				? (settings.ipv4_pool_cidr ?? settings.ipv4PoolCidr ?? base.ovIPv4Pool)
				: base.ovIPv4Pool,
		ovDNSServers:
			protocol === "openvpn"
				? joinLines(
						parseStringList(settings.dns_servers ?? settings.dnsServers),
					)
				: base.ovDNSServers,
		ovRedirectGateway:
			protocol === "openvpn"
				? Boolean(settings.redirect_gateway ?? base.ovRedirectGateway)
				: base.ovRedirectGateway,
		ovTproxyEnabled:
			protocol === "openvpn"
				? Boolean(settings.tproxy_enabled ?? base.ovTproxyEnabled)
				: base.ovTproxyEnabled,
		ovRequireDCO:
			protocol === "openvpn"
				? Boolean(settings.require_dco ?? base.ovRequireDCO)
				: base.ovRequireDCO,
		ovAccountingEnabled:
			protocol === "openvpn"
				? Boolean(settings.accounting_enabled ?? base.ovAccountingEnabled)
				: base.ovAccountingEnabled,
		ovManagementPort:
			protocol === "openvpn"
				? toInputValue(settings.management_port)
				: base.ovManagementPort,
		ovCipher:
			protocol === "openvpn"
				? (settings.cipher ?? base.ovCipher)
				: base.ovCipher,
		ovAuth:
			protocol === "openvpn" ? (settings.auth ?? base.ovAuth) : base.ovAuth,
		ovInlineCA:
			protocol === "openvpn"
				? Boolean(settings.inline_ca ?? base.ovInlineCA)
				: base.ovInlineCA,
		ovSetClientCertNone:
			protocol === "openvpn"
				? Boolean(settings.set_client_cert_none ?? base.ovSetClientCertNone)
				: base.ovSetClientCertNone,
		ovAuthNoCache:
			protocol === "openvpn"
				? Boolean(settings.auth_nocache ?? base.ovAuthNoCache)
				: base.ovAuthNoCache,
		ovEmbedCredentials:
			protocol === "openvpn"
				? Boolean(settings.embed_credentials ?? base.ovEmbedCredentials)
				: base.ovEmbedCredentials,
		ovRouteNoPull:
			protocol === "openvpn"
				? Boolean(settings.route_nopull ?? base.ovRouteNoPull)
				: base.ovRouteNoPull,
		ovBlockOutsideDNS:
			protocol === "openvpn"
				? Boolean(settings.block_outside_dns ?? base.ovBlockOutsideDNS)
				: base.ovBlockOutsideDNS,
		ovCA: protocol === "openvpn" ? (settings.ca ?? base.ovCA) : base.ovCA,
		ovServerCertificate:
			protocol === "openvpn"
				? (settings.server_certificate ??
					settings.serverCertificate ??
					base.ovServerCertificate)
				: base.ovServerCertificate,
		ovServerKey:
			protocol === "openvpn"
				? (settings.server_key ?? settings.serverKey ?? base.ovServerKey)
				: base.ovServerKey,
		ovDH: protocol === "openvpn" ? (settings.dh ?? base.ovDH) : base.ovDH,
		ovTlsCrypt:
			protocol === "openvpn"
				? (settings.tls_crypt ?? base.ovTlsCrypt)
				: base.ovTlsCrypt,
		ovTlsAuth:
			protocol === "openvpn"
				? (settings.tls_auth ?? base.ovTlsAuth)
				: base.ovTlsAuth,
		ovExtraClientConfig:
			protocol === "openvpn"
				? (settings.extra_client_config ?? base.ovExtraClientConfig)
				: base.ovExtraClientConfig,
		wgTunnelPort: wireguardLike
				? toInputValue(
						settings.tunnel_port ??
							settings.xray_tunnel_port ??
							settings.tproxy_port,
					)
				: base.wgTunnelPort,
		wgIPv4Pool: wireguardLike
				? (settings.address_pool ??
					settings.ipv4_pool_cidr ??
					settings.ipv4PoolCidr ??
					base.wgIPv4Pool)
				: base.wgIPv4Pool,
		wgServerAddress: wireguardLike
				? (settings.server_address ??
					settings.serverAddress ??
					base.wgServerAddress)
				: base.wgServerAddress,
		wgPrivateKey: wireguardLike
				? (settings.private_key ?? settings.privateKey ?? base.wgPrivateKey)
				: base.wgPrivateKey,
		wgPublicKey: wireguardLike
				? (settings.public_key ?? settings.publicKey ?? base.wgPublicKey)
				: base.wgPublicKey,
		wgMTU: wireguardLike
				? toInputValue(settings.mtu ?? base.wgMTU)
				: base.wgMTU,
		wgPersistentKeepalive: wireguardLike
				? toInputValue(
						settings.persistent_keepalive ??
							settings.persistentKeepalive ??
							base.wgPersistentKeepalive,
					)
				: base.wgPersistentKeepalive,
		wgTproxyEnabled: wireguardLike
				? Boolean(settings.tproxy_enabled ?? base.wgTproxyEnabled)
				: base.wgTproxyEnabled,
		wgNatEnabled: wireguardLike
				? Boolean(settings.nat_enabled ?? base.wgNatEnabled)
				: base.wgNatEnabled,
		wgAccountingEnabled: wireguardLike
				? Boolean(settings.accounting_enabled ?? base.wgAccountingEnabled)
				: base.wgAccountingEnabled,
		awgJc:
			protocol === "amneziawg" ? toInputValue(settings.jc ?? 4) : base.awgJc,
		awgJmin:
			protocol === "amneziawg"
				? toInputValue(settings.jmin ?? 8)
				: base.awgJmin,
		awgJmax:
			protocol === "amneziawg"
				? toInputValue(settings.jmax ?? 80)
				: base.awgJmax,
		awgS1:
			protocol === "amneziawg" ? toInputValue(settings.s1 ?? 77) : base.awgS1,
		awgS2:
			protocol === "amneziawg" ? toInputValue(settings.s2 ?? 90) : base.awgS2,
		awgExtra: awgExtraFromSettings(
			protocol === "amneziawg" ? settings : {},
		),
		awgH1:
			protocol === "amneziawg"
				? String(settings.h1 ?? 123456789)
				: base.awgH1,
		awgH2:
			protocol === "amneziawg"
				? String(settings.h2 ?? 234567891)
				: base.awgH2,
		awgH3:
			protocol === "amneziawg"
				? String(settings.h3 ?? 345678912)
				: base.awgH3,
		awgH4:
			protocol === "amneziawg"
				? String(settings.h4 ?? 456789123)
				: base.awgH4,
		greLocalAddress:
			protocol === "gre"
				? String(settings.local_address ?? "")
				: base.greLocalAddress,
		greMTU:
			protocol === "gre" ? toInputValue(settings.mtu ?? 1476) : base.greMTU,
		greTTL: protocol === "gre" ? toInputValue(settings.ttl ?? 64) : base.greTTL,
		l2tpTunnelPort:
			protocol === "l2tp"
				? "1702"
				: protocol === "pptp"
					? toInputValue(
							settings.tunnel_port ??
								settings.xray_tunnel_port ??
								settings.tproxy_port,
						)
					: base.l2tpTunnelPort,
		l2tpIPv4Pool:
			protocol === "l2tp" || protocol === "pptp"
				? (settings.ipv4_pool_cidr ??
					settings.ipv4PoolCidr ??
					base.l2tpIPv4Pool)
				: base.l2tpIPv4Pool,
		l2tpDNSServers:
			protocol === "l2tp" || protocol === "pptp"
				? joinLines(
						parseStringList(settings.dns_servers ?? settings.dnsServers),
					)
				: base.l2tpDNSServers,
		l2tpIPSecPSK:
			protocol === "l2tp"
				? (settings.ipsec_psk ?? base.l2tpIPSecPSK)
				: base.l2tpIPSecPSK,
		l2tpRedirectGateway:
			protocol === "l2tp" || protocol === "pptp"
				? Boolean(settings.redirect_gateway ?? base.l2tpRedirectGateway)
				: base.l2tpRedirectGateway,
		l2tpTproxyEnabled:
			protocol === "l2tp" || protocol === "pptp"
				? Boolean(settings.tproxy_enabled ?? base.l2tpTproxyEnabled)
				: base.l2tpTproxyEnabled,
		l2tpAccountingEnabled:
			protocol === "l2tp" || protocol === "pptp"
				? Boolean(settings.accounting_enabled ?? base.l2tpAccountingEnabled)
				: base.l2tpAccountingEnabled,
		l2tpMTU:
			protocol === "l2tp" || protocol === "pptp"
				? toInputValue(settings.mtu)
				: base.l2tpMTU,
		l2tpMRU:
			protocol === "l2tp" || protocol === "pptp"
				? toInputValue(settings.mru)
				: base.l2tpMRU,
		l2tpLcpEchoInterval:
			protocol === "l2tp" || protocol === "pptp"
				? toInputValue(settings.lcp_echo_interval)
				: base.l2tpLcpEchoInterval,
		l2tpLcpEchoFailure:
			protocol === "l2tp" || protocol === "pptp"
				? toInputValue(settings.lcp_echo_failure)
				: base.l2tpLcpEchoFailure,
		raAuthMode:
			protocol === "ikev2" || protocol === "anyconnect"
				? (settings.auth_mode ?? base.raAuthMode)
				: base.raAuthMode,
		raTunnelPort: remoteAccessLike
				? toInputValue(settings.tunnel_port)
				: base.raTunnelPort,
		raIPv4Pool: remoteAccessLike
				? (settings.ipv4_pool_cidr ?? base.raIPv4Pool)
				: base.raIPv4Pool,
		raDNSServers: remoteAccessLike
				? joinLines(parseStringList(settings.dns_servers))
				: base.raDNSServers,
		raTproxyEnabled: remoteAccessLike
				? Boolean(settings.tproxy_enabled ?? true)
				: base.raTproxyEnabled,
		raAccountingEnabled: remoteAccessLike
				? Boolean(settings.accounting_enabled ?? true)
				: base.raAccountingEnabled,
		raRedirectGateway: remoteAccessLike
				? Boolean(settings.redirect_gateway ?? true)
				: base.raRedirectGateway,
		raCA:
			protocol === "ikev2" || protocol === "anyconnect"
				? (settings.ca_certificate ?? "")
				: base.raCA,
		raServerCertificate:
			protocol === "ikev2" || protocol === "anyconnect" || protocol === "sstp"
				? (settings.server_certificate ?? "")
				: base.raServerCertificate,
		raServerKey:
			protocol === "ikev2" || protocol === "anyconnect" || protocol === "sstp"
				? (settings.server_key ?? "")
				: base.raServerKey,
		raCertificateNames:
			protocol === "anyconnect"
				? joinLines(parseStringList(settings.certificate_names))
				: base.raCertificateNames,
		raServerIdentity:
			protocol === "ikev2"
				? (settings.server_identity ?? "")
				: base.raServerIdentity,
		raMTU:
			protocol === "ikev2" || protocol === "anyconnect" || protocol === "sstp"
				? toInputValue(settings.mtu ?? 1400)
				: base.raMTU,
		ikeProposals:
			protocol === "ikev2"
				? (settings.ike_proposals ?? base.ikeProposals)
				: base.ikeProposals,
		ikeEspProposals:
			protocol === "ikev2"
				? (settings.esp_proposals ?? base.ikeEspProposals)
				: base.ikeEspProposals,
		ikeMobike:
			protocol === "ikev2" ? Boolean(settings.mobike ?? true) : base.ikeMobike,
		ikeFragmentation:
			protocol === "ikev2"
				? (settings.fragmentation ?? "yes")
				: base.ikeFragmentation,
		ikeReauth:
			protocol === "ikev2" ? Boolean(settings.reauth ?? false) : base.ikeReauth,
		ikeSendCert:
			protocol === "ikev2"
				? Boolean(settings.send_cert ?? true)
				: base.ikeSendCert,
		ikeLifetime:
			protocol === "ikev2"
				? toInputValue(settings.ike_lifetime ?? 10800)
				: base.ikeLifetime,
		ikeChildLifetime:
			protocol === "ikev2"
				? toInputValue(settings.child_lifetime ?? 3600)
				: base.ikeChildLifetime,
		ikeRekeyTime:
			protocol === "ikev2"
				? toInputValue(settings.rekey_time ?? 3000)
				: base.ikeRekeyTime,
		ikeDpdDelay:
			protocol === "ikev2"
				? toInputValue(settings.dpd_delay ?? 30)
				: base.ikeDpdDelay,
		ikeRoutes:
			protocol === "ikev2"
				? joinLines(parseStringList(settings.routes))
				: base.ikeRoutes,
		acUDPEnabled:
			protocol === "anyconnect"
				? Boolean(settings.udp_enabled ?? true)
				: base.acUDPEnabled,
		acUDPPort:
			protocol === "anyconnect"
				? toInputValue(settings.udp_port ?? raw.port ?? 443)
				: base.acUDPPort,
		acListenHost:
			protocol === "anyconnect"
				? (settings.listen_host ?? "")
				: base.acListenHost,
		acUDPListenHost:
			protocol === "anyconnect"
				? (settings.udp_listen_host ?? "")
				: base.acUDPListenHost,
		acListenHostIsDynDNS:
			protocol === "anyconnect"
				? Boolean(settings.listen_host_is_dyndns ?? false)
				: base.acListenHostIsDynDNS,
		acMaxClients:
			protocol === "anyconnect"
				? toInputValue(settings.max_clients ?? 1024)
				: base.acMaxClients,
		acMaxSameClients:
			protocol === "anyconnect"
				? toInputValue(settings.max_same_clients ?? 0)
				: base.acMaxSameClients,
		acCookieTimeout:
			protocol === "anyconnect"
				? toInputValue(settings.cookie_timeout ?? 300)
				: base.acCookieTimeout,
		acIdleTimeout:
			protocol === "anyconnect"
				? toInputValue(settings.idle_timeout ?? 1200)
				: base.acIdleTimeout,
		acMobileIdleTimeout:
			protocol === "anyconnect"
				? toInputValue(settings.mobile_idle_timeout ?? 2400)
				: base.acMobileIdleTimeout,
		acSessionTimeout:
			protocol === "anyconnect"
				? toInputValue(settings.session_timeout ?? 0)
				: base.acSessionTimeout,
		acKeepalive:
			protocol === "anyconnect"
				? toInputValue(settings.keepalive ?? 300)
				: base.acKeepalive,
		acDPD:
			protocol === "anyconnect" ? toInputValue(settings.dpd ?? 60) : base.acDPD,
		acMobileDPD:
			protocol === "anyconnect"
				? toInputValue(settings.mobile_dpd ?? 300)
				: base.acMobileDPD,
		acAuthTimeout:
			protocol === "anyconnect"
				? toInputValue(settings.auth_timeout ?? 240)
				: base.acAuthTimeout,
		acMinReauthTime:
			protocol === "anyconnect"
				? toInputValue(settings.min_reauth_time ?? 300)
				: base.acMinReauthTime,
		acMaxBanScore:
			protocol === "anyconnect"
				? toInputValue(settings.max_ban_score ?? 80)
				: base.acMaxBanScore,
		acBanResetTime:
			protocol === "anyconnect"
				? toInputValue(settings.ban_reset_time ?? 1200)
				: base.acBanResetTime,
		acRekeyTime:
			protocol === "anyconnect"
				? toInputValue(settings.rekey_time ?? 172800)
				: base.acRekeyTime,
		acRekeyMethod:
			protocol === "anyconnect"
				? (settings.rekey_method ?? "ssl")
				: base.acRekeyMethod,
		acSwitchToTCPTimeout:
			protocol === "anyconnect"
				? toInputValue(settings.switch_to_tcp_timeout ?? 25)
				: base.acSwitchToTCPTimeout,
		acStatsReportTime:
			protocol === "anyconnect"
				? toInputValue(settings.stats_report_time ?? 0)
				: base.acStatsReportTime,
		acRateLimitMs:
			protocol === "anyconnect"
				? toInputValue(settings.rate_limit_ms ?? 100)
				: base.acRateLimitMs,
		acRXDataPerSec:
			protocol === "anyconnect"
				? toInputValue(settings.rx_data_per_sec ?? 0)
				: base.acRXDataPerSec,
		acTXDataPerSec:
			protocol === "anyconnect"
				? toInputValue(settings.tx_data_per_sec ?? 0)
				: base.acTXDataPerSec,
		acOutputBuffer:
			protocol === "anyconnect"
				? toInputValue(settings.output_buffer ?? 0)
				: base.acOutputBuffer,
		acNetPriority:
			protocol === "anyconnect"
				? toInputValue(settings.net_priority ?? 0)
				: base.acNetPriority,
		acNoCompressLimit:
			protocol === "anyconnect"
				? toInputValue(settings.no_compress_limit ?? 256)
				: base.acNoCompressLimit,
		acCompression:
			protocol === "anyconnect"
				? Boolean(settings.compression ?? false)
				: base.acCompression,
		acCiscoCompat:
			protocol === "anyconnect"
				? Boolean(settings.cisco_client_compat ?? true)
				: base.acCiscoCompat,
		acDTLSPSK:
			protocol === "anyconnect"
				? Boolean(settings.dtls_psk ?? true)
				: base.acDTLSPSK,
		acDTLSLegacy:
			protocol === "anyconnect"
				? Boolean(settings.dtls_legacy ?? true)
				: base.acDTLSLegacy,
		acCiscoSVCCompat:
			protocol === "anyconnect"
				? Boolean(settings.cisco_svc_client_compat ?? false)
				: base.acCiscoSVCCompat,
		acClientBypassProtocol:
			protocol === "anyconnect"
				? Boolean(settings.client_bypass_protocol ?? false)
				: base.acClientBypassProtocol,
		acMatchTLSDTLSCiphers:
			protocol === "anyconnect"
				? Boolean(settings.match_tls_dtls_ciphers ?? false)
				: base.acMatchTLSDTLSCiphers,
		acDenyRoaming:
			protocol === "anyconnect"
				? Boolean(settings.deny_roaming ?? false)
				: base.acDenyRoaming,
		acPersistentCookies:
			protocol === "anyconnect"
				? Boolean(settings.persistent_cookies ?? false)
				: base.acPersistentCookies,
		acTryMTUDiscovery:
			protocol === "anyconnect"
				? Boolean(settings.try_mtu_discovery ?? false)
				: base.acTryMTUDiscovery,
		acPingLeases:
			protocol === "anyconnect"
				? Boolean(settings.ping_leases ?? false)
				: base.acPingLeases,
		acTunnelAllDNS:
			protocol === "anyconnect"
				? Boolean(settings.tunnel_all_dns ?? true)
				: base.acTunnelAllDNS,
		acRestrictToRoutes:
			protocol === "anyconnect"
				? Boolean(settings.restrict_user_to_routes ?? false)
				: base.acRestrictToRoutes,
		acRestrictToPorts:
			protocol === "anyconnect"
				? (settings.restrict_user_to_ports ?? "")
				: base.acRestrictToPorts,
		acRoutes:
			protocol === "anyconnect"
				? joinLines(parseStringList(settings.routes))
				: base.acRoutes,
		acNoRoutes:
			protocol === "anyconnect"
				? joinLines(parseStringList(settings.no_routes))
				: base.acNoRoutes,
		acNBNS:
			protocol === "anyconnect"
				? joinLines(parseStringList(settings.nbns_servers))
				: base.acNBNS,
		acSplitDNS:
			protocol === "anyconnect"
				? joinLines(parseStringList(settings.split_dns))
				: base.acSplitDNS,
		acBanner:
			protocol === "anyconnect" ? (settings.banner ?? "") : base.acBanner,
		acPreLoginBanner:
			protocol === "anyconnect"
				? (settings.pre_login_banner ?? "")
				: base.acPreLoginBanner,
		acDefaultDomain:
			protocol === "anyconnect"
				? (settings.default_domain ?? "")
				: base.acDefaultDomain,
		acTLSPriorities:
			protocol === "anyconnect"
				? (settings.tls_priorities ?? base.acTLSPriorities)
				: base.acTLSPriorities,
		acCertUserOID:
			protocol === "anyconnect"
				? (settings.cert_user_oid ?? "2.5.4.3")
				: base.acCertUserOID,
		targetIds: raw.targets?.length ? raw.targets : base.targetIds,
		usageCoefficient: Number.isFinite(Number(raw.usage_coefficient))
			? String(raw.usage_coefficient)
			: base.usageCoefficient,
	};
};

const normalizeHeaderMap = (
	headers: HeaderForm[],
): Record<string, string | string[]> | undefined => {
	const record: Record<string, string | string[]> = {};
	headers.forEach(({ name, value }) => {
		const trimmedName = name?.trim();
		const trimmedValue = value?.trim();
		if (!trimmedName || !trimmedValue) {
			return;
		}
		const parts = trimmedValue
			.split(",")
			.map((entry) => entry.trim())
			.filter(Boolean);
		record[trimmedName] = parts.length > 1 ? parts : trimmedValue;
	});
	return Object.keys(record).length ? record : undefined;
};

const headersToForm = (
	headers: Record<string, string | string[]> | undefined,
): HeaderForm[] => {
	if (!headers) {
		return [];
	}
	const result: HeaderForm[] = [];
	Object.entries(headers).forEach(([name, value]) => {
		if (Array.isArray(value)) {
			value.forEach((item) => {
				result.push({ name, value: item?.toString() ?? "" });
			});
		} else {
			result.push({ name, value: value?.toString() ?? "" });
		}
	});
	return result.length ? result : [];
};

const headersFromForm = (
	headers: HeaderForm[],
): Record<string, string | string[]> | undefined => normalizeHeaderMap(headers);

const headersFromFormSingleValue = (
	headers: HeaderForm[],
): Record<string, string> | undefined => {
	const record: Record<string, string> = {};
	headers.forEach(({ name, value }) => {
		const trimmedName = name?.trim();
		const trimmedValue = value?.trim();
		if (!trimmedName || !trimmedValue) {
			return;
		}
		record[trimmedName] = trimmedValue;
	});
	return Object.keys(record).length ? record : undefined;
};

export const parseHeaderPairs = (text: string): HeaderForm[] | undefined => {
	const input = text.trim();
	const pair = /([^\s=]+)=(?:"([^"]*)"|(\S+))\s*/y;
	const headers: HeaderForm[] = [];
	while (pair.lastIndex < input.length) {
		const match = pair.exec(input);
		if (!match) return undefined;
		headers.push({ name: match[1], value: match[2] ?? match[3] });
	}
	return headers.length ? headers : undefined;
};

const getHeaderValue = (
	headers: Record<string, string | string[]> | undefined,
	headerName: string,
): string | undefined => {
	if (!headers) return undefined;
	const target = headerName.toLowerCase();
	for (const [name, value] of Object.entries(headers)) {
		if (name.toLowerCase() !== target) continue;
		return Array.isArray(value) ? value.join(",") : String(value);
	}
	return undefined;
};

const omitHeader = (
	headers: Record<string, string | string[]> | undefined,
	headerName: string,
): Record<string, string | string[]> | undefined => {
	if (!headers) return undefined;
	const target = headerName.toLowerCase();
	const next: Record<string, string | string[]> = {};
	for (const [name, value] of Object.entries(headers)) {
		if (name.toLowerCase() === target) continue;
		next[name] = value;
	}
	return Object.keys(next).length ? next : undefined;
};

const XHTTP_FORM_KEYS = new Set([
	"path", "host", "headers", "mode", "xmux",
	"scMaxBufferedPosts", "scMaxEachPostBytes", "scMinPostsIntervalMs", "scStreamUpServerSecs",
	"xPaddingBytes", "xPaddingObfsMode", "xPaddingKey", "xPaddingHeader", "xPaddingPlacement", "xPaddingMethod",
	"noSSEHeader", "noGRPCHeader", "uplinkHTTPMethod", "uplinkChunkSize", "serverMaxHeaderBytes",
	"sessionIDPlacement", "sessionIDKey", "sessionIDTable", "sessionIDLength", "sessionPlacement", "sessionKey",
	"seqPlacement", "seqKey", "uplinkDataPlacement", "uplinkDataKey",
	"downloadSettings", "h2Params",
]);

const HYSTERIA_QUIC_KEYS = new Set([
	"congestion", "bbrProfile", "debug", "brutalUp", "brutalDown", "udpHop",
	"maxIdleTimeout", "keepAlivePeriod", "disablePathMTUDiscovery", "maxIncomingStreams",
	"initStreamReceiveWindow", "maxStreamReceiveWindow", "initConnectionReceiveWindow", "maxConnectionReceiveWindow",
]);


const mergeFinalmask = (
	built: Record<string, any> | undefined,
	original: any,
	managed: boolean,
	quicEnabled: boolean,
): Record<string, any> | undefined => {
	if (!original || typeof original !== "object") return built;
	if (!managed) return original;
	const merged: Record<string, any> = { ...(built ?? {}) };
	for (const [key, value] of Object.entries(original)) {
		if (key !== "udp" && key !== "quicParams" && !(key in merged)) merged[key] = value;
	}
	const originalUdp: any[] = Array.isArray(original.udp) ? original.udp : [];
	if (originalUdp.some((mask) => mask?.type !== "salamander")) {
		const formMasks: any[] = [...(built?.udp ?? [])];
		const udp: any[] = [];
		for (const mask of originalUdp) {
			if (mask?.type !== "salamander") udp.push(mask);
			else if (formMasks.length) udp.push(formMasks.shift());
		}
		udp.push(...formMasks);
		merged.udp = udp;
	}
	const quic = original.quicParams;
	if (quicEnabled && quic && typeof quic === "object") {
		const extras = Object.fromEntries(
			Object.entries(quic).filter(([key]) => !HYSTERIA_QUIC_KEYS.has(key)),
		);
		if (Object.keys(extras).length) {
			merged.quicParams = { ...(built?.quicParams ?? {}), ...extras };
		}
	}
	return merged;
};

const buildStreamSettings = (
	values: InboundFormValues,
	options?: BuildInboundOptions,
): Record<string, any> => {
	const defaults = createDefaultInboundForm(values.protocol);
	const initial = options?.initial ?? null;
	const stream: Record<string, any> = {
		network: values.streamNetwork,
	};
	if (
		shouldIncludeValue(
			values.streamSecurity,
			defaults.streamSecurity,
			initial,
			["streamSettings", "security"],
		)
	) {
		stream.security = values.streamSecurity;
	}

	if (values.streamNetwork === "ws") {
		const headers = omitHeader(
			headersFromFormSingleValue(values.wsHeaders),
			"Host",
		);
		const wsHost = values.wsHost.trim();

		stream.wsSettings = cleanObject({
			acceptProxyProtocol: values.wsAcceptProxyProtocol || undefined,
			path: values.wsPath || undefined,
			host: wsHost || undefined,
			headers,
			heartbeatPeriod: parseOptionalNumber(values.wsHeartbeatPeriod),
		});
	}

	if (values.streamNetwork === "tcp") {
		const tcpSettings: Record<string, any> = {
			acceptProxyProtocol: values.tcpAcceptProxyProtocol || undefined,
		};
		if (values.tcpHeaderType === "http") {
			tcpSettings.header = cleanObject({
				type: "http",
				request: {
					version: "1.1",
					method: "GET",
					path: splitLines(values.tcpHttpPath),
					headers: cleanObject({
						Host: splitLines(values.tcpHttpHosts),
					}),
				},
				response: {
					version: "1.1",
					status: "200",
					reason: "OK",
					headers: {},
				},
			});
		} else {
			tcpSettings.header = { type: "none" };
		}
		stream.tcpSettings = cleanObject(tcpSettings);
	}

	if (values.streamNetwork === "grpc") {
		stream.grpcSettings = cleanObject({
			serviceName: values.grpcServiceName,
			authority: values.grpcAuthority,
			multiMode: values.grpcMultiMode,
			idle_timeout: parseOptionalNumber(values.grpcIdleTimeout),
			health_check_timeout: parseOptionalNumber(values.grpcHealthCheckTimeout),
			permit_without_stream: values.grpcPermitWithoutStream || undefined,
			initial_windows_size: parseOptionalNumber(values.grpcInitialWindowsSize),
			user_agent: values.grpcUserAgent.trim() || undefined,
		});
	}

	if (values.streamNetwork === "kcp") {
		stream.kcpSettings = cleanObject({
			header: { type: values.kcpHeaderType },
			seed: values.kcpSeed,
			mtu: parseOptionalNumber(values.kcpMtu),
			tti: parseOptionalNumber(values.kcpTti),
			uplinkCapacity: parseOptionalNumber(values.kcpUplinkCapacity),
			downlinkCapacity: parseOptionalNumber(values.kcpDownlinkCapacity),
			cwndMultiplier: parseOptionalNumber(values.kcpCwndMultiplier),
			maxSendingWindow: parseOptionalNumber(values.kcpMaxSendingWindow),
			congestion: values.kcpCongestion || undefined,
			readBufferSize: parseOptionalNumber(values.kcpReadBufferSize),
			writeBufferSize: parseOptionalNumber(values.kcpWriteBufferSize),
		});
	}

	if (values.streamNetwork === "quic") {
		stream.quicSettings = cleanObject({
			security: values.quicSecurity,
			key: values.quicKey,
			header: { type: values.quicHeaderType },
		});
	}

	if (values.streamNetwork === "http") {
		stream.httpSettings = cleanObject({
			path: values.httpPath || undefined,
			host: splitLines(values.httpHost),
		});
	}

	if (values.streamNetwork === "httpupgrade") {
		stream.httpupgradeSettings = cleanObject({
			acceptProxyProtocol: values.httpupgradeAcceptProxyProtocol || undefined,
			path: values.httpupgradePath,
			host: values.httpupgradeHost,
			headers: headersFromFormSingleValue(values.httpupgradeHeaders),
		});
	}

	if (values.streamNetwork === "splithttp") {
		const headers = headersFromFormSingleValue(values.splithttpHeaders);
		const splithttpSettings = cleanObject({
			path: shouldIncludeValue(
				values.splithttpPath,
				defaults.splithttpPath,
				initial,
				["streamSettings", "splithttpSettings", "path"],
			)
				? values.splithttpPath
				: undefined,
			host: shouldIncludeValue(
				values.splithttpHost,
				defaults.splithttpHost,
				initial,
				["streamSettings", "splithttpSettings", "host"],
			)
				? values.splithttpHost
				: undefined,
			headers: headers || undefined,
			scMaxConcurrentPosts: shouldIncludeValue(
				values.splithttpScMaxConcurrentPosts,
				defaults.splithttpScMaxConcurrentPosts,
				initial,
				["streamSettings", "splithttpSettings", "scMaxConcurrentPosts"],
			)
				? values.splithttpScMaxConcurrentPosts?.trim() || undefined
				: undefined,
			scMaxEachPostBytes: shouldIncludeValue(
				values.splithttpScMaxEachPostBytes,
				defaults.splithttpScMaxEachPostBytes,
				initial,
				["streamSettings", "splithttpSettings", "scMaxEachPostBytes"],
			)
				? values.splithttpScMaxEachPostBytes?.trim() || undefined
				: undefined,
			scMinPostsIntervalMs: shouldIncludeValue(
				values.splithttpScMinPostsIntervalMs,
				defaults.splithttpScMinPostsIntervalMs,
				initial,
				["streamSettings", "splithttpSettings", "scMinPostsIntervalMs"],
			)
				? values.splithttpScMinPostsIntervalMs?.trim() || undefined
				: undefined,
			noSSEHeader: shouldIncludeValue(
				values.splithttpNoSSEHeader,
				defaults.splithttpNoSSEHeader,
				initial,
				["streamSettings", "splithttpSettings", "noSSEHeader"],
			)
				? values.splithttpNoSSEHeader || undefined
				: undefined,
			xPaddingBytes: shouldIncludeValue(
				values.splithttpXPaddingBytes,
				defaults.splithttpXPaddingBytes,
				initial,
				["streamSettings", "splithttpSettings", "xPaddingBytes"],
			)
				? values.splithttpXPaddingBytes?.trim() || undefined
				: undefined,
			xmux: cleanOptionalObject({
				maxConcurrency: shouldIncludeValue(
					values.splithttpXmuxMaxConcurrency,
					defaults.splithttpXmuxMaxConcurrency,
					initial,
					["streamSettings", "splithttpSettings", "xmux", "maxConcurrency"],
				)
					? values.splithttpXmuxMaxConcurrency?.trim() || undefined
					: undefined,
				maxConnections: shouldIncludeValue(
					values.splithttpXmuxMaxConnections,
					defaults.splithttpXmuxMaxConnections,
					initial,
					["streamSettings", "splithttpSettings", "xmux", "maxConnections"],
				)
					? parseOptionalNumber(values.splithttpXmuxMaxConnections)
					: undefined,
				cMaxReuseTimes: shouldIncludeValue(
					values.splithttpXmuxCMaxReuseTimes,
					defaults.splithttpXmuxCMaxReuseTimes,
					initial,
					["streamSettings", "splithttpSettings", "xmux", "cMaxReuseTimes"],
				)
					? values.splithttpXmuxCMaxReuseTimes?.trim() || undefined
					: undefined,
				cMaxLifetimeMs: shouldIncludeValue(
					values.splithttpXmuxCMaxLifetimeMs,
					defaults.splithttpXmuxCMaxLifetimeMs,
					initial,
					["streamSettings", "splithttpSettings", "xmux", "cMaxLifetimeMs"],
				)
					? parseOptionalNumber(values.splithttpXmuxCMaxLifetimeMs)
					: undefined,
			}),
			mode: shouldIncludeValue(
				values.splithttpMode,
				defaults.splithttpMode,
				initial,
				["streamSettings", "splithttpSettings", "mode"],
			)
				? values.splithttpMode
				: undefined,
			noGRPCHeader: shouldIncludeValue(
				values.splithttpNoGRPCHeader,
				defaults.splithttpNoGRPCHeader,
				initial,
				["streamSettings", "splithttpSettings", "noGRPCHeader"],
			)
				? values.splithttpNoGRPCHeader || undefined
				: undefined,
		});
		if (Object.keys(splithttpSettings).length) {
			stream.splithttpSettings = splithttpSettings;
		}
	}

	if (values.streamNetwork === "masque") {
		stream.masqueSettings = {
			...(initial?.streamSettings?.masqueSettings ?? {}),
			path: values.masquePath.trim() || "/.well-known/masque/ip/*/*/",
		};
	}

	if (values.streamNetwork === "xhttp") {
		const mode = values.xhttpMode;
		const sendsPackets = ["", "auto", "packet-up"].includes(mode);
		const headers = headersFromFormSingleValue(values.xhttpHeaders);
		const xhttpSettings = cleanObject({
			path: shouldIncludeValue(values.xhttpPath, defaults.xhttpPath, initial, [
				"streamSettings",
				"xhttpSettings",
				"path",
			])
				? values.xhttpPath
				: undefined,
			host: shouldIncludeValue(values.xhttpHost, defaults.xhttpHost, initial, [
				"streamSettings",
				"xhttpSettings",
				"host",
			])
				? values.xhttpHost
				: undefined,
			headers: headers || undefined,
			scMaxBufferedPosts:
				mode !== "stream-one" &&
				shouldIncludeValue(
					values.xhttpScMaxBufferedPosts,
					defaults.xhttpScMaxBufferedPosts,
					initial,
					["streamSettings", "xhttpSettings", "scMaxBufferedPosts"],
				)
					? parseOptionalNumber(values.xhttpScMaxBufferedPosts)
					: undefined,
			scMaxEachPostBytes:
				sendsPackets &&
				shouldIncludeValue(
					values.xhttpScMaxEachPostBytes,
					defaults.xhttpScMaxEachPostBytes,
					initial,
					["streamSettings", "xhttpSettings", "scMaxEachPostBytes"],
				)
					? values.xhttpScMaxEachPostBytes?.trim() || undefined
					: undefined,
			scMinPostsIntervalMs:
				sendsPackets &&
				shouldIncludeValue(
					values.xhttpScMinPostsIntervalMs,
					defaults.xhttpScMinPostsIntervalMs,
					initial,
					["streamSettings", "xhttpSettings", "scMinPostsIntervalMs"],
				)
					? values.xhttpScMinPostsIntervalMs?.trim() || undefined
					: undefined,
			scStreamUpServerSecs: shouldIncludeValue(
				values.xhttpScStreamUpServerSecs,
				defaults.xhttpScStreamUpServerSecs,
				initial,
				["streamSettings", "xhttpSettings", "scStreamUpServerSecs"],
			)
				? values.xhttpScStreamUpServerSecs?.trim() || undefined
				: undefined,
			xPaddingBytes: shouldIncludeValue(
				values.xhttpPaddingBytes,
				defaults.xhttpPaddingBytes,
				initial,
				["streamSettings", "xhttpSettings", "xPaddingBytes"],
			)
				? values.xhttpPaddingBytes?.trim() || undefined
				: undefined,
			noSSEHeader: shouldIncludeValue(
				values.xhttpNoSSEHeader,
				defaults.xhttpNoSSEHeader,
				initial,
				["streamSettings", "xhttpSettings", "noSSEHeader"],
			)
				? values.xhttpNoSSEHeader || undefined
				: undefined,
			noGRPCHeader:
				mode !== "packet-up" &&
				shouldIncludeValue(
					values.xhttpNoGRPCHeader,
					defaults.xhttpNoGRPCHeader,
					initial,
					["streamSettings", "xhttpSettings", "noGRPCHeader"],
				)
					? values.xhttpNoGRPCHeader || undefined
					: undefined,
			mode: shouldIncludeValue(mode, defaults.xhttpMode, initial, [
				"streamSettings",
				"xhttpSettings",
				"mode",
			])
				? mode
				: undefined,
			xPaddingObfsMode: shouldIncludeValue(
				values.xhttpPaddingObfsMode,
				defaults.xhttpPaddingObfsMode,
				initial,
				["streamSettings", "xhttpSettings", "xPaddingObfsMode"],
			)
				? values.xhttpPaddingObfsMode || undefined
				: undefined,
			xPaddingKey: shouldIncludeValue(
				values.xhttpPaddingKey,
				defaults.xhttpPaddingKey,
				initial,
				["streamSettings", "xhttpSettings", "xPaddingKey"],
			)
				? values.xhttpPaddingKey?.trim() || undefined
				: undefined,
			xPaddingHeader: shouldIncludeValue(
				values.xhttpPaddingHeader,
				defaults.xhttpPaddingHeader,
				initial,
				["streamSettings", "xhttpSettings", "xPaddingHeader"],
			)
				? values.xhttpPaddingHeader?.trim() || undefined
				: undefined,
			xPaddingPlacement: shouldIncludeValue(
				values.xhttpPaddingPlacement,
				defaults.xhttpPaddingPlacement,
				initial,
				["streamSettings", "xhttpSettings", "xPaddingPlacement"],
			)
				? values.xhttpPaddingPlacement?.trim() || undefined
				: undefined,
			xPaddingMethod: shouldIncludeValue(
				values.xhttpPaddingMethod,
				defaults.xhttpPaddingMethod,
				initial,
				["streamSettings", "xhttpSettings", "xPaddingMethod"],
			)
				? values.xhttpPaddingMethod?.trim() || undefined
				: undefined,
			uplinkHTTPMethod: shouldIncludeValue(
				values.xhttpUplinkHTTPMethod,
				defaults.xhttpUplinkHTTPMethod,
				initial,
				["streamSettings", "xhttpSettings", "uplinkHTTPMethod"],
			)
				? values.xhttpUplinkHTTPMethod?.trim() || undefined
				: undefined,
			sessionIDPlacement: shouldIncludeValue(
				values.xhttpSessionPlacement,
				defaults.xhttpSessionPlacement,
				initial,
				["streamSettings", "xhttpSettings", "sessionIDPlacement"],
			)
				? values.xhttpSessionPlacement?.trim() || undefined
				: undefined,
			sessionIDKey: shouldIncludeValue(
				values.xhttpSessionKey,
				defaults.xhttpSessionKey,
				initial,
				["streamSettings", "xhttpSettings", "sessionIDKey"],
			)
				? values.xhttpSessionKey?.trim() || undefined
				: undefined,
			sessionIDTable: shouldIncludeValue(
				values.xhttpSessionIDTable,
				defaults.xhttpSessionIDTable,
				initial,
				["streamSettings", "xhttpSettings", "sessionIDTable"],
			)
				? values.xhttpSessionIDTable?.trim() || undefined
				: undefined,
			sessionIDLength: shouldIncludeValue(
				values.xhttpSessionIDLength,
				defaults.xhttpSessionIDLength,
				initial,
				["streamSettings", "xhttpSettings", "sessionIDLength"],
			)
				? values.xhttpSessionIDLength?.trim() || undefined
				: undefined,
			seqPlacement: shouldIncludeValue(
				values.xhttpSeqPlacement,
				defaults.xhttpSeqPlacement,
				initial,
				["streamSettings", "xhttpSettings", "seqPlacement"],
			)
				? values.xhttpSeqPlacement?.trim() || undefined
				: undefined,
			seqKey: shouldIncludeValue(
				values.xhttpSeqKey,
				defaults.xhttpSeqKey,
				initial,
				["streamSettings", "xhttpSettings", "seqKey"],
			)
				? values.xhttpSeqKey?.trim() || undefined
				: undefined,
			uplinkDataPlacement: shouldIncludeValue(
				values.xhttpUplinkDataPlacement,
				defaults.xhttpUplinkDataPlacement,
				initial,
				["streamSettings", "xhttpSettings", "uplinkDataPlacement"],
			)
				? values.xhttpUplinkDataPlacement?.trim() || undefined
				: undefined,
			uplinkDataKey: shouldIncludeValue(
				values.xhttpUplinkDataKey,
				defaults.xhttpUplinkDataKey,
				initial,
				["streamSettings", "xhttpSettings", "uplinkDataKey"],
			)
				? values.xhttpUplinkDataKey?.trim() || undefined
				: undefined,
			uplinkChunkSize: shouldIncludeValue(
				values.xhttpUplinkChunkSize,
				defaults.xhttpUplinkChunkSize,
				initial,
				["streamSettings", "xhttpSettings", "uplinkChunkSize"],
			)
				? values.xhttpUplinkChunkSize?.trim() || undefined
				: undefined,
			serverMaxHeaderBytes: shouldIncludeValue(
				values.xhttpServerMaxHeaderBytes,
				defaults.xhttpServerMaxHeaderBytes,
				initial,
				["streamSettings", "xhttpSettings", "serverMaxHeaderBytes"],
			)
				? parseOptionalNumber(values.xhttpServerMaxHeaderBytes)
				: undefined,
			xmux: cleanOptionalObject({
				maxConcurrency: values.xhttpXmuxMaxConcurrency.trim() || undefined,
				maxConnections: values.xhttpXmuxMaxConnections.trim() || undefined,
				cMaxReuseTimes: values.xhttpXmuxCMaxReuseTimes.trim() || undefined,
				hMaxRequestTimes: values.xhttpXmuxHMaxRequestTimes.trim() || undefined,
				hMaxReusableSecs: values.xhttpXmuxHMaxReusableSecs.trim() || undefined,
				hKeepAlivePeriod: parseOptionalNumber(values.xhttpXmuxHKeepAlivePeriod),
			}),
		});
		for (const [key, value] of Object.entries(values.xhttpRawSettings ?? {})) {
			if (!XHTTP_FORM_KEYS.has(key) && value !== undefined) {
				xhttpSettings[key] = value;
			}
		}
		const download = buildXhttpDownload(
			values.xhttpDownload,
			values.xhttpPath,
		);
		if (download) xhttpSettings.downloadSettings = download;
		const h2Params = parseJsonObject(values.xhttpH2Params);
		if (h2Params) xhttpSettings.h2Params = h2Params;
		if (Object.keys(xhttpSettings).length) {
			stream.xhttpSettings = xhttpSettings;
		}
	}

	if (values.streamNetwork === "hysteria") {
		const masquerade = values.hysteriaMasqueradeEnabled
			? cleanObject({
					type: values.hysteriaMasqueradeType || undefined,
					dir:
						values.hysteriaMasqueradeType === "file"
							? values.hysteriaMasqueradeDir.trim() || undefined
							: undefined,
					url:
						values.hysteriaMasqueradeType === "proxy"
							? values.hysteriaMasqueradeUrl.trim() || undefined
							: undefined,
					xForwarded:
						values.hysteriaMasqueradeType === "proxy"
							? values.hysteriaMasqueradeXForwarded || undefined
							: undefined,
					rewriteHost:
						values.hysteriaMasqueradeType === "proxy"
							? values.hysteriaMasqueradeRewriteHost || undefined
							: undefined,
					insecure:
						values.hysteriaMasqueradeType === "proxy"
							? values.hysteriaMasqueradeInsecure || undefined
							: undefined,
					content:
						values.hysteriaMasqueradeType === "string"
							? values.hysteriaMasqueradeContent || undefined
							: undefined,
					statusCode:
						values.hysteriaMasqueradeType === "string"
							? parseOptionalNumber(values.hysteriaMasqueradeStatusCode)
							: undefined,
					headers: headersFromForm(values.hysteriaMasqueradeHeaders),
				})
			: undefined;
		stream.hysteriaSettings = cleanObject({
			version: parseOptionalNumber(values.hysteriaVersion) || 2,
			udpIdleTimeout: parseOptionalNumber(values.hysteriaUdpIdleTimeout) || 60,
			masquerade,
		});
		const udpMasks = (values.hysteriaUdpMasks ?? [])
			.map((mask) => {
				const settings = cleanObject({
					password: mask.password.trim() || undefined,
					packetSize:
						mask.mode === "gecko"
							? mask.packetSize.trim() || undefined
							: undefined,
				});
				if (!Object.keys(settings).length) return null;
				return {
					type: "salamander",
					settings,
				};
			})
			.filter(Boolean);
		const quic = values.hysteriaQuicParams;
		const quicParams = quic?.enabled
			? cleanObject({
					congestion: quic.congestion || undefined,
					bbrProfile:
						quic.congestion === "bbr"
							? quic.bbrProfile || undefined
							: undefined,
					debug: quic.debug || undefined,
					brutalUp:
						quic.congestion === "brutal" || quic.congestion === "force-brutal"
							? quic.brutalUp.trim() || undefined
							: undefined,
					brutalDown:
						quic.congestion === "brutal" || quic.congestion === "force-brutal"
							? quic.brutalDown.trim() || undefined
							: undefined,
					udpHop: quic.udpHopEnabled
						? cleanObject({
								ports: quic.udpHopPorts.trim() || undefined,
								interval: quic.udpHopInterval.trim() || undefined,
							})
						: undefined,
					maxIdleTimeout: parseOptionalNumber(quic.maxIdleTimeout),
					keepAlivePeriod: parseOptionalNumber(quic.keepAlivePeriod),
					disablePathMTUDiscovery: quic.disablePathMTUDiscovery || undefined,
					maxIncomingStreams: parseOptionalNumber(quic.maxIncomingStreams),
					initStreamReceiveWindow: parseOptionalNumber(
						quic.initStreamReceiveWindow,
					),
					maxStreamReceiveWindow: parseOptionalNumber(
						quic.maxStreamReceiveWindow,
					),
					initConnectionReceiveWindow: parseOptionalNumber(
						quic.initConnectionReceiveWindow,
					),
					maxConnectionReceiveWindow: parseOptionalNumber(
						quic.maxConnectionReceiveWindow,
					),
				})
			: undefined;
		const finalmask = cleanObject({
			udp: udpMasks.length ? udpMasks : undefined,
			quicParams:
				quicParams && Object.keys(quicParams).length ? quicParams : undefined,
		});
		if (Object.keys(finalmask).length) {
			stream.finalmask = finalmask;
		}
	}

	if (values.streamSecurity === "tls") {
		const tlsPayload =
			values.tlsRawSettings && typeof values.tlsRawSettings === "object"
				? { ...values.tlsRawSettings }
				: {};
		tlsPayload.serverName = values.tlsServerName || undefined;
		tlsPayload.minVersion = values.tlsMinVersion || undefined;
		tlsPayload.maxVersion = values.tlsMaxVersion || undefined;
		tlsPayload.cipherSuites =
			values.protocol === "hysteria" || values.protocol === "masque"
				? undefined
				: values.tlsCipherSuites || undefined;
		tlsPayload.rejectUnknownSni = values.tlsRejectUnknownSni;
		tlsPayload.verifyPeerCertByName =
			values.tlsVerifyPeerCertByName || undefined;
		tlsPayload.pinnedPeerCertSha256 =
			values.tlsPinnedPeerCertSha256.trim() || undefined;
		tlsPayload.curvePreferences = splitLines(values.tlsCurvePreferences);
		delete tlsPayload.verifyPeerCertInNames; // Remove old format
		tlsPayload.disableSystemRoot = values.tlsDisableSystemRoot;
		tlsPayload.enableSessionResumption = values.tlsEnableSessionResumption;
		tlsPayload.certificates = values.tlsCertificates.map((certificate) =>
			certificateFromForm(certificate),
		);
		tlsPayload.alpn = values.tlsAlpn?.length ? values.tlsAlpn : undefined;
		tlsPayload.echServerKeys = values.tlsEchServerKeys || undefined;
		const settingsPayload =
			tlsPayload.settings && typeof tlsPayload.settings === "object"
				? { ...tlsPayload.settings }
				: {};
		settingsPayload.allowInsecure = values.tlsAllowInsecure;
		settingsPayload.fingerprint = values.tlsFingerprint || undefined;
		settingsPayload.echConfigList = values.tlsEchConfigList || undefined;
		tlsPayload.settings = cleanObject(settingsPayload);
		stream.tlsSettings = cleanObject(tlsPayload);
	}

	if (values.streamSecurity === "reality") {
		const realityPayload =
			values.realityRawSettings && typeof values.realityRawSettings === "object"
				? { ...values.realityRawSettings }
				: {};
		const serverNames = splitLines(values.realityServerNames);
		const shortIds = splitLines(values.realityShortIds);
		const target = values.realityTarget?.trim();
		realityPayload.show = values.realityShow;
		realityPayload.xver = parseOptionalNumber(values.realityXver);
		realityPayload.target = target || undefined;
		realityPayload.dest = target || undefined;
		realityPayload.serverNames = serverNames.length ? serverNames : undefined;
		realityPayload.privateKey = values.realityPrivateKey?.trim() || undefined;
		realityPayload.minClientVer =
			values.realityMinClientVer?.trim() || undefined;
		realityPayload.maxClientVer =
			values.realityMaxClientVer?.trim() || undefined;
		realityPayload.maxTimeDiff = parseOptionalNumber(values.realityMaxTimediff);
		delete realityPayload.maxTimediff;
		realityPayload.shortIds = shortIds.length ? shortIds : undefined;
		realityPayload.mldsa65Seed = values.realityMldsa65Seed?.trim() || undefined;
		realityPayload.limitFallbackUpload = cleanOptionalObject({
			afterBytes: parseOptionalNumber(
				values.realityLimitFallbackUploadAfterBytes,
			),
			bytesPerSec: parseOptionalNumber(
				values.realityLimitFallbackUploadBytesPerSec,
			),
			burstBytesPerSec: parseOptionalNumber(
				values.realityLimitFallbackUploadBurstBytesPerSec,
			),
		});
		realityPayload.limitFallbackDownload = cleanOptionalObject({
			afterBytes: parseOptionalNumber(
				values.realityLimitFallbackDownloadAfterBytes,
			),
			bytesPerSec: parseOptionalNumber(
				values.realityLimitFallbackDownloadBytesPerSec,
			),
			burstBytesPerSec: parseOptionalNumber(
				values.realityLimitFallbackDownloadBurstBytesPerSec,
			),
		});
		const realitySettings =
			realityPayload.settings && typeof realityPayload.settings === "object"
				? { ...realityPayload.settings }
				: {};
		realitySettings.publicKey = values.realityPublicKey?.trim() || undefined;
		realitySettings.fingerprint = values.realityFingerprint || undefined;
		realitySettings.serverName = values.realityServerName?.trim() || undefined;
		realitySettings.spiderX = values.realitySpiderX?.trim() || undefined;
		realitySettings.mldsa65Verify =
			values.realityMldsa65Verify?.trim() || undefined;
		realityPayload.settings = cleanObject(realitySettings);
		stream.realitySettings = cleanObject(realityPayload);
	}

	const sockoptPayload = buildSockoptSettings(values);
	if (sockoptPayload) {
		stream.sockopt = sockoptPayload;
	}

	const finalmask = mergeFinalmask(
		stream.finalmask,
		pruneNulls(values.finalmaskRaw ?? {}),
		values.streamNetwork === "hysteria",
		Boolean(values.hysteriaQuicParams?.enabled),
	);
	if (finalmask && Object.keys(finalmask).length) {
		stream.finalmask = finalmask;
	}

	if (PASSTHROUGH_NETWORKS.includes(values.streamNetwork)) {
		for (const key of [`${values.streamNetwork}Settings`, "address", "port"]) {
			const original = values.streamRaw?.[key];
			if (original !== undefined && original !== null) stream[key] = original;
		}
	}

	return pruneNulls(cleanObject(stream));
};

const buildSettings = (values: InboundFormValues): Record<string, any> => {
	const base: Record<string, any> = {};

	if (
		["vmess", "vless", "trojan", "shadowsocks", "hysteria", "masque"].includes(
			values.protocol,
		)
	) {
		base.clients = [];
	}

	switch (values.protocol) {
		case "vmess":
			base.disableInsecureEncryption = values.disableInsecureEncryption;
			break;
		case "vless":
			base.decryption = values.vlessDecryption || "none";
			if (values.vlessTestseed.trim()) {
				base.testseed = values.vlessTestseed
					.split(/[\s,]+/)
					.filter(Boolean)
					.map(Number);
			}
			if (values.vlessEncryption) {
				base.encryption = values.vlessEncryption;
			}
			if (values.vlessSelectedAuth) {
				base.selectedAuth = values.vlessSelectedAuth;
			}
			if (values.fallbacks.length) {
				base.fallbacks = values.fallbacks
					.map(formToFallback)
					.filter((fallback) => Object.keys(fallback).length);
			}
			break;
		case "trojan":
			if (values.fallbacks.length) {
				base.fallbacks = values.fallbacks
					.map(formToFallback)
					.filter((fallback) => Object.keys(fallback).length);
			}
			break;
		case "shadowsocks":
			base.network = values.shadowsocksNetwork || "tcp,udp";
			base.method = values.shadowsocksMethod || undefined;
			base.password = values.shadowsocksPassword || undefined;
			base.ivCheck = values.shadowsocksIvCheck || undefined;
			break;
		case "hysteria":
			base.version = parseOptionalNumber(values.hysteriaVersion) || 2;
			break;
		case "ssh":
			base.user_limit = parseOptionalNumber(values.sshUserLimit);
			base.idle_timeout = parseOptionalNumber(values.sshIdleTimeout);
			break;
		case "mtproto":
			base.secret = values.mtSecret.trim();
			base.sponsor_tag = values.mtSponsorTag.trim() || undefined;
			base.public_host = values.mtPublicHost.trim();
			base.mode_classic = values.mtModeClassic;
			base.mode_secure = values.mtModeSecure;
			base.mode_tls = values.mtModeTLS;
			base.tls_domain = values.mtTLSDomain.trim().toLowerCase();
			base.user_limit = parseOptionalNumber(values.mtUserLimit);
			base.max_connections = parseOptionalNumber(values.mtMaxConnections);
			break;
		case "web":
			base.hostname = values.webHostname.trim().toLowerCase();
			base.acme_email = values.webACMEEmail.trim();
			base.secret = values.webSecret.trim();
			base.site_upstream = values.webSiteUpstream.trim() || undefined;
			break;
		case "dnstt":
		case "vaydns":
			base.domain = values.vayDNSDomain.trim().toLowerCase();
			base.private_key = values.vayDNSPrivateKey;
			base.public_key = values.vayDNSPublicKey;
			applyDNSMethod(base, values);
			base.mtu = parseOptionalNumber(values.vayDNSMTU);
			if (values.protocol === "vaydns") {
				base.log_level = values.vayDNSLogLevel;
				base.dnstt_compat = values.vayDNSDnsttCompat;
				base.extra_options = buildVayDNSFlags(values);
				base.fallback = values.vayDNSFallback.trim() || undefined;
				base.disable_tcp = !values.vayDNSTCP || undefined;
			}
			break;
		case "slipstream":
			base.domain = values.vayDNSDomain.trim().toLowerCase();
			applyDNSMethod(base, values);
			base.certificate = values.slipstreamCertificate.trim() || undefined;
			base.certificate_key =
				values.slipstreamCertificateKey.trim() || undefined;
			base.max_connections = parseOptionalNumber(
				values.slipstreamMaxConnections,
			);
			base.idle_timeout_seconds = parseOptionalNumber(
				values.slipstreamIdleTimeout,
			);
			base.fallback = values.vayDNSFallback.trim() || undefined;
			break;
		case "soar":
			base.domain = values.vayDNSDomain.trim().toLowerCase();
			base.private_key = values.soarPrivateKey;
			base.public_key = values.soarPublicKey;
			base.allow_ports = values.soarAllowPorts.replace(/\s/g, "") || undefined;
			base.max_sessions = parseOptionalNumber(values.soarMaxSessions);
			base.memory_limit_mb = parseOptionalNumber(values.soarMemoryLimit);
			base.access = values.soarAccess || undefined;
			base.disable_tcp = !values.soarTCP || undefined;
			base.verbose = values.soarVerbose || undefined;
			break;
		case "cottendns":
		case "masterdns":
			base.domain = values.masterDNSDomain.trim().toLowerCase();
			base.encryption_method = Number(values.masterDNSEncryption);
			base.encryption_key = values.masterDNSKey.trim();
			applyDNSMethod(base, values);
			if (values.dnsMethod === "custom") {
				base.protocol_type = values.masterDNSMode;
				base.external_socks5 =
					values.masterDNSMode === "SOCKS5" && values.masterDNSExternalSocks;
				if (values.masterDNSMode === "TCP" || base.external_socks5) {
					base.forward_ip = values.masterDNSForwardIP.trim();
					base.forward_port = Number(values.masterDNSForwardPort);
				}
				if (base.external_socks5 && values.masterDNSSocksUser) {
					base.socks5_user = values.masterDNSSocksUser;
					base.socks5_pass = values.masterDNSSocksPass;
				}
			} else {
				base.protocol_type = "SOCKS5";
				base.external_socks5 = false;
			}
			base.dns_upstreams = values.masterDNSUpstreams
				.split(",")
				.map((server) => server.trim())
				.filter(Boolean);
			base.upload_compression = values.masterDNSUpload.map(Number).sort();
			base.download_compression = values.masterDNSDownload.map(Number).sort();
			base.max_sessions = parseOptionalNumber(values.masterDNSMaxSessions);
			base.max_streams = parseOptionalNumber(values.masterDNSMaxStreams);
			base.log_level = values.masterDNSLogLevel;
			base.extra_options = values.masterDNSExtra.trim() || undefined;
			if (values.protocol === "cottendns") {
				base.advertise_domains = splitList(values.cottenAdvertiseDomains);
				base.zone_ns = splitList(values.cottenZoneNS);
				base.fec_download = values.cottenFECDownload || undefined;
				base.disable_tcp = !values.cottenTCP || undefined;
			}
			break;
		case "http": {
			const accounts = values.httpAccounts
				.map(formToAccount)
				.filter((account) => Object.keys(account).length);
			if (accounts.length) {
				base.accounts = accounts;
			}
			if (values.httpAllowTransparent) {
				base.allowTransparent = true;
			}
			break;
		}
		case "mixed": {
			base.auth = values.socksAuth;
			if (values.socksAuth === "password") {
				const accounts = values.socksAccounts
					.map(formToAccount)
					.filter((account) => Object.keys(account).length);
				if (accounts.length) {
					base.accounts = accounts;
				}
			}
			base.udp = values.socksUdpEnabled;
			base.ip = values.socksUdpIp.trim() || "127.0.0.1";
			break;
		}
		case "masque":
			base.address = splitLines(values.masqueAddress);
			base.mtu = parseOptionalNumber(values.masqueMtu);
			break;
		case "tunnel": {
			base.rewriteAddress = values.tunnelRewriteAddress.trim() || undefined;
			base.rewritePort = parseOptionalNumber(values.tunnelRewritePort);
			base.portMap = textToPortMap(values.tunnelPortMap);
			base.allowedNetwork = values.tunnelAllowedNetwork;
			base.followRedirect = values.tunnelFollowRedirect;
			break;
		}
		case "tun": {
			base.name = values.tunName.trim() || "xray0";
			base.desc = values.tunDesc.trim() || undefined;
			base.mtu = parseOptionalNumber(values.tunMtu) ?? 1500;
			base.gateway = splitLines(values.tunGateway);
			base.dns = splitLines(values.tunDns);
			base.userLevel = parseOptionalNumber(values.tunUserLevel) ?? 0;
			base.autoSystemRoutingTable = splitLines(values.tunAutoRoutingTable);
			base.autoOutboundsInterface =
				values.tunAutoOutboundsInterface.trim() || "auto";
			base.autoSystemDnsToGateway =
				values.tunAutoSystemDnsToGateway === ""
					? undefined
					: values.tunAutoSystemDnsToGateway === "true";
			base.autoSystemWfpBlockLeak = splitLines(values.tunWfpBlockLeak);
			break;
		}
		case "wireguard-xray": {
			base.mtu = parseOptionalNumber(values.wgxMtu);
			base.secretKey = values.wgxSecretKey.trim();
			base.peers = values.wgxPeers.map((peer) =>
				cleanObject({
					privateKey: peer.privateKey.trim(),
					publicKey: peer.publicKey.trim(),
					preSharedKey: peer.preSharedKey.trim(),
					allowedIPs: splitLines(peer.allowedIPs),
					keepAlive: parseOptionalNumber(peer.keepAlive),
					comment: peer.comment.trim(),
				}),
			);
			base.noKernelTun = values.wgxNoKernelTun;
			base.dns = values.wgxDns.trim() || undefined;
			break;
		}
		case "openvpn":
			base.transport = values.ovTransport;
			base.ipv4_pool_cidr = values.ovIPv4Pool.trim() || "10.66.0.0/16";
			base.dns_servers = splitLines(values.ovDNSServers);
			base.redirect_gateway = values.ovRedirectGateway;
			base.tproxy_enabled = values.ovTproxyEnabled;
			base.require_dco = values.ovRequireDCO;
			base.accounting_enabled = values.ovAccountingEnabled;
			base.tunnel_port = values.ovTproxyEnabled
				? parseOptionalNumber(values.ovTunnelPort)
				: undefined;
			base.management_port = parseOptionalNumber(values.ovManagementPort);
			base.cipher = values.ovCipher.trim() || undefined;
			base.auth = values.ovAuth.trim() || undefined;
			base.inline_ca = values.ovInlineCA;
			base.set_client_cert_none = values.ovSetClientCertNone;
			base.auth_nocache = values.ovAuthNoCache;
			base.embed_credentials = values.ovEmbedCredentials;
			base.route_nopull = values.ovRouteNoPull;
			base.block_outside_dns = values.ovBlockOutsideDNS;
			base.ca = values.ovCA.trim() || undefined;
			base.server_certificate = values.ovServerCertificate.trim() || undefined;
			base.server_key = values.ovServerKey.trim() || undefined;
			base.dh = values.ovDH.trim() || undefined;
			base.tls_crypt = values.ovTlsCrypt.trim() || undefined;
			base.tls_auth = values.ovTlsAuth.trim() || undefined;
			base.extra_client_config = values.ovExtraClientConfig.trim() || undefined;
			break;
		case "wireguard":
		case "amneziawg":
			base.address_pool =
				values.wgIPv4Pool.trim() ||
				(values.protocol === "amneziawg" ? "10.73.0.0/16" : "10.69.0.0/16");
			base.ipv4_pool_cidr = base.address_pool;
			base.server_address = values.wgServerAddress.trim() || "10.69.0.1/16";
			base.private_key = values.wgPrivateKey.trim() || undefined;
			base.public_key = values.wgPublicKey.trim() || undefined;
			base.tunnel_port = values.wgTproxyEnabled
				? parseOptionalNumber(values.wgTunnelPort)
				: undefined;
			base.mtu = parseOptionalNumber(values.wgMTU);
			base.persistent_keepalive = parseOptionalNumber(
				values.wgPersistentKeepalive,
			);
			base.tproxy_enabled = values.wgTproxyEnabled;
			base.nat_enabled = !values.wgTproxyEnabled || values.wgNatEnabled;
			base.accounting_enabled = values.wgAccountingEnabled;
			if (values.protocol === "amneziawg") {
				base.jc = parseOptionalNumber(values.awgJc);
				base.jmin = parseOptionalNumber(values.awgJmin);
				base.jmax = parseOptionalNumber(values.awgJmax);
				base.s1 = parseOptionalNumber(values.awgS1);
				base.s2 = parseOptionalNumber(values.awgS2);
				base.h1 = awgHeaderValue(values.awgH1);
				base.h2 = awgHeaderValue(values.awgH2);
				base.h3 = awgHeaderValue(values.awgH3);
				base.h4 = awgHeaderValue(values.awgH4);
				Object.assign(base, awgExtraToSettings(values.awgExtra));
			}
			break;
		case "sstp":
			base.ipv4_pool_cidr = values.raIPv4Pool.trim() || "10.72.0.0/16";
			base.dns_servers = splitLines(values.raDNSServers);
			base.redirect_gateway = values.raRedirectGateway;
			base.tproxy_enabled = values.raTproxyEnabled;
			base.accounting_enabled = values.raAccountingEnabled;
			base.tunnel_port = values.raTproxyEnabled
				? parseOptionalNumber(values.raTunnelPort)
				: undefined;
			base.mtu = parseOptionalNumber(values.raMTU);
			base.server_certificate = values.raServerCertificate.trim() || undefined;
			base.server_key = values.raServerKey.trim() || undefined;
			break;
		case "gre":
			base.ipv4_pool_cidr = values.raIPv4Pool.trim() || "10.74.0.0/16";
			base.tproxy_enabled = values.raTproxyEnabled;
			base.accounting_enabled = values.raAccountingEnabled;
			base.tunnel_port = values.raTproxyEnabled
				? parseOptionalNumber(values.raTunnelPort)
				: undefined;
			base.local_address = values.greLocalAddress.trim() || undefined;
			base.mtu = parseOptionalNumber(values.greMTU);
			base.ttl = parseOptionalNumber(values.greTTL);
			break;
		case "l2tp":
		case "pptp":
			base.ipv4_pool_cidr = values.l2tpIPv4Pool.trim() || "10.67.0.0/16";
			base.dns_servers = splitLines(values.l2tpDNSServers);
			if (values.protocol === "l2tp") {
				base.ipsec_psk = values.l2tpIPSecPSK.trim() || undefined;
				base.l2tp_port = 1701;
				base.ipsec_ike_port = 500;
				base.ipsec_nat_port = 4500;
			} else {
				base.pptp_port = parsePort(values.port) || 1723;
			}
			base.redirect_gateway = values.l2tpRedirectGateway;
			base.tproxy_enabled = values.l2tpTproxyEnabled;
			base.accounting_enabled = values.l2tpAccountingEnabled;
			base.tunnel_port = values.l2tpTproxyEnabled
				? values.protocol === "l2tp"
					? 1702
					: parseOptionalNumber(values.l2tpTunnelPort)
				: undefined;
			base.mtu = parseOptionalNumber(values.l2tpMTU);
			base.mru = parseOptionalNumber(values.l2tpMRU);
			base.lcp_echo_interval = parseOptionalNumber(values.l2tpLcpEchoInterval);
			base.lcp_echo_failure = parseOptionalNumber(values.l2tpLcpEchoFailure);
			break;
		case "ikev2":
		case "anyconnect":
			base.auth_mode = values.raAuthMode;
			base.ipv4_pool_cidr = values.raIPv4Pool.trim();
			base.dns_servers = splitLines(values.raDNSServers);
			base.tproxy_enabled = values.raTproxyEnabled;
			base.accounting_enabled = values.raAccountingEnabled;
			base.redirect_gateway = values.raRedirectGateway;
			base.tunnel_port = values.raTproxyEnabled
				? parseOptionalNumber(values.raTunnelPort)
				: undefined;
			base.ca_certificate = values.raCA.trim() || undefined;
			base.server_certificate = values.raServerCertificate.trim() || undefined;
			base.server_key = values.raServerKey.trim() || undefined;
			if (values.protocol === "ikev2") {
				base.server_identity = values.raServerIdentity.trim();
				base.ike_proposals = values.ikeProposals.trim();
				base.esp_proposals = values.ikeEspProposals.trim();
				base.mobike = values.ikeMobike;
				base.fragmentation = values.ikeFragmentation;
				base.reauth = values.ikeReauth;
				base.send_cert = values.ikeSendCert;
				base.ike_lifetime = parseOptionalNumber(values.ikeLifetime);
				base.child_lifetime = parseOptionalNumber(values.ikeChildLifetime);
				base.rekey_time = parseOptionalNumber(values.ikeRekeyTime);
				base.dpd_delay = parseOptionalNumber(values.ikeDpdDelay);
				base.routes = splitLines(values.ikeRoutes);
			} else {
				base.certificate_names = splitLines(values.raCertificateNames);
				base.mtu = parseOptionalNumber(values.raMTU);
				base.udp_enabled = values.acUDPEnabled;
				base.udp_port = values.acUDPEnabled
					? parseOptionalNumber(values.acUDPPort)
					: undefined;
				base.listen_host = values.acListenHost.trim() || undefined;
				base.udp_listen_host = values.acUDPEnabled
					? values.acUDPListenHost.trim() || undefined
					: undefined;
				base.listen_host_is_dyndns = values.acListenHostIsDynDNS;
				base.max_clients = parseOptionalNumber(values.acMaxClients);
				base.max_same_clients = parseOptionalNumber(values.acMaxSameClients);
				base.cookie_timeout = parseOptionalNumber(values.acCookieTimeout);
				base.idle_timeout = parseOptionalNumber(values.acIdleTimeout);
				base.mobile_idle_timeout = parseOptionalNumber(
					values.acMobileIdleTimeout,
				);
				base.session_timeout = parseOptionalNumber(values.acSessionTimeout);
				base.keepalive = parseOptionalNumber(values.acKeepalive);
				base.dpd = parseOptionalNumber(values.acDPD);
				base.mobile_dpd = parseOptionalNumber(values.acMobileDPD);
				base.auth_timeout = parseOptionalNumber(values.acAuthTimeout);
				base.min_reauth_time = parseOptionalNumber(values.acMinReauthTime);
				base.max_ban_score = parseOptionalNumber(values.acMaxBanScore);
				base.ban_reset_time = parseOptionalNumber(values.acBanResetTime);
				base.rekey_time = parseOptionalNumber(values.acRekeyTime);
				base.rekey_method = values.acRekeyMethod;
				base.switch_to_tcp_timeout = parseOptionalNumber(
					values.acSwitchToTCPTimeout,
				);
				base.stats_report_time = parseOptionalNumber(values.acStatsReportTime);
				base.rate_limit_ms = parseOptionalNumber(values.acRateLimitMs);
				base.rx_data_per_sec = parseOptionalNumber(values.acRXDataPerSec);
				base.tx_data_per_sec = parseOptionalNumber(values.acTXDataPerSec);
				base.output_buffer = parseOptionalNumber(values.acOutputBuffer);
				base.net_priority = parseOptionalNumber(values.acNetPriority);
				base.no_compress_limit = parseOptionalNumber(values.acNoCompressLimit);
				base.compression = values.acCompression;
				base.cisco_client_compat = values.acCiscoCompat;
				base.dtls_psk = values.acDTLSPSK;
				base.dtls_legacy = values.acDTLSLegacy;
				base.cisco_svc_client_compat = values.acCiscoSVCCompat;
				base.client_bypass_protocol = values.acClientBypassProtocol;
				base.match_tls_dtls_ciphers = values.acMatchTLSDTLSCiphers;
				base.deny_roaming = values.acDenyRoaming;
				base.persistent_cookies = values.acPersistentCookies;
				base.try_mtu_discovery = values.acTryMTUDiscovery;
				base.ping_leases = values.acPingLeases;
				base.tunnel_all_dns = values.acTunnelAllDNS;
				base.restrict_user_to_routes = values.acRestrictToRoutes;
				base.restrict_user_to_ports =
					values.acRestrictToPorts.trim() || undefined;
				base.routes = splitLines(values.acRoutes);
				base.no_routes = splitLines(values.acNoRoutes);
				base.nbns_servers = splitLines(values.acNBNS);
				base.split_dns = splitLines(values.acSplitDNS);
				base.banner = values.acBanner.trim() || undefined;
				base.pre_login_banner = values.acPreLoginBanner.trim() || undefined;
				base.default_domain = values.acDefaultDomain.trim() || undefined;
				base.tls_priorities = values.acTLSPriorities.trim() || undefined;
				base.cert_user_oid = values.acCertUserOID.trim() || undefined;
			}
			break;
	}

	return cleanObject(base);
};

export const buildInboundPayload = (
	values: InboundFormValues,
	options?: BuildInboundOptions,
): RawInbound => {
	const supportsStream =
		!HOSTLESS_PROTOCOLS.includes(values.protocol) &&
		values.protocol !== "openvpn" &&
		values.protocol !== "wireguard" &&
		values.protocol !== "amneziawg" &&
		values.protocol !== "sstp" &&
		values.protocol !== "gre" &&
		values.protocol !== "l2tp" &&
		values.protocol !== "pptp" &&
		values.protocol !== "ikev2" &&
		values.protocol !== "anyconnect" &&
		values.protocol !== "ssh" &&
		values.protocol !== "mtproto" &&
		values.protocol !== "web" &&
		!isDNSTunnel(values.protocol);
	const streamSettings = supportsStream
		? buildStreamSettings(values, options)
		: undefined;
	const payload: RawInbound = {
		tag: values.tag.trim(),
		listen: values.listen.trim() || undefined,
		port: parsePort(values.port),
		protocol: values.protocol,
		usage_coefficient: Number.isFinite(Number(values.usageCoefficient))
			? Number(values.usageCoefficient)
			: 1,
		settings: buildSettings(values),
	};
	// Keep an explicit empty value so legacy service defaults cannot re-enable it.
	if (values.protocol === "vless") {
		payload.settings.flow = values.vlessFlow;
	}

	if (streamSettings) {
		payload.streamSettings = streamSettings;
	}
	if (values.protocol === "tun") {
		payload.port = 0;
		payload.listen = undefined;
	}
	if (values.protocol === "tunnel" || values.protocol === "wireguard-xray") {
		const sockopt = options?.initial?.streamSettings?.sockopt;
		if (sockopt && typeof sockopt === "object") {
			payload.streamSettings = { sockopt };
		}
	}

	if (!supportsSniffing(values.protocol)) {
		delete payload.sniffing;
	} else if (values.sniffingEnabled) {
		const initial = options?.initial ?? null;
		const sniffing = cleanObject({
			enabled: true,
			destOverride: values.sniffingDestinations.filter((destination) =>
				sniffingDestinationsFor(values).includes(destination),
			),
			ipsExcluded: splitLines(values.sniffingIpsExcluded),
			domainsExcluded: splitLines(values.sniffingDomainsExcluded),
			routeOnly:
				values.sniffingRouteOnly ||
				(hasInitialField(initial, ["sniffing", "routeOnly"])
					? values.sniffingRouteOnly
					: undefined),
			metadataOnly:
				values.sniffingMetadataOnly ||
				(hasInitialField(initial, ["sniffing", "metadataOnly"])
					? values.sniffingMetadataOnly
					: undefined),
		});
		payload.sniffing = sniffing;
	} else {
		payload.sniffing = { enabled: false };
	}

	return payload;
};
