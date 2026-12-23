import { describe, expect, it } from "vitest";
import { buildsForChannel, type BuildCatalog } from "./BuildVersionSelect";

const catalog: BuildCatalog = {
	floor: "v1.7.0",
	stable: [{ version: "v1.10.1", channel: "stable" }],
	dev: [{ version: "dev-355754d", channel: "dev", commit: "355754d9" }],
};

describe("buildsForChannel", () => {
	it("lists only dev builds for the dev channel", () => {
		expect(buildsForChannel(catalog, "dev").map((b) => b.version)).toEqual(["dev-355754d"]);
	});

	it("lists only stable builds for the latest channel", () => {
		expect(buildsForChannel(catalog, "latest").map((b) => b.version)).toEqual(["v1.10.1"]);
	});

	it("lists every build when the channel is unknown", () => {
		expect(buildsForChannel(catalog, "unknown")).toHaveLength(2);
		expect(buildsForChannel(catalog, undefined)).toHaveLength(2);
	});
});
