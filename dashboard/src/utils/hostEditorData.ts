import type { HostsSchema } from "contexts/HostsContext";
import {
	cloneFinalMask,
	type FinalMaskObject,
	getFinalMaskCapabilities,
	hostFinalMaskValue,
	isFinalMaskObject,
	sanitizeFinalMask,
} from "./finalmask";
import {
	type HostClientInbound,
	hostClientSettingsError,
	parseHostClientSettings,
	isVision,
	readMuxOption,
	setMuxOption,
	settingsObject,
	setClientOption,
} from "./hostClientSettings";
import { normalizeHostEncryption } from "./hostEncryption";
import {
	effectiveHostSecurity,
	getHostFormFields,
	supportsHostPort,
	normalizeHostNetwork,
	hostXhttpModes,
} from "./hostFormFields";

export type HostData = {
	// Carry the source template through clone drafts without adding it to editable fields.
	xray_json_template?: Record<string, unknown> | null;
	id: number | null;
	tags: string[];
	remark: string;
	address: string;
	dns_primary: string;
	dns_secondary: string;
	address_options: string;
	address_selection_mode: string;
	address_ttl_seconds: number | null;
	port: number | null;
	path: string;
	sni: string;
	sni_options: string;
	sni_selection_mode: string;
	sni_ttl_seconds: number | null;
	host: string;
	host_options: string;
	host_selection_mode: string;
	host_ttl_seconds: number | null;
	mux_enable: boolean;
	allowinsecure: boolean;
	is_disabled: boolean;
	fragment_setting: string;
	noise_setting: string;
	finalmask: FinalMaskObject | null;
	client_settings: string;
	random_user_agent: boolean;
	security: string;
	alpn: string;
	fingerprint: string;
	verify_peer_cert_by_name: string;
	pinned_peer_cert_sha256: string;
	host_encryption: string;
	use_sni_as_host: boolean;
};

// Validate the full JSON edit before committing any changes. ID is read-only.
export const parseHostEditorJSON = (text: string, current: HostData, maskMessage: string) => {
	const parsed: unknown = JSON.parse(text);
	if (!isFinalMaskObject(parsed)) throw new Error("Invalid JSON payload");
	if (parsed.inboundTag !== undefined && typeof parsed.inboundTag !== "string") {
		throw new Error("Invalid inboundTag");
	}
	const data = { ...current };
	for (const key of Object.keys(EMPTY_HOST_DATA) as Array<keyof HostData>) {
		if (!Object.hasOwn(parsed, key) || key === "id" || key === "xray_json_template") continue;
		const value = parsed[key];
		if (key === "finalmask") {
			if (value !== null && !isFinalMaskObject(value)) throw new Error(maskMessage);
			data.finalmask = cloneFinalMask(value);
		} else if (key === "client_settings") {
			const json = typeof value === "string" ? value : JSON.stringify(value ?? {}, null, 2);
			parseHostClientSettings(json);
			data.client_settings = json;
		} else if (
			key === "tags" ||
			key === "address_options" ||
			key === "sni_options" ||
			key === "host_options"
		) {
			if (value != null && (!Array.isArray(value) || !value.every((item) => typeof item === "string")))
				throw new Error(`Invalid ${key}`);
			const items: string[] = Array.isArray(value) ? value : [];
			if (key === "tags") data.tags = items;
			else data[key] = rotationOptionsToText(items);
		} else if (
			key === "port" ||
			key === "address_ttl_seconds" ||
			key === "sni_ttl_seconds" ||
			key === "host_ttl_seconds"
		) {
			if (value != null && !Number.isInteger(value)) throw new Error(`Invalid ${key}`);
			data[key] = typeof value === "number" ? value : null;
		} else if (
			key === "mux_enable" ||
			key === "allowinsecure" ||
			key === "is_disabled" ||
			key === "random_user_agent" ||
			key === "use_sni_as_host"
		) {
			if (value != null && typeof value !== "boolean") throw new Error(`Invalid ${key}`);
			data[key] = value === true;
		} else {
			if (value != null && typeof value !== "string") throw new Error(`Invalid ${key}`);
			data[key] = value ?? "";
		}
	}
	return { data, inboundTag: parsed.inboundTag };
};

export const EMPTY_HOST_DATA: HostData = {
	id: null,
	tags: [],
	remark: "",
	address: "",
	dns_primary: "1.1.1.1",
	dns_secondary: "8.8.8.8",
	address_options: "",
	address_selection_mode: "random",
	address_ttl_seconds: null,
	port: null,
	path: "",
	sni: "",
	sni_options: "",
	sni_selection_mode: "random",
	sni_ttl_seconds: null,
	host: "",
	host_options: "",
	host_selection_mode: "random",
	host_ttl_seconds: null,
	mux_enable: false,
	allowinsecure: false,
	is_disabled: false,
	fragment_setting: "",
	noise_setting: "",
	finalmask: null,
	client_settings: "{}",
	random_user_agent: false,
	security: "inbound_default",
	alpn: "",
	fingerprint: "",
	verify_peer_cert_by_name: "",
	pinned_peer_cert_sha256: "",
	host_encryption: "",
	use_sni_as_host: false,
};

export type HostState = {
	uid: string;
	inboundTag: string;
	initialInboundTag: string;
	data: HostData;
	original: HostData;
	stored?: HostsSchema[string][number];
};

export type InboundOption = HostClientInbound & {
	finalmask?: FinalMaskObject | null;
	label: string;
	value: string;
	protocol: string;
	network: string;
	headerType?: string;
	alpn?: string;
	tls?: string;
	flow?: string;
	proxyNetwork?: string;
	port?: number;
	validationError?: string;
};

export const inheritedHostValue = (value: string, fallback?: string) =>
	["", "none", "default", "inbound_default", "inbound-default"].includes(value.trim().toLowerCase())
		? fallback
		: value;

export const finalMaskCapabilitiesForHost = (data: HostData, inbound?: InboundOption) =>
	getFinalMaskCapabilities({
		protocol: inbound?.protocol,
		network: inbound?.network,
		alpn: inheritedHostValue(data.alpn, inbound?.alpn),
		security: effectiveHostSecurity(data.security, inbound?.tls, inbound?.protocol),
		client: true,
		inherited: inbound?.finalmask,
		address: data.address,
		addressOptions: rotationTextToOptions(data.address_options),
		flow: inbound?.flow,
		proxyNetwork: inbound?.proxyNetwork,
	});

export const fitHostToInbound = (data: HostData, inbound?: InboundOption): HostData => {
	const capabilities = finalMaskCapabilitiesForHost(data, inbound);
	return {
		...data,
		port: supportsHostPort(inbound?.protocol) ? data.port : null,
		finalmask: sanitizeFinalMask(data.finalmask, capabilities),
		mux_enable: capabilities.mux && data.mux_enable,
	};
};

const hasHostTLS = (data: HostData) =>
	!hostClientSettingsError(data.client_settings) && Boolean(parseHostClientSettings(data.client_settings).tlsSettings);

// These fields used to be editable. Keep existing rows intact until the
// operator explicitly clears them, including rows opened for cloning.
export const legacyOverrideFields = (data: HostData, inbound?: InboundOption) => {
	const transport = normalizeHostNetwork(inbound?.network);
	const keys: Array<keyof HostData> = [];
	if ((transport === "grpc" || transport === "kcp") && data.path) keys.push("path");
	if (transport === "kcp") {
		if (data.host) keys.push("host");
		if (data.host_options) keys.push("host_options");
	}
	if (inbound?.tls === "reality") {
		if (data.security === "tls" || data.security === "force_none") keys.push("security");
		if (data.allowinsecure) keys.push("allowinsecure");
		if (hasHostTLS(data)) keys.push("client_settings");
		if (data.alpn) keys.push("alpn");
		if (data.pinned_peer_cert_sha256) keys.push("pinned_peer_cert_sha256");
		if (data.verify_peer_cert_by_name) keys.push("verify_peer_cert_by_name");
		if (["unsafe", "hellogolang"].includes(data.fingerprint.toLowerCase())) keys.push("fingerprint");
	}
	return keys;
};

// A reset must leave unrelated transport and socket overrides intact.
export const withoutHostTLS = (value: string) => {
	if (hostClientSettingsError(value)) return value;
	const settings = parseHostClientSettings(value);
	delete settings.tlsSettings;
	return JSON.stringify(settings, null, 2);
};

const plaintextDefaults = {
	alpn: "",
	fingerprint: "",
	pinned_peer_cert_sha256: "",
	verify_peer_cert_by_name: "",
	allowinsecure: false,
	use_sni_as_host: false,
};

// Keep TLS edits in the draft while switching security. Only the outgoing
// plaintext payload drops them. Leave unchanged legacy defaults alone.
export const hostSecurityForSave = (
	data: HostData,
	inbound?: InboundOption,
	original?: HostData,
): HostData => {
	if (!inbound || effectiveHostSecurity(data.security, inbound.tls, inbound.protocol) !== "none")
		return data;
	const fields = getHostFormFields(inbound.network, inbound.tls, inbound.headerType, inbound.protocol);
	if (!fields.supportsStreamSecurity) return data;
	if (data.id && data.security !== "force_none" && original?.security !== "tls") {
		const keys = Object.keys(plaintextDefaults) as Array<keyof typeof plaintextDefaults>;
		if (!original || (keys.every((key) => data[key] === original[key]) && hasHostTLS(data) === hasHostTLS(original)))
			return data;
	}
	return { ...data, ...plaintextDefaults, client_settings: withoutHostTLS(data.client_settings) };
};

// A legacy Vision host with only mux_enable had no effective multiplexing.
// Initialize UDP counts only when the user explicitly enables it or applies a default.
export const enableVisionMux = (value: string) => {
	if (hostClientSettingsError(value)) return value;
	const settings = parseHostClientSettings(value);
	const udp = Number(readMuxOption(settingsObject(settings.mux), "xudpMaxInnerConns"));
	const updated = setMuxOption(
		setMuxOption(settings, "maxInnerConns", 0),
		"xudpMaxInnerConns",
		udp > 0 ? udp : 8,
	);
	return JSON.stringify(updated, null, 2);
};

// Run only on a deliberate inbound switch or when applying creation defaults.
// Editing an existing host must leave its stored values untouched.
export const switchHostInbound = (
	source: HostData,
	inbound?: InboundOption,
	previous?: InboundOption,
): HostData => {
	if (!inbound || inbound.value === previous?.value) return source;
	const next = { ...source };
	if (!supportsHostPort(inbound.protocol)) next.port = null;
	const transport = normalizeHostNetwork(inbound.network);
	if (next.security === "force_none" && (
		!["vmess", "vless", "shadowsocks", "trojan"].includes(inbound.protocol) ||
		(isVision(inbound) && !inbound.encrypted)
	)) next.security = "inbound_default";
	const security = effectiveHostSecurity(next.security, inbound.tls, inbound.protocol);
	const fields = getHostFormFields(
		transport,
		security,
		inbound.headerType,
		inbound.protocol,
		inheritedHostValue(source.alpn, inbound.alpn),
	);
	if (!fields.showsRequestPath) next.path = "";
	if (!fields.showsRequestHost) {
		next.host = next.host_options = "";
		next.random_user_agent = false;
	}
	if (!fields.showsSNI || !fields.showsRequestHost) next.use_sni_as_host = false;
	if (security === "reality" || ["hysteria", "masque"].includes(inbound.protocol))
		next.security = "inbound_default";
	if (!fields.showsALPN) next.alpn = "";
	if (
		!fields.showsFingerprint ||
		(security === "reality" && ["unsafe", "hellogolang"].includes(next.fingerprint))
	)
		next.fingerprint = "";
	if (!fields.usesTLS) {
		next.pinned_peer_cert_sha256 = next.verify_peer_cert_by_name = "";
		next.allowinsecure = false;
	}
	if (security === "reality") {
		const names = new Set(inbound.sni);
		next.sni = rotationTextToOptions(next.sni)
			.filter((name) => names.has(name))
			.join(", ");
		next.sni_options = rotationOptionsToText(
			rotationTextToOptions(next.sni_options).filter((name) => names.has(name)),
		);
	}
	if (inbound.protocol !== "vmess" || previous?.protocol !== "vmess") next.host_encryption = "";
	if (!hostClientSettingsError(next.client_settings)) {
		let settings = parseHostClientSettings(next.client_settings);
		for (const name of ["ws", "httpupgrade", "grpc", "tcp", "kcp", "xhttp", "masque"]) {
			if (name !== transport || (name === "tcp" && !fields.showsRequestPath))
				delete settings[`${name}Settings`];
		}
		if (!fields.usesTLS) delete settings.tlsSettings;
		if (security !== "reality") delete settings.realitySettings;
		else {
			const shortId = settingsObject(settings.realitySettings).shortId;
			if (shortId !== undefined && !inbound.sids?.includes(String(shortId))) {
				settings = setClientOption(settings, "realitySettings.shortId", undefined);
			}
		}
		delete settings.clientEncryption;
		if (inbound.protocol !== "vless") delete settings.vlessRoutes;
		if (inbound.protocol !== "vmess") delete settings.vmessSecurity;
		if (inbound.protocol !== "masque") delete settings.remoteDNS;
		if (!["vmess", "vless"].includes(inbound.protocol)) delete settings.mux;
		if (!isVision(inbound)) delete settings.visionUDP443;
		else if (!isVision(previous) && previous) {
			next.mux_enable = false;
			delete settings.mux;
		}
		if (transport === "xhttp" && settings.xhttpSettings) {
			const mode = settingsObject(settings.xhttpSettings).mode;
			if (mode && !hostXhttpModes(inbound.mode).includes(String(mode)))
				settings = setClientOption(settings, "xhttpSettings.mode", undefined);
			if (inbound.mode === "stream-one")
				settings = setClientOption(settings, "xhttpSettings.downloadSettings", undefined);
		}
		next.client_settings = JSON.stringify(settings, null, 2);
		if (!previous && next.mux_enable && isVision(inbound))
			next.client_settings = enableVisionMux(next.client_settings);
	}
	return fitHostToInbound(next, inbound);
};

export const createUid = () => `${Date.now().toString(36)}-${Math.random().toString(36).slice(2, 8)}`;

const normalizeString = (value: string | null | undefined) => (value ?? "").trim();

const normalizeRotationMode = (value: string | null | undefined) => (value === "ttl" ? "ttl" : "random");

export const rotationOptionsToText = (values: string[] | null | undefined) =>
	(values ?? [])
		.map((value) => value.trim())
		.filter(Boolean)
		.join("\n");

export const rotationTextToOptions = (value: string) =>
	value
		.split(/\r?\n|,/)
		.map((item) => item.trim())
		.filter(Boolean);

const mergeRotationValue = (value: string | null | undefined, options: string[] | null | undefined) =>
	rotationTextToOptions([value ?? "", ...(options ?? [])].join(",")).join(", ");

export const rotationValue = (data: HostData, key: "address" | "sni" | "host") =>
	mergeRotationValue(data[key], rotationTextToOptions(data[`${key}_options`]));

export const hasMultipleRotationValues = (value: string) => rotationTextToOptions(value).length > 1;

const normalizeBoolean = (value: boolean | null | undefined, fallback = false) =>
	typeof value === "boolean" ? value : fallback;

const normalizeHostData = (host: HostsSchema[string][number]): HostData => ({
	id: host.id ?? null,
	xray_json_template: host.xray_json_template,
	tags: host.tags ?? [],
	remark: host.remark ?? "",
	address: normalizeString(host.address),
	dns_primary: normalizeString(host.dns_primary) || "1.1.1.1",
	dns_secondary: normalizeString(host.dns_secondary) || "8.8.8.8",
	address_options: rotationOptionsToText(host.address_options),
	address_selection_mode: normalizeRotationMode(host.address_selection_mode),
	address_ttl_seconds: host.address_ttl_seconds ?? null,
	port: host.port ?? null,
	path: normalizeString(host.path),
	sni: normalizeString(host.sni),
	sni_options: rotationOptionsToText(host.sni_options),
	sni_selection_mode: normalizeRotationMode(host.sni_selection_mode),
	sni_ttl_seconds: host.sni_ttl_seconds ?? null,
	host: normalizeString(host.host),
	host_options: rotationOptionsToText(host.host_options),
	host_selection_mode: normalizeRotationMode(host.host_selection_mode),
	host_ttl_seconds: host.host_ttl_seconds ?? null,
	mux_enable: normalizeBoolean(host.mux_enable),
	allowinsecure: normalizeBoolean(host.allowinsecure),
	is_disabled: normalizeBoolean(host.is_disabled, false),
	fragment_setting: "",
	noise_setting: "",
	finalmask: hostFinalMaskValue(
		host.finalmask,
		normalizeString(host.fragment_setting),
		normalizeString(host.noise_setting),
	),
	client_settings: JSON.stringify(host.client_settings ?? {}, null, 2),
	random_user_agent: normalizeBoolean(host.random_user_agent),
	security: host.security ?? "inbound_default",
	alpn: host.alpn ?? "",
	fingerprint: host.fingerprint ?? "",
	verify_peer_cert_by_name: host.verify_peer_cert_by_name ?? "",
	pinned_peer_cert_sha256: host.pinned_peer_cert_sha256 ?? "",
	host_encryption: host.host_encryption ?? "",
	use_sni_as_host: normalizeBoolean(host.use_sni_as_host),
});

export const cloneHostData = (data: HostData): HostData => ({
	...data,
	tags: [...data.tags],
	...(data.xray_json_template && { xray_json_template: structuredClone(data.xray_json_template) }),
	finalmask: cloneFinalMask(data.finalmask),
});

const serializeHostData = (data: HostData) => ({
	...data,
	client_settings: hostClientSettingsError(data.client_settings)
		? data.client_settings
		: parseHostClientSettings(data.client_settings),
	id: data.id ?? null,
	port: data.port ?? null,
	path: normalizeString(data.path),
	sni: normalizeString(data.sni),
	host: normalizeString(data.host),
	address_options: rotationTextToOptions(data.address_options),
	address_selection_mode: normalizeRotationMode(data.address_selection_mode),
	address_ttl_seconds: data.address_ttl_seconds ?? null,
	sni_options: rotationTextToOptions(data.sni_options),
	sni_selection_mode: normalizeRotationMode(data.sni_selection_mode),
	sni_ttl_seconds: data.sni_ttl_seconds ?? null,
	host_options: rotationTextToOptions(data.host_options),
	host_selection_mode: normalizeRotationMode(data.host_selection_mode),
	host_ttl_seconds: data.host_ttl_seconds ?? null,
	fragment_setting: "",
	noise_setting: "",
	finalmask: data.finalmask,
});

export const isHostDirty = (host: HostState) => {
	const current = serializeHostData(host.data);
	const original = serializeHostData(host.original);
	if (host.inboundTag !== host.initialInboundTag) {
		return true;
	}
	return JSON.stringify(current) !== JSON.stringify(original);
};

export const formatHostForApi = (
	rawData: HostData,
	inbound?: InboundOption,
	fitToInbound = true,
	original?: HostData,
): HostsSchema[string][number] => {
	const data = fitToInbound ? fitHostToInbound(hostSecurityForSave(rawData, inbound, original), inbound) : rawData;
	return {
		id: data.id ?? null,
		// The API preserves omitted templates on updates. Only inserts need the copy.
		...(data.id == null && data.xray_json_template && { xray_json_template: data.xray_json_template }),
		tags: data.tags ?? [],
		remark: data.remark.trim(),
		address: rotationTextToOptions(data.address).join(", "),
		dns_primary: data.dns_primary.trim(),
		dns_secondary: data.dns_secondary.trim(),
		address_options: rotationTextToOptions(data.address_options),
		address_selection_mode: normalizeRotationMode(data.address_selection_mode),
		address_ttl_seconds: data.address_ttl_seconds ?? null,
		port: data.port,
		path: data.path.trim() ? data.path.trim() : null,
		sni: rotationTextToOptions(data.sni).join(", ") || null,
		sni_options: rotationTextToOptions(data.sni_options),
		sni_selection_mode: normalizeRotationMode(data.sni_selection_mode),
		sni_ttl_seconds: data.sni_ttl_seconds ?? null,
		host: rotationTextToOptions(data.host).join(", ") || null,
		host_options: rotationTextToOptions(data.host_options),
		host_selection_mode: normalizeRotationMode(data.host_selection_mode),
		host_ttl_seconds: data.host_ttl_seconds ?? null,
		mux_enable: data.mux_enable,
		allowinsecure: data.allowinsecure,
		is_disabled: data.is_disabled,
		fragment_setting: null,
		noise_setting: null,
		finalmask: cloneFinalMask(data.finalmask),
		client_settings: hostClientSettingsError(data.client_settings)
			? null
			: parseHostClientSettings(data.client_settings),
		random_user_agent: data.random_user_agent,
		security: data.security || "inbound_default",
		alpn: data.alpn || "",
		fingerprint: data.fingerprint || "",
		verify_peer_cert_by_name: data.verify_peer_cert_by_name.trim(),
		pinned_peer_cert_sha256: data.pinned_peer_cert_sha256.trim(),
		// The API preserves dormant legacy values when this field is omitted.
		...(inbound?.protocol === "vless" || inbound?.protocol === "shadowsocks"
			? {}
			: { host_encryption: inbound?.protocol === "vmess" ? data.host_encryption.trim() : normalizeHostEncryption(data.host_encryption) }),
		use_sni_as_host: data.use_sni_as_host,
	};
};

export const sortHosts = (hosts: HostState[]) =>
	[...hosts].sort((a, b) => {
		const inboundDiff = a.inboundTag.localeCompare(b.inboundTag);
		if (inboundDiff !== 0) return inboundDiff;
		const leftID = a.data.id ?? Number.MAX_SAFE_INTEGER;
		const rightID = b.data.id ?? Number.MAX_SAFE_INTEGER;
		if (leftID !== rightID) return leftID - rightID;
		return a.data.remark.localeCompare(b.data.remark);
	});

export const mapHostsToState = (hosts: HostsSchema): HostState[] => {
	const result: HostState[] = [];
	if (!hosts || typeof hosts !== "object") {
		return result;
	}
	Object.entries(hosts).forEach(([tag, hostList]) => {
		if (!Array.isArray(hostList)) {
			console.warn(`Host list for tag ${tag} is not an array:`, hostList);
			return;
		}
		hostList.forEach((host, index) => {
			try {
				const normalized = normalizeHostData(host);
				const persistentUid = normalized.id != null ? `host-${normalized.id}` : createUid();
				result.push({
					uid: persistentUid,
					// Do not send server-only response properties back on bulk updates.
					stored: Object.fromEntries(
						Object.entries(host).filter(([key]) => Object.hasOwn(EMPTY_HOST_DATA, key)),
					) as HostsSchema[string][number],
					inboundTag: tag,
					initialInboundTag: tag,
					data: cloneHostData(normalized),
					original: cloneHostData(normalized),
				});
			} catch (error) {
				throw new Error(`Invalid host at index ${index} for tag ${tag}`, { cause: error });
			}
		});
	});
	return sortHosts(result);
};

const groupHostsByInbound = (
	items: HostState[],
	inboundOptions: InboundOption[],
	fitHostUid?: string,
): HostsSchema => {
	const grouped = new Map<string, HostState[]>();
	items.forEach((host) => {
		const tag = host.uid === fitHostUid ? host.inboundTag : host.initialInboundTag;
		const list = grouped.get(tag) ?? [];
		list.push(host);
		grouped.set(tag, list);
	});
	const result: HostsSchema = Object.create(null);
	grouped.forEach((value, key) => {
		// Bulk replacement must not normalize unrelated siblings or save drafts.
		result[key] = value.map((host) =>
			host.stored && host.uid !== fitHostUid
				? { ...host.stored, is_disabled: host.data.is_disabled }
				: formatHostForApi(
						host.data,
						inboundOptions.find((option) => option.value === host.inboundTag),
						host.uid === fitHostUid,
						host.original,
					),
		);
	});
	return result;
};

export const buildInboundPayload = (
	items: HostState[],
	inboundTags: Iterable<string>,
	inboundOptions: InboundOption[],
	fitHostUid?: string,
): Partial<HostsSchema> => {
	const grouped = groupHostsByInbound(items, inboundOptions, fitHostUid);
	const uniqueTags = Array.from(new Set(inboundTags));
	const payload: Partial<HostsSchema> = Object.create(null);
	uniqueTags.forEach((tag) => {
		payload[tag] = grouped[tag] ?? [];
	});
	return payload;
};
