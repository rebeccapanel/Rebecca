import { execFileSync } from "node:child_process";
import { env } from "node:process";
import { mkdtempSync, writeFileSync, rmSync } from "node:fs";
import { join } from "node:path";
import { tmpdir } from "node:os";
import { it } from "vitest";
import {
	STREAM_NETWORK_OPTIONS_BY_PROTOCOL as networks,
	defaultValues,
	buildOutboundJson,
	type OutboundFormValues,
} from "./outboundForm";
import { optionGroups, applyOptions, type Edits } from "./outboundOptions";
import { validateOutbound } from "./outboundValidation";

// Opt in with XRAY_BIN pointing to a local build. -test never starts the proxy.
const binary = env.XRAY_BIN;
it.skipIf(!binary)(
	"loads editor outputs with Xray-core",
	({ onTestFinished }) => {
		const dir = mkdtempSync(join(tmpdir(), "outbound-"));
		onTestFinished(() => rmSync(dir, { recursive: true, force: true }));
		const file = join(dir, "config.json");
		function test(
			protocol: string,
			network: string,
			extra: Partial<OutboundFormValues> = {},
			edits: Edits = {},
		) {
			const form = {
				...defaultValues,
				protocol,
				network: network as OutboundFormValues["network"],
				tag: "check",
				address: "127.0.0.1",
				id: "01234567-89ab-cdef-0123-456789abcdef",
				password: "secret",
				user: "a",
				pass: "b",
				wireguardSecret: `${"A".repeat(43)}=`,
				wireguardAddress: "10.0.0.2/32",
				wireguardPeers: [
					{
						presharedKey: "",
						keepAlive: 0,
						publicKey: `${"B".repeat(43)}=`,
						endpoint: "127.0.0.1:9999",
						allowedIPs: "0.0.0.0/0",
					},
				],
				tlsEnabled: ["hysteria", "masque"].includes(protocol),
				...extra,
			};
			const out = applyOptions(
				buildOutboundJson(form),
				optionGroups(form, {}),
				edits,
			);
			validateOutbound(out);

			writeFileSync(file, JSON.stringify({ outbounds: [out] }));
			execFileSync(binary!, ["run", "-test", "-c", file], {
				timeout: 5000,
				stdio: "pipe",
			});
		}
		for (const [p, ns] of Object.entries(networks))
			for (const n of ns.length ? ns : ["tcp"]) if (n !== "xdrive") test(p, n);
		test("vless", "tcp", {
			realityEnabled: true,
			realityFingerprint: "chrome",
			realityPublicKey: "A".repeat(43),
			muxEnabled: true,
		});
		test(
			"vless",
			"xhttp",
			{ tlsEnabled: true, muxEnabled: true, sockoptEnabled: true },
			{
				"settings.multiplex.maxReuseTimes": "20",
				"streamSettings.xhttpSettings.headers": '{"X":"1"}',
				"streamSettings.sockopt.mark": "10",
			},
		);
		test(
			"dns",
			"tcp",
			{},
			{ "settings.rules": '[{"action":"return","qType":"65","rCode":5}]' },
		);
		test(
			"freedom",
			"tcp",
			{},
			{
				"settings.firewall": '[{"action":"block","network":"tcp","port":"25"}]',
			},
		);
		test(
			"http",
			"tcp",
			{ tlsEnabled: true },
			{ "settings.headers": '{"X":"1"}' },
		);
		test(
			"loopback",
			"tcp",
			{},
			{
				"settings.inboundTag": "local",
				"settings.sniffing": '{"enabled":true,"destOverride":["http","tls"]}',
			},
		);
		test(
			"masque",
			"masque",
			{},
			{
				"streamSettings.masqueSettings.host": "example.com",
				"streamSettings.masqueSettings.user": "aaa",
				"streamSettings.masqueSettings.pass": "bbb",
			},
		);
		test(
			"vless",
			"xdrive",
			{ encryption: `mlkem768x25519plus.native.1rtt.${"A".repeat(43)}` },
			{
				"streamSettings.xdriveSettings.service": "local",
				"streamSettings.xdriveSettings.remoteFolder": "local-test",
			},
		);
	},
	30000,
);
