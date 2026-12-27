import { ColorModeProvider } from "lib/color-mode";
import * as React from "react";
import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, it, vi } from "vitest";
import { HostClientSettingsEditor } from "./HostClientSettingsEditor";

Object.assign(globalThis, { React });
vi.mock("react-i18next", () => ({ useTranslation: () => ({ t: (key: string) => key }) }));

describe("HostClientSettingsEditor", () => {
	it("shows per-host ECH controls for TLS only", () => {
		const render = (usesTLS: boolean) =>
			renderToStaticMarkup(
				React.createElement(
					ColorModeProvider,
					null,
					React.createElement(HostClientSettingsEditor, {
						value: '{"tlsSettings":{"echConfigList":"cloudflare-ech.com+udp://1.1.1.1"}}',
						onChange: () => undefined,
						usesTLS,
						protocol: "vless",
						network: "ws",
					}),
				),
			);
		expect(render(true)).toContain("ECH Config List");
		expect(render(true)).toContain('value="cloudflare-ech.com+udp://1.1.1.1"');
		expect(render(false)).not.toContain("ECH Config List");
	});
	it("keeps malformed JSON editable without crashing", () => {
		const html = renderToStaticMarkup(
			React.createElement(
				ColorModeProvider,
				null,
				React.createElement(HostClientSettingsEditor, {
					value: "{",
					onChange: () => undefined,
					usesTLS: true,
				}),
			),
		);
		expect(html).toContain("hostsDialog.clientSettingsJSON");
		expect(html).toContain("disabled");
	});
});

describe("client control visibility", () => {
	const render = (props: Partial<React.ComponentProps<typeof HostClientSettingsEditor>>) =>
		renderToStaticMarkup(
			React.createElement(
				ColorModeProvider,
				null,
				React.createElement(HostClientSettingsEditor, {
					value: "{}",
					onChange: () => undefined,
					usesTLS: false,
					...props,
				}),
			),
		);
	it("distinguishes inherited and explicitly empty REALITY IDs", () => {
		const html = render({
			protocol: "vless",
			network: "raw",
			inbound: { tls: "reality", sids: ["", "aaff"] },
			value: '{"realitySettings":{"shortId":""}}',
		});
		expect(html).toContain('value="inherit"');
		expect(html).toContain('value="" selected=""');
		expect(html).toContain("spiderX");
		expect(html).not.toContain("ECH Config List");
	});
	it("renders MASQUE, XHTTP and Vision controls for their respective transports", () => {
		const masque = render({ protocol: "masque", network: "masque", usesTLS: true, alpn: "h3" });
		expect(masque).toContain("remoteDNS");
		expect(masque).toContain("hKeepAlivePeriod");
		expect(masque).not.toContain("tcpFastOpen");
		const xhttp = render({
			protocol: "vless",
			network: "splithttp",
			usesTLS: true,
			alpn: "h2",
			muxEnabled: true,
			inbound: {
				protocol: "vless",
				flow: "xtls-rprx-vision",
				mode: "packet-up",
				uplinkDataPlacement: "cookie",
			},
		});
		for (const name of [
			"uplinkChunkSize",
			"h2Params",
			"downloadSettings",
			"visionUDP443",
			"xudpMaxReuseTimes",
			"maxInnerConns",
		])
			expect(xhttp).toContain(name);
		expect(xhttp).not.toContain("noGRPCHeader");
	});
	it("keeps VMess legacy security visible without offering it as a new choice", () => {
		const legacy = render({ protocol: "vmess", legacyVmess: "zero" });
		expect(legacy).toContain("hostsDialog.vmessLegacy");
		expect(legacy).toContain('value="zero" disabled=""');
		expect(render({ protocol: "vmess" })).not.toContain('value="zero"');
	});
});
