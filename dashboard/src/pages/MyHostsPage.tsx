import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { AppleEmojiText } from "components/common/AppleEmojiText";
import { ReorderItem } from "components/common/ReorderItem";
import { PageHeader, PageLoadingSkeleton } from "components/ui";
import { Alert } from "components/ui/alert";
import { Button } from "components/ui/button";
import { Input } from "components/ui/input";
import { toast } from "components/ui/sonner";
import { Switch } from "components/ui/switch";
import { Reorder } from "framer-motion";
import { cn } from "lib/cn";
import { ArrowDown, ArrowUp, CircleAlert, RotateCcw, Server } from "lucide-react";
import { useMemo, useState } from "react";
import { useTranslation } from "react-i18next";
import { fetch as apiFetch } from "service/http";

type MyHost = {
	id: number;
	remark: string;
	default_remark: string;
	enabled: boolean;
	customized: boolean;
};

type MyHostsResponse = { hosts: MyHost[]; customized: boolean };

const snapshot = (hosts: MyHost[]) =>
	JSON.stringify(hosts.map(({ id, remark, enabled }) => [id, remark.trim(), enabled]));

const MyHostsPage = () => {
	const { t } = useTranslation();
	const queryClient = useQueryClient();
	const query = useQuery({
		queryKey: ["myhosts"],
		queryFn: () => apiFetch<MyHostsResponse>("/myhosts"),
		refetchOnWindowFocus: false,
	});
	const [edited, setEdited] = useState<MyHost[] | null>(null);
	const draft = edited ?? query.data?.hosts ?? [];

	const dirty = useMemo(
		() => edited !== null && snapshot(edited) !== snapshot(query.data?.hosts ?? []),
		[edited, query.data],
	);
	const hasCustomizations = Boolean(query.data?.customized);

	const onSaved = (data: MyHostsResponse, message: string) => {
		queryClient.setQueryData(["myhosts"], data);
		setEdited(null);
		toast.success(message, { duration: 2500 });
	};
	const onFailed = (error: Error) => toast.error(t("myhosts.saveFailed"), { description: error.message, duration: 5000 });

	const save = useMutation({
		mutationFn: () =>
			apiFetch<MyHostsResponse>("/myhosts", {
				method: "PUT",
				body: JSON.stringify({
					hosts: draft.map((host) => {
						const remark = host.remark.trim();
						return { id: host.id, enabled: host.enabled, remark: remark && remark !== host.default_remark ? remark : null };
					}),
				}),
			}),
		onSuccess: (data) => onSaved(data, t("myhosts.saved")),
		onError: onFailed,
	});
	const reset = useMutation({
		mutationFn: () => apiFetch<MyHostsResponse>("/myhosts", { method: "DELETE" }),
		onSuccess: (data) => onSaved(data, t("myhosts.resetDone")),
		onError: onFailed,
	});

	const update = (id: number, patch: Partial<MyHost>) =>
		setEdited(draft.map((host) => (host.id === id ? { ...host, ...patch } : host)));
	const move = (index: number, offset: number) => {
		const next = [...draft];
		const [item] = next.splice(index, 1);
		next.splice(index + offset, 0, item);
		setEdited(next);
	};

	if (query.isLoading) return <PageLoadingSkeleton />;
	if (query.isError) {
		return (
			<Alert variant="destructive" className="rounded-xl">
				<CircleAlert className="size-4" aria-hidden="true" />
				{t("myhosts.loadFailed")}
			</Alert>
		);
	}

	const busy = save.isPending || reset.isPending;

	return (
		<div className="flex flex-col gap-5 max-w-[1180px] mx-auto">
			<PageHeader
				title={t("myhosts.title")}
				description={t("myhosts.subtitle")}
				actions={
					<div className="flex items-center gap-2">
						<Button variant="outline" onClick={() => reset.mutate()} loading={reset.isPending} disabled={busy || !hasCustomizations}>
							<RotateCcw className="size-4" aria-hidden="true" />
							{t("myhosts.reset")}
						</Button>
						<Button onClick={() => save.mutate()} loading={save.isPending} disabled={busy || !dirty}>
							{t("myhosts.save")}
						</Button>
					</div>
				}
			/>

			{draft.length === 0 ? (
				<div className="rounded-xl border border-panel-border! bg-panel-surface py-14 text-center">
					<Server className="mx-auto size-10 text-panel-text-muted" aria-hidden="true" />
					<p className="mt-4 font-semibold">{t("myhosts.empty")}</p>
				</div>
			) : (
				<Reorder.Group axis="y" values={draft} onReorder={setEdited} className="flex flex-col divide-y divide-panel-border rounded-xl border border-panel-border! bg-panel-surface">
					{draft.map((host, index) => (
						<ReorderItem key={host.id} value={host} disabled={busy} className={cn("relative flex flex-wrap items-center gap-3 bg-panel-surface px-3 py-3 first:rounded-t-xl last:rounded-b-xl md:flex-nowrap", !host.enabled && "opacity-60")}>
							{(handle) => (
								<>
									<div className="flex shrink-0 items-center">
										{handle}
										<Button aria-label={t("a11y.moveUp")} disabled={index === 0 || busy} onClick={() => move(index, -1)} variant="ghost" size="xs" className="size-8 p-0">
											<ArrowUp className="size-4" />
										</Button>
										<Button aria-label={t("a11y.moveDown")} disabled={index === draft.length - 1 || busy} onClick={() => move(index, 1)} variant="ghost" size="xs" className="size-8 p-0">
											<ArrowDown className="size-4" />
										</Button>
									</div>
									<div className="min-w-0 flex-1 basis-[220px]">
										<Input
											aria-label={t("myhosts.name")}
											value={host.remark}
											placeholder={host.default_remark}
											maxLength={256}
											disabled={busy}
											onChange={(event) => update(host.id, { remark: event.target.value })}
										/>
										<p className="mt-1 truncate text-xs text-panel-text-secondary" dir="auto">
											<AppleEmojiText>{host.default_remark}</AppleEmojiText>
										</p>
									</div>
									<label className="flex shrink-0 items-center gap-2 text-sm">
										{t("myhosts.visible")}
										<Switch checked={host.enabled} disabled={busy} onCheckedChange={(enabled) => update(host.id, { enabled })} />
									</label>
								</>
							)}
						</ReorderItem>
					))}
				</Reorder.Group>
			)}
			<p className="text-xs text-panel-text-secondary">{t("myhosts.hint")}</p>
		</div>
	);
};

export default MyHostsPage;
