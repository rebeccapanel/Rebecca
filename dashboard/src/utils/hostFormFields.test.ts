import { describe, expect, it } from "vitest";
import {
	effectiveHostSecurity,
	effectiveXhttpMode,
	getHostFormFields,
	hostXhttpModes,
	hostSecurityChoice,
	normalizeHostNetwork,
	supportsHostDNS,
	supportsHostPort,
} from "./hostFormFields";

describe("getHostFormFields", () => {
	it("shows DNS on both WireGuard profiles and only editable endpoint ports", () => {
		for (const protocol of ["wireguard", "amneziawg"]) {
			expect(supportsHostDNS(protocol)).toBe(true);
			expect(supportsHostPort(protocol)).toBe(true);
		}
		for (const protocol of ["gre", "l2tp", "pptp", "ikev2", "openvpn"]) {
			expect(supportsHostPort(protocol)).toBe(false);
		}
		expect(supportsHostPort("anyconnect")).toBe(true);
		expect(supportsHostDNS("anyconnect")).toBe(false);
	});

	it("shows only fields supported by the selected inbound", () => {
		expect(getHostFormFields("WS", "tls", "none", "vless")).toEqual({
			supportsStreamSecurity: true,
			showsRequestHost: true,
			showsRequestPath: true,
			showsSNI: true,
			showsALPN: true,
			showsFingerprint: true,
			showsCertificateVerification: true,
			usesTLS: true,
		});
		expect(getHostFormFields("grpc", "reality", "none", "trojan")).toEqual({
			supportsStreamSecurity: true,
			showsRequestHost: true,
			showsRequestPath: false,
			showsSNI: true,
			showsALPN: false,
			showsFingerprint: true,
			showsCertificateVerification: false,
			usesTLS: false,
		});
		expect(getHostFormFields("tcp", "none", "none", "shadowsocks")).toEqual({
			supportsStreamSecurity: true,
			showsRequestHost: false,
			showsRequestPath: false,
			showsSNI: false,
			showsALPN: false,
			showsFingerprint: false,
			showsCertificateVerification: false,
			usesTLS: false,
		});
		expect(getHostFormFields("raw", "none", "http", "vmess").showsRequestHost).toBe(true);
		expect(getHostFormFields("tcp", "tls", "none", "wireguard")).toMatchObject({
			supportsStreamSecurity: false,
			showsSNI: false,
			showsFingerprint: false,
		});
	});
});

describe("host transport capabilities", () => {
	it("normalizes the Xray aliases and keeps old transports out of the request editor", () => {
		for (const [alias, target] of Object.entries({
			websocket: "ws",
			raw: "tcp",
			mkcp: "kcp",
			splithttp: "xhttp",
		})) {
			expect(normalizeHostNetwork(alias)).toBe(target);
		}
		for (const group of ["mkcp", "quic", "http", "h2", "h3"]) {
			expect(getHostFormFields(group, "tls", "none", "vless")).toMatchObject({
				showsRequestHost: false,
				showsRequestPath: false,
			});
		}
	});
	it("uses actual security and ALPN for QUIC and REALITY", () => {
		expect(hostSecurityChoice("none")).toBe("inbound_default");
		expect(hostSecurityChoice("force_none")).toBe("force_none");
		expect(effectiveHostSecurity("force_none", "tls", "vless")).toBe("none");
		expect(effectiveHostSecurity("force_none", "reality", "trojan")).toBe("reality");
		expect(effectiveHostSecurity("force_none", "tls", "masque")).toBe("tls");
		expect(effectiveHostSecurity("tls", "none", "vmess")).toBe("tls");
		expect(effectiveHostSecurity("none", "tls", "vless")).toBe("tls");
		expect(effectiveHostSecurity("tls", "reality", "vless")).toBe("reality");
		expect(getHostFormFields("masque", "none", "", "masque", "h2")).toMatchObject({
			usesTLS: true,
			showsFingerprint: true,
			showsRequestHost: true,
			showsRequestPath: true,
		});
		expect(getHostFormFields("masque", "tls", "", "masque", "h2,h3").showsFingerprint).toBe(false);
		expect(getHostFormFields("xhttp", "tls", "", "vless", "h3").showsFingerprint).toBe(false);
		expect(getHostFormFields("hysteria", "none", "", "hysteria")).toMatchObject({
			usesTLS: true,
			showsFingerprint: false,
			showsALPN: false,
		});
	});
	it("restricts effective XHTTP modes", () => {
		expect(hostXhttpModes("stream-up")).toEqual(["stream-up", "stream-one"]);
		expect(hostXhttpModes("packet-up")).toEqual(["packet-up"]);
		expect(effectiveXhttpMode("auto", false, false)).toBe("packet-up");
		expect(effectiveXhttpMode("auto", true, false)).toBe("stream-one");
		expect(effectiveXhttpMode("auto", true, true)).toBe("stream-up");
	});
});
