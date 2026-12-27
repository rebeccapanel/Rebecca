import { proxyFingerprint } from "constants/Proxies";
import { Button } from "components/ui/button";
import { Field, FieldDescription, FieldError, FieldLabel } from "components/ui/field";
import { Input } from "components/ui/input";
import { NativeSelect } from "components/ui/native-select";
import { Textarea } from "components/ui/textarea";
import { useId, type ReactNode } from "react";
import { useTranslation } from "react-i18next";
import {
	clientRangeValue,
	type HostClientInbound,
	type HostClientSettings,
	hostClientSettingsError,
	hostClientValidationError,
	isVision,
	parseHostClientSettings,
	readClientOption,
	readMuxOption,
	setClientOption,
	setMuxOption,
	settingsObject,
} from "utils/hostClientSettings";
import {
	effectiveXhttpMode,
	getHostFormFields,
	hostXhttpModes,
	normalizeHostNetwork,
} from "utils/hostFormFields";
import { OutboundDomainStrategies } from "utils/outbound";

type Props = {
	value: string;
	onChange: (value: string) => void;
	usesTLS: boolean;
	protocol?: string;
	network?: string;
	inbound?: HostClientInbound;
	muxEnabled?: boolean;
	alpn?: string;
	fingerprint?: string;
	requestPath?: string;
	legacyVmess?: string;
	onVmessChange?: () => void;
};

type Kind = "boolean" | "number" | "text" | "list" | "range" | "fastOpen" | readonly string[];
type FieldOptions = {
	label?: string;
	placeholder?: string;
	min?: number;
	max?: number;
	reset?: boolean;
	disabled?: boolean;
	fallback?: string;
	hint?: string;
};

const tlsVersions = ["1.0", "1.1", "1.2", "1.3"];
const addressStrategies = [
	"none",
	"SrvPortOnly",
	"SrvAddressOnly",
	"SrvPortAndAddress",
	"TxtPortOnly",
	"TxtAddressOnly",
	"TxtPortAndAddress",
];
const fingerprints = proxyFingerprint.map(({ value }) => value).filter(Boolean);
const realityFingerprints = fingerprints.filter((name) => name !== "unsafe" && name !== "hellogolang");
const vmessModes = ["auto", "aes-128-gcm", "chacha20-poly1305"];
const grid = "grid grid-cols-1 md:grid-cols-2 gap-3";
const full = "col-span-full";
const inputText = (value: unknown) => (value == null || typeof value === "object" ? "" : String(value));

function section(name: string, controls: ReactNode) {
	return (
		<details className="col-span-full rounded-md border p-3">
			<summary className="cursor-pointer text-sm font-medium">{name}</summary>
			<div className={`${grid} mt-3`}>{controls}</div>
		</details>
	);
}

export const HostClientSettingsEditor = ({
	value,
	onChange,
	usesTLS,
	protocol,
	network,
	inbound,
	muxEnabled,
	alpn,
	fingerprint,
	requestPath,
	legacyVmess,
	onVmessChange,
}: Props) => {
	const { t } = useTranslation();
	const id = useId();
	const error = hostClientSettingsError(value);
	const issue = hostClientValidationError(value, inbound, muxEnabled);
	const settings = error ? {} : parseHostClientSettings(value);
	const get = (path: string) => readClientOption(settings, path);
	const save = (next: HostClientSettings) => onChange(JSON.stringify(next, null, 2));
	const update = (path: string, next: unknown) => {
		if (path === "vmessSecurity") onVmessChange?.();
		if (path.startsWith("mux.")) return save(setMuxOption(settings, path.slice(4), next));
		if (path === "xhttpSettings.downloadSettings.security") {
			let updated = setClientOption(settings, path, next);
			for (const type of ["tls", "reality"]) {
				if (next !== type)
					updated = setClientOption(updated, `xhttpSettings.downloadSettings.${type}Settings`, undefined);
			}
			return save(updated);
		}
		save(setClientOption(settings, path, next));
	};
	const transport = normalizeHostNetwork(network);
	const reality = inbound?.tls === "reality";
	const vision = isVision(inbound);
	const inherit = t("hostsDialog.clientInherit");
	const formFields = getHostFormFields(
		transport,
		usesTLS ? "tls" : inbound?.tls,
		inbound?.headerType,
		protocol,
		alpn,
	);
	const udpOnly =
		["kcp", "hysteria"].includes(transport) ||
		protocol === "hysteria" ||
		(["masque", "xhttp"].includes(transport) && usesTLS && !formFields.showsFingerprint);
	const download = "xhttpSettings.downloadSettings";
	const hasDownload = Boolean(get(download) || inbound?.downloadSettings);
	const pathQuery = (requestPath || inbound?.path || "").split("?")[1];
	const inheritedED = new URLSearchParams(pathQuery).get("ed") || "0";

	const field = (path: string, kind: Kind = "text", options: FieldOptions = {}) => {
		const key = path.split(".").pop()!;
		const current = path.startsWith("mux.") ? readMuxOption(settingsObject(settings.mux), key) : get(path);
		const text = Array.isArray(current)
			? current.map(inputText).join(",")
			: inputText(current ?? options.fallback);
		const choices = kind === "boolean" ? ["true", "false"] : typeof kind !== "string" ? kind : null;
		const change = (raw: string) => {
			let next: unknown = raw;
			if (!raw && !options.reset) next = undefined;
			else if (kind === "boolean" || (kind === "fastOpen" && ["true", "false"].includes(raw)))
				next = raw === "true";
			else if (kind === "number") next = Number(raw);
			else if (kind === "range") next = clientRangeValue(raw);
			else if (kind === "fastOpen" && /^-?\d+$/.test(raw)) next = Number(raw);
			else if (kind === "list") next = raw ? raw.split(",").map((part) => part.trim()) : [];
			update(path, next);
		};
		const fieldId = `${id}-${path}`;
		return (
			<Field key={path} className={options.reset ? full : "min-w-0"}>
				<div className="flex items-center justify-between gap-2">
					<FieldLabel className="break-all" htmlFor={fieldId}>
						{options.label ?? key}
					</FieldLabel>
					{options.reset && (
						<Button type="button" onClick={() => update(path, undefined)} variant="ghost" size="xs">
							{inherit}
						</Button>
					)}
				</div>
				{choices ? (
					<NativeSelect
						dir="ltr"
						id={fieldId}
						disabled={options.disabled}
						value={text}
						onChange={(e) => change(e.target.value)}
					>
						<option value="">{options.placeholder ?? inherit}</option>
						{text && !choices.includes(text) && (
							<option value={text} disabled>
								{text}
							</option>
						)}
						{choices.map((item) => (
							<option key={item} value={item}>
								{item}
							</option>
						))}
					</NativeSelect>
				) : (
					<Input
						dir="ltr"
						id={fieldId}
						disabled={options.disabled}
						type={kind === "number" ? "number" : "text"}
						min={kind === "number" ? (options.min ?? 0) : undefined}
						max={options.max}
						step={kind === "number" ? 1 : undefined}
						placeholder={options.placeholder ?? (kind === "range" ? "N / N-M" : inherit)}
						value={text}
						onChange={(e) => change(e.target.value)}
						onBlur={() => {
							if (kind === "list" && Array.isArray(current) && current.some((item) => !item)) {
								update(path, current.filter(Boolean));
							}
						}}
					/>
				)}
				{options.hint && <FieldDescription>{options.hint}</FieldDescription>}
			</Field>
		);
	};

	const headers = (path: string, multi = false) => {
		const entries = Object.entries(settingsObject(get(path)));
		const commit = (rows: [string, unknown][]) =>
			update(path, rows.length ? Object.fromEntries(rows) : undefined);
		const nameLabel = t("hostsDialog.headerName");
		const valueLabel = t("hostsDialog.headerValue");
		return (
			<div className="col-span-full space-y-2">
				<div className="flex items-center justify-between gap-2">
					<FieldLabel>headers</FieldLabel>
					<Button
						type="button"
						size="xs"
						variant="outline"
						disabled={entries.some(([name]) => !name)}
						onClick={() => commit([...entries, ["", multi ? [""] : ""]])}
					>
						+ {nameLabel}
					</Button>
				</div>
				{entries.map(([key, val], index) => {
					const change = (name: string, next: unknown) => {
						if (entries.some(([existing], i) => i !== index && existing.toLowerCase() === name.toLowerCase()))
							return;
						const rows = [...entries];
						rows[index] = [name, next];
						commit(rows);
					};
					return (
						// biome-ignore lint/suspicious/noArrayIndexKey: The editable name changes on every keystroke. Stable row positions preserve input focus.
						<div className="flex gap-2" key={index}>
							<Input
								dir="ltr"
								aria-label={nameLabel}
								className="min-w-0 flex-1"
								placeholder={nameLabel}
								value={key}
								onChange={(e) => change(e.target.value, val)}
							/>
							{multi ? (
								<Textarea
									aria-label={valueLabel}
									className="min-w-0 flex-1"
									dir="ltr"
									rows={2}
									placeholder={valueLabel}
									value={Array.isArray(val) ? val.map(inputText).join("\n") : inputText(val)}
									onChange={(e) => change(key, e.target.value.split("\n"))}
								/>
							) : (
								<Input
									aria-label={valueLabel}
									className="min-w-0 flex-1"
									dir="ltr"
									value={inputText(val)}
									placeholder={valueLabel}
									onChange={(e) => change(key, e.target.value)}
								/>
							)}
							<Button
								type="button"
								variant="ghost"
								size="sm"
								aria-label={t("delete")}
								onClick={() => commit(entries.filter((_, i) => i !== index))}
							>
								×
							</Button>
						</div>
					);
				})}
				<FieldDescription>
					{multi ? t("hostsDialog.rawHeadersHint") : t("hostsDialog.hostHeaderHint")}
				</FieldDescription>
			</div>
		);
	};

	const socket = (path: string, tcp = true) =>
		section(
			path.split(".").pop()!,
			<>
				{field(`${path}.domainStrategy`, OutboundDomainStrategies)}
				{field(`${path}.addressPortStrategy`, addressStrategies)}
				{path === "sockopt" && transport === "xhttp" && hasDownload && field("sockopt.penetrate", "boolean")}
				{tcp && (
					<>
						{field(`${path}.tcpFastOpen`, "fastOpen", { placeholder: "true / false / 0 / 1" })}
						{field(`${path}.tcpMptcp`, "boolean")}
						{field(`${path}.tcpKeepAliveIdle`, "number", { min: -2147483648 })}
						{field(`${path}.tcpKeepAliveInterval`, "number", { min: -2147483648 })}
						{field(`${path}.tcpUserTimeout`, "number", { min: -1 })}
						{field(`${path}.tcpCongestion`)}
						{field(`${path}.tcpMaxSeg`, "number")}
						{field(`${path}.tcpWindowClamp`, "number")}
						{section(
							"Happy Eyeballs",
							<>
								<FieldDescription className={full}>{t("hostsDialog.happyEyeballsHint")}</FieldDescription>
								{field(`${path}.happyEyeballs.prioritizeIPv6`, "boolean")}
								{field(`${path}.happyEyeballs.tryDelayMs`, "number", { placeholder: "0" })}
								{field(`${path}.happyEyeballs.interleave`, "number", { min: 1 })}
								{field(`${path}.happyEyeballs.maxConcurrentTry`, "number", { min: 1 })}
							</>,
						)}
					</>
				)}
			</>,
		);

	const tls = (path: string) => {
		const ech = inputText(get(`${path}.echConfigList`));
		return section(
			"TLS",
			<>
				{path !== "tlsSettings" && (
					<>
						{field(`${path}.serverName`)}
						{field(`${path}.fingerprint`, fingerprints)}
						{field(`${path}.alpn`, "list", { placeholder: "h2,http/1.1" })}
						{field(`${path}.verifyPeerCertByName`)}
						{field(`${path}.pinnedPeerCertSha256`)}
					</>
				)}
				{field(`${path}.echConfigList`, "text", {
					label: "ECH Config List",
					reset: true,
					placeholder: "example.com+udp://1.1.1.1",
					hint: t("hostsDialog.clientECHHint"),
				})}
				{(/(?:^|\+)(https|udp|h2c):\/\//.test(ech) ||
					(path === "tlsSettings" && inbound?.echDNS && get(`${path}.echConfigList`) === undefined) ||
					Boolean(get(`${path}.echSockopt`))) &&
					socket(`${path}.echSockopt`, !ech.includes("udp://"))}
				{field(`${path}.disableSystemRoot`, "boolean")}
				{field(`${path}.useSystemCA`, "boolean", { disabled: get(`${path}.disableSystemRoot`) === true })}
				{field(`${path}.minVersion`, tlsVersions)}
				{field(`${path}.maxVersion`, tlsVersions)}
				{field(`${path}.enableSessionResumption`, "boolean")}
				{field(`${path}.curvePreferences`, "list", { placeholder: "X25519,CurveP256", reset: true })}
				{field(`${path}.cipherSuites`, "text", {
					reset: true,
					placeholder: "TLS_ECDHE_RSA_WITH_AES_128_GCM_SHA256:…",
				})}
				<FieldDescription className={full}>{t("hostsDialog.tlsClientHint")}</FieldDescription>
			</>,
		);
	};

	const xmux = (path: string) =>
		section(
			"XMux",
			<>
				<FieldDescription className={full}>{t("hostsDialog.xmuxHint")}</FieldDescription>
				{["maxConcurrency", "maxConnections", "cMaxReuseTimes", "hMaxRequestTimes", "hMaxReusableSecs"].map(
					(key) =>
						field(`${path}.xmux.${key}`, "range", {
							placeholder: !path.includes("downloadSettings")
								? inputText(inbound?.xmux?.[key]) || undefined
								: undefined,
						}),
				)}
				{field(`${path}.xmux.hKeepAlivePeriod`, "number", { min: -1 })}
			</>,
		);

	const h2Params = (path: string) =>
		section(
			"h2Params",
			[
				"StrictMaxConcurrentRequests",
				"MaxDecoderHeaderTableSize",
				"MaxEncoderHeaderTableSize",
				"MaxReadFrameSize",
				"MaxReceiveBufferPerConnection",
				"MaxReceiveBufferPerStream",
				"SendPingTimeout",
				"PingTimeout",
				"WriteByteTimeout",
			].map((name) => {
				const key = `${name[0].toLowerCase()}${name.slice(1)}`;
				const fieldPath = `${path}.h2Params.${get(`${path}.h2Params.${name}`) !== undefined ? name : key}`;
				return field(fieldPath, key.startsWith("strict") ? "boolean" : "number", {
					label: name.endsWith("Timeout") ? `${key} (ns)` : key,
				});
			}),
		);

	const xhttp = (path: string, nested = false) => {
		const mode = inputText(get(`${path}.mode`) ?? (nested ? "auto" : inbound?.mode)) || "auto";
		const security = nested ? get(`${download}.security`) === "reality" : reality;
		const effective = effectiveXhttpMode(mode, security, !nested && hasDownload);
		const placement = nested ? "" : inbound?.uplinkDataPlacement;
		const protocols = nested ? get(`${download}.tlsSettings.alpn`) : alpn?.split(",");
		const tlsEnabled = nested ? get(`${download}.security`) === "tls" : usesTLS;
		const unsafe = nested
			? get(`${download}.tlsSettings.fingerprint`) === "unsafe"
			: fingerprint === "unsafe" || Boolean(get("tlsSettings.cipherSuites"));
		const h2 =
			security ||
			(tlsEnabled &&
				(!Array.isArray(protocols) ||
					protocols.length !== 1 ||
					(protocols[0] !== "h3" && !(protocols[0] === "http/1.1" && unsafe))));
		return (
			<>
				{nested && (
					<>
						{field(`${path}.host`)}
						{field(`${path}.path`)}
					</>
				)}
				{field(`${path}.mode`, hostXhttpModes(nested ? undefined : inbound?.mode), {
					placeholder: `${inherit} (${effective})`,
				})}
				{field(`${path}.xPaddingBytes`, "range", {
					placeholder: !nested && inbound?.xPaddingBytes ? String(inbound.xPaddingBytes) : "100-1000",
				})}
				{effective === "packet-up" && (
					<>
						{field(`${path}.scMaxEachPostBytes`, "range", {
							placeholder:
								!nested && inbound?.scMaxEachPostBytes ? String(inbound.scMaxEachPostBytes) : "1000000",
						})}
						{field(`${path}.scMinPostsIntervalMs`, "range", { placeholder: "30" })}
						{(placement === "cookie" || placement === "header") && field(`${path}.uplinkChunkSize`, "range")}
					</>
				)}
				{field(`${path}.uplinkHTTPMethod`, "text", {
					placeholder: (!nested && inbound?.uplinkHTTPMethod) || "POST",
				})}
				{effective !== "packet-up" && field(`${path}.noGRPCHeader`, "boolean")}
				{effective !== "stream-one" && (
					<>
						{field(`${path}.sessionIDTable`)}
						{field(`${path}.sessionIDLength`, "range")}
					</>
				)}
				{headers(`${path}.headers`)}
				{xmux(path)}
				{h2 && h2Params(path)}
			</>
		);
	};

	const downloadSecurity = get(`${download}.security`);
	const streamOne = (get("xhttpSettings.mode") ?? inbound?.mode) === "stream-one";
	const shortId = get("realitySettings.shortId");
	const sidOptions = [...new Set(inbound?.sids)];
	const vmess = inputText(settings.vmessSecurity ?? legacyVmess);
	const downloadNetworkKey = get(`${download}.method`) === undefined ? "network" : "method";
	const downloadKey =
		get(`${download}.xhttpSettings`) || !get(`${download}.splithttpSettings`)
			? "xhttpSettings"
			: "splithttpSettings";
	const realityKey = get(`${download}.realitySettings.password`) === undefined ? "publicKey" : "password";
	return (
		<div className="flex flex-col gap-3">
			<FieldDescription>{t("hostsDialog.clientSettingsHint")}</FieldDescription>
			<fieldset disabled={Boolean(error)} className={grid}>
				{protocol === "vmess" &&
					field("vmessSecurity", vmessModes, {
						label: "VMess security",
						fallback: legacyVmess,
						hint: vmess && !vmessModes.includes(vmess) ? t("hostsDialog.vmessLegacy") : undefined,
					})}
				{vision && field("visionUDP443", "boolean", { label: "Vision · UDP 443" })}
				{reality && (
					<>
						<Field>
							<FieldLabel htmlFor={`${id}-shortId`}>REALITY shortId</FieldLabel>
							<NativeSelect
								dir="ltr"
								id={`${id}-shortId`}
								value={shortId === undefined ? "inherit" : inputText(shortId)}
								onChange={(e) =>
									update("realitySettings.shortId", e.target.value === "inherit" ? undefined : e.target.value)
								}
							>
								<option value="inherit">{inherit}</option>
								{sidOptions.map((sid) => (
									<option key={sid} value={sid}>
										{sid || t("hostsDialog.emptyId")}
									</option>
								))}
							</NativeSelect>
						</Field>
						{field("realitySettings.spiderX", "text", { placeholder: inbound?.spx || "/" })}
					</>
				)}
				{usesTLS && tls("tlsSettings")}
				{transport === "tcp" &&
					inbound?.headerType === "http" &&
					section(
						"RAW · HTTP",
						<>
							{field("tcpSettings.header.request.method", "text", { placeholder: "GET" })}
							{field("tcpSettings.header.request.version", "text", { placeholder: "1.1" })}
							{headers("tcpSettings.header.request.headers", true)}
						</>,
					)}
				{(transport === "ws" || transport === "httpupgrade") &&
					section(
						transport === "ws" ? "WebSocket" : "HTTPUpgrade",
						<>
							{field(`${transport}Settings.ed`, "number", {
								max: 4294967295,
								placeholder: inheritedED,
								hint: t(transport === "ws" ? "hostsDialog.wsEDHint" : "hostsDialog.upgradeEDHint"),
							})}
							{transport === "ws" &&
								field("wsSettings.heartbeatPeriod", "number", {
									max: 4294967295,
									placeholder: inputText(inbound?.heartbeatPeriod) || inherit,
								})}
							{headers(`${transport}Settings.headers`)}
						</>,
					)}
				{transport === "grpc" &&
					section(
						"gRPC",
						<>
							{field("grpcSettings.multiMode", "boolean", {
								placeholder: inbound?.multiMode === undefined ? inherit : `${inherit} (${inbound.multiMode})`,
							})}
							{field("grpcSettings.user_agent")}
							{field("grpcSettings.idle_timeout", "number", { label: "idle_timeout (s)", min: -1 })}
							{field("grpcSettings.health_check_timeout", "number", {
								label: "health_check_timeout (s)",
								min: -1,
							})}
							{field("grpcSettings.permit_without_stream", "boolean")}
							{field("grpcSettings.initial_windows_size", "number", { min: -1 })}
						</>,
					)}
				{transport === "kcp" &&
					section(
						"mKCP",
						<>
							{field("kcpSettings.uplinkCapacity", "number")}
							{field("kcpSettings.downlinkCapacity", "number")}
							{field("kcpSettings.mtu", "number", { min: 21, placeholder: String(inbound?.mtu || 1350) })}
							{field("kcpSettings.tti", "number", { min: 10, max: 1000 })}
							{field("kcpSettings.cwndMultiplier", "number", { min: 1 })}
							{field("kcpSettings.maxSendingWindow", "number", {
								min: Number(inputText(get("kcpSettings.mtu"))) || inbound?.mtu || 1350,
							})}
						</>,
					)}
				{protocol === "masque" &&
					section(
						"MASQUE",
						<>
							{field("remoteDNS", "list", { placeholder: "1.1.1.1,2606:4700:4700::1111" })}
							{headers("masqueSettings.headers")}
							<FieldDescription className={full}>{t("hostsDialog.masqueXmuxHint")}</FieldDescription>
							{xmux("masqueSettings")}
						</>,
					)}
				{transport === "xhttp" &&
					section(
						"XHTTP",
						<>
							{xhttp("xhttpSettings")}
							<Button
								type="button"
								variant="outline"
								size="sm"
								className={full}
								disabled={streamOne && !get(download)}
								onClick={() =>
									update(
										download,
										get(download) ? undefined : { address: "", port: 443, network: "xhttp", security: "tls" },
									)
								}
							>
								{get(download) ? "−" : "+"} downloadSettings
							</Button>
							{Boolean(get(download)) && (
								<>
									{field(`${download}.address`)}
									{field(`${download}.port`, "number", { min: 1, max: 65535 })}
									{field(`${download}.${downloadNetworkKey}`, ["xhttp", "splithttp"], { label: "network" })}
									{field(`${download}.security`, ["none", "tls", "reality"], { placeholder: "none" })}
									{downloadSecurity === "tls" && tls(`${download}.tlsSettings`)}
									{downloadSecurity === "reality" &&
										section(
											"REALITY",
											<>
												{field(`${download}.realitySettings.serverName`)}
												{field(`${download}.realitySettings.fingerprint`, realityFingerprints)}
												{field(`${download}.realitySettings.shortId`, "text", { reset: true })}
												{field(`${download}.realitySettings.spiderX`, "text", { placeholder: "/" })}
												{field(`${download}.realitySettings.${realityKey}`, "text", { label: "publicKey" })}
												{field(`${download}.realitySettings.mldsa65Verify`)}
											</>,
										)}
									{socket(`${download}.sockopt`)}
									{section("XHTTP · downloadSettings", xhttp(`${download}.${downloadKey}`, true))}
								</>
							)}
						</>,
					)}
				{muxEnabled &&
					(protocol === "vless" || protocol === "vmess") &&
					section(
						"Multiplex",
						<>
							{vision && <FieldDescription className={full}>{t("hostsDialog.visionMux")}</FieldDescription>}
							<FieldDescription className={full}>{t("hostsDialog.muxDefaults")}</FieldDescription>
							{field("mux.maxInnerConns", "number", {
								disabled: vision,
								max: 32767,
								placeholder: vision ? "0" : inherit,
							})}
							{field("mux.xudpMaxInnerConns", "number", { min: vision ? 1 : 0, max: 32767 })}
							{!vision && field("mux.maxReuseTimes", "number")}
							{field("mux.xudpMaxReuseTimes", "number")}
							{field("mux.xudpProxyUDP443", ["reject", "allow", "skip"])}
						</>,
					)}
				{field("targetStrategy", OutboundDomainStrategies, { hint: t("hostsDialog.targetStrategyHint") })}
				{socket("sockopt", !udpOnly)}
			</fieldset>
			{issue && <FieldError>{issue.startsWith("hostsPage.") ? t(issue) : issue}</FieldError>}
			{section(
				t("hostsDialog.clientSettingsJSON"),
				<Field className={full} data-invalid={Boolean(error)}>
					<FieldDescription>{t("hostsDialog.clientJSONHint")}</FieldDescription>
					<Textarea
						dir="ltr"
						aria-label={t("hostsDialog.clientSettingsJSON")}
						rows={8}
						value={value}
						onChange={(event) => onChange(event.target.value)}
						className="font-mono"
					/>
					<FieldDescription>{t("hostsDialog.clientExtraHint")}</FieldDescription>
				</Field>,
			)}
		</div>
	);
};
