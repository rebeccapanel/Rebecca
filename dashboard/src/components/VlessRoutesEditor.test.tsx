import * as React from "react";
import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, it, vi } from "vitest";
import { VlessRoutesEditor } from "./VlessRoutesEditor";

Object.assign(globalThis, { React });
vi.mock("react-i18next", () => ({
	useTranslation: () => ({ t: (s: string) => s }),
}));
vi.mock("service/http", () => ({ fetch: vi.fn() }));
const query = vi.hoisted(() => vi.fn());
vi.mock("@tanstack/react-query", () => ({ useQuery: query }));

describe("VlessRoutesEditor", () => {
	const render = () =>
		renderToStaticMarkup(
			React.createElement(VlessRoutesEditor, {
				inboundTag: "in",
				value: [{ id: 14, name: "Finland" }, { id: 0 }],
				remark: "{ROUTE_NAME} {ROUTE_ID}",
				ports: "443,8443",
				onChange: vi.fn(),
			}),
		);
	it("previews both ports and shows unmatched and conditional rules", () => {
		query.mockReturnValue({
			isSuccess: true,
			data: [
				{
					rule: 2,
					first: 12,
					last: 15,
					destination: "eu",
					balancer: true,
					conditional: true,
				},
			],
		});
		const html = render();
		for (const text of [
			"Finland 14 :443",
			"Finland 14 :8443",
			"vr.missing",
			"vr.overlap",
			"Balancer",
			"Route 0",
		])
			expect(html).toContain(text);
	});
	it("keeps the selection if discovery fails", () => {
		query.mockReturnValue({ isError: true });
		const html = render();
		expect(html).toContain("vr.unavailable");
		expect(html).toContain("Finland");
		expect(html).not.toContain("vr.missing");
	});
});
