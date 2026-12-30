import {
	Address_Port_Strategy,
	GrpcStreamSettings,
	HttpUpgradeStreamSettings,
	KcpStreamSettings,
	type MODE_OPTION,
	Mux,
	Outbound,
	Protocols,
	RealityStreamSettings,
	SSMethods,
	SockoptStreamSettings,
	StreamSettings,
	TcpStreamSettings,
	TlsStreamSettings,
	WireguardDomainStrategy,
	WsStreamSettings,
	XHTTPStreamSettings,
} from "./outbound";
export type ProtocolValue = (typeof Protocols)[keyof typeof Protocols];
export type StreamNetworkValue =
	| "tcp"
	| "kcp"
	| "ws"
	| "grpc"
	| "httpupgrade"
	| "xhttp"
	| "masque"
	| "xdrive"
	| "hysteria";
export type OutboundSecurityValue = "none" | "tls" | "reality";
type XhttpModeValue = (typeof MODE_OPTION)[keyof typeof MODE_OPTION];

interface WireguardPeerForm {
	publicKey: string;
	allowedIPs: string;
	endpoint: string;
	keepAlive: number;
	presharedKey: string;
	email?: string;
	level?: number;
	original?: Record<string, unknown>;
}

export interface OutboundFormValues {
	tag: string;
	protocol: string;
	sendThrough: string;
	address: string;
	port: number;
	id: string;
	encryption: string;
	flow: string;
	reverseTag: string;
	password: string;
	user: string;
	pass: string;
	method: string;
	ssIvCheck: boolean;
	hysteriaVersion: number;
	hysteriaAuth: string;
	hysteriaUdpIdleTimeout: number;
	tlsEnabled: boolean;
	tlsServerName: string;
	tlsFingerprint: string;
	tlsAlpn: string;
	tlsEchConfigList: string;
	tlsPinnedPeerCertSha256: string;
	tlsVerifyPeerCertByName: string;
	realityEnabled: boolean;
	realityServerName: string;
	realityFingerprint: string;
	realityPublicKey: string;
	realityShortId: string;
	realitySpiderX: string;
	realityMldsa65Verify: string;
	network: StreamNetworkValue;
	tcpType: "none" | "http";
	tcpHost: string;
	tcpPath: string;
	kcpType: string;
	kcpSeed: string;
	wsHost: string;
	wsPath: string;
	grpcServiceName: string;
	grpcAuthority: string;
	grpcMultiMode: boolean;
	httpupgradeHost: string;
	httpupgradePath: string;
	xhttpHost: string;
	xhttpPath: string;
	xhttpMode: XhttpModeValue | "";
	xhttpNoGRPCHeader: boolean;
	xhttpScMinPostsIntervalMs: string;
	xhttpXmuxMaxConcurrency: string;
	xhttpXmuxMaxConnections: string;
	xhttpXmuxCMaxReuseTimes: string;
	xhttpXmuxHMaxRequestTimes: string;
	xhttpXmuxHMaxReusableSecs: string;
	xhttpXmuxHKeepAlivePeriod: number;
	muxEnabled: boolean;
	muxConcurrency: number;
	muxXudpConcurrency: number;
	muxXudpProxyUdp443: "reject" | "allow" | "skip";
	sockoptEnabled: boolean;
	sockoptTcpFastOpen: boolean;
	sockoptTcpMptcp: boolean;
	sockoptPenetrate: boolean;
	sockoptDialerProxy: string;
	sockoptTcpKeepAliveInterval: number;
	sockoptAddressPortStrategy: string;
	vnextEncryption: string;
	dnsNetwork: string;
	dnsAddress: string;
	dnsPort: number;
	freedomStrategy: string;
	blackholeResponse: string;
	blackholeCustomResponseData: string;
	wireguardSecret: string;
	wireguardAddress: string;
	wireguardMtu: number;
	wireguardWorkers: number;
	wireguardDomainStrategy: string;
	wireguardRemoteDNS: string;
	wireguardReserved: string;
	wireguardNoKernelTun: boolean;
	wireguardPeers: WireguardPeerForm[];
}

export const defaultValues: OutboundFormValues = {
	tag: "",
	protocol: Protocols.VLESS,
	sendThrough: "",
	address: "",
	port: 443,
	id: "",
	encryption: "none",
	flow: "",
	reverseTag: "",
	password: "",
	user: "",
	pass: "",
	method: SSMethods.AES_128_GCM,
	ssIvCheck: false,
	hysteriaVersion: 2,
	hysteriaAuth: "",
	hysteriaUdpIdleTimeout: 60,
	tlsEnabled: false,
	tlsServerName: "",
	tlsFingerprint: "",
	tlsAlpn: "",
	tlsEchConfigList: "",
	tlsPinnedPeerCertSha256: "",
	tlsVerifyPeerCertByName: "",
	realityEnabled: false,
	realityServerName: "",
	realityFingerprint: "",
	realityPublicKey: "",
	realityShortId: "",
	realitySpiderX: "",
	realityMldsa65Verify: "",
	network: "tcp",
	tcpType: "none",
	tcpHost: "",
	tcpPath: "",
	kcpType: "none",
	kcpSeed: "",
	wsHost: "",
	wsPath: "",
	grpcServiceName: "",
	grpcAuthority: "",
	grpcMultiMode: false,
	httpupgradeHost: "",
	httpupgradePath: "/",
	xhttpHost: "",
	xhttpPath: "/",
	xhttpMode: "",
	xhttpNoGRPCHeader: false,
	xhttpScMinPostsIntervalMs: "30",
	xhttpXmuxMaxConcurrency: "16-32",
	xhttpXmuxMaxConnections: "0",
	xhttpXmuxCMaxReuseTimes: "0",
	xhttpXmuxHMaxRequestTimes: "600-900",
	xhttpXmuxHMaxReusableSecs: "1800-3000",
	xhttpXmuxHKeepAlivePeriod: 0,
	muxEnabled: false,
	muxConcurrency: 8,
	muxXudpConcurrency: 16,
	muxXudpProxyUdp443: "reject",
	sockoptEnabled: false,
	sockoptTcpFastOpen: false,
	sockoptTcpMptcp: false,
	sockoptPenetrate: false,
	sockoptDialerProxy: "",
	sockoptTcpKeepAliveInterval: 0,
	sockoptAddressPortStrategy: Address_Port_Strategy.NONE,
	vnextEncryption: "auto",
	dnsNetwork: "udp",
	dnsAddress: "",
	dnsPort: 53,
	freedomStrategy: "",
	blackholeResponse: "",
	blackholeCustomResponseData: "",
	wireguardSecret: "",
	wireguardAddress: "",
	wireguardMtu: 1420,
	wireguardWorkers: 0,
	wireguardDomainStrategy: "",
	wireguardRemoteDNS: "",
	wireguardReserved: "",
	wireguardNoKernelTun: false,
	wireguardPeers: [
		{
			publicKey: "",
			allowedIPs: "0.0.0.0/0,::/0",
			endpoint: "",
			keepAlive: 0,
			presharedKey: "",
		},
	],
};

export const STREAM_NETWORK_OPTIONS_BY_PROTOCOL: Record<
	ProtocolValue,
	StreamNetworkValue[]
> = {
	[Protocols.VMess]: ["tcp", "kcp", "ws", "grpc", "httpupgrade", "xhttp"],
	[Protocols.VLESS]: [
		"tcp",
		"xdrive",
		"kcp",
		"ws",
		"grpc",
		"httpupgrade",
		"xhttp",
	],
	[Protocols.Trojan]: ["tcp", "kcp", "ws", "grpc", "httpupgrade", "xhttp"],
	[Protocols.Shadowsocks]: ["tcp", "kcp", "ws", "grpc", "httpupgrade", "xhttp"],
	[Protocols.Hysteria]: ["hysteria"],
	[Protocols.Freedom]: [],
	[Protocols.Blackhole]: [],
	[Protocols.DNS]: [],
	[Protocols.Socks]: ["tcp", "ws", "grpc", "httpupgrade", "xhttp", "kcp"],
	[Protocols.HTTP]: ["tcp", "ws", "grpc", "httpupgrade", "xhttp", "kcp"],
	direct: [],
	block: [],
	loopback: [],
	masque: ["masque"],
	[Protocols.Wireguard]: [],
};

const splitComma = (value: string): string[] =>
	String(value)
		.split(",")
		.map((item) => item.trim())
		.filter(Boolean);

const projectForm = (values: OutboundFormValues) => {
	const settings: Record<string, unknown> = {};
	const baseAddress = values.address || undefined;
	const basePort = Number(values.port) || undefined;

	switch (values.protocol) {
		case Protocols.VMess:
			Object.assign(settings, {
				address: baseAddress,
				port: basePort,
				id: values.id,
				security: values.vnextEncryption,
			});
			break;
		case Protocols.VLESS:
			Object.assign(settings, {
				address: baseAddress,
				port: basePort,
				id: values.id,
				encryption: values.encryption || "none",
				flow: values.flow || undefined,
				reverse: values.reverseTag ? { tag: values.reverseTag } : undefined,
			});
			break;
		case Protocols.Trojan:
		case Protocols.Shadowsocks:
			Object.assign(settings, {
				address: baseAddress,
				port: basePort,
				password: values.password,
			});
			if (values.protocol === "shadowsocks")
				Object.assign(settings, {
					method: values.method,
					ivCheck: values.ssIvCheck || undefined,
				});
			break;
		case Protocols.Masque:
			Object.assign(settings, { address: baseAddress, port: basePort });
			break;
		case Protocols.Hysteria:
			settings.address = baseAddress;
			settings.port = basePort || 443;
			settings.version = Number(values.hysteriaVersion) || 2;
			break;
		case Protocols.Socks:
		case Protocols.HTTP:
			Object.assign(settings, {
				address: baseAddress,
				port: basePort,
				user: values.user || undefined,
				pass: values.pass || undefined,
			});
			break;
		case Protocols.Direct:
		case Protocols.Freedom:
			settings.domainStrategy = values.freedomStrategy || undefined;
			break;
		case Protocols.Block:
		case Protocols.Blackhole:
			settings.response = values.blackholeResponse
				? {
						type: values.blackholeResponse,
						customResponseData:
							values.blackholeResponse.toLowerCase() === "custom"
								? values.blackholeCustomResponseData.trim()
								: undefined,
					}
				: undefined;
			break;
		case Protocols.DNS:
			settings.rewriteNetwork = values.dnsNetwork;
			settings.rewriteAddress = values.dnsAddress || undefined;
			settings.rewritePort = Number(values.dnsPort) || undefined;
			break;
		case Protocols.Wireguard:
			settings.mtu = Number(values.wireguardMtu) || undefined;
			settings.secretKey = values.wireguardSecret || undefined;
			settings.address = values.wireguardAddress
				? splitComma(values.wireguardAddress)
				: undefined;
			settings.workers = Number(values.wireguardWorkers) || undefined;
			settings.domainStrategy = WireguardDomainStrategy.includes(
				values.wireguardDomainStrategy as never,
			)
				? values.wireguardDomainStrategy
				: undefined;
			settings.remoteDNS = values.wireguardRemoteDNS
				? splitComma(values.wireguardRemoteDNS)
				: undefined;
			settings.reserved = values.wireguardReserved
				? splitComma(values.wireguardReserved).map((value) => Number(value))
				: undefined;
			settings.noKernelTun = values.wireguardNoKernelTun;
			settings.peers = values.wireguardPeers.map((peer: WireguardPeerForm) => ({
				...peer.original,
				email: peer.email || undefined,
				level: Number.isFinite(peer.level) ? peer.level : undefined,
				publicKey: peer.publicKey || undefined,
				allowedIPs: peer.allowedIPs ? splitComma(peer.allowedIPs) : undefined,
				endpoint: peer.endpoint || undefined,
				keepAlive: Number(peer.keepAlive) || undefined,
				preSharedKey: peer.presharedKey || undefined,
			}));
			break;
		default:
			break;
	}

	const security: OutboundSecurityValue =
		values.protocol === Protocols.Hysteria
			? "tls"
			: values.realityEnabled
				? "reality"
				: values.tlsEnabled
					? "tls"
					: "none";
	const streamSettings = new StreamSettings(
		values.protocol === Protocols.Hysteria ? "hysteria" : values.network,
		security,
	);

	if (values.network === "tcp") {
		streamSettings.tcp = new TcpStreamSettings(
			values.tcpType,
			values.tcpHost,
			values.tcpPath,
		);
	} else if (values.network === "kcp") {
		streamSettings.kcp = new KcpStreamSettings();
		streamSettings.kcp.type = values.kcpType || "none";
		streamSettings.kcp.seed = values.kcpSeed || "";
	} else if (values.network === "ws") {
		streamSettings.ws = new WsStreamSettings(values.wsPath, values.wsHost, 0);
	} else if (values.network === "grpc") {
		streamSettings.grpc = new GrpcStreamSettings(
			values.grpcServiceName,
			values.grpcAuthority,
			values.grpcMultiMode,
		);
	} else if (values.network === "httpupgrade") {
		streamSettings.httpupgrade = new HttpUpgradeStreamSettings(
			values.httpupgradePath,
			values.httpupgradeHost,
		);
	} else if (values.network === "xhttp") {
		streamSettings.xhttp = new XHTTPStreamSettings(
			values.xhttpPath,
			values.xhttpHost,
			values.xhttpMode,
			values.xhttpNoGRPCHeader,
			values.xhttpScMinPostsIntervalMs,
			{
				maxConcurrency: values.xhttpXmuxMaxConcurrency,
				maxConnections: values.xhttpXmuxMaxConnections || "0",
				cMaxReuseTimes: values.xhttpXmuxCMaxReuseTimes || "0",
				hMaxRequestTimes: values.xhttpXmuxHMaxRequestTimes,
				hMaxReusableSecs: values.xhttpXmuxHMaxReusableSecs,
				hKeepAlivePeriod: Number(values.xhttpXmuxHKeepAlivePeriod) || 0,
			},
		);
	}
	if (values.protocol === Protocols.Hysteria) {
		streamSettings.hysteria.auth = values.hysteriaAuth || "";
		streamSettings.hysteria.version = Number(values.hysteriaVersion) || 2;
		streamSettings.hysteria.udpIdleTimeout = Number(
			values.hysteriaUdpIdleTimeout ?? 60,
		);
	}

	if (values.tlsEnabled) {
		streamSettings.tls = new TlsStreamSettings(
			values.tlsServerName,
			splitComma(values.tlsAlpn),
			values.tlsFingerprint,
			values.tlsEchConfigList,
			values.tlsPinnedPeerCertSha256,
			values.tlsVerifyPeerCertByName,
		);
	}

	if (values.realityEnabled) {
		streamSettings.reality = new RealityStreamSettings(
			values.realityPublicKey,
			values.realityFingerprint,
			values.realityServerName,
			values.realityShortId,
			values.realitySpiderX,
			values.realityMldsa65Verify,
		);
	}

	if (values.sockoptEnabled) {
		streamSettings.sockopt = new SockoptStreamSettings(
			values.sockoptDialerProxy,
			values.sockoptTcpFastOpen,
			Number(values.sockoptTcpKeepAliveInterval) || 0,
			values.sockoptTcpMptcp,
			values.sockoptPenetrate,
			values.sockoptAddressPortStrategy || Address_Port_Strategy.NONE,
		);
	}

	const mux = values.muxEnabled
		? new Mux(
				true,
				Number(values.muxConcurrency),
				Number(values.muxXudpConcurrency),
				values.muxXudpProxyUdp443 || defaultValues.muxXudpProxyUdp443,
			)
		: undefined;
	const outbound = new Outbound(
		values.tag,
		values.protocol,
		settings,
		streamSettings,
		values.sendThrough || undefined,
		mux,
	);
	const out = outbound.toJson();
	if (values.protocol === "masque" || values.network === "xdrive") {
		const stream = out.streamSettings as OutboundData;
		stream[`${values.network}Settings`] = {};
	}
	if (values.muxEnabled && ["vmess", "vless"].includes(values.protocol)) {
		delete out.mux;
		settings.multiplex = {
			maxInnerConns: Number(values.muxConcurrency),
			xudpMaxInnerConns: Number(values.muxXudpConcurrency),
			xudpProxyUDP443: values.muxXudpProxyUdp443,
		};
	}
	return clean(out);
};

export function mapJsonToFormValues(input: any): OutboundFormValues {
	const json = formSource(input);
	const outbound = Outbound.fromJson(json);
	const sockopt = json?.streamSettings?.sockopt;
	const mapped: OutboundFormValues = {
		...defaultValues,
		tag: json?.tag ?? "",
		protocol: ((outbound?.protocol as ProtocolValue) ||
			defaultValues.protocol) as ProtocolValue,
		sendThrough: json?.sendThrough ?? "",
		muxEnabled: Boolean(json?.mux?.enabled),
		muxConcurrency: Number(
			json?.mux?.concurrency ?? defaultValues.muxConcurrency,
		),
		muxXudpConcurrency: Number(
			json?.mux?.xudpConcurrency ?? defaultValues.muxXudpConcurrency,
		),
		muxXudpProxyUdp443:
			json?.mux?.xudpProxyUDP443 === "allow" ||
			json?.mux?.xudpProxyUDP443 === "skip" ||
			json?.mux?.xudpProxyUDP443 === "reject"
				? json.mux.xudpProxyUDP443
				: defaultValues.muxXudpProxyUdp443,
		sockoptEnabled: Boolean(sockopt),
		sockoptTcpFastOpen: Boolean(sockopt?.tcpFastOpen),
		sockoptTcpMptcp: Boolean(sockopt?.tcpMptcp),
		sockoptPenetrate: Boolean(sockopt?.penetrate),
		sockoptDialerProxy: sockopt?.dialerProxy ?? "",
		sockoptTcpKeepAliveInterval: Number(sockopt?.tcpKeepAliveInterval) || 0,
		sockoptAddressPortStrategy:
			sockopt?.addressPortStrategy ?? Address_Port_Strategy.NONE,
	};

	const stream = outbound?.stream ?? json?.streamSettings ?? json?.stream ?? {};
	const streamRaw: any = stream;
	const streamSecurity =
		(streamRaw?.security as OutboundSecurityValue | undefined) ?? "none";
	mapped.network =
		((streamRaw?.method ??
			streamRaw?.network) as OutboundFormValues["network"]) ??
		defaultValues.network;
	mapped.tlsEnabled = streamSecurity === "tls";
	mapped.realityEnabled = streamSecurity === "reality";
	const tlsSettings = streamRaw?.tls ?? streamRaw?.tlsSettings ?? {};
	mapped.tlsServerName = tlsSettings?.serverName ?? "";
	mapped.tlsFingerprint = tlsSettings?.fingerprint ?? "";
	mapped.tlsAlpn = Array.isArray(tlsSettings?.alpn)
		? tlsSettings.alpn.join(",")
		: "";
	mapped.tlsEchConfigList = tlsSettings?.echConfigList ?? "";
	mapped.tlsPinnedPeerCertSha256 = tlsSettings?.pinnedPeerCertSha256 ?? "";
	mapped.tlsVerifyPeerCertByName = tlsSettings?.verifyPeerCertByName ?? "";

	const realitySettings =
		streamRaw?.reality ?? streamRaw?.realitySettings ?? {};
	mapped.realityServerName = realitySettings?.serverName ?? "";
	mapped.realityFingerprint = realitySettings?.fingerprint ?? "";
	mapped.realityPublicKey = realitySettings?.publicKey ?? "";
	mapped.realityShortId = realitySettings?.shortId ?? "";
	mapped.realitySpiderX = realitySettings?.spiderX ?? "";
	mapped.realityMldsa65Verify = realitySettings?.mldsa65Verify ?? "";

	if (mapped.network === "tcp" && streamRaw?.tcp) {
		mapped.tcpType = streamRaw.tcp.type as OutboundFormValues["tcpType"];
		mapped.tcpHost = streamRaw.tcp.host ?? "";
		mapped.tcpPath = streamRaw.tcp.path ?? "";
	}
	if (mapped.network === "kcp" && streamRaw?.kcp) {
		mapped.kcpType = streamRaw.kcp.type ?? "none";
		mapped.kcpSeed = streamRaw.kcp.seed ?? "";
	}
	if (mapped.network === "ws" && streamRaw?.ws) {
		mapped.wsHost = streamRaw.ws.host ?? "";
		mapped.wsPath = streamRaw.ws.path ?? "";
	}
	if (mapped.network === "grpc" && streamRaw?.grpc) {
		mapped.grpcServiceName = streamRaw.grpc.serviceName ?? "";
		mapped.grpcAuthority = streamRaw.grpc.authority ?? "";
		mapped.grpcMultiMode = Boolean(streamRaw.grpc.multiMode);
	}
	if (mapped.network === "httpupgrade" && streamRaw?.httpupgrade) {
		mapped.httpupgradeHost = streamRaw.httpupgrade.host ?? "";
		mapped.httpupgradePath = streamRaw.httpupgrade.path ?? "/";
	}
	if (mapped.network === "xhttp" && streamRaw?.xhttp) {
		mapped.xhttpHost = streamRaw.xhttp.host ?? "";
		mapped.xhttpPath = streamRaw.xhttp.path ?? "/";
		mapped.xhttpMode = streamRaw.xhttp.mode ?? "";
		mapped.xhttpNoGRPCHeader = Boolean(streamRaw.xhttp.noGRPCHeader);
		mapped.xhttpScMinPostsIntervalMs =
			streamRaw.xhttp.scMinPostsIntervalMs ??
			defaultValues.xhttpScMinPostsIntervalMs;
		mapped.xhttpXmuxMaxConcurrency =
			streamRaw.xhttp?.xmux?.maxConcurrency ??
			(streamRaw.xhttp?.xmux?.maxConnections
				? "0"
				: defaultValues.xhttpXmuxMaxConcurrency);
		mapped.xhttpXmuxMaxConnections = String(
			streamRaw.xhttp?.xmux?.maxConnections ??
				defaultValues.xhttpXmuxMaxConnections,
		);
		mapped.xhttpXmuxCMaxReuseTimes = String(
			streamRaw.xhttp?.xmux?.cMaxReuseTimes ??
				defaultValues.xhttpXmuxCMaxReuseTimes,
		);
		mapped.xhttpXmuxHMaxRequestTimes =
			streamRaw.xhttp?.xmux?.hMaxRequestTimes ??
			defaultValues.xhttpXmuxHMaxRequestTimes;
		mapped.xhttpXmuxHMaxReusableSecs =
			streamRaw.xhttp?.xmux?.hMaxReusableSecs ??
			defaultValues.xhttpXmuxHMaxReusableSecs;
		mapped.xhttpXmuxHKeepAlivePeriod = Number(
			streamRaw.xhttp?.xmux?.hKeepAlivePeriod ??
				defaultValues.xhttpXmuxHKeepAlivePeriod,
		);
	}
	if (mapped.network === "hysteria") {
		const hysteriaSettings =
			streamRaw?.hysteria ?? streamRaw?.hysteriaSettings ?? {};
		mapped.hysteriaVersion = Number(
			hysteriaSettings?.version ?? defaultValues.hysteriaVersion,
		);
		mapped.hysteriaAuth = hysteriaSettings?.auth ?? "";
		mapped.hysteriaUdpIdleTimeout = Number(
			hysteriaSettings?.udpIdleTimeout ?? defaultValues.hysteriaUdpIdleTimeout,
		);
		mapped.tlsEnabled = true;
		mapped.realityEnabled = false;
	}

	if (outbound?.hasAddressPort()) {
		mapped.address =
			outbound.settings?.address ?? json?.settings?.address ?? "";
		mapped.port = Number(
			outbound.settings?.port ?? json?.settings?.port ?? defaultValues.port,
		);
	}

	switch (mapped.protocol) {
		case Protocols.Masque:
			mapped.address = json.settings?.address ?? "";
			mapped.port = json.settings?.port ?? 443;
			break;
		case Protocols.VMess: {
			const settings = outbound.settings as Outbound.VmessSettings;
			mapped.id = settings?.id ?? "";
			mapped.vnextEncryption =
				settings?.security ?? defaultValues.vnextEncryption;
			mapped.address = settings?.address ?? mapped.address;
			mapped.port = Number(settings?.port ?? mapped.port);
			break;
		}
		case Protocols.VLESS: {
			const settings = outbound.settings as Outbound.VLESSSettings;
			mapped.reverseTag = json?.settings?.reverse?.tag ?? "";
			mapped.id = settings?.id ?? "";
			mapped.flow = settings?.flow ?? "";
			mapped.encryption = settings?.encryption ?? mapped.encryption;
			mapped.address = settings?.address ?? mapped.address;
			mapped.port = Number(settings?.port ?? mapped.port);
			break;
		}
		case Protocols.Trojan: {
			const settings = outbound.settings as Outbound.TrojanSettings;
			mapped.password = settings?.password ?? "";
			mapped.address = settings?.address ?? mapped.address;
			mapped.port = Number(settings?.port ?? mapped.port);
			break;
		}
		case Protocols.Shadowsocks: {
			const settings = outbound.settings as Outbound.ShadowsocksSettings;
			mapped.password = settings?.password ?? "";
			mapped.method = settings?.method ?? defaultValues.method;
			mapped.address = settings?.address ?? mapped.address;
			mapped.port = Number(settings?.port ?? mapped.port);
			mapped.ssIvCheck = (settings as any)?.ivCheck ?? false;
			break;
		}
		case Protocols.Hysteria: {
			const settings = outbound.settings as Outbound.HysteriaSettings;
			mapped.address = settings?.address ?? mapped.address;
			mapped.port = Number(settings?.port ?? mapped.port);
			mapped.hysteriaVersion = Number(
				settings?.version ?? mapped.hysteriaVersion,
			);
			mapped.network = "hysteria";
			mapped.tlsEnabled = true;
			mapped.realityEnabled = false;
			break;
		}
		case Protocols.Socks:
		case Protocols.HTTP: {
			const settings =
				mapped.protocol === Protocols.Socks
					? (outbound.settings as Outbound.SocksSettings)
					: (outbound.settings as Outbound.HttpSettings);
			mapped.user = settings?.user ?? "";
			mapped.pass = settings?.pass ?? "";
			mapped.address = settings?.address ?? mapped.address;
			mapped.port = Number(settings?.port ?? mapped.port);
			break;
		}
		case Protocols.DNS: {
			const settings = outbound.settings as Outbound.DNSSettings;
			mapped.dnsNetwork = settings?.network ?? defaultValues.dnsNetwork;
			mapped.dnsAddress = settings?.address ?? "";
			mapped.dnsPort = Number(settings?.port ?? defaultValues.dnsPort);
			break;
		}
		case Protocols.Direct:
		case Protocols.Freedom: {
			const settings = outbound.settings as Outbound.FreedomSettings;
			mapped.freedomStrategy = settings?.domainStrategy ?? "";
			break;
		}
		case Protocols.Block:
		case Protocols.Blackhole: {
			const settings = outbound.settings as Outbound.BlackholeSettings;
			mapped.blackholeResponse = settings?.type ?? "";
			mapped.blackholeCustomResponseData = settings?.customResponseData ?? "";
			break;
		}
		case Protocols.Wireguard: {
			const settings = outbound.settings as Outbound.WireguardSettings;
			mapped.wireguardSecret = settings?.secretKey ?? "";
			mapped.wireguardAddress = Array.isArray((settings as any)?.address)
				? (settings as any).address.join(",")
				: (settings?.address ?? "");
			mapped.wireguardMtu = Number(
				(settings as any)?.mtu ?? defaultValues.wireguardMtu,
			);
			mapped.wireguardWorkers = Number(
				(settings as any)?.workers ?? defaultValues.wireguardWorkers,
			);
			mapped.wireguardDomainStrategy = (settings as any)?.domainStrategy ?? "";
			mapped.wireguardRemoteDNS = Array.isArray(settings?.remoteDNS)
				? settings.remoteDNS.join(",")
				: "";
			mapped.wireguardReserved = Array.isArray((settings as any)?.reserved)
				? (settings as any).reserved.join(",")
				: ((settings as any)?.reserved ?? "");
			mapped.wireguardNoKernelTun = Boolean((settings as any)?.noKernelTun);
			const peers =
				settings?.peers?.map((peer: Outbound.WireguardPeer, index: number) => ({
					original: json.settings?.peers?.[index],
					email: json.settings?.peers?.[index]?.email,
					level: json.settings?.peers?.[index]?.level,
					publicKey: peer.publicKey ?? "",
					allowedIPs: Array.isArray(peer.allowedIPs)
						? peer.allowedIPs.join(",")
						: "",
					endpoint: peer.endpoint ?? "",
					keepAlive: Number(peer.keepAlive ?? 0),
					presharedKey: (peer as any).psk ?? (peer as any).preSharedKey ?? "",
				})) ?? [];
			mapped.wireguardPeers =
				peers.length > 0 ? peers : defaultValues.wireguardPeers;
			break;
		}
		default:
			break;
	}

	if (mapped.protocol === Protocols.Wireguard) {
		mapped.tlsEnabled = false;
		mapped.realityEnabled = false;
		mapped.network = "tcp";
	}

	const protocolNetworks =
		STREAM_NETWORK_OPTIONS_BY_PROTOCOL[
			(mapped.protocol as ProtocolValue) ?? defaultValues.protocol
		] ?? [];
	if (
		protocolNetworks.length > 0 &&
		!protocolNetworks.includes(mapped.network)
	) {
		mapped.network = protocolNetworks[0];
	}

	if (!mapped.wireguardPeers || mapped.wireguardPeers.length === 0) {
		mapped.wireguardPeers = defaultValues.wireguardPeers;
	}

	return mapped;
}

export type OutboundData = Record<string, any>;
const clean = (data: OutboundData): OutboundData =>
	JSON.parse(JSON.stringify(data));
function formSource(input: OutboundData): OutboundData {
	const settings = input.settings ?? {};
	const streamSettings = { ...input.streamSettings };
	for (const name of ["xhttpSettings", "splithttpSettings"]) {
		const x = streamSettings[name];
		if (x?.extra)
			streamSettings[name] = {
				...x.extra,
				host: x.host,
				path: x.path,
				mode: x.mode,
			};
	}
	input = { ...input, streamSettings };
	const multiplex = settings.multiplex;
	const mux = multiplex
		? {
				enabled: true,
				concurrency: multiplex.maxInnerConns ?? 0,
				xudpConcurrency: multiplex.xudpMaxInnerConns ?? 0,
				xudpProxyUDP443: multiplex.xudpProxyUDP443,
			}
		: input.mux;
	if (input.protocol !== "dns") return { ...input, mux };
	return {
		...input,
		mux,
		settings: {
			...settings,
			network: settings.network ?? settings.rewriteNetwork,
			address: settings.address ?? settings.rewriteAddress,
			port: settings.port ?? settings.rewritePort,
		},
	};
}

// Compare the two projections, never the original with a projection. Otherwise
// form defaults overwrite absent properties and unrecognised keys disappear.
function applyChanges(
	source: OutboundData,
	before: OutboundData,
	after: OutboundData,
) {
	for (const key of new Set([...Object.keys(before), ...Object.keys(after)])) {
		const prev = before[key],
			next = after[key];
		if (JSON.stringify(prev) === JSON.stringify(next)) continue;
		if (next === undefined) {
			delete source[key];
			continue;
		}
		if (next && typeof next === "object" && !Array.isArray(next)) {
			const current = source[key];
			const target =
				current && typeof current === "object" && !Array.isArray(current)
					? current
					: {};
			applyChanges(target, prev ?? {}, next);
			source[key] = target;
		} else source[key] = next;
	}
}

function rename(obj: OutboundData | undefined, from: string, to: string) {
	if (obj && Object.hasOwn(obj, from)) {
		obj[to] = obj[from];
		delete obj[from];
	}
}

function alignAliases(view: OutboundData, original: OutboundData) {
	const stream = original.streamSettings,
		s = view.streamSettings;
	if (stream?.method != null) rename(s, "network", "method");
	if (stream?.rawSettings) rename(s, "tcpSettings", "rawSettings");
	if (
		s?.xhttpSettings &&
		(stream?.xhttpSettings ?? stream?.splithttpSettings)?.extra
	) {
		const { host, path, mode, ...extra } = s.xhttpSettings;
		s.xhttpSettings = { host, path, mode, extra };
	}
	if (stream?.splithttpSettings && !stream.xhttpSettings)
		rename(s, "xhttpSettings", "splithttpSettings");
	if (stream?.realitySettings?.password)
		rename(s?.realitySettings, "publicKey", "password");
	if (view.protocol === "dns") {
		for (const name of ["Network", "Address", "Port"]) {
			const key = name.toLowerCase();
			if (original.settings?.[key] != null)
				rename(view.settings, `rewrite${name}`, key);
		}
	}
	if (
		original.mux &&
		!original.settings?.multiplex &&
		view.settings?.multiplex
	) {
		const mux = view.settings.multiplex;
		rename(mux, "maxInnerConns", "concurrency");
		rename(mux, "xudpMaxInnerConns", "xudpConcurrency");
		view.mux = { ...mux, enabled: true };
		delete view.settings.multiplex;
	}
}

export function buildOutboundJson(
	values: OutboundFormValues,
	original?: OutboundData | null,
): OutboundData {
	const after = projectForm(values);
	if (!original || values.protocol !== original.protocol) return after;
	const before = projectForm(mapJsonToFormValues(original));
	const result = clean(original);
	alignAliases(before, original);
	alignAliases(after, original);
	// A legacy list may have multiple endpoints/users. The form only edits the first.
	const key = ["vless", "vmess"].includes(values.protocol)
		? "vnext"
		: "servers";
	const server =
		["vless", "vmess", "http", "socks", "shadowsocks", "trojan"].includes(
			values.protocol,
		) && result.settings?.[key]?.[0];
	if (server && !original.settings?.address) {
		const account =
			key === "vnext" || ["http", "socks"].includes(values.protocol);
		const user = server.users?.[0] ?? {};
		for (const name of Object.keys({ ...before.settings, ...after.settings })) {
			if (["multiplex", "reverse"].includes(name)) continue;
			const target =
				account && !["address", "port"].includes(name) ? user : server;
			applyChanges(
				target,
				{ [name]: before.settings[name] },
				{ [name]: after.settings[name] },
			);
			delete before.settings[name];
			delete after.settings[name];
		}
		if (account && Object.keys(user).length && !server.users?.length)
			server.users = [user];
	}
	applyChanges(result, before, after);
	return result;
}
