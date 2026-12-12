import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, it, vi } from "vitest";
import { NodeConnectivitySettings } from "./NodeConnectivitySettings";

const { useQuery } = vi.hoisted(() => ({ useQuery: vi.fn() }));

vi.mock("@tanstack/react-query", () => ({
	useQuery,
	useQueryClient: vi.fn(),
	useMutation: () => ({}),
}));
vi.mock("react-i18next", () => ({
	useTranslation: () => ({ t: (key: string) => key, i18n: { language: "en" } }),
}));
vi.mock("react-router-dom", () => ({
	Link: ({ children }: { children: React.ReactNode }) => (
		<a href="/ssl">{children}</a>
	),
}));

const status = {
	enabled: false,
	mode: "automatic",
	primary_host: "",
	custom_host: "",
	public_port: 62443,
	listen_port: 62443,
	bind_host: "",
	certificate: "",
	revision: 0,
	source: "dashboard",
	status: "disabled",
	endpoint: "",
	bind: ":62443",
	detected_primary_host: "",
	listener_bound: false,
	problem: undefined as string | undefined,
	reverse_available: false,
	dependent_nodes: 0,
	certificates: [],
	gateway_certificate: false,
};

const render = (data?: Partial<typeof status>, flags = {}) => {
	useQuery.mockReturnValue({
		data: data ? { ...status, ...data } : undefined,
		...flags,
	});
	return renderToStaticMarkup(<NodeConnectivitySettings />);
};

describe("node connectivity settings", () => {
	it("keeps a working automatic listener compact and shows repair controls when there is a problem", () => {
		const healthy = render({
			enabled: true,
			endpoint: "panel.example:62443",
			status: "listening",
			listener_bound: true,
			reverse_available: true,
		});
		expect(healthy).toContain("panel.example:62443");
		expect(healthy).toContain('aria-expanded="false"');
		expect(healthy).not.toContain('type="submit"');
		const failed = render({
			enabled: true,
			problem: "port_unavailable",
			status: "configuration_error",
		});
		expect(failed).toContain("nodeConnectivity.problem.port_unavailable");
		expect(failed).toContain('type="submit"');
		expect(render(undefined, { isPending: true })).toContain("common.loading");
		expect(render(undefined, { isError: true })).toContain(
			"nodeConnectivity.loadError",
		);
	});

	it("shows the effective route for environment-managed settings without editable controls", () => {
		const managed = render({
			enabled: true,
			source: "environment",
			endpoint: "panel.example:62443",
			listener_bound: true,
			status: "listening",
		});
		expect(managed).toContain("panel.example:62443");
		expect(managed).toContain("nodeConnectivity.environment");
		expect(managed).not.toContain('role="switch"');
		expect(managed).not.toContain('type="submit"');
	});

	it("shows the automatic host or custom certificate and separate TCP ports", () => {
		const automatic = render({
			enabled: true,
			detected_primary_host: "panel.example",
			problem: "certificate_unavailable",
		});
		expect(automatic).toContain("panel.example");
		expect(automatic).not.toContain("nodeConnectivity.publicPort");
		const custom = render({
			enabled: true,
			mode: "custom",
			problem: "port_unavailable",
		});
		expect(custom).toContain("nodeConnectivity.publicPort");
		expect(custom).toContain("nodeConnectivity.listenPort");
		expect(custom).toContain("nodeConnectivity.selectCertificate");
	});
});
