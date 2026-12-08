import { NodeInstallCommand } from "./NodeInstallCommand";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useEffect, useId, useState } from "react";
import { useTranslation } from "react-i18next";
import { Button } from "components/ui/button";
import { FormField } from "components/ui/form-field";
import { Input } from "components/ui/input";
import { Textarea } from "components/ui/textarea";
import { fetch as apiFetch, getAPIErrorMessage } from "service/http";

type Direction = "master_to_node" | "node_to_master";
type ProxyType = "" | "http" | "socks5";
type Profile = { type: ProxyType; host: string; port: number; username: string };
type Settings = {
	direction: Direction;
	active_direction: Direction;
	generation: number;
	active_generation: number;
	activating: boolean;
	identity_revoked: boolean;
	reverse_proxy: Profile;
	has_password: boolean;
	has_certificate: boolean;
	reverse_available: boolean;
	reverse_connected: boolean;
	last_error: string;
};

const selectClass = "h-9 w-full rounded-md border bg-background px-3 text-sm";

export function NodeControlTransport({ nodeId, onReverseEnrolled }: {
	nodeId: number;
	onReverseEnrolled?: () => void;
}) {
	const { t } = useTranslation();
	const [expanded, setExpanded] = useState(false);
	const [savedGeneration, setSavedGeneration] = useState<number>();
	const path = `/node/${nodeId}/transport`;
	const key = ["node-control-transport", nodeId];
	const result = useQuery({
		queryKey: key,
		queryFn: () => apiFetch<Settings>(path),
		enabled: expanded,
		refetchInterval: expanded ? 2500 : false,
	});
	useEffect(() => {
		if (result.data?.has_certificate) onReverseEnrolled?.();
	}, [result.data?.has_certificate, onReverseEnrolled]);
	return (
		<details className="rounded-lg border p-4" onToggle={(event) => {
			setExpanded(event.currentTarget.open);
			if (!event.currentTarget.open) setSavedGeneration(undefined);
		}}>
			<summary className="cursor-pointer text-sm font-semibold">{t("nodes.controlTransport")}</summary>
			{expanded && result.isPending && <p className="mt-3 text-sm text-muted-foreground">{t("common.loading")}</p>}
			{expanded && result.isError && <p className="mt-3 text-sm text-destructive" role="alert">{getAPIErrorMessage(result.error)}</p>}
			{expanded && result.data && (
				<TransportFields key={result.data.generation} settings={result.data} path={path} nodeId={nodeId}
					saved={savedGeneration === result.data.generation} onSaved={setSavedGeneration} />
			)}
		</details>
	);
}

type TransportFieldsProps = {
	settings: Settings;
	path: string;
	nodeId: number;
	saved: boolean;
	onSaved: (generation?: number) => void;
};

function TransportFields({ settings, path, nodeId, saved, onSaved }: TransportFieldsProps) {
	const prefix = useId();
	const { t } = useTranslation();
	const queries = useQueryClient();
	const [direction, setDirection] = useState(settings.direction);
	const [profile, setProfile] = useState<Profile>(settings.reverse_proxy);
	const [password, setPassword] = useState("");
	const [clearPassword, setClearPassword] = useState(false);
	const [certificate, setCertificate] = useState("");
	const hasUnsavedProfile = direction !== settings.direction || JSON.stringify(profile) !== JSON.stringify(settings.reverse_proxy) ||
		Boolean(password || clearPassword || certificate.trim());
	const switching = settings.generation !== settings.active_generation;
	const labels = {
		master_to_node: t("nodes.controlMasterToNode"),
		node_to_master: t("nodes.controlNodeToMaster"),
	};
	const save = useMutation({
		mutationFn: () => apiFetch<Settings>(path, {
			method: "PUT",
			body: {
				direction,
				generation: settings.generation,
				reverse_proxy: profile.type ? profile : { type: "", host: "", port: 0, username: "" },
				reverse_proxy_password: profile.type && profile.username ? (clearPassword ? "" : password || undefined) : undefined,
				node_certificate_pem: certificate.trim(),
			},
		}),
		onSuccess(data) {
			setPassword("");
			setCertificate("");
			onSaved(data.generation);
			queries.setQueryData(["node-control-transport", nodeId], data);
		},
		onError() {
			void queries.invalidateQueries({ queryKey: ["node-control-transport", nodeId] });
		},
	});
	const bootstrap = useMutation({
		mutationFn: async () => {
			const content = await apiFetch<Record<string, unknown>>(`${path}/bootstrap`);
			const url = URL.createObjectURL(new Blob([JSON.stringify(content, null, 2)], { type: "application/json" }));
			const link = document.createElement("a");
			link.href = url;
			link.download = "rebecca-control-bootstrap.json";
			link.click();
			window.setTimeout(() => URL.revokeObjectURL(url), 2000);
		},
	});
	const revoke = useMutation({
		mutationFn: () => apiFetch(`${path}/identity`, { method: "DELETE" }),
		onSuccess: () => queries.invalidateQueries({ queryKey: ["node-control-transport", nodeId] }),
	});
	return (
		<div
			className="mt-3 flex flex-col gap-3"
			onChange={() => { if (saved) onSaved(); }}
			onKeyDown={(event) => {
				if (event.key === "Enter" && event.target instanceof HTMLInputElement) event.preventDefault();
			}}
		>
			<p className="text-sm" role="status">
				{t("nodes.controlActive", { direction: labels[settings.active_direction] })}
				{switching && ` · ${t("nodes.controlPending", { direction: labels[settings.direction] })}`}
				{settings.reverse_connected && ` · ${t("nodes.installConnected")}`}
				{settings.active_direction === "node_to_master" && !settings.reverse_connected && ` · ${t("nodes.controlWaiting")}`}
			</p>
			{settings.activating && <p className="text-sm text-muted-foreground" role="status">{t("nodes.controlActivating")}</p>}
			{settings.last_error && <p className="text-sm text-muted-foreground" role="status">{settings.last_error}</p>}
			{!settings.reverse_available && <p className="text-sm text-muted-foreground">{t("nodes.controlUnavailable")}</p>}
			<fieldset disabled={!settings.reverse_available || save.isPending} className="flex flex-col gap-3">
				<FormField htmlFor={`${prefix}-direction`} label={t("nodes.controlDirection")}>
					<select id={`${prefix}-direction`} className={selectClass} value={direction} onChange={(event) => setDirection(event.target.value as Direction)}>
						<option value="master_to_node">{labels.master_to_node}</option>
						<option value="node_to_master">{labels.node_to_master}</option>
					</select>
				</FormField>
				<FormField htmlFor={`${prefix}-proxy-type`} label={t("nodes.controlReverseProxy")}>
					<select id={`${prefix}-proxy-type`} className={selectClass} value={profile.type} onChange={(event) => setProfile({ ...profile, type: event.target.value as ProxyType })}>
						<option value="">{t("nodes.controlNoProxy")}</option>
						<option value="http">HTTP CONNECT</option>
						<option value="socks5">SOCKS5</option>
					</select>
				</FormField>
				{profile.type && (
					<div className="grid gap-3 sm:grid-cols-2">
						<FormField htmlFor={`${prefix}-host`} label={t("nodes.proxyHost")}>
							<Input id={`${prefix}-host`} value={profile.host} onChange={(event) => setProfile({ ...profile, host: event.target.value })} />
						</FormField>
						<FormField htmlFor={`${prefix}-port`} label={t("nodes.proxyPort")}>
							<Input id={`${prefix}-port`} type="number" min={1} max={65535} value={profile.port || ""} onChange={(event) => setProfile({ ...profile, port: Number(event.target.value) })} />
						</FormField>
						<FormField htmlFor={`${prefix}-username`} label={t("nodes.proxyUsername")}>
							<Input id={`${prefix}-username`} value={profile.username} onChange={(event) => setProfile({ ...profile, username: event.target.value })} />
						</FormField>
						<FormField htmlFor={`${prefix}-password`} label={t("nodes.proxyPassword")}>
							<Input id={`${prefix}-password`} type="password" autoComplete="new-password" value={password} disabled={clearPassword} onChange={(event) => setPassword(event.target.value)} />
						</FormField>
						{settings.has_password && (
							<label className="flex items-center gap-2 text-sm sm:col-span-2">
								<input type="checkbox" checked={clearPassword} onChange={(event) => setClearPassword(event.target.checked)} />
								{t("nodes.controlClearPassword")}
							</label>
						)}
					</div>
				)}
				{direction === "node_to_master" && (
					<details open={settings.identity_revoked || undefined} className="rounded-md border p-3">
						<summary className="cursor-pointer text-sm">{t("nodes.installManualIdentity")}</summary>
						<FormField htmlFor={`${prefix}-identity`} label={t("nodes.controlIdentity")}>
						<Textarea dir="ltr" id={`${prefix}-identity`} rows={3} value={certificate} onChange={(event) => setCertificate(event.target.value)} maxLength={8192} />
						<p className="text-xs text-muted-foreground">{t("nodes.controlIdentityHint")}</p>
					</FormField>
					</details>
				)}
				<div className="flex flex-wrap gap-2">
					<Button type="button" disabled={settings.activating} onClick={() => save.mutate()}>{t("nodes.controlSave")}</Button>
					{settings.direction === "node_to_master" && settings.has_certificate && (
						<Button type="button" variant="outline" disabled={bootstrap.isPending} onClick={() => bootstrap.mutate()}>
							{t("nodes.controlBootstrap")}
						</Button>
					)}
					{settings.has_certificate && (
						<Button type="button" variant="outline" disabled={revoke.isPending} onClick={() => {
							if (window.confirm(t("nodes.controlRevokeConfirm"))) revoke.mutate();
						}}>
							{t("nodes.controlRevoke")}
						</Button>
					)}
				</div>
			</fieldset>
			{settings.reverse_available && !hasUnsavedProfile && direction === "node_to_master" && settings.direction === direction &&
				!settings.has_certificate && !settings.identity_revoked && settings.active_generation === 0 &&
				<NodeInstallCommand nodeId={nodeId} generation={settings.generation} />}
			{saved && <p className="text-sm" role="status">{t("nodes.controlSaved")}</p>}
			{(save.isError || bootstrap.isError || revoke.isError) && (
				<p className="text-sm text-destructive" role="alert">{getAPIErrorMessage(save.error ?? bootstrap.error ?? revoke.error)}</p>
			)}
		</div>
	);
}
