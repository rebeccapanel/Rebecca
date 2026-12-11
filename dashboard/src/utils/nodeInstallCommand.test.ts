/// <reference types="node" />
import { execFileSync } from "node:child_process";
import { mkdtempSync, writeFileSync, rmSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { describe, expect, it } from "vitest";
import { installCommand } from "./nodeInstallCommand";

const token = "x".repeat(43);
describe("one-paste enrollment", () => {
	it("requires an HTTPS API without user info or query parameters", () => {
		for (const url of [
			"http://panel.test/api",
			"https://a@panel.test/api",
			"https://panel.test/?q",
			"https://panel.test/#fragment",
		]) {
			expect(installCommand(url, 1, token, "https://panel.test")).toBe("");
		}
		expect(installCommand("/api", 0, token, "https://panel.test")).toBe("");
		expect(installCommand("/api", 1, "invalid", "https://panel.test")).toBe("");
	});
	it("passes the exact endpoint as a single argument and the ticket only on stdin", () => {
		const dir = mkdtempSync(join(tmpdir(), "rebecca-command-"));
		const api = "https://panel.test/a'b/$(false)";
		try {
			writeFileSync(
				join(dir, "curl"),
				`#!/bin/bash
[[ "$4" == "$API/node-install/installer.sh" && "$5" == -o ]] || exit 1
cat > "$6" <<'SCRIPT'
#!/bin/bash
read -r ticket
[[ "$ticket" == "$EXPECTED" && "$#" == 3 && "$1" == quick-install && "$2" == "$API" && "$3" == 7 ]]
SCRIPT
`,
				{ mode: 0o700 },
			);
			execFileSync(
				"bash",
				["-c", installCommand(api, 7, token, "https://panel.test")],
				{
					env: {
						...process.env,
						PATH: dir + ":" + process.env.PATH,
						API: api,
						EXPECTED: token,
					},
				},
			);
		} finally {
			rmSync(dir, { recursive: true, force: true });
		}
	});
});
