import { describe, expect, it } from "vitest";
import { previewRoutes, validRoutes } from "./vlessRoutes";
import { hostClientValidationError } from "./hostClientSettings";

describe("VLESS route selection", () => {
	it("allows explicit zero, rejects duplicates, invalid IDs and other protocols", () => {
		expect(validRoutes([{ id: 0 }, { id: 65535 }])).toBe(true);
		for (const id of [-1, 65536, "14", null, 1.1])
			expect(validRoutes([{ id }])).toBe(false);
		expect(validRoutes([{ id: 1 }, { id: 1 }])).toBe(false);
		expect(
			hostClientValidationError('{"vlessRoutes":[{"id":0}]}', {
				protocol: "vmess",
			}),
		).toBe("vr.invalid");
	});
	it("keeps ordering, resolves ranges, and retains overrides without a rule", () => {
		const routes = [{ id: 14 }, { id: 1, name: "🇫🇮 فنلاند" }];
		const rule = { first: 10, last: 20, rule: 2, destination: "eu" };
		const rows = previewRoutes(routes, [rule], "{ROUTE_ID} {ROUTE_NAME}");
		expect(rows.map((r) => r.label)).toEqual(["14 eu", "1 🇫🇮 فنلاند"]);
		expect(rows[1].matches).toHaveLength(0);
		expect(
			previewRoutes(
				routes,
				[rule, { ...rule, destination: "us" }],
				"{ROUTE_NAME}",
			)[0].label,
		).toBe("Route 14");
		expect(previewRoutes(routes, [], "host").map((r) => r.label)).toEqual([
			"host [14]",
			"host [1]",
		]);
	});
});
