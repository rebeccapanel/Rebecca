import { describe, expect, it } from "vitest";

import {
	finalMaskValidationError,
	getFinalMaskCapabilities,
	hostFinalMaskValue,
	sanitizeFinalMask,
} from "./finalmask";

describe("FinalMask host compatibility", () => {
	it.each([
		"openvpn",
		"wireguard",
		"pptp",
		"l2tp",
		"ikev2",
		"anyconnect",
		"http",
		"socks",
	])("hides FinalMask for %s inbounds", (protocol) => {
		expect(
			getFinalMaskCapabilities({ protocol, network: "tcp" }).supported,
		).toBe(false);
	});

	it("selects the socket family used by the inbound transport", () => {
		expect(
			getFinalMaskCapabilities({ protocol: "vless", network: "raw" }),
		).toMatchObject({
			tcp: true,
			udp: false,
			quic: false,
			mux: true,
		});
		expect(
			getFinalMaskCapabilities({ protocol: "vmess", network: "mkcp" }),
		).toMatchObject({
			tcp: false,
			udp: true,
			quic: false,
		});
		expect(
			getFinalMaskCapabilities({
				protocol: "hysteria",
				network: "hysteria",
			}),
		).toMatchObject({
			tcp: false,
			udp: true,
			quic: true,
			mux: true,
		});
	});

	it("uses UDP and QUIC only for TLS XHTTP with an exclusive h3 ALPN", () => {
		expect(
			getFinalMaskCapabilities({
				protocol: "vless",
				network: "xhttp",
				security: "tls",
				alpn: "h3",
			}),
		).toMatchObject({
			tcp: false,
			udp: true,
			quic: true,
			mux: true,
			allowNegotiatedBrutal: false,
		});
		expect(
			getFinalMaskCapabilities({
				protocol: "vless",
				network: "xhttp",
				security: "tls",
				alpn: "h3,h2",
			}),
		).toMatchObject({ tcp: true, udp: false, quic: false });
		expect(
			getFinalMaskCapabilities({
				protocol: "vless",
				network: "xhttp",
				security: "reality",
				alpn: "h3",
			}),
		).toMatchObject({ tcp: true, udp: false, quic: false });
	});

	it("offers mKCP legacy on UDP and hides XDNS only on QUIC", () => {
		const kcp = getFinalMaskCapabilities({
			protocol: "vless",
			network: "kcp",
		});
		const hysteria = getFinalMaskCapabilities({
			protocol: "hysteria",
			network: "hysteria",
		});
		expect(kcp.udpTypes).toEqual(
			expect.arrayContaining(["mkcp-legacy", "xdns"]),
		);
		expect(hysteria.udpTypes).toContain("mkcp-legacy");
		expect(hysteria.udpTypes).not.toContain("xdns");
		expect(hysteria.allowNegotiatedBrutal).toBe(true);
	});

	it("rejects removed transports and classic Mux conflicts", () => {
		expect(
			getFinalMaskCapabilities({ protocol: "vless", network: "quic" })
				.supported,
		).toBe(false);
		expect(
			getFinalMaskCapabilities({ protocol: "hysteria", network: "raw" })
				.supported,
		).toBe(false);
		expect(
			getFinalMaskCapabilities({
				protocol: "vless",
				network: "raw",
				flow: "xtls-rprx-vision",
			}).mux,
		).toBe(false);
	});

	it("shows both families for Shadowsocks native UDP plus TCP", () => {
		expect(
			getFinalMaskCapabilities({
				protocol: "shadowsocks",
				network: "raw",
			}),
		).toMatchObject({ tcp: true, udp: false, mux: true });
		expect(
			getFinalMaskCapabilities({
				protocol: "shadowsocks",
				network: "raw",
				proxyNetwork: "tcp,udp",
			}),
		).toMatchObject({ tcp: true, udp: true, mux: true });
		expect(
			getFinalMaskCapabilities({
				protocol: "shadowsocks",
				network: "raw",
				proxyNetwork: "udp",
			}),
		).toMatchObject({ tcp: false, udp: true, mux: false });
		expect(
			getFinalMaskCapabilities({
				protocol: "shadowsocks",
				network: "kcp",
				proxyNetwork: "udp",
			}),
		).toMatchObject({
			tcp: false,
			udp: true,
			quic: false,
			udpTypes: expect.arrayContaining(["mkcp-legacy", "xdns"]),
		});
	});
});

describe("FinalMask host values", () => {
	it("converts legacy Fragment and Noise settings once", () => {
		expect(
			hostFinalMaskValue(
				null,
				"3-5,10-20,tlshello,3-6",
				"rand:1-8,5-10&hex:deadbeef,0",
			),
		).toEqual({
			tcp: [
				{
					type: "fragment",
					settings: {
						packets: "tlshello",
						lengths: ["3-5"],
						delays: ["10-20"],
						maxSplit: "3-6",
					},
				},
			],
			udp: [
				{
					type: "noise",
					settings: {
						noise: [
							{ rand: "1-8", delay: "5-10" },
							{ type: "hex", packet: "deadbeef", delay: "0" },
						],
					},
				},
			],
		});
	});

	it("drops hidden layers while preserving compatible settings and order", () => {
		const value = {
			tcp: [{ type: "fragment", settings: { lengths: ["1-2"] } }],
			udp: [
				{ type: "noise", settings: { reset: "30-60", future: true } },
				{ type: "mkcp-legacy", settings: { header: "dns" } },
				{ type: "sudoku", settings: { password: "secret" } },
			],
			quicParams: { congestion: "bbr" },
		};
		expect(
			sanitizeFinalMask(
				value,
				getFinalMaskCapabilities({
					protocol: "hysteria",
					network: "hysteria",
				}),
			),
		).toEqual({
			udp: [
				{ type: "noise", settings: { reset: "30-60", future: true } },
				{ type: "mkcp-legacy", settings: { header: "dns" } },
				{ type: "sudoku", settings: { password: "secret" } },
			],
			quicParams: { congestion: "bbr" },
		});
	});

	it("normalizes Xray's constrained layer positions and UDP-hop conflict", () => {
		const capabilities = getFinalMaskCapabilities({
			protocol: "hysteria",
			network: "hysteria",
		});
		expect(
			sanitizeFinalMask(
				{
					udp: [
						{ type: "sudoku" },
						{ type: "realm" },
						{ type: "xicmp" },
						{ type: "noise" },
					],
					quicParams: {
						congestion: "bbr",
						udpHop: { ports: "20000-30000" },
					},
				},
				capabilities,
			),
		).toEqual({
			udp: [{ type: "realm" }, { type: "noise" }, { type: "sudoku" }],
			quicParams: { congestion: "bbr" },
		});
	});

	it("drops transport-specific fields when their transport is unavailable", () => {
		const value = {
			udp: [
				{
					type: "salamander",
					settings: { password: "mask", packetSize: 1200 },
				},
			],
			quicParams: { congestion: "brutal", brutalDown: "1 mbps" },
		};
		expect(
			sanitizeFinalMask(
				value,
				getFinalMaskCapabilities({
					protocol: "vless",
					network: "xhttp",
					security: "tls",
					alpn: "h3",
				}),
			),
		).toEqual({
			udp: [
				{
					type: "salamander",
					settings: { password: "mask", packetSize: 1200 },
				},
			],
			quicParams: { brutalDown: "1 mbps" },
		});
		expect(
			sanitizeFinalMask(
				value,
				getFinalMaskCapabilities({ protocol: "vless", network: "kcp" }),
			),
		).toEqual({
			udp: [{ type: "salamander", settings: { password: "mask" } }],
		});
	});

	it("keeps TCP Sudoku layers in their configured positions", () => {
		const value = {
			tcp: [{ type: "sudoku" }, { type: "header-custom" }, { type: "sudoku" }],
		};
		expect(
			sanitizeFinalMask(
				value,
				getFinalMaskCapabilities({ protocol: "vless", network: "raw" }),
			),
		).toEqual(value);
		expect(finalMaskValidationError(value)).toBeNull();
	});

	it("canonicalizes stored layer types without dropping settings", () => {
		expect(
			hostFinalMaskValue({
				tcp: [{ type: " SUDOKU ", settings: { future: true } }],
				udp: [{ type: "NoIsE", settings: { reset: 0 } }],
			}),
		).toEqual({
			tcp: [{ type: "sudoku", settings: { future: true } }],
			udp: [{ type: "noise", settings: { reset: 0 } }],
		});
	});

	it("matches server-side required-field validation", () => {
		expect(
			finalMaskValidationError({
				tcp: [{ type: "fragment", settings: {} }],
			}),
		).toContain("length");
		expect(
			finalMaskValidationError({ udp: [{ type: "xdns", settings: {} }] }),
		).toBeNull();
		expect(
			finalMaskValidationError({
				udp: [
					{
						type: "realm",
						settings: {
							url: "realm://token@example.com/id",
							stunServers: ["stun.example.com:3478"],
						},
					},
				],
			}),
		).toBeNull();
	});
});

const layerError = (
	direction: "tcp" | "udp",
	type: string,
	settings: Record<string, unknown>,
) =>
	finalMaskValidationError(
		direction === "tcp"
			? { tcp: [{ type, settings }] }
			: { udp: [{ type, settings }] },
	);

describe("FinalMask structured validation", () => {
	it("accepts every documented packet encoding and Int32Range form", () => {
		expect(
			layerError("tcp", "header-custom", {
				clients: [
					[
						{ packet: [0, 255], delay: "10-0" },
						{ type: "STR", packet: "hello" },
						{ type: "hex", packet: "deadBEEF" },
						{ type: "base64", packet: "AQI=" },
						{ rand: 8, randRange: "255-0" },
					],
				],
				servers: [],
				errors: [],
			}),
		).toBeNull();
	});

	it.each([
		[{ type: "wat", packet: [] }, "type"],
		[{ packet: [256] }, "bytes"],
		[{ type: "hex", packet: "abc" }, "hex"],
		[{ type: "base64", packet: "###=" }, "Base64"],
		[{ packet: [], rand: 1 }, "mutually exclusive"],
		[{ rand: 1, randRange: "0-256" }, "randRange"],
		[{ rand: -1 }, "rand"],
		[{ packet: [], delay: -1 }, "delay"],
	])("rejects invalid TCP packet item %j", (item, message) => {
		expect(layerError("tcp", "header-custom", { clients: [[item]] })).toContain(
			message,
		);
	});

	it("validates Fragment and Sudoku ranges, aliases, tables, and padding", () => {
		expect(
			layerError("tcp", "fragment", {
				packets: "1-3",
				lengths: ["0-10", "5-1"],
				delays: ["10-0"],
				maxSplit: "3-1",
			}),
		).toBeNull();
		expect(
			layerError("tcp", "fragment", { packets: "3-1", lengths: [1] }),
		).toContain("ascending");
		expect(layerError("tcp", "fragment", { lengths: [1, 0] })).toContain(
			"greater than zero",
		);
		expect(
			layerError("udp", "sudoku", {
				ascii: "ENTROPY",
				custom_table: " XX PP VVVV ",
				customTables: ["xpvxvpvv"],
				padding_min: 10,
				padding_max: 20,
			}),
		).toBeNull();
		expect(layerError("udp", "sudoku", { customTable: "xxxpvvvv" })).toContain(
			"2 x",
		);
		expect(
			layerError("udp", "sudoku", { paddingMin: 50, paddingMax: 49 }),
		).toContain("maximum padding");
	});

	it("validates each UDP-specific structured format", () => {
		expect(
			layerError("udp", "mkcp-legacy", { header: "WIREGUARD", value: "x" }),
		).toBeNull();
		expect(
			layerError("udp", "noise", {
				reset: "60-30",
				noise: [{ rand: "1-8", randRange: "0-255", delay: "10-0" }],
			}),
		).toBeNull();
		expect(
			layerError("udp", "salamander", { password: "🔒", packetSize: "1-2048" }),
		).toBeNull();
		expect(
			layerError("udp", "xdns", {
				domains: [{ names: ["mask.example"], types: [16] }],
				resolvers: [{ addrs: ["udp://[2001:4860:4860::8888]:53"] }],
			}),
		).toBeNull();
		expect(layerError("udp", "xdns", { domains: ["mask.example"] })).toContain(
			"object",
		);
		expect(
			layerError("udp", "xicmp", {
				dgram: true,
				ips: ["192.0.2.1", "2001:db8::1"],
			}),
		).toBeNull();
		expect(
			layerError("udp", "xdns", {
				resolvers: [{ addrs: ["quic://dns.example"] }],
			}),
		).toContain("resolver");
		expect(layerError("udp", "xicmp", { ips: ["example.com"] })).toContain(
			"literal",
		);
	});

	it("validates Realm URL, STUN, and current TLS fields", () => {
		expect(
			layerError("udp", "realm", {
				url: "realm+http://token@example.com:443/id",
				stunServers: ["stun.example.com:3478", "[2001:db8::1]:3478"],
				tlsConfig: {
					serverName: "example.com",
					fingerprint: "HelloChrome_106_Shuffle",
					minVersion: "1.2",
					maxVersion: "1.3",
					alpn: ["h2"],
					rejectUnknownSni: true,
				},
			}),
		).toBeNull();
		expect(
			layerError("udp", "realm", {
				url: "realm://token:password@example.com/id",
				stunServers: ["stun.example.com:3478"],
			}),
		).toBeNull();
		expect(
			layerError("udp", "realm", {
				url: "realm://token@example.com/",
				stunServers: ["x:1"],
			}),
		).toContain("URL");
		expect(
			layerError("udp", "realm", {
				url: "realm://token@example.com/id",
				stunServers: ["::1:3478"],
			}),
		).toContain("host:port");
		expect(
			layerError("udp", "realm", {
				url: "realm://token@example.com/id",
				stunServers: ["stun.example.com:3478"],
				tlsConfig: { allowInsecure: true },
			}),
		).toContain("removed");
		expect(
			layerError("udp", "realm", {
				url: "realm://token@example.com/id",
				stunServers: ["stun.example.com:3478"],
				tlsConfig: { fingerprint: "typo" },
			}),
		).toContain("fingerprint");
	});

	it("validates all QUIC parameters and transport-specific brutal mode", () => {
		const params = {
			congestion: "force-brutal",
			bbrProfile: "aggressive",
			debug: true,
			brutalUp: "524.288 kbps",
			brutalDown: "1 mbps",
			udpHop: { ports: "20000-30000,443", interval: "10-5" },
			initStreamReceiveWindow: 16384,
			maxStreamReceiveWindow: 0,
			initConnectionReceiveWindow: 32768,
			maxConnectionReceiveWindow: 65536,
			maxIdleTimeout: 120,
			keepAlivePeriod: 2,
			disablePathMTUDiscovery: false,
			maxIncomingStreams: 8,
		};
		expect(finalMaskValidationError({ quicParams: params })).toBeNull();
		expect(
			finalMaskValidationError({
				quicParams: { udpHop: { ports: "20000", interval: 0 } },
			}),
		).toBeNull();
		expect(
			finalMaskValidationError({ quicParams: { udpHop: { ports: 20000 } } }),
		).toBeNull();
		expect(
			finalMaskValidationError({ quicParams: { udpHop: { interval: 1 } } }),
		).toContain("interval");
		for (const [override, message] of [
			[{ congestion: "cubic" }, "congestion"],
			[{ bbrProfile: "fast" }, "profile"],
			[{ brutalUp: 0 }, "brutalUp"],
			[{ brutalUp: "511 kbps" }, "brutalUp"],
			[{ initStreamReceiveWindow: 16383 }, "initStreamReceiveWindow"],
			[{ maxIdleTimeout: 3 }, "maxIdleTimeout"],
			[{ keepAlivePeriod: 61 }, "keepAlivePeriod"],
			[{ maxIncomingStreams: 7 }, "maxIncomingStreams"],
			[{ debug: "yes" }, "debug"],
			[{ udpHop: { ports: "9-8" } }, "ports"],
			[{ udpHop: { ports: "80", interval: 4 } }, "interval"],
		] as Array<[Record<string, unknown>, string]>) {
			expect(
				finalMaskValidationError({ quicParams: { ...params, ...override } }),
			).toContain(message);
		}
		const h3 = getFinalMaskCapabilities({
			protocol: "vless",
			network: "xhttp",
			security: "tls",
			alpn: "h3",
		});
		expect(
			finalMaskValidationError({ quicParams: { congestion: "brutal" } }, h3),
		).toContain("XHTTP H3");
	});

	it("only conflicts Realm/XICMP with an active UDP hop", () => {
		const realm = {
			type: "realm",
			settings: {
				url: "realm://token@example.com/id",
				stunServers: ["stun.example.com:3478"],
			},
		};
		expect(
			finalMaskValidationError({ udp: [realm], quicParams: { udpHop: {} } }),
		).toBeNull();
		expect(
			finalMaskValidationError({
				udp: [realm],
				quicParams: { udpHop: { ports: "20000" } },
			}),
		).toContain("cannot be combined");
	});
});

describe("legacy XDNS strings", () => {
	it("become the object form that current Xray reads", () => {
		const upgraded = hostFinalMaskValue({
			udp: [
				{
					type: "xdns",
					settings: {
						domains: ["t.example.com:txt"],
						resolvers: [
							"t.example.com:txt+udp://8.8.8.8:53",
							"u.example.com+udp://1.1.1.1:53",
						],
					},
				},
			],
		});
		expect(upgraded?.udp).toEqual([
			{
				type: "xdns",
				settings: {
					domains: [
						{ names: ["t.example.com"], types: [16] },
						{ names: ["u.example.com"] },
					],
					resolvers: [{ addrs: ["udp://8.8.8.8:53", "udp://1.1.1.1:53"] }],
				},
			},
		]);
		expect(finalMaskValidationError(upgraded)).toBeNull();
	});
});

describe("Host client FinalMask", () => {
	it("selects MASQUE H2 or H3 and keeps server flags out", () => {
		const masque = { protocol: "masque", network: "masque", client: true };
		const h2 = getFinalMaskCapabilities({ ...masque, alpn: "h2" });
		expect(h2).toMatchObject({
			tcp: true,
			udp: false,
			quic: false,
			mux: false,
		});
		expect(h2.tcpTypes).not.toContain("filter");
		expect(h2.tcpTypes).not.toContain("xmc");
		for (const alpn of ["", "h3", "h3,h2"]) {
			const h3 = getFinalMaskCapabilities({ ...masque, alpn });
			expect(h3).toMatchObject({ tcp: false, udp: true, quic: true });
			expect(h3.udpTypes).not.toContain("filter");
			expect(
				sanitizeFinalMask(
					{
						quicParams: {
							disableGSO: true,
							disableStatelessReset: true,
							disableChromeParrot: true,
							maxIncomingStreams: 16,
							brutalDown: "1mbps",
						},
					},
					h3,
				),
			).toEqual({ quicParams: { disableGSO: true } });
		}
	});

	it("retains VLESS Vision UDP mux and inherited layers", () => {
		const capabilities = getFinalMaskCapabilities({
			client: true,
			protocol: "vless",
			network: "raw",
			flow: "xtls-rprx-vision",
			inherited: { tcp: [{ type: "sudoku" }, { type: "xmc" }] },
		});
		expect(capabilities.mux).toBe(true);
		expect(capabilities.tcpTypes).not.toContain("sudoku");
		const mask = sanitizeFinalMask(
			{
				tcp: [
					{
						type: "xmc",
						settings: {
							hostname: "mc.example",
							password: "unsafe",
							profiles: [{}],
						},
					},
					{ type: "sudoku", settings: { password: "unsafe" } },
					{ type: "filter" },
				],
			},
			capabilities,
		);
		expect(mask).toEqual({
			tcp: [{ type: "xmc", settings: { hostname: "mc.example" } }],
		});
		expect(finalMaskValidationError(mask, capabilities)).toBeNull();
		for (const protocol of ["trojan", "shadowsocks", "hysteria"]) {
			expect(
				getFinalMaskCapabilities({ client: true, protocol, network: "tcp" })
					.mux,
			).toBe(false);
		}
	});

	it("validates the client UDP layers and legacy hop precedence", () => {
		const capabilities = getFinalMaskCapabilities({
			client: true,
			protocol: "hysteria",
			network: "hysteria",
			address: "example.com",
		});
		const hop = {
			type: "udphop",
			settings: {
				mode: "intervalLocal,perConnRemote",
				interval: "5-10",
				remoteIPs: ["198.51.100.1", "2001:db8::/32"],
				remotePorts: "443,1000-1100",
			},
		};
		const mask = sanitizeFinalMask(
			{
				udp: [{ type: "noise", settings: { noise: [{ rand: 2 }] } }, hop],
				quicParams: { udpHop: { ports: "123" }, disableGSO: false },
			},
			capabilities,
		);
		expect(mask?.udp?.[0]).toEqual(hop);
		expect(mask?.quicParams).toEqual({ disableGSO: false });
		expect(finalMaskValidationError(mask, capabilities)).toBeNull();
		for (const bad of [
			{ interval: "0-10" },
			{ remoteIPs: ["1.2.3.4/33"] },
			{ remotePorts: "41-30" },
		]) {
			expect(
				finalMaskValidationError(
					{ udp: [{ ...hop, settings: { ...hop.settings, ...bad } }] },
					capabilities,
				),
			).toBeTruthy();
		}
		expect(
			finalMaskValidationError({ udp: [{ type: "xicmp" }] }, capabilities),
		).toContain("IP addresses");
	});

	it("keeps XDNS domain and Realm endpoint settings inherited", () => {
		const capabilities = getFinalMaskCapabilities({
			client: true,
			protocol: "vmess",
			network: "kcp",
			inherited: { udp: [{ type: "realm" }, { type: "xdns" }] },
		});
		const mask = sanitizeFinalMask(
			{
				udp: [
					{
						type: "realm",
						settings: {
							url: "hidden",
							ipMode: "v6",
							portMapping: { enabled: true, timeout: 1 },
						},
					},
					{
						type: "xdns",
						settings: {
							domains: [{ names: ["example.org"] }],
							extraPoll: 3,
							resolvers: [
								{
									addrs: ["https://dns.example"],
									worker: 2,
									tlsConfig: { alpn: ["h3"] },
									quicConfig: { disableGSO: true },
								},
							],
						},
					},
				],
			},
			capabilities,
		);
		expect(mask?.udp?.[0].settings?.url).toBeUndefined();
		expect(mask?.udp?.[1].settings?.domains).toBeUndefined();
		expect(finalMaskValidationError(mask, capabilities)).toBeNull();
		expect(
			finalMaskValidationError(
				{
					udp: [{ type: "realm", settings: { portMapping: { lifetime: -1 } } }],
				},
				capabilities,
			),
		).toContain("lifetime");
		expect(
			finalMaskValidationError(
				{
					udp: [
						{
							type: "xdns",
							settings: { extraPoll: 4, resolvers: [{ addrs: ["8.8.8.8"] }] },
						},
					],
				},
				capabilities,
			),
		).toContain("extraPoll");
	});
});
