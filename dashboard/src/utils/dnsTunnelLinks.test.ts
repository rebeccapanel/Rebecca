import { describe, expect, it } from "vitest";
import { buildDNSTunnelLinks, type DNSTunnelLinkInput } from "./dnsTunnelLinks";

const input: DNSTunnelLinkInput = {
	protocol: "vaydns",
	name: "my|tunnel",
	domain: "T.Example.com, b.example.com",
	masterDNSKey: "ab".repeat(16),
	masterDNSEncryption: "5",
	publicKey: "cd".repeat(32),
	soarPublicKey: "cHVibGlj",
	username: "user",
	password: "pass",
	builtinProxy: true,
	dnsttCompat: false,
	recordType: "",
	idleTimeout: "1m30s",
	keepalive: "",
	clientIDSize: "",
};

const decode = (link: string): string =>
	atob(link.split("://")[1].replace(/-/g, "+").replace(/_/g, "/"));

describe("DNS tunnel client links", () => {
	it("builds a version 22 SlipNet profile", () => {
		const [link] = buildDNSTunnelLinks(input);
		const fields = decode(link.link).split("|");
		expect(fields).toHaveLength(60);
		expect(fields.slice(0, 4)).toEqual([
			"22",
			"vaydns",
			"my-tunnel",
			"t.example.com",
		]);
		expect(fields[11]).toBe(input.publicKey);
		expect([fields[12], fields[13]]).toEqual(["user", "pass"]);
		expect(fields[45]).toBe("90");
	});

	it("offers dnstt and NoizDNS profiles and hides custom proxy logins", () => {
		const links = buildDNSTunnelLinks({
			...input,
			protocol: "dnstt",
			builtinProxy: false,
		});
		expect(links.map((link) => decode(link.link).split("|")[1])).toEqual([
			"dnstt",
			"sayedns",
		]);
		expect(decode(links[0].link).split("|")[12]).toBe("");
	});

	it("builds WhiteDNS and Unbar profiles", () => {
		const [link] = buildDNSTunnelLinks({ ...input, protocol: "cottendns" });
		expect(link.link.startsWith("cottendns://")).toBe(true);
		expect(link.link).not.toContain("=");
		expect(JSON.parse(decode(link.link)).profile.server).toEqual({
			domain: "t.example.com",
			encryption_key: input.masterDNSKey,
			encryption_method: 5,
		});
		const [soar, unbar] = buildDNSTunnelLinks({ ...input, protocol: "soar" });
		expect(JSON.parse(decode(soar.link)).profile.server.public_key).toBe(
			"cHVibGlj",
		);
		expect(JSON.parse(decode(unbar.link)).zone).toBe("t.example.com");
	});

	it("returns nothing without a domain", () => {
		expect(buildDNSTunnelLinks({ ...input, domain: "" })).toEqual([]);
	});
});
