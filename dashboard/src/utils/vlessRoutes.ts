export type HostRoute = { id: number; name?: string };
export type RouteRule = {
	first: number;
	last: number;
	destination?: string;
	target?: string;
	rule: number;
	balancer?: boolean;
	conditional?: boolean;
};

export function validRoutes(value: unknown): value is HostRoute[] {
	if (!Array.isArray(value)) return false;
	const seen = new Set<number>();
	for (const row of value) {
		if (
			!row ||
			!Number.isInteger(row.id) ||
			row.id < 0 ||
			row.id > 65535 ||
			seen.has(row.id)
		)
			return false;
		if (Object.keys(row).some((key) => key !== "id" && key !== "name"))
			return false;
		if (
			row.name !== undefined &&
			(typeof row.name !== "string" || /[\r\n\0]/.test(row.name))
		)
			return false;
		seen.add(row.id);
	}
	return true;
}

export function previewRoutes(
	routes: HostRoute[],
	rules: RouteRule[],
	remark: string,
) {
	const rows = routes.map(({ id, name }) => {
		const matches = rules.filter((rule) => rule.first <= id && id <= rule.last);
		const tags = new Set(matches.map((row) => row.destination));
		const tag = tags.size === 1 ? (matches[0]?.destination ?? "") : "";
		const automatic = tag || "Route " + id;
		const label = remark.replace(/\{ROUTE_(NAME|ID|TAG)\}/g, (_, key) =>
			key === "ID"
				? String(id)
				: key === "TAG"
					? tag
					: name?.trim() || automatic,
		);
		return { id, matches, automatic, label };
	});
	const seen = new Set<string>();
	const duplicate = new Set<string>();
	for (const { label } of rows) {
		if (seen.has(label)) duplicate.add(label);
		seen.add(label);
	}
	return rows.map((row) => ({
		...row,
		label: duplicate.has(row.label)
			? row.label + " [" + row.id + "]"
			: row.label,
	}));
}
