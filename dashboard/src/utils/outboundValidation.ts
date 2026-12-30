import { OutboundDomainStrategies, normalizeNetwork } from "./outbound";
import type { OutboundData } from "./outboundForm";

function check(ok: unknown, message: string) {
	if (!ok) throw new Error(message);
}
function uint(n: unknown, max = 4294967295) {
	return typeof n === "number" && Number.isInteger(n) && n >= 0 && n <= max;
}
function ip(s: string) {
	if (typeof s !== "string") return false;
	if (s.includes(":")) {
		try {
			return (
				!/[[\]]/.test(s) && new URL(`http://[${s}]/`).hostname.startsWith("[")
			);
		} catch {
			return false;
		}
	}
	const parts = s.split(".");
	return (
		parts.length === 4 &&
		parts.every((n) => String(Number(n)) === n && uint(Number(n), 255))
	);
}
function privateHost(address: string) {
	const host = address.toLowerCase().replace(/^\[|\]$|\.$/g, "");
	if (ip(host)) {
		if (host.includes(":")) {
			const canonical = new URL(`http://[${host}]/`).hostname.slice(1, -1);
			if (canonical.startsWith("::ffff:")) {
				const [a, b] = canonical
					.slice(7)
					.split(":")
					.map((n) => Number.parseInt(n, 16));
				return privateHost([a >> 8, a & 255, b >> 8, b & 255].join("."));
			}
			return canonical === "::1" || /^(f[cd]..|fe[89ab].):/.test(canonical);
		}
		return /^(10\.|127\.|192\.168\.|169\.254\.|172\.(1[6-9]|2\d|3[01])\.)/.test(
			host,
		);
	}
	return (
		/^[a-z]([a-z0-9-]{0,61}[a-z0-9])?$/.test(host) ||
		/\.(lan|localdomain|example|invalid|localhost|test|local|home\.arpa|internal)$/.test(
			host,
		) ||
		host === "home.arpa"
	);
}
export function transportWarning(out: OutboundData) {
	const p = out.protocol,
		s = out.settings ?? {},
		server = s.vnext?.[0] ?? s.servers?.[0] ?? s,
		user = server.users?.[0] ?? server;
	if (
		!["vless", "trojan"].includes(p) ||
		typeof server.address !== "string" ||
		!server.address ||
		!["", "none"].includes(out.streamSettings?.security ?? "")
	)
		return;
	if (p === "vless" && user.encryption && user.encryption !== "none") return;
	if (!privateHost(server.address))
		return (
			"Xray ≥ 26.7.11 · " +
			p +
			" → " +
			server.address +
			" · TLS / REALITY" +
			(p === "vless" ? " / VLESS encryption" : "") +
			" required"
		);
}

export function validateOutbound(out: OutboundData) {
	const { protocol: p, settings: s = {}, streamSettings: t = {} } = out;
	check(typeof out.tag === "string" && out.tag.trim(), "tag is required");
	check(
		p && s && typeof s === "object" && !Array.isArray(s),
		"Invalid outbound settings",
	);
	const n = normalizeNetwork(t.method ?? t.network);
	const server = s.vnext?.[0] ?? s.servers?.[0] ?? s,
		user = server.users?.[0] ?? server;
	if (
		[
			"vless",
			"vmess",
			"shadowsocks",
			"trojan",
			"http",
			"socks",
			"hysteria",
			"masque",
		].includes(p)
	) {
		check(
			typeof server.address === "string" &&
				server.address.trim() &&
				uint(server.port, 65535) &&
				server.port,
			"Invalid address or port",
		);
	}
	if (p === "vless" || p === "vmess") check(user.id, "id is required");
	if (p === "trojan" || p === "shadowsocks")
		check(server.password, "password is required");
	if (p === "shadowsocks") check(server.method, "method is required");
	if (p === "vless") {
		check(user.encryption, "VLESS encryption is required (none or encrypted)");
		check(
			["", "xtls-rprx-vision", "xtls-rprx-vision-udp443"].includes(
				user.flow ?? "",
			),
			"Invalid VLESS flow",
		);
		if (s.reverse) check(s.reverse.tag, "reverse.tag is required");
		if (s.testseed)
			check(
				s.testseed.every((v: unknown) => uint(v)),
				"Invalid testseed",
			);
	}
	for (const v of [
		out.targetStrategy,
		t.sockopt?.domainStrategy,
		s.domainStrategy,
		s.targetStrategy,
	])
		if (v)
			check(
				OutboundDomainStrategies.some(
					(k) => k.toLowerCase() === v.toLowerCase(),
				),
				"Invalid domain strategy",
			);
	for (const v of [s.userLevel, user.level, s.testpre])
		if (v != null) check(uint(v), "Invalid level or testpre");
	if (t.security === "reality") {
		const r = t.realitySettings ?? {};
		check(
			["tcp", "grpc", "xhttp"].includes(n),
			"REALITY requires RAW, gRPC or XHTTP",
		);
		check(
			/^[A-Za-z0-9_-]{43}$/.test(r.password || r.publicKey || ""),
			"Invalid REALITY password / publicKey",
		);
		check(
			/^(?:[a-f0-9]{2}){0,8}$/i.test(r.shortId ?? ""),
			"Invalid REALITY shortId",
		);
		check(
			!["unsafe", "hellogolang"].includes(r.fingerprint?.toLowerCase()),
			"Invalid REALITY fingerprint",
		);
		check(
			!r.mldsa65Verify || /^[A-Za-z0-9_-]{2603}$/.test(r.mldsa65Verify),
			"Invalid mldsa65Verify",
		);
		check(!r.spiderX || r.spiderX.startsWith("/"), "spiderX must start with /");
	}
	const m = s.multiplex;
	if (m) {
		check(["vless", "vmess"].includes(p), "Multiplex requires VLESS or VMess");
		for (const k of [
			"maxInnerConns",
			"xudpMaxInnerConns",
			"maxReuseTimes",
			"xudpMaxReuseTimes",
		])
			check(
				uint(m[k] ?? 0, k.endsWith("Conns") ? 32767 : 2147483647),
				`Invalid multiplex.${k}`,
			);
		check(
			["", "reject", "allow", "skip"].includes(m.xudpProxyUDP443 ?? ""),
			"Invalid xudpProxyUDP443",
		);
	}
	if (p === "dns") {
		check(
			!s.rules || (s.blockTypes == null && s.nonIPQuery == null),
			"DNS rules conflict with blockTypes / nonIPQuery",
		);
		for (const rule of s.rules ?? [])
			check(
				["drop", "return", "direct", "hijack"].includes(
					rule?.action?.toLowerCase(),
				) && uint(rule.rCode ?? 0, 65535),
				"Invalid DNS action or rCode",
			);
	}
	if (["direct", "freedom"].includes(p)) {
		check(
			["", "none"].includes(
				(t.sockopt?.addressPortStrategy ?? "").toLowerCase(),
			),
			"Freedom does not support addressPortStrategy",
		);
		for (const rule of [...(s.firewall ?? []), ...(s.finalRules ?? [])]) {
			const action = rule?.action?.toLowerCase();
			check(["allow", "block"].includes(action), "Invalid firewall action");
			check(
				action === "block" ||
					!(rule.delay || rule.reply || rule.logLevel || rule.blockDelay),
				"delay, reply and logLevel require block",
			);
			check(
				["", "info", "none", "debug", "warning", "error"].includes(
					rule.logLevel?.toLowerCase() ?? "",
				),
				"Invalid firewall logLevel",
			);
		}
	}
	if (["blackhole", "block"].includes(p))
		check(
			["none", "http", "custom", ""].includes(
				s.response?.type?.toLowerCase() ?? "",
			),
			"Invalid response type",
		);
	if (p === "wireguard") {
		check(s.secretKey, "secretKey is required");
		if (Array.isArray(s.reserved) && s.reserved.length)
			check(
				s.reserved.length === 3 &&
					s.reserved.every((v: unknown) => uint(v, 255)),
				"reserved requires 3 bytes",
			);
		for (const peer of s.peers ?? [])
			check(
				peer.publicKey && uint(peer.level ?? 0) && uint(peer.keepAlive ?? 0),
				"Invalid WireGuard peer",
			);
	}
	if (p === "masque" || n === "masque") {
		check(
			p === "masque" && n === "masque",
			"MASQUE requires the masque protocol and transport",
		);
		const c = t.masqueSettings ?? {};
		check(!c.warp || (!c.user && !c.pass), "warp conflicts with user/pass");
		check(!c.user?.includes(":"), "Invalid MASQUE user");
		check(
			!Object.keys(c.headers ?? {}).some(
				(k) =>
					/^(host|capsule-protocol)$/i.test(k) ||
					(/^authorization$/i.test(k) && (c.user || c.pass)),
			),
			"Invalid MASQUE headers",
		);
	}
	if (p === "masque" || p === "wireguard")
		check((s.remoteDNS ?? []).every(ip), "remoteDNS requires IP addresses");
	if (n === "xdrive") {
		const c = t.xdriveSettings ?? {};
		check(
			p === "vless" && user.encryption !== "none" && !user.flow && !s.testpre,
			"XDrive needs encrypted VLESS without flow or testpre",
		);
		check(
			s.reverse || (m ?? out.mux)?.xudpProxyUDP443 !== "skip",
			"XDrive does not support skip",
		);
		check(
			["local", "google-drive", "Google Drive", "s3", "template"].includes(
				c.service,
			),
			"Invalid XDrive service",
		);
		if (["Google Drive", "google-drive"].includes(c.service))
			check(c.secrets?.length === 3, "Google Drive needs 3 secrets");
		if (["s3", "template"].includes(c.service))
			check(c[c.service], `Missing XDrive ${c.service}`);
	}
	if (n === "hysteria") {
		const h = t.hysteriaSettings ?? {};
		check(
			h.version === 2 && (p !== "hysteria" || s.version === 2),
			"Hysteria requires version 2",
		);
		check(
			!h.udpIdleTimeout || (h.udpIdleTimeout >= 2 && h.udpIdleTimeout <= 600),
			"Invalid udpIdleTimeout",
		);
	}
	if (n === "kcp") {
		const k = t.kcpSettings ?? {};
		check(
			(k.mtu ?? 21) >= 21 &&
				(k.tti ?? 10) >= 10 &&
				(k.tti ?? 10) <= 1000 &&
				(k.cwndMultiplier ?? 1) >= 1,
			"Invalid KCP MTU, TTI or cwndMultiplier",
		);
	}
	const x = t.xhttpSettings ?? t.splithttpSettings ?? {},
		config = x.extra ?? x;
	for (const xmux of [
		config.xmux,
		t.masqueSettings?.xmux,
		t.xdriveSettings?.xmux,
	])
		check(
			!parseInt(xmux?.maxConcurrency, 10) ||
				!parseInt(xmux?.maxConnections, 10),
			"Choose maxConcurrency or maxConnections",
		);
	if (n === "xhttp" || n === "httpupgrade")
		check(
			!Object.keys(
				(n === "xhttp" ? config : t.httpupgradeSettings)?.headers ?? {},
			).some((k) => /^host$/i.test(k)),
			"Use host outside headers",
		);
	if (n === "xhttp") {
		check(
			["", "auto", "packet-up", "stream-up", "stream-one"].includes(
				x.mode ?? "",
			),
			"Invalid XHTTP mode",
		);
		for (const [key, allowed] of Object.entries({
			xPaddingPlacement: ["cookie", "header", "query", "queryInHeader"],
			xPaddingMethod: ["repeat-x", "tokenish"],
			sessionIDPlacement: ["path", "cookie", "header", "query"],
			seqPlacement: ["path", "cookie", "header", "query"],
			uplinkDataPlacement: ["auto", "body", "cookie", "header"],
		})) {
			check(
				!config[key] || allowed.includes(config[key]),
				`Invalid XHTTP ${key}`,
			);
		}
		check(
			!["cookie", "header"].includes(config.uplinkDataPlacement) ||
				x.mode === "packet-up",
			"Header and cookie uplinks require packet-up",
		);
		check(
			(config.serverMaxHeaderBytes ?? 0) >= 0,
			"Invalid serverMaxHeaderBytes",
		);
		check(
			!config.downloadSettings || x.mode !== "stream-one",
			"stream-one conflicts with downloadSettings",
		);
		check(
			config.uplinkHTTPMethod?.toUpperCase() !== "GET" ||
				x.mode === "packet-up",
			"GET requires packet-up",
		);
	}
	for (const key of ["tcp", "udp"])
		for (const mask of t.finalmask?.[key] ?? [])
			check(
				typeof mask?.type === "string" && mask.type,
				`Invalid finalmask.${key}`,
			);
}
