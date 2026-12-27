import { fetch } from "service/http";
import { create } from "zustand";

export type HostsSchema = Record<
	string,
	{
		id?: number | null;
		tags?: string[];
		remark: string;
		address: string;
		dns_primary: string;
		dns_secondary: string;
		address_options?: string[];
		address_selection_mode?: string;
		address_ttl_seconds?: number | null;
		port: number | null;
		path: string | null;
		sni: string | null;
		sni_options?: string[];
		sni_selection_mode?: string;
		sni_ttl_seconds?: number | null;
		host: string | null;
		host_options?: string[];
		host_selection_mode?: string;
		host_ttl_seconds?: number | null;
		mux_enable: boolean | null;
		allowinsecure: boolean | null;
		is_disabled: boolean;
		fragment_setting: string | null;
		noise_setting: string | null;
		finalmask: Record<string, unknown> | null;
		xray_json_template?: Record<string, unknown> | null;
		client_settings?: Record<string, unknown> | null;
		random_user_agent: boolean | null;
		security: string;
		alpn: string;
		fingerprint: string;
		verify_peer_cert_by_name: string;
		pinned_peer_cert_sha256: string;
		host_encryption?: string;
		use_sni_as_host: boolean | null;
	}[]
>;

type HostsStore = {
	loading: boolean;
	ready: boolean;
	isPostLoading: boolean;
	hosts: HostsSchema;
	fetchHosts: () => Promise<void>;
	setHosts: (hosts: Partial<HostsSchema>, snapshot: HostsSchema | null) => Promise<void>;
	setHostStatus: (hostId: number, isDisabled: boolean) => Promise<void>;
};
let hostsFetchSequence = 0;

export const useHosts = create<HostsStore>((set, get) => ({
	loading: false,
	ready: false,
	isPostLoading: false,
	hosts: {},
	async fetchHosts() {
		const requestId = ++hostsFetchSequence;
		set({ loading: true, ready: false });
		try {
			const hosts = await fetch<HostsSchema>("/hosts");
			if (requestId !== hostsFetchSequence) return;
			if (!hosts || typeof hosts !== "object" || Array.isArray(hosts) ||
				!Object.values(hosts).every(Array.isArray)) {
				throw new Error("Invalid hosts response");
			}
			set({ hosts, ready: true });
		} catch (error) {
			if (requestId !== hostsFetchSequence) return;
			console.error("Failed to fetch hosts:", error);
			// Keep the last snapshot visible, but never replace an inbound from it.
		} finally {
			if (requestId === hostsFetchSequence) {
				set({ loading: false });
			}
		}
	},
	setHosts: async (body, snapshot) => {
		const state = get();
		if (!state.ready || state.loading || state.isPostLoading || snapshot !== state.hosts) {
			throw new Error("Refresh hosts before saving changes.");
		}
		set({ isPostLoading: true });
		// Inbound tags are arbitrary keys. ofetch cannot infer JSON for a
		// null-prototype map or an object with a tag named "constructor".
		return fetch<void>("/hosts", {
			method: "PUT",
			body: JSON.stringify(body),
			headers: { "Content-Type": "application/json" },
		}).finally(() => {
			set({ isPostLoading: false });
		});
	},
	setHostStatus: (hostId, isDisabled) => {
		set({ isPostLoading: true });
		return fetch(`/hosts/${hostId}/status`, {
			method: "PUT",
			body: { is_disabled: isDisabled },
		}).finally(() => {
			set({ isPostLoading: false });
		});
	},
}));

export const clearHostsCache = () => {
	hostsFetchSequence += 1;
	useHosts.setState({
		loading: false,
		ready: false,
		isPostLoading: false,
		hosts: {},
	});
};
