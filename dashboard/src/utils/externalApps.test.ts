import { readFileSync } from "node:fs";
import { resolve } from "node:path";
import type { ExternalAppRecord } from "service/settings";
import { describe, expect, it } from "vitest";
import { externalAppUpdateCopyKeys, filterExternalApps } from "./externalApps";

const makeApp = (
	overrides: Partial<ExternalAppRecord>,
): ExternalAppRecord => ({
	id: "49d3b7c76b19",
	template: "rebeccasellbot",
	name: "RebeccaSellBot @V2rayNG900_bot",
	domain: "bot.subsnet.ir",
	path: "bot49d3b7c76b19",
	enabled: true,
	runtime: "node",
	version: "0.9.6",
	installed_at: "2026-12-27T21:49:54Z",
	bot_username: "V2rayNG900_bot",
	index_file: "",
	fallback_to_index: false,
	max_request_body_mb: 32,
	static_cache_seconds: 3600,
	not_found_file: "",
	has_database: true,
	public_url: "https://bot.subsnet.ir/bot49d3b7c76b19/",
	update_available: true,
	latest_version: "1.0.0",
	...overrides,
});

describe("externalAppUpdateCopyKeys", () => {
	it("returns RebeccaSellBot-specific copy keys for rebeccasellbot", () => {
		expect(externalAppUpdateCopyKeys("rebeccasellbot")).toEqual({
			confirm: "externalApps.rebeccaSellBotUpdateConfirm",
			success: "externalApps.rebeccaSellBotUpdateSuccess",
			failed: "externalApps.rebeccaSellBotUpdateFailed",
		});
	});

	it("keeps MirzaBot copy keys for mirzabot", () => {
		expect(externalAppUpdateCopyKeys("mirzabot")).toEqual({
			confirm: "externalApps.updateConfirm",
			success: "externalApps.updateSuccess",
			failed: "externalApps.updateFailed",
		});
	});

	it("ships accurate RebeccaSellBot update copy across all dashboard locales", () => {
		const localesDir = resolve(process.cwd(), "public/statics/locales");
		const keys = externalAppUpdateCopyKeys("rebeccasellbot");
		for (const file of ["en.json", "fa.json", "ru.json", "zh.json"]) {
			const messages = JSON.parse(
				readFileSync(resolve(localesDir, file), "utf8"),
			) as Record<string, string>;
			const confirm = messages[keys.confirm];
			const success = messages[keys.success];
			const failed = messages[keys.failed];
			expect(confirm, `${file}:${keys.confirm}`).toContain("RebeccaSellBot");
			expect(confirm, `${file}:${keys.confirm}`).toContain("{{version}}");
			expect(confirm, `${file}:${keys.confirm}`).toContain(".env");
			expect(confirm, `${file}:${keys.confirm}`).toContain("PostgreSQL");
			for (const wrong of ["MirzaBot", "config.php", "Composer", "table.php"]) {
				expect(confirm, `${file}:${keys.confirm}`).not.toContain(wrong);
			}
			expect(success, `${file}:${keys.success}`).toContain("RebeccaSellBot");
			expect(success, `${file}:${keys.success}`).toContain("{{version}}");
			expect(failed, `${file}:${keys.failed}`).toContain("RebeccaSellBot");
		}
	});
});

describe("filterExternalApps", () => {
	const apps = [
		makeApp({
			id: "49d3b7c76b19",
			template: "rebeccasellbot",
			name: "RebeccaSellBot @V2rayNG900_bot",
			domain: "bot.subsnet.ir",
			bot_username: "V2rayNG900_bot",
		}),
		makeApp({
			id: "abcdef012345",
			template: "mirzabot",
			name: "MirzaBot @shop_bot",
			domain: "shop.example.com",
			path: "botabcdef012345",
			runtime: "php",
			bot_username: "shop_bot",
		}),
	];

	it("matches by username, path, domain, template, and id", () => {
		expect(filterExternalApps(apps, "v2rayng900")).toHaveLength(1);
		expect(filterExternalApps(apps, "botabcdef012345")[0]?.id).toBe(
			"abcdef012345",
		);
	});

	it("respects matchCase and matchWholeWord search options", () => {
		expect(
			filterExternalApps(apps, "rebeccasellbot", {
				matchCase: true,
				matchWholeWord: false,
			}),
		).toHaveLength(0);
		expect(
			filterExternalApps(apps, "RebeccaSellBot", {
				matchCase: true,
				matchWholeWord: false,
			}),
		).toHaveLength(1);
		expect(
			filterExternalApps(apps, "shop", {
				matchCase: false,
				matchWholeWord: true,
			}),
		).toHaveLength(1);
		expect(
			filterExternalApps(apps, "subs", {
				matchCase: false,
				matchWholeWord: true,
			}),
		).toHaveLength(0);
	});
});
