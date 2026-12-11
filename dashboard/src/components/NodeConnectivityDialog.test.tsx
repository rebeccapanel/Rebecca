import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, it, vi } from "vitest";
import { NodeConnectivityDialog } from "./NodeConnectivityDialog";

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
	Link: ({ children }: { children: React.ReactNode }) => <a href="/ssl">{children}</a>,
}));
vi.mock("./ui/dialog", () => {
	const Container = ({ children }: { children: React.ReactNode }) => <div>{children}</div>;
	return {
		Dialog: Container, DialogContent: Container, DialogDescription: Container,
		DialogFooter: Container, DialogHeader: Container, DialogTitle: Container,
	};
});

const status = {
	enabled: false, mode: "automatic", primary_host: "", custom_host: "", public_port: 62443,
	listen_port: 62443, bind_host: "", certificate: "", revision: 0, source: "dashboard",
	status: "disabled", endpoint: "", bind: ":62443", detected_primary_host: "", listener_bound: false,
	reverse_available: false, dependent_nodes: 0, certificates: [], gateway_certificate: false,
};

const render = (data?: Partial<typeof status>, flags = {}) => {
	useQuery.mockReturnValue({ data: data ? { ...status, ...data } : undefined, ...flags });
	return renderToStaticMarkup(<NodeConnectivityDialog open onClose={() => undefined} />);
};

describe("node connectivity settings", () => {
	it("offers explicit enablement and reports loading and request errors", () => {
		const disabled = render({});
		expect(disabled).toContain("nodeConnectivity.status.disabled");
		expect(disabled).toContain('role="switch" aria-checked="false"');
		expect(disabled).not.toContain("nodeConnectivity.mode");
		expect(render(undefined, { isPending: true })).toContain("common.loading");
		expect(render(undefined, { isError: true })).toContain("nodeConnectivity.loadError");
	});

	it("shows the effective route for environment-managed settings without editable controls", () => {
		const managed = render({ enabled: true, source: "environment", endpoint: "panel.example:62443", listener_bound: true, status: "listening" });
		expect(managed).toContain("panel.example:62443");
		expect(managed).toContain("nodeConnectivity.environment");
		expect(managed).not.toContain('role="switch"');
		expect(managed).not.toContain('type="submit"');
	});

	it("shows the automatic host or custom certificate and separate TCP ports", () => {
		const automatic = render({ enabled: true, detected_primary_host: "panel.example" });
		expect(automatic).toContain("panel.example");
		expect(automatic).not.toContain("nodeConnectivity.publicPort");
		const custom = render({ enabled: true, mode: "custom" });
		expect(custom).toContain("nodeConnectivity.publicPort");
		expect(custom).toContain("nodeConnectivity.listenPort");
		expect(custom).toContain("nodeConnectivity.selectCertificate");
	});
});
