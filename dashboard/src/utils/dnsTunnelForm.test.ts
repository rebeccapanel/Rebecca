import { describe, expect, it } from "vitest";
import {
	buildInboundPayload,
	createDefaultInboundForm,
	rawInboundToFormValues,
} from "./inbounds";

describe("DNS tunnel inbound forms", () => {
	it.each([
		[
			"cottendns",
			{ masterDNSDomain: "c.example.com", cottenZoneNS: "ns.example.com" },
		],
		[
			"slipstream",
			{ vayDNSDomain: "s.example.com", slipstreamMaxConnections: "10" },
		],
		[
			"soar",
			{
				vayDNSDomain: "r.example.com",
				soarPrivateKey: "cHJpdmF0ZQ==",
				soarPublicKey: "cHVibGlj",
				soarAccess: "iran",
				soarMemoryLimit: "512",
				soarTCP: false,
			},
		],
	] as const)("keeps %s settings through a round trip", (protocol, changes) => {
		const values = {
			...createDefaultInboundForm(protocol),
			...changes,
			tag: "t",
		};
		const payload = buildInboundPayload(values);
		expect(payload.port).toBe(53);
		expect(payload.streamSettings).toBeUndefined();
		expect(rawInboundToFormValues(payload)).toMatchObject(changes);
		expect(
			buildInboundPayload(rawInboundToFormValues(payload)).settings,
		).toEqual(payload.settings);
	});
});
