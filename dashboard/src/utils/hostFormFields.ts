const HOST_TRANSPORTS = new Set(["ws", "httpupgrade", "xhttp", "masque"]);
const INHERITED_PORT_PROTOCOLS = new Set(["openvpn", "l2tp", "pptp", "ikev2", "gre"]);
export const supportsHostPort = (protocol?: string) => !INHERITED_PORT_PROTOCOLS.has(protocol ?? "");
export const supportsHostDNS = (protocol?: string) =>
	protocol === "wireguard" || protocol === "amneziawg";
const STREAM_SECURITY_PROTOCOLS = new Set(["vmess", "vless", "trojan", "shadowsocks", "hysteria", "masque"]);

export const normalizeHostNetwork = (network?: string) => {
	const value = network?.trim().toLowerCase() || "tcp";
	switch (value) {
		case "raw":
			return "tcp";
		case "websocket":
			return "ws";
		case "gun":
			return "grpc";
		case "mkcp":
			return "kcp";
		case "splithttp":
			return "xhttp";
		default:
			return value;
	}
};

// Old records with "none" inherit the listener's security.
export const hostSecurityChoice = (security: string) =>
	security === "tls" || security === "force_none" ? security : "inbound_default";

export const effectiveHostSecurity = (security: string, inbound?: string, protocol?: string) => {
	if (protocol === "masque" || protocol === "hysteria") return "tls";
	if (inbound === "reality") return "reality";
	if (security === "force_none") return "none";
	return security === "tls" ? "tls" : inbound || "none";
};

export const getHostFormFields = (
	network?: string,
	security?: string,
	headerType?: string,
	protocol?: string,
	alpn?: string,
) => {
	const transport = normalizeHostNetwork(network);
	const name = protocol?.trim().toLowerCase() ?? "";
	const securityMode = effectiveHostSecurity("", security?.trim().toLowerCase(), name);
	const supportsStreamSecurity = STREAM_SECURITY_PROTOCOLS.has(name);
	const rawHTTP = transport === "tcp" && headerType?.trim().toLowerCase() === "http";
	const showsRequestFields = supportsStreamSecurity && (HOST_TRANSPORTS.has(transport) || rawHTTP);
	const usesTLS = supportsStreamSecurity && securityMode === "tls";
	const usesReality = supportsStreamSecurity && securityMode === "reality";
	const protocols = alpn?.split(",").map((p) => p.trim()) ?? [];
	const usesH3 =
		name === "hysteria" ||
		(name === "masque" && (!protocols.includes("h2") || protocols.includes("h3"))) ||
		(transport === "xhttp" && protocols.length === 1 && protocols[0] === "h3");
	return {
		supportsStreamSecurity,
		showsRequestHost: showsRequestFields || (supportsStreamSecurity && transport === "grpc"),
		showsRequestPath: showsRequestFields,
		showsSNI: usesTLS || usesReality,
		showsALPN: usesTLS && name !== "hysteria",
		showsFingerprint: (usesTLS && !usesH3) || usesReality,
		showsCertificateVerification: usesTLS,
		usesTLS,
	};
};

export const hostXhttpModes = (inbound?: string) => {
	switch (inbound) {
		case "stream-up":
			return ["stream-up", "stream-one"];
		case "stream-one":
		case "packet-up":
			return [inbound];
		default:
			return ["auto", "packet-up", "stream-up", "stream-one"];
	}
};

export const effectiveXhttpMode = (mode: string, reality: boolean, download: boolean) => {
	if (mode && mode !== "auto") return mode;
	if (!reality) return "packet-up";
	return download ? "stream-up" : "stream-one";
};
