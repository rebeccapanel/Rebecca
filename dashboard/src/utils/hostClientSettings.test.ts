import { describe, expect, it } from "vitest";
import {
	clientRangeValue,
	hostClientSettingsError,
	hostClientValidationError,
	parseHostClientSettings,
	readMuxOption,
	setClientOption,
	setMuxOption,
} from "./hostClientSettings";

describe("host client settings", () => {
	it("preserves explicit disabled values and nested per-host options", () => {
		expect(
			parseHostClientSettings('{"tlsSettings":{"echConfigList":"","enableSessionResumption":false}}'),
		).toEqual({ tlsSettings: { echConfigList: "", enableSessionResumption: false } });
		expect(parseHostClientSettings("")).toEqual({});
	});
	it("rejects invalid JSON, non-objects and oversized payloads", () => {
		for (const value of [
			"{",
			"[]",
			"null",
			"false",
			'"value"',
			JSON.stringify({ value: "a".repeat(65536) }),
		]) {
			expect(hostClientSettingsError(value)).not.toBeNull();
		}
		expect(hostClientSettingsError('{"sockopt":{"tcpFastOpen":true}}')).toBeNull();
	});
});

describe("host client controls", () => {
	it("deletes only an explicit override and keeps false, 0 and shortId empty", () => {
		const settings = { realitySettings: { shortId: "" }, sockopt: { tcpFastOpen: false, tcpUserTimeout: 0 } };
		expect(setClientOption(settings, "realitySettings.shortId", undefined)).toEqual({
			sockopt: settings.sockopt,
		});
		expect(settings.realitySettings.shortId).toBe("");
		expect(hostClientValidationError(JSON.stringify(settings), { sids: ["", "aabb"] })).toBeNull();
		expect(hostClientValidationError(JSON.stringify(settings), { sids: ["aabb"] })).toBe(
			"hostsPage.error.shortId",
		);
	});
	it("uses the current Mux field on edits and checks UDP-only Vision", () => {
		const settings = { mux: { concurrency: 8, xudpConcurrency: 4, maxReuseTimes: 0 } };
		expect(readMuxOption(settings.mux, "maxInnerConns")).toBe(8);
		const next = setMuxOption(settings, "maxInnerConns", 0);
		expect(next.mux).toEqual({ maxInnerConns: 0, xudpConcurrency: 4, maxReuseTimes: 0 });
		const vision = { protocol: "vless", flow: "xtls-rprx-vision" };
		expect(hostClientValidationError(JSON.stringify(settings), vision, true)).toBe(
			"hostsPage.error.visionMux",
		);
		expect(hostClientValidationError(JSON.stringify(next), vision, true)).toBeNull();
	});
	it("validates ranges and XMux against effective inbound limits", () => {
		expect(clientRangeValue("100")).toBe(100);
		expect(clientRangeValue("0")).toBe(0);
		expect(clientRangeValue("100-400")).toBe("100-400");
		const check = (xhttpSettings: object) =>
			hostClientValidationError(JSON.stringify({ xhttpSettings }), {
				mode: "packet-up",
				xPaddingBytes: "100-600",
				scMaxEachPostBytes: 500000,
				xmux: { maxConcurrency: "4-8" },
			});
		expect(check({ xPaddingBytes: "101-500", scMaxEachPostBytes: "100000-400000" })).toBeNull();
		expect(check({ xPaddingBytes: "101-700" })).toBe("hostsPage.error.paddingRange");
		expect(check({ scMaxEachPostBytes: 600000 })).toBe("hostsPage.error.xhttpPost");
		expect(check({ scMaxEachPostBytes: "0-100" })).toBe("hostsPage.error.xhttpPost");
		expect(check({ xmux: { maxConnections: 2 } })).toBe("hostsPage.error.xmux");
		expect(check({ xmux: { maxConnections: 2, maxConcurrency: 0 } })).toBeNull();
		expect(check({ mode: "stream-up" })).toBe("hostsPage.error.xhttpMode");
	});
	it("checks paired session fields, download mode, headers and socket settings", () => {
		const check = (settings: object) => hostClientValidationError(JSON.stringify(settings));
		expect(check({ xhttpSettings: { sessionIDTable: "hex", sessionIDLength: 8 } })).toBeNull();
		expect(check({ xhttpSettings: { sessionIDTable: "hex", sessionIDLength: 6 } })).toBe(
			"hostsPage.error.sessionID",
		);
		expect(check({ xhttpSettings: { mode: "auto", uplinkHTTPMethod: "GET" } })).toBe(
			"hostsPage.error.xhttpGet",
		);
		expect(check({ xhttpSettings: { mode: "stream-one", downloadSettings: {} } })).toBe(
			"hostsPage.error.downloadMode",
		);
		expect(check({ wsSettings: { headers: { HoST: "x" } } })).toBe("hostsPage.error.headers");
		expect(check({ masqueSettings: { headers: { Authorization: "x" } } })).toBe("hostsPage.error.headers");
		expect(check({ sockopt: { tcpKeepAliveIdle: 2, tcpKeepAliveInterval: -1 } })).toBe(
			"hostsPage.error.keepAlive",
		);
		expect(check({ kcpSettings: { mtu: 1300, maxSendingWindow: 1200 } })).toBe("hostsPage.error.kcpWindow");
	});
});
