import type { OutboundData, OutboundFormValues } from "./outboundForm";
import { OutboundDomainStrategies } from "./outbound";

type Kind =
	| "text"
	| "integer"
	| "boolean"
	| "object"
	| "array"
	| "range"
	| "strategy";
export interface Option {
	path: string;
	name: string;
	kind: Kind;
	value: string;
}
export interface Group {
	title: string;
	fields: Option[];
}
export type Edits = Record<string, string>;
export const choices = {
	strategy: OutboundDomainStrategies,
	boolean: ["true", "false"],
};
export const hints: Record<string, string> = {
	rules: '[{"action":"return","qType":"65","rCode":5}]',
	firewall: '[{"action":"block","network":"tcp","port":"25"}]',
	sniffing: '{"enabled":true,"destOverride":["http","tls"]}',
	tcp: '[{"type":"fragment","settings":{"packets":"tlshello","length":"50-100","interval":"1-3"}}]',
	udp: '[{"type":"noise","settings":{}}]',
	headers: '{"X-Example":"value"}',
	remoteDNS: '["1.1.1.1"]',
	service: "local / google-drive / template / s3",
};
export function optionGroups(
	form: OutboundFormValues,
	base: OutboundData,
): Group[] {
	const groups: Group[] = [];
	const { protocol: p, network } = form;
	const settings = base.settings ?? {},
		stream = base.streamSettings ?? {};
	const group = (
		title: string,
		prefix: string,
		spec: Partial<Record<Kind, string>>,
	) => {
		const fields: Option[] = [];
		for (const [kind, names] of Object.entries(spec)) {
			for (const name of names.split(" ")) {
				const path = prefix ? `${prefix}.${name}` : name;
				const raw = path.split(".").reduce((o, k) => o?.[k], base);
				fields.push({
					path,
					name,
					kind: kind as Kind,
					value:
						raw == null
							? ""
							: typeof raw === "object"
								? JSON.stringify(raw, null, 2)
								: String(raw),
				});
			}
		}
		groups.push({ title, fields });
	};
	group("Outbound", "", { strategy: "targetStrategy" });
	if (
		["vmess", "vless", "shadowsocks", "trojan", "http", "socks"].includes(p)
	) {
		const prefix = settings.vnext?.length
			? "settings.vnext.0.users.0"
			: settings.servers?.length
				? "settings.servers.0" +
					(["socks", "http"].includes(p) ? ".users.0" : "")
				: "settings";
		group("Account", prefix, {
			integer: "level",
			text: p === "vmess" ? "email experiments" : "email",
		});
	}
	if (p === "http") group("HTTP", "settings", { object: "headers" });
	if (p === "loopback")
		group("Loopback", "settings", { text: "inboundTag", object: "sniffing" });
	if (p === "masque") group("MASQUE", "settings", { array: "remoteDNS" });
	if (p === "vless") {
		group("VLESS", "settings", {
			integer: "testpre",
			array: "testseed",
			text: "seed",
		});
		if (form.reverseTag)
			group("Reverse", "settings.reverse", { object: "sniffing" });
	}
	if (form.muxEnabled && ["vmess", "vless"].includes(p))
		group(
			"Multiplex",
			base.mux && !settings.multiplex ? "mux" : "settings.multiplex",
			{ integer: "maxReuseTimes xudpMaxReuseTimes" },
		);
	if (p === "dns")
		group("DNS", "settings", {
			integer: "userLevel",
			array: "rules blockTypes",
			text: "nonIPQuery",
		});
	if (["freedom", "direct"].includes(p))
		group("Freedom", "settings", {
			text: "redirect",
			integer: "userLevel proxyProtocol",
			array: "firewall noises finalRules ipsBlocked",
			object: "fragment",
		});
	if (!["blackhole", "block"].includes(p)) {
		group("Stream", "streamSettings", { text: "address", integer: "port" });
		group("FinalMask", "streamSettings.finalmask", {
			array: "tcp udp",
			object: "quicParams",
		});
	}
	if (form.sockoptEnabled)
		group("Sockopt", "streamSettings.sockopt", {
			integer: "mark tcpKeepAliveIdle tcpWindowClamp tcpMaxSeg tcpUserTimeout",
			text: "interface tcpCongestion tproxy",
			strategy: "domainStrategy",
			boolean: "v6only acceptProxyProtocol",
			array: "customSockopt trustedXForwardedFor",
			object: "happyEyeballs",
		});
	if (form.tlsEnabled)
		group("TLS", "streamSettings.tlsSettings", {
			array: "certificates curvePreferences",
			boolean:
				"enableSessionResumption disableSystemRoot useSystemCA rejectUnknownSni",
			text: "minVersion maxVersion cipherSuites masterKeyLog echServerKeys",
			object: "echSockopt",
		});
	if (form.realityEnabled)
		group("REALITY", "streamSettings.realitySettings", {
			boolean: "show",
			text: "masterKeyLog",
		});
	const transport = (
		spec: Partial<Record<Kind, string>>,
		key = `${network}Settings`,
	) => group(network.toUpperCase(), `streamSettings.${key}`, spec);
	switch (network) {
		case "tcp":
			if (
				["vless", "vmess", "trojan", "http", "socks", "shadowsocks"].includes(p)
			) {
				const key = stream.rawSettings ? "rawSettings" : "tcpSettings";
				transport({ boolean: "acceptProxyProtocol" }, key);
				if (form.tcpType === "http")
					group("HTTP header", `streamSettings.${key}.header`, {
						object: "request response",
					});
			}
			break;
		case "ws":
			transport({
				object: "headers",
				integer: "heartbeatPeriod",
				boolean: "acceptProxyProtocol",
			});
			break;
		case "httpupgrade":
			transport({ object: "headers", boolean: "acceptProxyProtocol" });
			break;
		case "grpc":
			transport({
				integer: "idle_timeout health_check_timeout initial_windows_size",
				boolean: "permit_without_stream",
				text: "user_agent",
			});
			break;
		case "hysteria":
			transport({ object: "masquerade" });
			break;
		case "kcp":
			transport({
				integer:
					"mtu tti uplinkCapacity downlinkCapacity cwndMultiplier maxSendingWindow",
			});
			break;
		case "masque":
			transport({ text: "host path user pass", object: "headers warp xmux" });
			break;
		case "xdrive":
			transport({
				text: "service remoteFolder",
				array: "secrets",
				integer:
					"segmentBytes flushIntervalMs pollIntervalMs maxPollIntervalMs sessionTtlSeconds concurrency eagerWindowMs holeTimeoutMs",
				object: "template s3 xmux",
			});
			break;
		case "xhttp": {
			const key =
				stream.splithttpSettings && !stream.xhttpSettings
					? "splithttpSettings"
					: "xhttpSettings";
			transport({ object: "extra" }, key);
			transport(
				{
					object: "headers downloadSettings h2Params",
					range:
						"xPaddingBytes sessionIDLength uplinkChunkSize scMaxEachPostBytes scStreamUpServerSecs",
					boolean: "xPaddingObfsMode noSSEHeader",
					integer: "scMaxBufferedPosts serverMaxHeaderBytes",
					text: "xPaddingKey xPaddingHeader xPaddingPlacement xPaddingMethod uplinkHTTPMethod sessionIDPlacement sessionIDKey sessionIDTable seqPlacement seqKey uplinkDataPlacement uplinkDataKey",
				},
				key + (stream[key]?.extra ? ".extra" : ""),
			);
			break;
		}
	}
	return groups;
}

export function parseOption(field: Option, text: string) {
	if (text === "") return undefined;
	switch (field.kind) {
		case "boolean":
			return text === "true";
		case "integer":
			if (!/^-?\d+$/.test(text) || !Number.isSafeInteger(Number(text)))
				throw Error("Expected an integer");
			return Number(text);
		case "range":
			if (!/^\d+(-\d+)?$/.test(text)) throw Error("Expected a number or range");
			return text;
		case "object":
		case "array": {
			const value = JSON.parse(text);
			if (
				!value ||
				typeof value !== "object" ||
				Array.isArray(value) !== (field.kind === "array")
			)
				throw Error(`Expected JSON ${field.kind}`);
			return value;
		}
		default:
			return text;
	}
}

// Paths come exclusively from the schema above, never from imported JSON.
export function applyOptions(out: OutboundData, groups: Group[], edits: Edits) {
	for (const { fields } of groups)
		for (const field of fields) {
			if (!Object.hasOwn(edits, field.path)) continue;
			const keys = field.path.split(".");
			const value = parseOption(field, edits[field.path]);
			let current = out;
			for (let i = 0; i < keys.length - 1; i++) {
				current = current[keys[i]] ??= keys[i + 1] === "0" ? [] : {};
			}
			if (value === undefined) delete current[field.name];
			else current[field.name] = value;
		}
	return out;
}
