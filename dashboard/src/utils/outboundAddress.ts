type Endpoint = { address?: string; port?: number };
function display({ address, port }: Endpoint) {
	const host = String(address ?? "").trim();
	if (!host || !port) return host;
	return (
		(host.includes(":") && !host.startsWith("[") ? `[${host}]` : host) +
		":" +
		port
	);
}
export function findOutboundAddress({
	protocol,
	settings: s,
}: Record<string, any>): string[] {
	if (!s) return [];
	switch (protocol) {
		case "vmess":
		case "vless":
		case "trojan":
		case "shadowsocks":
		case "socks":
		case "http":
		case "masque":
		case "hysteria": {
			const servers = s.address ? [s] : (s.vnext ?? s.servers);
			return Array.isArray(servers)
				? servers.filter(Boolean).map(display).filter(Boolean)
				: [];
		}
		case "dns":
			return [
				display({
					address: s.address || s.rewriteAddress,
					port: s.port || s.rewritePort,
				}),
			].filter(Boolean);
		case "wireguard":
			return Array.isArray(s.peers)
				? s.peers
						.map((peer: { endpoint?: string }) =>
							String(peer?.endpoint ?? "").trim(),
						)
						.filter(Boolean)
				: [];
		default:
			return [];
	}
}
