import { findOutboundAddress } from "./outboundAddress";
import { describe, expect, it } from "vitest";
import {
	buildOutboundJson,
	defaultValues,
	mapJsonToFormValues,
	type OutboundData,
} from "./outboundForm";
import { applyOptions, optionGroups } from "./outboundOptions";
import { transportWarning, validateOutbound } from "./outboundValidation";

const endpoint = {
	address: "localhost",
	port: 443,
	level: 2,
	email: "a@b.test",
};
const id = "b3a17f44-3ab5-42ef-aa81-73fe4801bbd3";
const credentials = { user: "a", pass: "p" };
const example: Record<string, OutboundData> = {
	vless: {
		...endpoint,
		id,
		encryption: "none",
		reverse: { tag: "r", sniffing: { enabled: true } },
		multiplex: { maxInnerConns: 0, xudpMaxInnerConns: 6, maxReuseTimes: 20 },
	},
	vmess: { ...endpoint, id, security: "auto", experiments: "test" },
	trojan: { ...endpoint, password: "p" },
	shadowsocks: { ...endpoint, password: "p", method: "aes-128-gcm" },
	http: { ...endpoint, ...credentials, headers: { Key: "v" } },
	socks: { ...endpoint, ...credentials },
	loopback: { inboundTag: "in", sniffing: { enabled: true } },
	freedom: { redirect: "localhost:1234", firewall: [{ action: "block" }] },
	direct: { userLevel: 1 },
	block: { response: { type: "http" } },
	blackhole: { response: { type: "none" } },
	dns: {
		rewriteAddress: "localhost",
		rewritePort: 1234,
		rewriteNetwork: "tcp",
		rules: [{ action: "drop" }],
	},
	masque: { address: "localhost", port: 443, remoteDNS: ["1.1.1.1"] },
	hysteria: { address: "localhost", port: 443, version: 2 },
	wireguard: {
		secretKey: "test",
		peers: [
			{
				level: 0,
				email: "peer",
				publicKey: "key",
				endpoint: "localhost:80",
				custom: 123,
			},
		],
	},
};
describe("outbound editor", () => {
	for (const [protocol, settings] of Object.entries(example))
		it(`preserves ${protocol} on tag change`, () => {
			const original = {
				tag: "old",
				protocol,
				settings,
				targetStrategy: "UseIP",
				custom: { a: true },
				streamSettings: {
					method: protocol === "masque" ? "masque" : "raw",
					sockopt: { tcpFastOpen: 15, interface: "eth0" },
					finalmask: { tcp: [{ type: "fragment" }] },
				},
			};
			const form = mapJsonToFormValues(original);
			expect(
				buildOutboundJson({ ...form, tag: "new" }, original),
			).toStrictEqual({ ...original, tag: "new" });
			if (settings.address === "localhost" && protocol !== "dns") {
				expect(form.address).toBe("localhost");
				expect(
					buildOutboundJson({ ...form, port: 8443 }, original).settings,
				).toEqual({ ...settings, port: 8443 });
			}
		});
	it("edits legacy lists without replacing other entries", () => {
		const original = {
			tag: "t",
			protocol: "http",
			settings: {
				servers: [
					{ ...endpoint, users: [credentials, { user: "b" }] },
					endpoint,
				],
			},
		};
		const form = mapJsonToFormValues(original);
		const changed = buildOutboundJson({ ...form, user: "new" }, original);
		expect(changed.settings.servers).toEqual([
			{ ...endpoint, users: [{ user: "new", pass: "p" }, { user: "b" }] },
			endpoint,
		]);
		expect(original.settings.servers[0]).toMatchObject({
			users: [credentials, { user: "b" }],
		});
	});
	it("edits DNS rewrite fields without masking them", () => {
		const original = { tag: "t", protocol: "dns", settings: example.dns };
		const form = mapJsonToFormValues(original);
		expect(form.dnsPort).toBe(1234);
		expect(
			buildOutboundJson({ ...form, dnsAddress: "::1" }, original).settings,
		).toEqual({ ...example.dns, rewriteAddress: "::1" });
	});
	it("uses the active REALITY alias and retains zero pool sizes", () => {
		const original = {
			tag: "t",
			protocol: "vless",
			settings: example.vless,
			streamSettings: {
				method: "raw",
				security: "reality",
				realitySettings: { password: "a", show: true },
			},
		};
		const form = mapJsonToFormValues(original);
		expect(form.realityPublicKey).toBe("a");
		expect(form.muxConcurrency).toBe(0);
		const updated = buildOutboundJson(
			{ ...form, muxXudpConcurrency: 4, realityPublicKey: "b" },
			original,
		);
		expect(updated.streamSettings.realitySettings).toEqual({
			password: "b",
			show: true,
		});
		expect(updated.settings.multiplex).toEqual({
			...example.vless.multiplex,
			xudpMaxInnerConns: 4,
		});
		expect(
			buildOutboundJson({ ...form, muxEnabled: false }, original).settings
				.multiplex,
		).toBeUndefined();
	});
	it("creates typed advanced fields without mutating the source", () => {
		const form = {
			...defaultValues,
			tag: "t",
			address: "localhost",
			id,
			network: "xhttp" as const,
			muxEnabled: true,
			sockoptEnabled: true,
		};
		const groups = optionGroups(form, {});
		const out = applyOptions(buildOutboundJson(form), groups, {
			"settings.multiplex.maxReuseTimes": "9",
			"streamSettings.sockopt.mark": "10",
			"streamSettings.xhttpSettings.headers": '{"X":"1"}',
			"streamSettings.finalmask.tcp": '[{"type":"fragment"}]',
		});
		validateOutbound(out);
		expect(out.settings.multiplex.maxReuseTimes).toBe(9);
		expect(out.streamSettings.sockopt.mark).toBe(10);
		expect(out.streamSettings.xhttpSettings.headers).toEqual({ X: "1" });
		expect(() =>
			applyOptions(out, groups, { "streamSettings.finalmask.tcp": "{}" }),
		).toThrow();
	});
	it("detects incompatible combinations", () => {
		for (const out of [
			{ protocol: "dns", settings: { rules: [{ action: "unknown" }] } },
			{
				protocol: "freedom",
				settings: { firewall: [{ action: "allow", delay: 1 }] },
			},
			{
				protocol: "masque",
				settings: example.masque,
				streamSettings: {
					network: "masque",
					masqueSettings: { user: "a", warp: {} },
				},
			},
			{
				protocol: "vless",
				settings: example.vless,
				streamSettings: { method: "xdrive" },
			},
			{
				protocol: "vmess",
				settings: { ...example.vmess, multiplex: { maxInnerConns: -1 } },
			},
		])
			expect(() => validateOutbound({ tag: "test", ...out })).toThrow();
	});
	it("warns about public plaintext without rewriting legacy connections", () => {
		const out = { protocol: "trojan", settings: example.trojan };
		expect(transportWarning(out)).toBeUndefined();
		expect(
			transportWarning({
				...out,
				settings: { servers: [{ address: "8.8.8.8" }] },
			}),
		).toContain("TLS");
	});
});

it("edits the effective XHTTP extra object and accepts ranges", () => {
	const original = {
		tag: "t",
		protocol: "vmess",
		settings: example.vmess,
		streamSettings: {
			method: "splithttp",
			splithttpSettings: {
				host: "local",
				extra: { xmux: { maxConnections: "2-5" }, noSSEHeader: true },
			},
		},
	};
	const form = mapJsonToFormValues(original);
	expect(form.xhttpXmuxMaxConnections).toBe("2-5");
	const out = buildOutboundJson(
		{ ...form, xhttpXmuxMaxConnections: "4-6" },
		original,
	);
	expect(out.streamSettings.splithttpSettings.extra).toEqual({
		xmux: { maxConnections: "4-6" },
		noSSEHeader: true,
	});
});

it("lists endpoints for address-based tests with both layouts", () => {
	for (const protocol of [
		"vmess",
		"vless",
		"trojan",
		"shadowsocks",
		"http",
		"socks",
		"masque",
		"hysteria",
	]) {
		expect(
			findOutboundAddress({ protocol, settings: example[protocol] }),
		).toEqual(["localhost:443"]);
	}
	expect(
		findOutboundAddress({ protocol: "dns", settings: example.dns }),
	).toEqual(["localhost:1234"]);
	expect(
		findOutboundAddress({
			protocol: "http",
			settings: { servers: [endpoint, { address: "::1", port: 80 }] },
		}),
	).toEqual(["localhost:443", "[::1]:80"]);
});
