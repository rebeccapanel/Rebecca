import { afterEach, describe, expect, it, vi } from "vitest";

vi.mock("service/http", () => ({ fetch: vi.fn() }));

import { fetch as apiFetch } from "service/http";

import { useHosts } from "./HostsContext";
import { buildInboundPayload } from "../utils/hostEditorData";

type PendingRequest = { resolve: (value: unknown) => void };

describe("fetchHosts", () => {
	it("sends a JSON body for arbitrary inbound tags on save", async () => {
		vi.mocked(apiFetch).mockResolvedValueOnce(undefined);
		const tags = ["ws", "__proto__", "constructor", "buffer"];
		useHosts.setState({ ready: true });
		await useHosts.getState().setHosts(buildInboundPayload([], tags, []), useHosts.getState().hosts);
		expect(apiFetch).toHaveBeenCalledWith("/hosts", {
			method: "PUT",
			headers: { "Content-Type": "application/json" },
			body: JSON.stringify(Object.fromEntries(tags.map((tag) => [tag, []]))),
		});
	});

	afterEach(() => {
		vi.clearAllMocks();
		useHosts.setState({ loading: false, ready: false, hosts: {} });
	});

	it("keeps the newest hosts response when requests finish out of order", async () => {
		const pending: PendingRequest[] = [];
		vi.mocked(apiFetch).mockImplementation(
			() =>
				new Promise((resolve) => {
					pending.push({ resolve });
				}),
		);

		const first = useHosts.getState().fetchHosts();
		const second = useHosts.getState().fetchHosts();

		pending[1].resolve({ fresh: [] });
		await second;
		pending[0].resolve({ stale: [] });
		await first;

		expect(useHosts.getState().hosts).toEqual({ fresh: [] });
		expect(useHosts.getState().loading).toBe(false);
	});

	it("blocks replacements until a successful refresh and rejects stale snapshots", async () => {
		const { fetchHosts, setHosts } = useHosts.getState();
		const snapshot = { A: [] };
		useHosts.setState({ hosts: snapshot, ready: false });
		await expect(setHosts({}, snapshot)).rejects.toThrow();
		useHosts.setState({ ready: true });
		vi.mocked(apiFetch).mockRejectedValueOnce(new Error("offline"));
		const pending = fetchHosts();
		await expect(setHosts({}, snapshot)).rejects.toThrow();
		await pending;
		expect(useHosts.getState().hosts).toBe(snapshot);
		await expect(setHosts({}, snapshot)).rejects.toThrow();
		vi.mocked(apiFetch).mockResolvedValueOnce({});
		await fetchHosts();
		await expect(setHosts({}, snapshot)).rejects.toThrow();
		expect(apiFetch).toHaveBeenCalledTimes(2);
		vi.mocked(apiFetch).mockResolvedValueOnce(undefined);
		await setHosts({}, useHosts.getState().hosts);
	});
});
