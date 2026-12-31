import { Button } from "./ui/button";
import { useTranslation } from "react-i18next";
import { FinalMaskEditor } from "./FinalMaskEditor";
import {
	getFinalMaskCapabilities,
	FINAL_MASK_TCP_TYPES,
	FINAL_MASK_UDP_TYPES,
	type FinalMaskObject,
} from "../utils/finalmask";
import type { OutboundFormValues } from "../utils/outboundForm";
import {
	ProxyField as FormField,
	FormControl,
	FormLabel,
	ProxySection,
} from "./xray/ProxyForm";
import { Switch } from "./ui/switch";
import { SearchableTagSelect } from "./common/SearchableTagSelect";
import { Input } from "./ui/input";
import { Textarea } from "./ui/textarea";
import {
	choices,
	hints,
	parseOption,
	type Edits,
	type Group,
} from "../utils/outboundOptions";

export type OptionSlot =
	| "basic"
	| "account"
	| "stream"
	| "security"
	| "sockopt"
	| "multiplex"
	| "finalmask";
function slotFor(path: string): OptionSlot {
	if (path === "targetStrategy") return "basic";
	if (path.startsWith("mux.") || path.startsWith("settings.multiplex."))
		return "multiplex";
	if (path.startsWith("settings.")) return "account";
	switch (path.split(".")[1]) {
		case "tlsSettings":
		case "realitySettings":
			return "security";
		case "sockopt":
			return "sockopt";
		case "finalmask":
			return "finalmask";
		default:
			return "stream";
	}
}
// Keep listener-only properties intact in the source JSON, outside the client form.
const listenerFields = new Set([
	"acceptProxyProtocol",
	"trustedXForwardedFor",
	"rejectUnknownSni",
	"echServerKeys",
	"masquerade",
	"v6only",
	"tproxy",
	"response",
	"serverMaxHeaderBytes",
	"scMaxBufferedPosts",
	"scStreamUpServerSecs",
	"noSSEHeader",
]);
const labels: Record<string, string> = {
	mark: "inbounds.sockopt.routeMark",
	tcpKeepAliveIdle: "inbounds.sockopt.tcpKeepAliveIdle",
	tcpCongestion: "inbounds.sockopt.tcpCongestion",
	tcpWindowClamp: "inbounds.sockopt.tcpWindowClamp",
	tcpMaxSeg: "inbounds.sockopt.tcpMaxSeg",
	tcpUserTimeout: "inbounds.sockopt.tcpUserTimeout",
};
const optionLists: Record<string, string[]> = {
	service: ["local", "google-drive", "template", "s3"],
	xPaddingPlacement: ["cookie", "header", "query", "queryInHeader"],
	xPaddingMethod: ["repeat-x", "tokenish"],
	sessionIDPlacement: ["path", "cookie", "header", "query"],
	seqPlacement: ["path", "cookie", "header", "query"],
	uplinkDataPlacement: ["auto", "body", "cookie", "header"],
	nonIPQuery: ["reject", "drop", "skip"],
};
export function OutboundOptions({
	form,
	groups,
	edits,
	onEdit,
	slot,
}: {
	form: OutboundFormValues;
	groups: Group[];
	edits: Edits;
	onEdit: (key: string, value: string) => void;
	slot: OptionSlot;
}) {
	const { t } = useTranslation();
	const fields = groups
		.flatMap((g) => g.fields)
		.filter((f) => slotFor(f.path) === slot && !listenerFields.has(f.name));
	if (!fields.length) return null;
	if (slot === "finalmask")
		return (
			<MaskFields form={form} fields={fields} edits={edits} onEdit={onEdit} />
		);
	const render = (f: Group["fields"][number]) => {
		const value = edits[f.path] ?? f.value;
		const label = labels[f.name]
			? t(labels[f.name], { defaultValue: f.name })
			: f.name;
		const change = (v: string) => onEdit(f.path, v);
		const props = {
			value,
			dir: "ltr" as const,
			"aria-label": f.path,
			onChange: (
				event: React.ChangeEvent<HTMLInputElement | HTMLTextAreaElement>,
			) => change(event.target.value),
		};
		let error: string | undefined;
		if (Object.hasOwn(edits, f.path))
			try {
				parseOption(f, value);
			} catch (e) {
				error = (e as Error).message;
			}
		if (f.kind === "boolean")
			return (
				<FormControl className="flex items-center" key={f.path}>
					<FormLabel className="mb-0">{label}</FormLabel>
					<Switch
						aria-label={f.path}
						checked={value === "true"}
						onCheckedChange={(v) => change(String(v))}
					/>
				</FormControl>
			);
		const opts = f.kind === "strategy" ? choices.strategy : optionLists[f.name];
		const json = f.kind === "array" || f.kind === "object";
		const policy = ["firewall", "finalRules", "rules"].includes(f.name);
		return (
			<div key={f.path} className={policy ? "md:col-span-2" : "min-w-0"}>
				<FormField label={label} error={error}>
					{policy && !error ? (
						<PolicyRules
							dns={f.name === "rules"}
							value={value}
							onChange={change}
						/>
					) : opts ? (
						<SearchableTagSelect
							options={[{ value: "", label: t("common.default") }, ...opts]}
							value={value}
							placeholder={label}
							onChange={(v) => change(String(v))}
						/>
					) : json ? (
						<Textarea
							{...props}
							rows={3}
							spellCheck={false}
							placeholder={hints[f.name] ?? (f.kind === "array" ? "[]" : "{}")}
						/>
					) : (
						<Input
							{...props}
							placeholder={hints[f.name] ?? (f.kind === "range" ? "1-10" : "")}
							type={
								f.kind === "integer"
									? "number"
									: f.name === "pass"
										? "password"
										: "text"
							}
						/>
					)}
				</FormField>
			</div>
		);
	};
	if (slot === "basic") return <>{fields.map(render)}</>;
	const grid = (items: typeof fields) =>
		items.length ? (
			<div className="grid grid-cols-1 md:grid-cols-2 gap-3">
				{items.map(render)}
			</div>
		) : null;
	if (slot === "stream" && form.network === "xhttp") {
		const session = fields.filter((f) =>
			/^(sessionID|seq|uplink)/.test(f.name),
		);
		const padding = fields.filter((f) => f.name.startsWith("xPadding"));
		return (
			<>
				{grid(
					fields.filter((f) => !session.includes(f) && !padding.includes(f)),
				)}
				<ProxySection id="xhttp-session" title="Session">
					{grid(session)}
				</ProxySection>
				<ProxySection id="xhttp-obfs" title={t("inbounds.xhttp.obfsOptions")}>
					{grid(padding)}
				</ProxySection>
			</>
		);
	}
	return grid(fields);
}

function MaskFields({
	form,
	fields,
	edits,
	onEdit,
}: {
	form: OutboundFormValues;
	fields: Group["fields"];
	edits: Edits;
	onEdit: (key: string, value: string) => void;
}) {
	const value: FinalMaskObject = {};
	try {
		for (const f of fields) {
			const v = parseOption(f, edits[f.path] ?? f.value);
			if (v !== undefined) value[f.name] = v;
		}
	} catch {
		return null;
	}
	if (
		[...(value.tcp ?? []), ...(value.udp ?? [])].some(
			(item) => typeof item?.type !== "string",
		)
	)
		return null;
	const capabilities = getFinalMaskCapabilities({
		client: true,
		protocol: form.protocol,
		network: form.network,
		address: form.address,
		alpn: form.tlsAlpn,
		security: form.tlsEnabled ? "tls" : "none",
		flow: form.flow,
	});
	// An outbound can carry both TCP and UDP masks, even for direct connections.
	return (
		<div className="mt-4">
			<FinalMaskEditor
				standalone
				value={value}
				capabilities={{
					...capabilities,
					supported: true,
					tcp: true,
					udp: true,
					quic:
						capabilities.quic ||
						form.network === "xdrive" ||
						!!value.quicParams,
					tcpTypes: [...FINAL_MASK_TCP_TYPES, "proxy-protocol"],
					udpTypes: [...FINAL_MASK_UDP_TYPES, "turn"],
				}}
				onChange={(next) => {
					for (const field of fields) {
						const updated = next?.[field.name];
						if (updated !== value[field.name])
							onEdit(
								field.path,
								updated === undefined ? "" : JSON.stringify(updated, null, 2),
							);
					}
				}}
			/>
		</div>
	);
}

// Both views update the same array so fields only present in JSON survive
// edits to an action or a match condition.
function PolicyRules({
	dns,
	value,
	onChange,
}: {
	dns: boolean;
	value: string;
	onChange: (text: string) => void;
}) {
	const { t } = useTranslation();
	let rules: Record<string, unknown>[];
	try {
		rules = value ? JSON.parse(value) : [];
	} catch {
		return null;
	}
	if (!Array.isArray(rules) || rules.some((r) => !r || typeof r !== "object"))
		return null;
	const actions = dns
		? ["direct", "drop", "return", "hijack"]
		: ["allow", "block"];
	const commit = (next: typeof rules) =>
		onChange(next.length ? JSON.stringify(next, null, 2) : "");
	return (
		<div className="space-y-2">
			{rules.map((rule, i) => {
				const change = (name: string, text: string) => {
					const updated = { ...rule };
					if (!text) delete updated[name];
					else if (name === "rCode") updated[name] = Number(text);
					else updated[name] = text;
					if (!dns && name === "action" && text === "allow") {
						for (const key of ["reply", "delay", "blockDelay", "logLevel"])
							delete updated[key];
					}
					commit(rules.map((r, j) => (i === j ? updated : r)));
				};
				const fields = dns
					? ["qType", "domain", "rCode"]
					: [
							"network",
							"port",
							"ip",
							...(rule.action === "block" ? ["delay", "logLevel"] : []),
						];
				return (
					<div
						// biome-ignore lint/suspicious/noArrayIndexKey: policy rows have no ID and all values are controlled
						key={i}
						className="grid gap-2 rounded-md border p-3 md:grid-cols-3"
					>
						<FormField label="action">
							<SearchableTagSelect
								options={actions}
								placeholder="action"
								value={String(rule.action ?? "")}
								onChange={(v) => change("action", String(v))}
							/>
						</FormField>
						{fields.map((name) => (
							<FormField key={name} label={name}>
								<Input
									aria-label={name}
									type={name === "rCode" ? "number" : "text"}
									value={String(rule[name] ?? "")}
									onChange={(e) => change(name, e.target.value)}
								/>
							</FormField>
						))}
						<Button
							type="button"
							className="self-end"
							variant="outline"
							onClick={() => commit(rules.filter((_, j) => i !== j))}
						>
							{t("delete")}
						</Button>
					</div>
				);
			})}
			<Button
				type="button"
				variant="outline"
				size="sm"
				onClick={() => commit([...rules, { action: actions[0] }])}
			>
				{t("add")}
			</Button>
		</div>
	);
}
