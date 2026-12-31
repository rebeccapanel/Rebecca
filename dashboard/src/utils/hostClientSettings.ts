import { validRoutes } from "./vlessRoutes";
import { hostEncryptionValid } from "./hostEncryption";
import { effectiveXhttpMode, hostXhttpModes } from "./hostFormFields";

export type HostClientSettings = Record<string, unknown>;

export const parseHostClientSettings = (value: string): HostClientSettings => {
	const parsed: unknown = JSON.parse(value.trim() || "{}");
	if (!parsed || typeof parsed !== "object" || Array.isArray(parsed)) {
		throw new Error("Client settings must be a JSON object.");
	}
	if (new TextEncoder().encode(JSON.stringify(parsed)).length > 65536) {
		throw new Error("Client settings must not exceed 64 KiB.");
	}
	return parsed as HostClientSettings;
};

export const hostClientSettingsError = (value: string): string | null => {
	try {
		parseHostClientSettings(value);
		return null;
	} catch (error) {
		return error instanceof Error ? error.message : "Invalid client settings.";
	}
};

export const settingsObject = (value: unknown): HostClientSettings =>
	value && typeof value === "object" && !Array.isArray(value) ? (value as HostClientSettings) : {};

// Paths below come from the form schema, never from user-supplied JSON keys.
export const readClientOption = (settings: HostClientSettings, path: string) =>
	path.split(".").reduce<unknown>((value, key) => settingsObject(value)[key], settings);

export const setClientOption = (
	settings: HostClientSettings,
	path: string,
	value: unknown,
): HostClientSettings => {
	const [key, ...rest] = path.split(".");
	const result = { ...settings };
	if (rest.length) {
		const child = setClientOption(settingsObject(settings[key]), rest.join("."), value);
		if (Object.keys(child).length) result[key] = child;
		else delete result[key];
	} else if (value === undefined) {
		delete result[key];
	} else {
		result[key] = value;
	}
	return result;
};

// Preserve unfinished ranges while typing. The API accepts a single number or "N-M".
export const clientRangeValue = (text: string) =>
	text === "" ? undefined : /^\d+$/.test(text) ? Number(text) : text;

export const hostRange = (value: unknown): [number, number] | null => {
	if (typeof value !== "string" && typeof value !== "number") return null;
	const match = /^(\d+)(?:-(\d+))?$/.exec(String(value));
	if (!match) return null;
	const low = Number(match[1]);
	const high = Number(match[2] ?? match[1]);
	return high >= low && high <= 2147483647 ? [low, high] : null;
};

export type HostClientInbound = {
	protocol?: string;
	network?: string;
	headerType?: string;
	flow?: string;
	tls?: string;
	sids?: string[];
	sni?: string[];
	host?: string[];
	path?: string;
	paths?: string[];
	mode?: string;
	xPaddingBytes?: string | number;
	scMaxEachPostBytes?: string | number;
	uplinkDataPlacement?: string;
	uplinkHTTPMethod?: string;
	heartbeatPeriod?: number;
	multiMode?: boolean;
	fp?: string;
	spx?: string;
	xmux?: HostClientSettings;
	downloadSettings?: boolean;
	encrypted?: boolean;
	encryption?: string;
	shadowsocksMethod?: string;
	sessionIDPlacement?: string;
	echDNS?: boolean;
	mtu?: number;
};

const oldMuxNames: Record<string, string> = {
	maxInnerConns: "concurrency",
	xudpMaxInnerConns: "xudpConcurrency",
};

export const readMuxOption = (mux: HostClientSettings, key: string) =>
	mux[key] ?? (oldMuxNames[key] ? mux[oldMuxNames[key]] : undefined);

export const setMuxOption = (settings: HostClientSettings, key: string, value: unknown) => {
	const legacy = oldMuxNames[key];
	const cleaned = legacy ? setClientOption(settings, `mux.${legacy}`, undefined) : settings;
	return setClientOption(cleaned, `mux.${key}`, value);
};

export const isVision = (inbound?: HostClientInbound) =>
	inbound?.protocol === "vless" && /^xtls-rprx-vision(?:-udp443)?$/.test(inbound.flow ?? "");

const sessionTables = new Map<string, number>([
	["ALPHABET", 26],
	["Alphabet", 52],
	["BASE36", 36],
	["Base62", 62],
	["HEX", 16],
	["alphabet", 26],
	["base36", 36],
	["hex", 16],
	["number", 10],
] as const);

const validSessionID = (group: HostClientSettings) => {
	const table = group.sessionIDTable;
	const range = hostRange(group.sessionIDLength);
	if (table === undefined && group.sessionIDLength === undefined) return true;
	if (
		typeof table !== "string" ||
		Array.from(table).some((char) => char.charCodeAt(0) > 127) ||
		!range ||
		range[0] < 1
	)
		return false;
	const size = sessionTables.get(table) ?? table.length;
	if (size < 2) return false;
	// At least 2^31 possible IDs. Even the smallest table reaches this at length 31.
	if (range[1] >= 31) return true;
	let count = 0;
	for (let length = range[0]; length <= range[1]; length++) {
		count += size ** length;
		if (count >= 2 ** 31) return true;
	}
	return false;
};

const validHeaders = (value: unknown, masque = false) => {
	const names = new Set(["host"]);
	if (masque) {
		names.add("authorization");
		names.add("capsule-protocol");
	}
	for (const name of Object.keys(settingsObject(value))) {
		if (names.has(name.toLowerCase()) || !/^[!#$%&'*+.^_`|~0-9A-Za-z-]+$/.test(name)) return false;
		names.add(name.toLowerCase());
	}
	return true;
};

export const hostClientValidationError = (
	value: string,
	inbound?: HostClientInbound,
	muxEnabled = false,
): string | null => {
	const syntax = hostClientSettingsError(value);
	if (syntax) return syntax;
	const settings = parseHostClientSettings(value);
	if (settings.vlessRoutes !== undefined && (inbound?.protocol !== "vless" || !validRoutes(settings.vlessRoutes)))
		return "vr.invalid";
	if (settings.clientEncryption !== undefined &&
		(typeof settings.clientEncryption !== "string" || !hostEncryptionValid(settings.clientEncryption)))
		return "hostsDialog.hostEncryptionInvalid";
	const tls = settingsObject(settings.tlsSettings);
	const xhttp = settingsObject(settings.xhttpSettings);
	const download = settingsObject(xhttp.downloadSettings);
	const downXHTTP = settingsObject(download.xhttpSettings ?? download.splithttpSettings);
	const masque = settingsObject(settings.masqueSettings);
	const request = settingsObject(readClientOption(settings, "tcpSettings.header.request"));
	if (
		!validHeaders(masque.headers, true) ||
		[settings.wsSettings, settings.httpupgradeSettings, xhttp, downXHTTP, request].some(
			(group) => !validHeaders(settingsObject(group).headers),
		)
	)
		return "hostsPage.error.headers";
	if (xhttp.mode !== undefined && !hostXhttpModes(inbound?.mode).includes(String(xhttp.mode)))
		return "hostsPage.error.xhttpMode";
	for (const group of [xhttp, downXHTTP]) {
		const mode = group.mode ?? (group === xhttp ? inbound?.mode : undefined);
		const method = group.uplinkHTTPMethod ?? (group === xhttp ? inbound?.uplinkHTTPMethod : undefined);
		if (String(method ?? "").toUpperCase() === "GET" && mode !== "packet-up")
			return "hostsPage.error.xhttpGet";
		if (!validSessionID(group)) return "hostsPage.error.sessionID";
	}
	if (tls.minVersion && tls.maxVersion && String(tls.minVersion) > String(tls.maxVersion)) {
		return "hostsPage.error.tlsVersions";
	}
	if (
		typeof tls.echConfigList === "string" &&
		(tls.echConfigList.includes("https+local://") || (tls.echSockopt && !tls.echConfigList.includes("://")))
	)
		return "hostsPage.error.ech";
	for (const source of [settings.sockopt, tls.echSockopt]) {
		const sock = settingsObject(source);
		if (Number(sock.tcpKeepAliveInterval) * Number(sock.tcpKeepAliveIdle) < 0) {
			return "hostsPage.error.keepAlive";
		}
	}
	const reality = settingsObject(settings.realitySettings);
	if (reality.spiderX && !String(reality.spiderX).startsWith("/")) return "hostsPage.error.spiderX";
	if (
		reality.shortId !== undefined &&
		inbound?.sids?.length &&
		!inbound.sids.includes(String(reality.shortId))
	) {
		return "hostsPage.error.shortId";
	}
	const kcp = settingsObject(settings.kcpSettings);
	if (Number(kcp.maxSendingWindow) < Number(kcp.mtu ?? inbound?.mtu ?? 1350))
		return "hostsPage.error.kcpWindow";
	if (muxEnabled && isVision(inbound)) {
		const mux = settingsObject(settings.mux);
		const udp = readMuxOption(mux, "xudpMaxInnerConns");
		if (Number(readMuxOption(mux, "maxInnerConns") ?? 0) > 0 || (udp !== undefined && Number(udp) <= 0))
			return "hostsPage.error.visionMux";
	}
	if (
		(xhttp.mode ?? inbound?.mode) === "stream-one" &&
		(xhttp.downloadSettings || inbound?.downloadSettings)
	) {
		return "hostsPage.error.downloadMode";
	}
	if (xhttp.downloadSettings) {
		if (
			!String(download.address ?? "").trim() ||
			!["xhttp", "splithttp"].includes(String(download.method ?? download.network)) ||
			!Number.isInteger(download.port) ||
			Number(download.port) < 1 ||
			Number(download.port) > 65535
		)
			return "hostsPage.error.downloadAddress";
	}
	const padding = xhttp.xPaddingBytes === 0 ? [100, 1000] : hostRange(xhttp.xPaddingBytes);
	const inheritedPadding = hostRange(inbound?.xPaddingBytes);
	const allowed = inheritedPadding?.[1] ? inheritedPadding : [100, 1000];
	if (
		xhttp.xPaddingBytes !== undefined &&
		(!padding || (padding[1] > 0 && (padding[0] < allowed[0] || padding[1] > allowed[1])))
	) {
		return "hostsPage.error.paddingRange";
	}
	const xhttpMode = effectiveXhttpMode(
		String(xhttp.mode ?? inbound?.mode ?? "auto"),
		inbound?.tls === "reality",
		Boolean(xhttp.downloadSettings || inbound?.downloadSettings),
	);
	if (xhttp.scMaxEachPostBytes !== undefined && xhttpMode === "packet-up") {
		const size = hostRange(xhttp.scMaxEachPostBytes);
		const ceiling = hostRange(inbound?.scMaxEachPostBytes)?.[1] || 1000000;
		if (!size || (!size[0] && size[1]) || (size[1] || 1000000) > ceiling) return "hostsPage.error.xhttpPost";
	}
	for (const group of [xhttp, masque, downXHTTP]) {
		const inherited = group === (inbound?.protocol === "masque" ? masque : xhttp) ? inbound?.xmux : {};
		const mux = { ...inherited, ...settingsObject(group.xmux) };
		if (hostRange(mux.maxConcurrency)?.[1] && hostRange(mux.maxConnections)?.[1])
			return "hostsPage.error.xmux";
	}
	return null;
};
