import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { ExternalLink, Network } from "lucide-react";
import { useId, useState } from "react";
import { useTranslation } from "react-i18next";
import { Link } from "react-router-dom";
import { fetch as apiFetch, getAPIErrorMessage } from "service/http";
import { Button } from "./ui/button";
import {
	Dialog,
	DialogContent,
	DialogDescription,
	DialogFooter,
	DialogHeader,
	DialogTitle,
} from "./ui/dialog";
import { FormField } from "./ui/form-field";
import { Input } from "./ui/input";
import { SettingsCard } from "./ui/settings-card";
import { Switch } from "./ui/switch";

type ConnectivityInput = {
	enabled: boolean;
	mode: "automatic" | "custom";
	primary_host: string;
	custom_host: string;
	public_port: number;
	listen_port: number;
	bind_host: string;
	certificate: string;
	revision: number;
};

type ConnectivityStatus = ConnectivityInput & {
	source: "dashboard" | "environment";
	status: "disabled" | "not_configured" | "listening" | "configuration_error";
	problem?: string;
	endpoint: string;
	bind: string;
	detected_primary_host: string;
	listener_bound: boolean;
	reverse_available: boolean;
	dependent_nodes: number;
	certificate_info?: { name: string; expires: string; auto_renew: boolean };
	certificates: string[];
	gateway_certificate: boolean;
};

const queryKey = ["node-connectivity-settings"];
export const nodeCreationSettingsKey = ["node-creation-settings"];

const selectClass = "h-9 w-full rounded-md border bg-background px-3 text-sm";

export function NodeConnectivityDialog({
	open,
	onClose,
	onApply,
}: {
	open: boolean;
	onClose: () => void;
	onApply?: (available: boolean) => void;
}) {
	const { t, i18n } = useTranslation();
	const client = useQueryClient();
	const id = useId();
	const query = useQuery({
		queryKey,
		queryFn: () => apiFetch<ConnectivityStatus>("/settings/node-connectivity"),
		enabled: open,
		refetchOnWindowFocus: false,
	});
	const [draft, setDraft] = useState<ConnectivityInput>();
	const [saved, setSaved] = useState(false);
	const data = query.data;
	const input = draft ?? data;

	const apply = useMutation({
		mutationFn: (body: ConnectivityInput) =>
			apiFetch<ConnectivityStatus>("/settings/node-connectivity", {
				method: "PUT",
				body,
			}),
		onSuccess: (result) => {
			client.setQueryData(queryKey, result);
			client.setQueryData(nodeCreationSettingsKey, (previous: object | undefined) => ({
				...previous,
				reverse_available: result.reverse_available,
				reverse_problem: result.problem,
			}));
			setDraft(undefined);
			setSaved(true);
			onApply?.(result.reverse_available);
		},
	});
	const change = <K extends keyof ConnectivityInput>(key: K, value: ConnectivityInput[K]) => {
		if (!input) return;
		const { enabled, mode, primary_host, custom_host, public_port, listen_port, bind_host, certificate, revision } = input;
		setDraft({
			enabled, mode, primary_host, custom_host, public_port, listen_port, bind_host, certificate, revision,
			[key]: value,
		});
		setSaved(false);
		if (apply.isError) apply.reset();
	};
	const close = () => {
		if (apply.isPending) return;
		setSaved(false);
		setDraft(undefined);
		apply.reset();
		onClose();
	};

	const managedByEnv = data?.source === "environment";
	const automatic = input?.mode === "automatic";
	const certificate = data?.certificate_info;
	const problem = apply.isError ? getAPIErrorMessage(apply.error) : data?.problem;
	const primary = data?.primary_host || data?.detected_primary_host;
	const requirePrimary = !primary;
	const draftPrimary = input?.primary_host.trim() || primary;
	const proposedHost = draftPrimary?.includes(":") && !draftPrimary.startsWith("[") ? `[${draftPrimary}]` : draftPrimary;
	const proposedEndpoint = automatic && proposedHost && input ? `${proposedHost}:${input.public_port}` : "";

	return (
		<Dialog open={open} onOpenChange={(next) => { if (!next) close(); }}>
			<DialogContent className="flex max-h-[85dvh] flex-col gap-0 overflow-hidden p-0 sm:max-w-xl">
				<form className="flex min-h-0 flex-col" onSubmit={(event) => {
					event.preventDefault();
					if (input && !managedByEnv && !apply.isPending) apply.mutate(input);
				}}>
					<DialogHeader className="flex-row items-start gap-3 border-b px-5 py-4 pe-12 text-start sm:text-start">
						<div className="flex size-8 shrink-0 items-center justify-center rounded-full bg-primary text-primary-foreground">
							<Network className="size-4" aria-hidden="true" />
						</div>
						<div>
							<DialogTitle>{t("nodeConnectivity.title")}</DialogTitle>
							<DialogDescription className="mt-1">
								{t("nodeConnectivity.description")}
							</DialogDescription>
						</div>
					</DialogHeader>
					<div className="min-h-0 space-y-3 overflow-y-auto p-4 sm:p-5">
						{query.isPending && <p role="status">{t("common.loading")}</p>}
						{query.isError && (
							<div className="flex items-center justify-between gap-3">
								<p role="alert" className="text-sm text-destructive">{t("nodeConnectivity.loadError")}</p>
								<Button type="button" size="sm" variant="outline" onClick={() => query.refetch()}>{t("nodeConnectivity.retry")}</Button>
							</div>
						)}
						{data && input && (
							<SettingsCard
								title={t("nodes.controlNodeToMaster")}
								actions={<span className="rounded-full bg-muted px-2.5 py-1 text-xs font-medium" role="status">
									{t(`nodeConnectivity.status.${data.status}`)}
								</span>}
							>
								{managedByEnv ? (
									<p className="text-sm text-muted-foreground">{t("nodeConnectivity.environment")}</p>
								) : (
									<fieldset disabled={apply.isPending} className="space-y-4">
										<div className="flex items-center justify-between gap-3">
											<label className="text-sm font-medium" htmlFor={`${id}-enabled`}>{t("nodeConnectivity.enable")}</label>
											<Switch id={`${id}-enabled`} checked={input.enabled} onCheckedChange={(value) => change("enabled", value)} />
										</div>
										{input.enabled && (
											<>
												<FormField htmlFor={`${id}-mode`} label={t("nodeConnectivity.mode")}>
													<select id={`${id}-mode`} className={selectClass} value={input.mode} onChange={(event) => change("mode", event.target.value === "custom" ? "custom" : "automatic")}>
														<option value="automatic">{t("nodeConnectivity.automatic")}</option>
														<option value="custom">{t("nodeConnectivity.custom")}</option>
													</select>
												</FormField>
												{automatic && (requirePrimary ? (
													<FormField label={t("nodeConnectivity.primaryHost")} htmlFor={`${id}-primary`}>
														<Input id={`${id}-primary`} dir="ltr" value={input.primary_host} onChange={(event) => change("primary_host", event.target.value)} required />
													</FormField>
												) : (
													<details className="text-sm">
														<summary className="cursor-pointer rounded-sm text-muted-foreground focus-visible:outline-ring">
															{t("nodeConnectivity.primaryHost")} <bdi className="break-all font-medium text-foreground">{primary}</bdi>
														</summary>
														<FormField label={t("nodeConnectivity.primaryHost")} htmlFor={`${id}-primary-override`} className="mt-2">
															<Input id={`${id}-primary-override`} dir="ltr" placeholder={data.detected_primary_host} value={input.primary_host} onChange={(event) => change("primary_host", event.target.value)} />
														</FormField>
													</details>
												))}
												{!automatic && (
													<>
														<div className="grid gap-3 sm:grid-cols-[minmax(0,1fr)_8rem]">
															<FormField label={t("nodeConnectivity.host")} htmlFor={`${id}-host`}>
																<Input id={`${id}-host`} dir="ltr" value={input.custom_host} onChange={(event) => change("custom_host", event.target.value)} required />
															</FormField>
															<FormField label={t("nodeConnectivity.publicPort")} htmlFor={`${id}-public-port`}>
																<Input id={`${id}-public-port`} dir="ltr" type="number" min={1} max={65535} value={input.public_port || ""} onChange={(event) => change("public_port", Number(event.target.value))} required />
															</FormField>
														</div>
														<FormField label={t("nodeConnectivity.tlsCertificate")} htmlFor={`${id}-cert`}>
															<select id={`${id}-cert`} className={selectClass} value={input.certificate} onChange={(event) => change("certificate", event.target.value)} required>
																<option value="" disabled>{t("nodeConnectivity.selectCertificate")}</option>
																{data.gateway_certificate && <option value="@gateway">{t("nodeConnectivity.gatewayCertificate")}</option>}
																{data.certificates.map((name) => <option key={name} value={name}>{name}</option>)}
															</select>
														</FormField>
														<details className="text-sm">
															<summary className="cursor-pointer rounded-sm font-medium focus-visible:outline-ring">{t("nodeConnectivity.advanced")}</summary>
															<div className="mt-3 grid gap-3 sm:grid-cols-[minmax(0,1fr)_8rem]">
																<FormField label={t("nodeConnectivity.bindAddress")} htmlFor={`${id}-bind`}>
																	<Input id={`${id}-bind`} dir="ltr" placeholder={t("nodeConnectivity.allInterfaces")} value={input.bind_host} onChange={(event) => change("bind_host", event.target.value)} />
																</FormField>
																<FormField label={t("nodeConnectivity.listenPort")} htmlFor={`${id}-listen-port`}>
																	<Input id={`${id}-listen-port`} dir="ltr" type="number" min={1} max={65535} value={input.listen_port || ""} onChange={(event) => change("listen_port", Number(event.target.value))} required />
																</FormField>
															</div>
														</details>
													</>
												)}
											</>
										)}
									</fieldset>
								)}
								{(data.endpoint || data.listener_bound || certificate || input.enabled) && (
									<dl className="grid gap-x-4 gap-y-2 border-t pt-3 text-sm sm:grid-cols-2">
										{data.endpoint && <StatusValue label={t("nodeConnectivity.endpoint")} value={data.endpoint} />}
										{!data.endpoint && proposedEndpoint && <StatusValue label={t("nodeConnectivity.plannedEndpoint")} value={proposedEndpoint} />}
										<StatusValue label={t("nodeConnectivity.listenPort")} value={String(data.enabled ? data.listen_port : input.listen_port)} />
										{certificate && (
											<>
												<StatusValue label={t("nodeConnectivity.tlsCertificate")} value={certificate.name === "@gateway" ? t("nodeConnectivity.gatewayCertificate") : certificate.name} />
												<StatusValue label={t("nodeConnectivity.expires")} value={new Intl.DateTimeFormat(i18n.language, { dateStyle: "medium" }).format(new Date(certificate.expires))} />
												<StatusValue label={t("nodeConnectivity.renewal")} value={t(certificate.auto_renew ? "nodeConnectivity.renewalManaged" : "nodeConnectivity.renewalExternal")} />
											</>
										)}
									</dl>
								)}
								{!managedByEnv && input.enabled && (
									<Link to="/ssl" target="_blank" rel="noopener noreferrer" className="inline-flex w-fit items-center gap-1.5 rounded-sm text-sm font-medium text-primary underline-offset-4 hover:underline focus-visible:outline-ring">
										{t("nodeConnectivity.manageCertificates")}
										<ExternalLink className="size-3.5" aria-hidden="true" />
									</Link>
								)}
								{data.dependent_nodes > 0 && <p className="text-sm text-muted-foreground">{t("nodeConnectivity.dependencies", { count: data.dependent_nodes })}</p>}
								{(data.listener_bound || input.enabled) && (
									<p className="rounded-md bg-muted/60 p-3 text-sm text-muted-foreground">
										{t(input.enabled && !data.enabled ? "nodeConnectivity.exposure" : "nodeConnectivity.reachability")}
									</p>
								)}
								{problem && <p className="text-sm text-destructive" role="alert">
									{t(`nodeConnectivity.problem.${problem}`, { defaultValue: t("nodeConnectivity.problem.configuration_error") })}
								</p>}
								{saved && <p role="status" className="text-sm">{t("nodeConnectivity.saved")}</p>}
							</SettingsCard>
						)}
					</div>
					<DialogFooter className="border-t px-5 py-3">
						<Button type="button" variant="outline" onClick={close} disabled={apply.isPending}>{t(saved || managedByEnv ? "close" : "cancel")}</Button>
						{data && !managedByEnv && (
							<Button type="submit" loading={apply.isPending} disabled={!draft && !data.problem}>
								{t(apply.isPending ? "nodeConnectivity.applying" : input?.enabled && !data.enabled ? "nodeConnectivity.enableApply" : "nodeConnectivity.apply")}
							</Button>
						)}
					</DialogFooter>
				</form>
			</DialogContent>
		</Dialog>
	);
}

function StatusValue({ label, value }: { label: string; value: string }) {
	return (
		<div className="min-w-0">
			<dt className="text-xs text-muted-foreground">{label}</dt>
			<dd className="break-all"><bdi>{value}</bdi></dd>
		</div>
	);
}
