import { useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { useTranslation } from "react-i18next";
import { ArrowDown, ArrowUp, Plus, X } from "lucide-react";
import { Button } from "components/ui/button";
import { Input } from "components/ui/input";
import { fetch as apiFetch } from "service/http";
import {
	type HostRoute,
	type RouteRule,
	previewRoutes,
	validRoutes,
} from "utils/vlessRoutes";

type Props = {
	inboundTag: string;
	remark: string;
	ports: string;
	value: unknown;
	onChange: (routes: HostRoute[]) => void;
};

export function VlessRoutesEditor({
	inboundTag,
	remark,
	ports,
	value,
	onChange,
}: Props) {
	const { t } = useTranslation();
	const [search, setSearch] = useState("");
	const query = useQuery({
		queryKey: ["vless-routes", inboundTag],
		queryFn: () =>
			apiFetch<RouteRule[]>("/hosts/vless-routes", { query: { inboundTag } }),
		retry: false,
		refetchOnMount: "always",
	});
	const routes = value === undefined ? [] : value;
	if (!validRoutes(routes)) return <p role="alert">{t("vr.invalid")}</p>;
	const rules = Array.isArray(query.data) ? query.data : [];
	const rows = previewRoutes(routes, rules, remark);
	const used = new Set(routes.map((r) => r.id));
	const term = search
		.trim()
		.toLowerCase()
		.replace(/[۰-۹٠-٩]/g, (digit) => String(digit.charCodeAt(0) & 15));
	const candidate = /^\d+$/.test(term) ? Number(term) : -1;
	const canAdd = (n: number) => n >= 0 && n <= 65535 && !used.has(n);
	const add = (id: number) => {
		if (!canAdd(id)) return;
		onChange([...routes, { id }]);
		setSearch("");
	};
	const move = (i: number, j: number) => {
		const updated = routes.slice();
		[updated[i], updated[j]] = [updated[j], updated[i]];
		onChange(updated);
	};
	const describe = (r: RouteRule) =>
		[
			r.destination,
			r.balancer ? "Balancer" : "",
			r.target,
			r.rule ? "#" + r.rule : "",
			r.conditional ? t("vr.conditional") : "",
		]
			.filter(Boolean)
			.join(" · ");
	const filtered = rules.filter(
		(r) =>
			(candidate >= r.first && candidate <= r.last) ||
			[r.first, r.last, describe(r)].join(" ").toLowerCase().includes(term),
	);
	const portList = ports
		.split(",")
		.map((s) => s.trim())
		.filter(Boolean);
	return (
		<section className="space-y-3 rounded-lg border p-3 md:col-span-2">
			<div className="flex items-center justify-between gap-2">
				<h4 className="text-sm font-semibold">VLESS Routing</h4>
				<span className="text-xs text-panel-text-muted">
					{routes.length
						? t("vr.count", {
								total: routes.length * Math.max(1, portList.length),
							})
						: t("vr.original")}
				</span>
			</div>
			<p className="text-xs text-panel-text-muted">
				{t("vr.hint")}{" "}
				<code dir="ltr">{"{ROUTE_NAME} · {ROUTE_ID} · {ROUTE_TAG}"}</code>
			</p>
			{rows.map(({ id, matches, automatic, label }, i) => (
				<div key={id} className="space-y-1 rounded-md bg-muted/40 p-2">
					<div className="flex items-center gap-1">
						<strong
							dir="ltr"
							className="min-w-10 text-center text-sm tabular-nums"
						>
							{id}
						</strong>
						<Input
							dir="auto"
							className="min-w-0 flex-1"
							aria-label={t("vr.name") + " " + id}
							placeholder={automatic}
							value={routes[i].name ?? ""}
							onChange={(e) =>
								onChange(
									routes.map((row) =>
										row.id === id
											? { id, name: e.target.value || undefined }
											: row,
									),
								)
							}
						/>
						<Button
							type="button"
							size="icon-sm"
							variant="ghost"
							aria-label={t("vr.up")}
							disabled={!i}
							onClick={() => move(i, i - 1)}
						>
							<ArrowUp />
						</Button>
						<Button
							type="button"
							size="icon-sm"
							variant="ghost"
							aria-label={t("vr.down")}
							disabled={i === rows.length - 1}
							onClick={() => move(i, i + 1)}
						>
							<ArrowDown />
						</Button>
						<Button
							type="button"
							size="icon-sm"
							variant="ghost"
							aria-label={t("vr.remove")}
							onClick={() => onChange(routes.filter((row) => row.id !== id))}
						>
							<X />
						</Button>
					</div>
					<p className="break-words text-xs" dir="auto">
						{portList.length > 1
							? portList.map((p) => label + " :" + p).join(" · ")
							: label}
					</p>
					{query.isSuccess && !matches.length ? (
						<p
							role="status"
							className="text-xs text-amber-700 dark:text-amber-400"
						>
							{t("vr.missing")}
						</p>
					) : null}
					{matches.length > 1 || matches.some((r) => r.conditional) ? (
						<p className="text-xs text-amber-700 dark:text-amber-400">
							{t("vr.overlap")} {matches.map(describe).join(" / ")}
						</p>
					) : null}
				</div>
			))}
			<div className="flex gap-2">
				<Input
					aria-label={t("vr.search")}
					placeholder={t("vr.search")}
					value={search}
					onChange={(e) => setSearch(e.target.value)}
					onKeyDown={(e) => {
						if (e.key === "Enter") {
							e.preventDefault();
							add(candidate);
						}
					}}
				/>
				<Button
					type="button"
					variant="outline"
					disabled={!canAdd(candidate)}
					onClick={() => add(candidate)}
				>
					<Plus />
					{t("vr.add")}
				</Button>
			</div>
			{candidate >= 0 && !canAdd(candidate) ? (
				<p role="alert" className="text-xs text-destructive">
					{t("vr.invalid")}
				</p>
			) : null}
			{query.isPending ? (
				<p role="status" className="text-xs">
					{t("vr.loading")}
				</p>
			) : null}
			{query.isError ? (
				<p role="status" className="text-xs">
					{t("vr.unavailable")}
				</p>
			) : null}
			<div className="max-h-36 overflow-y-auto divide-y">
				{filtered.map((r, i) => (
					<button
						type="button"
						key={[r.target, r.rule, r.first, i].join("-")}
						className="flex w-full items-center gap-2 rounded px-2 py-1.5 text-start text-xs hover:bg-muted disabled:opacity-50"
						disabled={r.first === r.last && used.has(r.first)}
						onClick={() =>
							r.first === r.last
								? add(r.first)
								: candidate >= r.first && candidate <= r.last
									? add(candidate)
									: setSearch(String(r.first))
						}
					>
						<b dir="ltr">
							{r.first === r.last ? r.first : r.first + "–" + r.last}
						</b>
						<span dir="auto">{describe(r)}</span>
						{r.first !== r.last ? t("vr.range") : null}
					</button>
				))}
			</div>
			{routes.length > 0 ? (
				<p className="text-xs text-panel-text-muted">{t("vr.version")}</p>
			) : null}
		</section>
	);
}
