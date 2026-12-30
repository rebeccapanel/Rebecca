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
	withoutHostTLS,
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
	it.each([
		["vless", "mlkem768x25519plus.native.1rtt.AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"],
		["shadowsocks", "aes-256-gcm"],
	])("round-trips and clears the %s client encryption override", (protocol, value) => {
		const option = { ...inbound, protocol };
		const [host] = mapHostsToState({ A: [{ ...wire, host_encryption: value }] });
		const unchanged = formatHostForApi({ ...host.data, remark: "renamed" }, option);
		expect(unchanged).not.toHaveProperty("host_encryption");
		expect(unchanged.client_settings).toEqual(wire.client_settings);
		const settings = { ...wire.client_settings, clientEncryption: value };
		const edited = parseHostEditorJSON(JSON.stringify({ client_settings: settings }), host.data, "mask");
		expect(formatHostForApi(edited.data, option).client_settings).toEqual(settings);
		const cleared = parseHostEditorJSON(JSON.stringify({ client_settings: wire.client_settings }), edited.data, "mask");
		expect(formatHostForApi(cleared.data, option).client_settings).toEqual(wire.client_settings);
		expect(cleared.data.host_encryption).toBe(value);
		const moved = switchHostInbound(edited.data, { ...option, value: "B" }, option);
		expect(JSON.parse(moved.client_settings)).not.toHaveProperty("clientEncryption");
	});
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
	it("keeps TLS in the draft until plaintext is saved and preserves sibling settings", () => {
		const tls = { ...inbound, tls: "tls" };
		const row = {
			...wire,
			security: "tls",
			alpn: "h2",
			fingerprint: "chrome",
			pinned_peer_cert_sha256: "ab".repeat(32),
			verify_peer_cert_by_name: "one.example",
			use_sni_as_host: true,
			allowinsecure: true,
			client_settings: { tlsSettings: { minVersion: "1.2" }, sockopt: { tcpFastOpen: false } },
		};
		const [host] = mapHostsToState({ A: [row] });
		const save = () => buildInboundPayload([host], ["A"], [tls], host.uid).A?.[0];
		host.data.security = "force_none";
		expect(save()).toMatchObject({
			security: "force_none", alpn: "", fingerprint: "", pinned_peer_cert_sha256: "",
			verify_peer_cert_by_name: "", use_sni_as_host: false, allowinsecure: false,
		});
		expect(save()?.client_settings).toEqual({ sockopt: { tcpFastOpen: false } });
		host.data.security = "inbound_default";
		expect(save()).toEqual({ ...row, security: "inbound_default" });
		host.data.security = "tls";
		expect(save()).toEqual(row);
		host.data.security = "inbound_default";
		const plain = { ...tls, tls: "none" };
		expect(buildInboundPayload([host], ["A"], [plain], host.uid).A?.[0].client_settings)
			.toEqual({ sockopt: { tcpFastOpen: false } });
	});
	it("offers a selective reset after an inbound changes from plaintext to REALITY", () => {
		const settings = { ...wire.client_settings, tlsSettings: { minVersion: "1.2" } };
		const old = { ...EMPTY_HOST_DATA, security: "force_none", allowinsecure: true, client_settings: JSON.stringify(settings) };
		expect(legacyOverrideFields(old, inbound)).toEqual(["security", "allowinsecure", "client_settings"]);
		expect(JSON.parse(withoutHostTLS(old.client_settings))).toEqual(wire.client_settings);
		expect(legacyOverrideFields({ ...EMPTY_HOST_DATA, security: "none" }, inbound)).toEqual([]);
		expect(legacyOverrideFields(old, { ...inbound, tls: "tls" })).toEqual([]);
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

it("retains route choices between VLESS inbounds and clears them for VMess", () => {
	const data = { ...EMPTY_HOST_DATA, client_settings: '{"vlessRoutes":[{"id":0}]}' };
	const next = switchHostInbound(data, { ...inbound, value: "B" }, inbound);
	expect(JSON.parse(next.client_settings).vlessRoutes).toEqual([{id:0}]);
	const vmess = switchHostInbound(data, { ...inbound, value: "C", protocol: "vmess" }, inbound);
	expect(JSON.parse(vmess.client_settings).vlessRoutes).toBeUndefined();
});

it("copies the Xray template on clone without overwriting existing hosts", () => {
	const template = { dns: { servers: ["1.1.1.1"] } };
	const [source] = mapHostsToState({ A: [{ ...wire, xray_json_template: template }] });
	const data = { ...cloneHostData(source.data), id: null };
	const copy = { ...source, uid: "copy", data, original: cloneHostData(data), stored: undefined };
	const rows = buildInboundPayload([source, copy], ["A"], [inbound], copy.uid).A!;
	expect(rows[1].xray_json_template).toEqual(template);
	expect(rows[1].xray_json_template).not.toBe(template);
	expect(rows[0]).not.toHaveProperty("xray_json_template");
	expect(formatHostForApi(source.data, inbound)).not.toHaveProperty("xray_json_template");
	expect(formatHostForApi(EMPTY_HOST_DATA, inbound)).not.toHaveProperty("xray_json_template");
});
