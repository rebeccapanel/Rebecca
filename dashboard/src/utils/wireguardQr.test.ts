import { describe, expect, it } from "vitest";

import { wireguardLinkToConfig } from "./wireguardQr";

const PRIV = "yAnz5TF+lXXJte14tji3zlMNq+hd2rYUIgJBgB3fBmk=";
const PUB = "xTIBA5rboUvnH4htodjb6e697QjLERt1NAB4mZqp8Dg=";
const PSK = "FpCyhws9cxwWoV4xELtfJvjJN+zQVRPISllRWgeopVE=";

const link = (extra: Record<string, string>, host = "wire.example.com:51837", remark = "🇹🇷 TRK 3 ( فقط بازی )") => {
	const params = new URLSearchParams({ address: "10.66.43.157/32", publickey: PUB, ...extra });
	return `wireguard://${encodeURIComponent(PRIV)}@${host}?${params.toString()}#${encodeURIComponent(remark)}`;
};

describe("wireguardLinkToConfig", () => {
	it("writes the wg-quick config the WireGuard apps scan", () => {
		const config = wireguardLinkToConfig(
			link({ dns: "208.67.222.222,208.67.220.220", mtu: "1300", presharedkey: PSK, allowedips: "1.0.0.0/8,::/0", keepalive: "11" }),
			"test_ynkx35",
		);
		expect(config).toBe(
			[
				"# test_ynkx35 — 🇹🇷 TRK 3 ( فقط بازی )",
				"[Interface]",
				`PrivateKey = ${PRIV}`,
				"Address = 10.66.43.157/32",
				"DNS = 208.67.222.222, 208.67.220.220",
				"MTU = 1300",
				"",
				"[Peer]",
				`PublicKey = ${PUB}`,
				`PresharedKey = ${PSK}`,
				"AllowedIPs = 1.0.0.0/8, ::/0",
				"Endpoint = wire.example.com:51837",
				"PersistentKeepalive = 11",
				"",
			].join("\n"),
		);
	});

	it("keeps IPv6 endpoints in brackets and defaults the allowed IPs", () => {
		const config = wireguardLinkToConfig(link({}, "[2001:db8::1]:903", "home"));
		expect(config).toContain("Endpoint = [2001:db8::1]:903");
		expect(config).toContain("AllowedIPs = 0.0.0.0/0");
		expect(config?.startsWith("# home\n")).toBe(true);
	});

	it("ignores other links", () => {
		expect(wireguardLinkToConfig("vless://id@host:443#x")).toBeNull();
		expect(wireguardLinkToConfig("wireguard://broken")).toBeNull();
	});
});
