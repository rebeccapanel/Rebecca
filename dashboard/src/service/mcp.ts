import { $fetch, apiBaseURL } from "./http";

export type McpCategory = {
	key: string;
	description: string;
	read: boolean;
	write: boolean;
	destructive: boolean;
};

export type McpRule = { text: string; enabled: boolean };

export type McpSettings = {
	enabled: boolean;
	instructions: string;
	confirm_destructive: boolean;
	memory_write: boolean;
	categories: McpCategory[];
	rules: McpRule[];
};

export type McpSettingsBundle = {
	settings: McpSettings;
	defaults: McpSettings;
};

export type McpMemory = {
	id: number;
	title: string;
	content: string;
	updated_at: number;
};

export type McpToken = {
	id: number;
	admin: string;
	name: string;
	hint: string;
	created_at: number;
	last_used_at: number | null;
	expires_at: number | null;
};

export const mcpEndpointURL = () =>
	new URL(
		`${(apiBaseURL || "/api").replace(/\/+$/, "")}/mcp`,
		window.location.origin,
	).toString();

export const getMcpSettings = () => $fetch<McpSettingsBundle>("/mcp/settings");
export const saveMcpSettings = (body: McpSettings) =>
	$fetch<McpSettingsBundle>("/mcp/settings", { method: "PUT", body });

export const getMcpTokens = () => $fetch<McpToken[]>("/mcp/tokens");
export const createMcpToken = (body: { name: string; days: number }) =>
	$fetch<{ token: McpToken; secret: string }>("/mcp/tokens", {
		method: "POST",
		body,
	});
export const deleteMcpToken = (id: number) =>
	$fetch(`/mcp/tokens/${id}`, { method: "DELETE" });

export const getMcpMemory = () => $fetch<McpMemory[]>("/mcp/memory");
export const saveMcpMemory = ({
	id,
	...body
}: {
	id?: number;
	title: string;
	content: string;
}) =>
	$fetch<McpMemory>(id ? `/mcp/memory/${id}` : "/mcp/memory", {
		method: id ? "PUT" : "POST",
		body,
	});
export const deleteMcpMemory = (id: number) =>
	$fetch(`/mcp/memory/${id}`, { method: "DELETE" });
