const decode = (value: string) => {
	try {
		return decodeURIComponent(value);
	} catch {
		return value;
	}
};

const list = (value: string | null) =>
	(value ?? "")
		.split(",")
		.map((item) => item.trim())
		.filter(Boolean);

export const isWireguardLink = (link: string) => /^wireguard:\/\//i.test(link.trim());

/**
 * Turns a native WireGuard share link into the wg-quick config text the official
 * WireGuard apps scan from a QR code. Returns null when the link is not usable.
 */
export const wireguardLinkToConfig = (link: string, username?: string | null): string | null => {
	if (!isWireguardLink(link)) return null;
	let url: URL;
	try {
		url = new URL(link.trim());
	} catch {
		return null;
	}
	const privateKey = decode(url.username);
	const params = url.searchParams;
	const address = params.get("address")?.trim();
	const publicKey = params.get("publickey")?.trim();
	const host = url.hostname;
	const port = url.port;
	if (!privateKey || !address || !publicKey || !host || !port) return null;

	const remark = decode(url.hash.replace(/^#/, "")).trim();
	const title = [username?.trim(), remark].filter(Boolean).join(" — ");
	const lines: string[] = [];
	if (title) lines.push(`# ${title}`);
	lines.push("[Interface]", `PrivateKey = ${privateKey}`, `Address = ${address}`);
	const dns = list(params.get("dns"));
	if (dns.length) lines.push(`DNS = ${dns.join(", ")}`);
	const mtu = params.get("mtu")?.trim();
	if (mtu) lines.push(`MTU = ${mtu}`);
	lines.push("", "[Peer]", `PublicKey = ${publicKey}`);
	const presharedKey = params.get("presharedkey")?.trim();
	if (presharedKey) lines.push(`PresharedKey = ${presharedKey}`);
	const allowed = list(params.get("allowedips"));
	lines.push(`AllowedIPs = ${(allowed.length ? allowed : ["0.0.0.0/0"]).join(", ")}`);
	lines.push(`Endpoint = ${host}:${port}`);
	const keepalive = params.get("keepalive")?.trim();
	if (keepalive) lines.push(`PersistentKeepalive = ${keepalive}`);
	return `${lines.join("\n")}\n`;
};
