import { describe, expect, it } from "vitest";
import {
	buildInboundPayload,
	cloneHostData,
	EMPTY_HOST_DATA,
	formatHostForApi,
	mapHostsToState,
	parseHostEditorJSON,
	rotationValue,
	switchHostInbound,
	enableVisionMux,
	legacyOverrideFields,
} from "./hostEditorData";

const inbound = {
	label: "A",
	value: "A",
	protocol: "vless",
	network: "xhttp",
	tls: "reality",
	sids: ["", "ac"],
};
const wire = {
	...formatHostForApi(EMPTY_HOST_DATA, inbound),
	id: 10,
	remark: "host A",
	address: "one.example",
	address_options: ["two.example", "three.example"],
	sni_options: ["example.org"],
	host_options: ["proxy.example"],
	client_settings: {
		realitySettings: { shortId: "" },
		xhttpSettings: { scMinPostsIntervalMs: 0 },
		sockopt: { tcpFastOpen: false },
	},
};

describe("host edit and clone", () => {
	it("preserves rotation arrays and explicit client values through form, clone and JSON", () => {
		const [host] = mapHostsToState({ A: [wire] });
		expect(rotationValue(host.data, "address")).toBe("one.example, two.example, three.example");
		expect(formatHostForApi(host.data, inbound)).toEqual(wire);
		const clone = { ...cloneHostData(host.data), id: null };
		const { data } = parseHostEditorJSON(JSON.stringify({ ...wire, remark: "copy" }), clone, "invalid mask");
		expect(formatHostForApi(data, inbound)).toEqual({ ...wire, id: null, remark: "copy" });
	});
	it("clears overrides without pinning the current inbound value", () => {
		const [host] = mapHostsToState({
			A: [{ ...wire, path: "/override", host: "changed.example", port: 444 }],
		});
		const { data } = parseHostEditorJSON(
			'{"path":null,"port":null,"host":null,"host_options":[]}',
			host.data,
			"mask",
		);
		for (const port of [443, 8443]) {
			expect(formatHostForApi(data, { ...inbound, path: "/changed", port })).toMatchObject({
				port: null,
				path: null,
				host: null,
				host_options: [],
			});
		}
	});
	it("keeps other stored hosts intact when the API replaces an inbound", () => {
		const sibling = { ...wire, id: 11, remark: "sibling", allowinsecure: null, client_settings: null };
		const hosts = mapHostsToState({ A: [wire, sibling] });
		hosts[0].data.remark = "new remark";
		hosts[1].data.remark = "uncommitted";
		hosts[1].inboundTag = "B";
		expect(buildInboundPayload(hosts, ["A"], [inbound], hosts[0].uid).A).toEqual([
			{ ...wire, remark: "new remark" },
			sibling,
		]);
	});
	it("does not crash the full editor on malformed client JSON", () => {
		expect(
			formatHostForApi({ ...EMPTY_HOST_DATA, client_settings: "{" }, inbound).client_settings,
		).toBeNull();
		for (const value of [
			'{"address":123}',
			'{"client_settings":[]}',
			'{"mux_enable":"false"}',
			'{"tags":"a"}',
		]) {
			expect(() => parseHostEditorJSON(value, EMPTY_HOST_DATA, "mask")).toThrow();
		}
	});
});

describe("changing inbound and applying defaults", () => {
	it("removes obsolete overrides on WS/TLS to gRPC/REALITY, keeping compatible fields", () => {
		const source = {
			...EMPTY_HOST_DATA,
			path: "/ws",
			host: "authority.example",
			sni: "old.example",
			security: "tls",
			alpn: "h2,h3",
			fingerprint: "unsafe",
			client_settings:
				'{"wsSettings":{"ed":1},"tlsSettings":{"minVersion":"1.3"},"sockopt":{"tcpFastOpen":false}}',
		};
		const previous = { ...inbound, network: "ws", tls: "tls", value: "B" };
		const next = switchHostInbound(source, { ...inbound, network: "grpc", sni: ["new.example"] }, previous);
		expect(next).toMatchObject({
			path: "",
			host: "authority.example",
			sni: "",
			security: "inbound_default",
			alpn: "",
			fingerprint: "",
		});
		expect(JSON.parse(next.client_settings)).toEqual({ sockopt: { tcpFastOpen: false } });
		expect(source.path).toBe("/ws");
	});
	it("leaves legacy Vision disabled and initializes UDP only for a deliberate activation", () => {
		const vision = { ...inbound, flow: "xtls-rprx-vision" };
		const source = { ...EMPTY_HOST_DATA, mux_enable: true };
		expect(formatHostForApi(source, vision).client_settings).toEqual({});
		const initialized = switchHostInbound(source, vision);
		expect(JSON.parse(initialized.client_settings)).toEqual({
			mux: { maxInnerConns: 0, xudpMaxInnerConns: 8 },
		});
		expect(JSON.parse(enableVisionMux('{"mux":{"concurrency":5,"xudpConcurrency":4}}'))).toEqual({
			mux: { maxInnerConns: 0, xudpMaxInnerConns: 4 },
		});
	});
	it("offers clearing old gRPC service and mKCP seed overrides without losing gRPC authority", () => {
		const old = { ...EMPTY_HOST_DATA, path: "/legacy", host: "authority", host_options: "backup" };
		expect(legacyOverrideFields(old, { ...inbound, network: "grpc" })).toEqual(["path"]);
		expect(legacyOverrideFields(old, { ...inbound, network: "mkcp" })).toEqual([
			"path",
			"host",
			"host_options",
		]);
		expect(legacyOverrideFields(old, { ...inbound, network: "ws" })).toEqual([]);
	});
	it("does not echo unrelated response properties on sibling writes", () => {
		const row = { ...wire, extra_response_field: "ignore" };
		const hosts = mapHostsToState({ A: [row] });
		expect(buildInboundPayload(hosts, ["A"], [inbound]).A).toEqual([wire]);
	});
});
