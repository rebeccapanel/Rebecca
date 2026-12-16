import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { PanelSelect } from "components/common/PanelSelect";
import { Button } from "components/ui/button";
import { FormField } from "components/ui/form-field";
import { Input } from "components/ui/input";
import { NumberField } from "components/ui/number-field";
import { SettingsCard } from "components/ui/settings-card";
import { Spinner } from "components/ui/spinner";
import { toast } from "components/ui/sonner";
import { ToggleRow } from "components/ui/toggle-row";
import { getDefaultPermissionsForRole } from "constants/adminPermissions";
import { ChevronDown, ChevronUp, Trash2 } from "lucide-react";
import { type ReactNode, useEffect, useMemo, useState } from "react";
import { useTranslation } from "react-i18next";
import {
	defaultsKeys,
	fetchDefaults,
	normalizeDefaults,
	type PanelDefaults,
	saveDefaults,
} from "service/defaults";
import { fetch } from "service/http";
import { useGroups } from "service/labels";
import { type AdminPermissions, AdminRole } from "types/Admin";
import AdminPermissionsEditor from "./AdminPermissionsEditor";

const GB = 1024 * 1024 * 1024;

const numText = (value: number | null | undefined) =>
	value === null || value === undefined ? "" : String(value);

const parseNum = (value: string): number | null => {
	const trimmed = value.trim();
	if (!trimmed) return null;
	const parsed = Number(trimmed);
	return Number.isFinite(parsed) && parsed >= 0 ? parsed : null;
};

const parseInteger = (value: string): number | null => {
	const parsed = parseNum(value);
	return parsed === null ? null : Math.floor(parsed);
};

const textOrNull = (value: string): string | null => (value.trim() ? value : null);

const tagsToText = (tags: string[]) => tags.join(", ");
const textToTags = (value: string) =>
	value
		.split(/[,\n]/)
		.map((item) => item.trim())
		.filter(Boolean);

type NamedItem = { id: number; label: string };

type TriState = "unset" | "on" | "off";
const toTri = (value: boolean | null | undefined): TriState =>
	value === null || value === undefined ? "unset" : value ? "on" : "off";
const fromTri = (value: string): boolean | null =>
	value === "on" ? true : value === "off" ? false : null;

const NumInput = ({
	label,
	hint,
	value,
	onChange,
	unit,
	integer = false,
	step,
}: {
	label: ReactNode;
	hint?: ReactNode;
	value: number | null;
	onChange: (next: number | null) => void;
	unit?: string;
	integer?: boolean;
	step?: number;
}) => (
	<FormField label={label} description={hint}>
		<NumberField
			value={numText(value)}
			onChange={(raw) => onChange(integer ? parseInteger(raw) : parseNum(raw))}
			unit={unit}
			step={step ?? (integer ? 1 : 0.5)}
			inputMode={integer ? "numeric" : "decimal"}
		/>
	</FormField>
);

const TextInput = ({
	label,
	hint,
	value,
	onChange,
	placeholder,
}: {
	label: ReactNode;
	hint?: ReactNode;
	value: string | null;
	onChange: (next: string | null) => void;
	placeholder?: string;
}) => (
	<FormField label={label} description={hint}>
		<Input
			value={value ?? ""}
			placeholder={placeholder}
			onChange={(event) => onChange(textOrNull(event.target.value))}
		/>
	</FormField>
);

const TriSelect = ({
	label,
	value,
	onChange,
}: {
	label: ReactNode;
	value: boolean | null;
	onChange: (next: boolean | null) => void;
}) => {
	const { t } = useTranslation();
	return (
		<FormField label={label}>
			<PanelSelect
				showSearch={false}
				value={toTri(value)}
				onValueChange={(next) => onChange(fromTri(String(next)))}
				options={[
					{ value: "unset", label: t("defaults.notSet", "Not set") },
					{ value: "on", label: t("defaults.on", "On") },
					{ value: "off", label: t("defaults.off", "Off") },
				]}
			/>
		</FormField>
	);
};

const ChoiceSelect = ({
	label,
	value,
	onChange,
	options,
}: {
	label: ReactNode;
	value: string | null;
	onChange: (next: string | null) => void;
	options: Array<{ value: string; label: string }>;
}) => {
	const { t } = useTranslation();
	return (
		<FormField label={label}>
			<PanelSelect
				showSearch={false}
				value={value ?? ""}
				onValueChange={(next) => onChange(String(next) || null)}
				options={[{ value: "", label: t("defaults.notSet", "Not set") }, ...options]}
			/>
		</FormField>
	);
};

const MultiPick = ({
	label,
	hint,
	items,
	value,
	onChange,
}: {
	label: ReactNode;
	hint?: ReactNode;
	items: NamedItem[];
	value: number[];
	onChange: (next: number[]) => void;
}) => {
	const { t } = useTranslation();
	return (
		<FormField label={label} description={hint}>
			<PanelSelect
				mode="multiple"
				value={value.map(String)}
				placeholder={t("defaults.none", "None")}
				onValueChange={(next) =>
					onChange((Array.isArray(next) ? next : [next]).map(Number).filter((id) => id > 0))
				}
				options={items.map((item) => ({ value: String(item.id), label: item.label }))}
			/>
		</FormField>
	);
};

const PriorityList = ({
	items,
	value,
	onChange,
}: {
	items: NamedItem[];
	value: number[];
	onChange: (next: number[]) => void;
}) => {
	const { t } = useTranslation();
	const names = useMemo(() => new Map(items.map((item) => [item.id, item.label])), [items]);
	const available = items.filter((item) => !value.includes(item.id));
	const move = (from: number, to: number) => {
		if (to < 0 || to >= value.length) return;
		const next = [...value];
		const [moved] = next.splice(from, 1);
		next.splice(to, 0, moved);
		onChange(next);
	};
	return (
		<div className="flex flex-col gap-2">
			{value.length === 0 ? (
				<p className="text-sm text-muted-foreground">
					{t("defaults.users.servicesEmpty", "No default service. Nothing is pre-selected.")}
				</p>
			) : null}
			{value.map((id, index) => (
				<div key={id} className="flex items-center gap-2 rounded-lg border bg-card/40 px-3 py-2">
					<span className="w-6 text-sm text-muted-foreground">{index + 1}</span>
					<span className="min-w-0 flex-1 truncate text-sm font-medium">{names.get(id) ?? `#${id}`}</span>
					<Button
						type="button"
						variant="ghost"
						size="sm"
						className="size-8 p-0"
						aria-label={t("defaults.moveUp", "Move up")}
						disabled={index === 0}
						onClick={() => move(index, index - 1)}
					>
						<ChevronUp className="w-4" />
					</Button>
					<Button
						type="button"
						variant="ghost"
						size="sm"
						className="size-8 p-0"
						aria-label={t("defaults.moveDown", "Move down")}
						disabled={index === value.length - 1}
						onClick={() => move(index, index + 1)}
					>
						<ChevronDown className="w-4" />
					</Button>
					<Button
						type="button"
						variant="ghost"
						size="sm"
						className="size-8 p-0 text-destructive"
						aria-label={t("defaults.remove", "Remove")}
						onClick={() => onChange(value.filter((item) => item !== id))}
					>
						<Trash2 className="w-4" />
					</Button>
				</div>
			))}
			<PanelSelect
				value=""
				placeholder={t("defaults.users.addService", "Add a service to the priority list")}
				onValueChange={(next) => {
					const id = Number(next);
					if (id > 0 && !value.includes(id)) onChange([...value, id]);
				}}
				options={available.map((item) => ({ value: String(item.id), label: item.label }))}
			/>
		</div>
	);
};

const RolePermissions = ({
	role,
	value,
	onChange,
}: {
	role: "standard" | "sudo";
	value: AdminPermissions;
	onChange: (next: AdminPermissions) => void;
}) => {
	const gbText = (bytes: number | null) => (bytes ? String(Number((bytes / GB).toFixed(2))) : "");
	const [maxData, setMaxData] = useState(gbText(value.users.max_data_limit_per_user));
	const [minData, setMinData] = useState(gbText(value.users.min_data_limit_per_user));
	const [maxSpeed, setMaxSpeed] = useState(
		value.users.max_speed_limit_per_user ? String(value.users.max_speed_limit_per_user / 1000) : "",
	);
	const [maxIp, setMaxIp] = useState(
		value.users.max_ip_limit_per_user ? String(value.users.max_ip_limit_per_user) : "",
	);
	const patchUsers = (patch: Partial<AdminPermissions["users"]>) =>
		onChange({ ...value, users: { ...value.users, ...patch } });
	const num = (raw: string) => {
		const parsed = Number(raw);
		return !raw || Number.isNaN(parsed) ? null : Math.max(0, parsed);
	};
	return (
		<AdminPermissionsEditor
			value={value}
			onChange={onChange}
			hideExtendedSections={role === "standard"}
			forceDesktopLayout
			maxDataLimitValue={maxData}
			onMaxDataLimitChange={(raw) => {
				setMaxData(raw);
				const parsed = num(raw);
				patchUsers({ max_data_limit_per_user: parsed === null ? null : Math.round(parsed * GB) });
			}}
			minDataLimitValue={minData}
			onMinDataLimitChange={(raw) => {
				setMinData(raw);
				const parsed = num(raw);
				patchUsers({ min_data_limit_per_user: parsed === null ? null : Math.round(parsed * GB) });
			}}
			maxSpeedLimitValue={maxSpeed}
			onMaxSpeedLimitChange={(raw) => {
				setMaxSpeed(raw);
				const parsed = num(raw);
				patchUsers({ max_speed_limit_per_user: parsed === null ? null : Math.round(parsed * 1000) });
			}}
			maxIPLimitValue={maxIp}
			onMaxIPLimitChange={(raw) => {
				setMaxIp(raw);
				const parsed = num(raw);
				patchUsers({ max_ip_limit_per_user: parsed === null ? null : Math.floor(parsed) });
			}}
		/>
	);
};

export const DefaultsSettings = () => {
	const { t } = useTranslation();
	const queryClient = useQueryClient();
	const { data, isLoading, isError } = useQuery({
		queryKey: defaultsKeys.full,
		queryFn: fetchDefaults,
		staleTime: 0,
	});
	const [draft, setDraft] = useState<PanelDefaults>(() => normalizeDefaults(undefined));
	const [saved, setSaved] = useState<string>("");
	const [permRole, setPermRole] = useState<"standard" | "sudo">("standard");

	useEffect(() => {
		if (data) {
			setDraft(data);
			setSaved(JSON.stringify(data));
		}
	}, [data]);

	const services = useQuery({
		queryKey: ["defaults-services"],
		queryFn: () => fetch<{ services: Array<{ id: number; name: string }> }>("/v2/services", { query: { limit: 500 } }),
		staleTime: 15_000,
	});
	const hosts = useQuery({
		queryKey: ["defaults-hosts"],
		queryFn: () => fetch<Record<string, Array<{ id: number; remark: string }>>>("/hosts"),
		staleTime: 15_000,
	});
	const admins = useQuery({
		queryKey: ["defaults-admins"],
		queryFn: () =>
			fetch<{ admins: Array<{ id: number; username: string }> } | Array<{ id: number; username: string }>>("/admins", {
				query: { limit: 500 },
			}),
		staleTime: 15_000,
	});
	const userGroups = useGroups("user");
	const adminGroups = useGroups("admin");

	const serviceItems: NamedItem[] = (services.data?.services ?? []).map((item) => ({ id: item.id, label: item.name }));
	const hostItems: NamedItem[] = Object.values(hosts.data ?? {})
		.flat()
		.filter((item) => item?.id)
		.map((item) => ({ id: item.id, label: item.remark || `#${item.id}` }));
	const adminList = Array.isArray(admins.data) ? admins.data : (admins.data?.admins ?? []);
	const adminItems: NamedItem[] = adminList.map((item) => ({ id: item.id, label: item.username }));

	const dirty = JSON.stringify(draft) !== saved;

	const mutation = useMutation({
		mutationFn: saveDefaults,
		onSuccess: (updated) => {
			setDraft(updated);
			setSaved(JSON.stringify(updated));
			queryClient.setQueryData(defaultsKeys.full, updated);
			queryClient.invalidateQueries({ queryKey: defaultsKeys.effective });
			toast.success(t("defaults.saved", "Defaults saved"));
		},
		onError: (error: unknown) => {
			const message = error instanceof Error ? error.message : String(error);
			toast.error(message);
		},
	});

	const patch = <K extends keyof PanelDefaults>(section: K, values: Partial<PanelDefaults[K]>) =>
		setDraft((prev) => ({ ...prev, [section]: { ...(prev[section] as object), ...values } }));

	if (isLoading) {
		return (
			<div className="mt-5 flex justify-center">
				<Spinner />
			</div>
		);
	}
	if (isError) {
		return <p className="mt-5 text-sm text-destructive">{t("defaults.loadFailed", "Could not load the defaults.")}</p>;
	}

	const u = draft.users;
	const a = draft.admins;
	const customPerms = a.permissions_by_role?.[permRole] ?? null;
	const setRolePerms = (next: AdminPermissions | null) => {
		const current = { ...(a.permissions_by_role ?? {}) };
		if (next) current[permRole] = next;
		else delete current[permRole];
		patch("admins", { permissions_by_role: Object.keys(current).length ? current : null });
	};

	return (
		<div className="mt-5 flex flex-col gap-4">
			<div className="flex flex-col gap-2 rounded-lg border bg-card/40 p-3 md:flex-row md:items-center md:justify-between">
				<p className="text-sm text-muted-foreground">
					{t(
						"defaults.intro",
						"Defaults are suggestions for new items only. Existing users, admins, nodes and services are not changed, and any value sent explicitly always wins.",
					)}
				</p>
				<Button
					type="button"
					className="shrink-0"
					disabled={!dirty || mutation.isPending}
					loading={mutation.isPending}
					onClick={() => mutation.mutate(draft)}
				>
					{t("settings.save")}
				</Button>
			</div>

			<SettingsCard
				title={t("defaults.users.title", "New users")}
				description={t(
					"defaults.users.description",
					"Pre-filled when an admin opens Create user, and applied by the API when a field is omitted. Values an admin is not allowed to set are skipped for that admin.",
				)}
			>
				<FormField
					label={t("defaults.users.services", "Default services by priority")}
					description={t(
						"defaults.users.servicesHint",
						"The first service the admin can access is selected. If none is accessible, no service is selected.",
					)}
				>
					<PriorityList items={serviceItems} value={u.service_ids} onChange={(next) => patch("users", { service_ids: next })} />
				</FormField>
				<div className="grid gap-3 md:grid-cols-3">
					<NumInput label={t("defaults.users.dataLimit", "Data limit")} unit="GB" value={u.data_limit_gb} onChange={(next) => patch("users", { data_limit_gb: next })} />
					<NumInput label={t("defaults.users.expireDays", "Expires after")} unit={t("defaults.days", "days")} integer value={u.expire_days} onChange={(next) => patch("users", { expire_days: next })} />
					<ChoiceSelect
						label={t("defaults.users.status", "Initial status")}
						value={u.status}
						onChange={(next) => patch("users", { status: next as PanelDefaults["users"]["status"] })}
						options={[
							{ value: "active", label: t("status.active", "Active") },
							{ value: "on_hold", label: t("status.on_hold", "On hold") },
						]}
					/>
					<NumInput label={t("defaults.users.onHoldDays", "On-hold duration")} unit={t("defaults.days", "days")} integer value={u.on_hold_expire_days} onChange={(next) => patch("users", { on_hold_expire_days: next })} />
					<ChoiceSelect
						label={t("defaults.users.resetStrategy", "Usage reset")}
						value={u.data_limit_reset_strategy}
						onChange={(next) => patch("users", { data_limit_reset_strategy: next })}
						options={["no_reset", "day", "week", "month", "year"].map((value) => ({ value, label: value }))}
					/>
					<NumInput label={t("defaults.users.ipLimit", "IP limit")} integer value={u.ip_limit} onChange={(next) => patch("users", { ip_limit: next })} />
					<NumInput label={t("defaults.users.speedLimit", "Speed limit")} unit="Mbps" value={u.speed_limit_mbps} onChange={(next) => patch("users", { speed_limit_mbps: next })} />
					<TextInput label={t("defaults.users.flow", "Flow")} value={u.flow} onChange={(next) => patch("users", { flow: next })} />
					<ChoiceSelect
						label={t("defaults.group", "Group")}
						value={u.group_id ? String(u.group_id) : null}
						onChange={(next) => patch("users", { group_id: next ? Number(next) : null })}
						options={(userGroups.data ?? []).map((group) => ({ value: String(group.id), label: group.name }))}
					/>
				</div>
				<div className="grid gap-3 md:grid-cols-2">
					<TextInput label={t("defaults.users.note", "Note")} value={u.note} onChange={(next) => patch("users", { note: next })} />
					<FormField label={t("defaults.tags", "Tags")} description={t("defaults.tagsHint", "Separate with commas")}>
						<Input value={tagsToText(u.tags)} onChange={(event) => patch("users", { tags: textToTags(event.target.value) })} />
					</FormField>
				</div>
				<ToggleRow
					title={t("defaults.users.generateUsername", "Generate a username automatically")}
					hint={t("defaults.users.generateUsernameHint", "The Create user dialog opens with a random username already filled in.")}
					checked={u.generate_username}
					onChange={(next) => patch("users", { generate_username: next })}
				/>
			</SettingsCard>

			<SettingsCard
				title={t("defaults.admins.title", "New admins")}
				description={t("defaults.admins.description", "Pre-filled in Create admin and applied by the API when a field is omitted.")}
			>
				<div className="grid gap-3 md:grid-cols-3">
					<ChoiceSelect
						label={t("defaults.admins.role", "Role")}
						value={a.role}
						onChange={(next) => patch("admins", { role: next as PanelDefaults["admins"]["role"] })}
						options={[
							{ value: "standard", label: t("admins.roles.standard", "Standard") },
							{ value: "sudo", label: t("admins.roles.sudo", "Sudo") },
						]}
					/>
					<ChoiceSelect
						label={t("defaults.admins.trafficMode", "Traffic limit mode")}
						value={a.traffic_limit_mode}
						onChange={(next) => patch("admins", { traffic_limit_mode: next as PanelDefaults["admins"]["traffic_limit_mode"] })}
						options={[
							{ value: "used_traffic", label: t("defaults.admins.usedTraffic", "Used traffic") },
							{ value: "created_traffic", label: t("defaults.admins.createdTraffic", "Created traffic") },
						]}
					/>
					<NumInput label={t("defaults.admins.usersLimit", "Users limit")} integer value={a.users_limit} onChange={(next) => patch("admins", { users_limit: next })} />
					<NumInput label={t("defaults.admins.dataLimit", "Data limit")} unit="GB" value={a.data_limit_gb} onChange={(next) => patch("admins", { data_limit_gb: next })} />
					<NumInput label={t("defaults.admins.expireDays", "Expires after")} unit={t("defaults.days", "days")} integer value={a.expire_days} onChange={(next) => patch("admins", { expire_days: next })} />
					<TriSelect label={t("defaults.admins.serviceLimits", "Per-service limits")} value={a.use_service_traffic_limits} onChange={(next) => patch("admins", { use_service_traffic_limits: next })} />
					<TriSelect label={t("defaults.admins.showTraffic", "Show user traffic")} value={a.show_user_traffic} onChange={(next) => patch("admins", { show_user_traffic: next })} />
					<TriSelect label={t("defaults.admins.require2fa", "Require 2FA")} value={a.require_2fa} onChange={(next) => patch("admins", { require_2fa: next })} />
					<ChoiceSelect
						label={t("defaults.group", "Group")}
						value={a.group_id ? String(a.group_id) : null}
						onChange={(next) => patch("admins", { group_id: next ? Number(next) : null })}
						options={(adminGroups.data ?? []).map((group) => ({ value: String(group.id), label: group.name }))}
					/>
					<FormField label={t("defaults.tags", "Tags")} description={t("defaults.tagsHint", "Separate with commas")}>
						<Input value={tagsToText(a.tags)} onChange={(event) => patch("admins", { tags: textToTags(event.target.value) })} />
					</FormField>
				</div>
				<MultiPick
					label={t("defaults.admins.services", "Services")}
					hint={t("defaults.admins.servicesHint", "Services assigned to a new admin")}
					items={serviceItems}
					value={a.service_ids}
					onChange={(next) => patch("admins", { service_ids: next })}
				/>
				<div className="flex flex-col gap-3 rounded-lg border p-3">
					<div className="flex flex-col gap-2 md:flex-row md:items-center md:justify-between">
						<p className="text-sm font-medium">{t("defaults.admins.permissions", "Default permissions")}</p>
						<div className="flex gap-2">
							{(["standard", "sudo"] as const).map((role) => (
								<Button
									key={role}
									type="button"
									size="sm"
									variant={permRole === role ? "default" : "outline"}
									onClick={() => setPermRole(role)}
								>
									{t(`admins.roles.${role}`, role)}
								</Button>
							))}
						</div>
					</div>
					<ToggleRow
						title={t("defaults.admins.customPermissions", "Use custom permissions for this role")}
						hint={t("defaults.admins.customPermissionsHint", "Off means the built-in template for the role.")}
						checked={Boolean(customPerms)}
						onChange={(next) =>
							setRolePerms(
								next ? getDefaultPermissionsForRole(permRole === "sudo" ? AdminRole.Sudo : AdminRole.Standard) : null,
							)
						}
					/>
					{customPerms ? (
						<RolePermissions key={permRole} role={permRole} value={customPerms} onChange={(next) => setRolePerms(next)} />
					) : null}
				</div>
			</SettingsCard>

			<SettingsCard
				title={t("defaults.nodes.title", "New nodes")}
				description={t("defaults.nodes.description", "Used by Add node and by the API when a field is omitted.")}
			>
				<div className="grid gap-3 md:grid-cols-4">
					<NumInput label={t("defaults.nodes.port", "Port")} integer value={draft.nodes.port} onChange={(next) => patch("nodes", { port: next })} />
					<NumInput label={t("defaults.nodes.apiPort", "API port")} integer value={draft.nodes.api_port} onChange={(next) => patch("nodes", { api_port: next })} />
					<NumInput label={t("defaults.nodes.coefficient", "Usage coefficient")} step={0.1} value={draft.nodes.usage_coefficient} onChange={(next) => patch("nodes", { usage_coefficient: next })} />
					<NumInput label={t("defaults.nodes.dataLimit", "Data limit")} unit="GB" value={draft.nodes.data_limit_gb} onChange={(next) => patch("nodes", { data_limit_gb: next })} />
				</div>
				<TextInput label={t("defaults.nodes.note", "Note")} value={draft.nodes.note} onChange={(next) => patch("nodes", { note: next })} />
			</SettingsCard>

			<SettingsCard
				title={t("defaults.hosts.title", "New hosts")}
				description={t(
					"defaults.hosts.description",
					"Pre-filled in the host form when you add a host. Hosts are saved as a whole list, so the API does not fill them.",
				)}
			>
				<div className="grid gap-3 md:grid-cols-3">
					<NumInput label={t("defaults.hosts.port", "Port")} integer value={draft.hosts.port} onChange={(next) => patch("hosts", { port: next })} />
					<ChoiceSelect
						label={t("defaults.hosts.security", "Security")}
						value={draft.hosts.security}
						onChange={(next) => patch("hosts", { security: next })}
						options={[
							{ value: "inbound_default", label: "inbound_default" },
							{ value: "none", label: "none" },
							{ value: "tls", label: "tls" },
						]}
					/>
					<TextInput label="ALPN" value={draft.hosts.alpn} onChange={(next) => patch("hosts", { alpn: next })} />
					<TextInput label={t("defaults.hosts.fingerprint", "Fingerprint")} value={draft.hosts.fingerprint} onChange={(next) => patch("hosts", { fingerprint: next })} />
					<TextInput label="SNI" value={draft.hosts.sni} onChange={(next) => patch("hosts", { sni: next })} />
					<TextInput label={t("defaults.hosts.host", "Host")} value={draft.hosts.host} onChange={(next) => patch("hosts", { host: next })} />
					<TextInput label={t("defaults.hosts.path", "Path")} value={draft.hosts.path} onChange={(next) => patch("hosts", { path: next })} />
					<TriSelect label={t("defaults.hosts.allowInsecure", "Allow insecure")} value={draft.hosts.allowinsecure} onChange={(next) => patch("hosts", { allowinsecure: next })} />
					<TriSelect label="Mux" value={draft.hosts.mux_enable} onChange={(next) => patch("hosts", { mux_enable: next })} />
				</div>
			</SettingsCard>

			<SettingsCard
				title={t("defaults.services.title", "New services")}
				description={t("defaults.services.description", "Used by Create service and by the API when a field is omitted.")}
			>
				<div className="grid gap-3 md:grid-cols-3">
					<NumInput label={t("defaults.services.coefficient", "Usage coefficient")} step={0.1} value={draft.services.usage_coefficient} onChange={(next) => patch("services", { usage_coefficient: next })} />
				</div>
				<MultiPick label={t("defaults.services.hosts", "Hosts")} items={hostItems} value={draft.services.host_ids} onChange={(next) => patch("services", { host_ids: next })} />
				<MultiPick label={t("defaults.services.admins", "Admins")} items={adminItems} value={draft.services.admin_ids} onChange={(next) => patch("services", { admin_ids: next })} />
			</SettingsCard>
		</div>
	);
};

export default DefaultsSettings;
