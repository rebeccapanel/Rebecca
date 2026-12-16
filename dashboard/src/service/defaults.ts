import { useQuery } from "@tanstack/react-query";
import { fetch } from "service/http";
import type { AdminPermissions } from "types/Admin";

export type UserDefaults = {
	service_ids: number[];
	data_limit_gb: number | null;
	expire_days: number | null;
	status: "active" | "on_hold" | null;
	on_hold_expire_days: number | null;
	data_limit_reset_strategy: string | null;
	ip_limit: number | null;
	speed_limit_mbps: number | null;
	flow: string | null;
	note: string | null;
	group_id: number | null;
	tags: string[];
	generate_username: boolean;
};

export type AdminDefaults = {
	role: "standard" | "reseller" | "sudo" | null;
	permissions_by_role: Record<string, AdminPermissions> | null;
	traffic_limit_mode: "used_traffic" | "created_traffic" | null;
	use_service_traffic_limits: boolean | null;
	show_user_traffic: boolean | null;
	users_limit: number | null;
	data_limit_gb: number | null;
	expire_days: number | null;
	service_ids: number[];
	require_2fa: boolean | null;
	group_id: number | null;
	tags: string[];
};

export type NodeDefaults = {
	port: number | null;
	api_port: number | null;
	usage_coefficient: number | null;
	data_limit_gb: number | null;
	note: string | null;
};

export type HostDefaults = {
	port: number | null;
	security: string | null;
	alpn: string | null;
	fingerprint: string | null;
	sni: string | null;
	host: string | null;
	path: string | null;
	allowinsecure: boolean | null;
	mux_enable: boolean | null;
};

export type ServiceDefaults = {
	usage_coefficient: number | null;
	host_ids: number[];
	admin_ids: number[];
};

export type PanelDefaults = {
	users: UserDefaults;
	admins: AdminDefaults;
	nodes: NodeDefaults;
	hosts: HostDefaults;
	services: ServiceDefaults;
	extra?: Record<string, unknown>;
};

export type UserSuggestion = {
	service_id: number | null;
	data_limit_gb?: number;
	expire_days?: number;
	status?: "active" | "on_hold";
	on_hold_expire_days?: number;
	data_limit_reset_strategy?: string;
	ip_limit?: number;
	speed_limit_mbps?: number;
	flow?: string;
	note?: string;
	group_id?: number;
	tags?: string[];
	generate_username: boolean;
};

export type EffectiveDefaults = {
	users: UserSuggestion;
	admins?: Partial<AdminDefaults>;
	nodes?: Partial<NodeDefaults>;
	hosts?: Partial<HostDefaults>;
	services?: Partial<ServiceDefaults>;
};

export const emptyDefaults = (): PanelDefaults => ({
	users: {
		service_ids: [],
		data_limit_gb: null,
		expire_days: null,
		status: null,
		on_hold_expire_days: null,
		data_limit_reset_strategy: null,
		ip_limit: null,
		speed_limit_mbps: null,
		flow: null,
		note: null,
		group_id: null,
		tags: [],
		generate_username: false,
	},
	admins: {
		role: null,
		permissions_by_role: null,
		traffic_limit_mode: null,
		use_service_traffic_limits: null,
		show_user_traffic: null,
		users_limit: null,
		data_limit_gb: null,
		expire_days: null,
		service_ids: [],
		require_2fa: null,
		group_id: null,
		tags: [],
	},
	nodes: { port: null, api_port: null, usage_coefficient: null, data_limit_gb: null, note: null },
	hosts: {
		port: null,
		security: null,
		alpn: null,
		fingerprint: null,
		sni: null,
		host: null,
		path: null,
		allowinsecure: null,
		mux_enable: null,
	},
	services: { usage_coefficient: null, host_ids: [], admin_ids: [] },
});

export const normalizeDefaults = (raw: Partial<PanelDefaults> | undefined): PanelDefaults => {
	const base = emptyDefaults();
	if (!raw) return base;
	return {
		users: { ...base.users, ...(raw.users ?? {}), service_ids: raw.users?.service_ids ?? [], tags: raw.users?.tags ?? [] },
		admins: {
			...base.admins,
			...(raw.admins ?? {}),
			service_ids: raw.admins?.service_ids ?? [],
			tags: raw.admins?.tags ?? [],
		},
		nodes: { ...base.nodes, ...(raw.nodes ?? {}) },
		hosts: { ...base.hosts, ...(raw.hosts ?? {}) },
		services: {
			...base.services,
			...(raw.services ?? {}),
			host_ids: raw.services?.host_ids ?? [],
			admin_ids: raw.services?.admin_ids ?? [],
		},
		extra: raw.extra,
	};
};

export const defaultsKeys = {
	full: ["panel-defaults"] as const,
	effective: ["panel-defaults-effective"] as const,
};

export const fetchDefaults = () =>
	fetch<PanelDefaults>("/settings/defaults").then(normalizeDefaults);

export const saveDefaults = (payload: PanelDefaults) =>
	fetch<PanelDefaults>("/settings/defaults", { method: "PUT", body: payload }).then(normalizeDefaults);

export const fetchEffectiveDefaults = () =>
	fetch<EffectiveDefaults>("/settings/defaults/effective");

export const useEffectiveDefaults = (enabled = true) =>
	useQuery({
		queryKey: defaultsKeys.effective,
		queryFn: fetchEffectiveDefaults,
		enabled,
		staleTime: 30_000,
		retry: false,
	});
