import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import {
	ChevronDown,
	ExternalLink,
	Info,
	RefreshCw,
	TriangleAlert,
} from "lucide-react";
import { useId, useState } from "react";
import { useTranslation } from "react-i18next";
import { Link } from "react-router-dom";
import { cn } from "lib/cn";
import { fetch as apiFetch, getAPIErrorMessage } from "service/http";
import { Alert, AlertDescription, AlertTitle } from "./ui/alert";
import { Button } from "./ui/button";
import { FormField } from "./ui/form-field";
import { Input } from "./ui/input";
import { SegmentedControl } from "./ui/segmented-control";
import { SettingsCard } from "./ui/settings-card";
import { ToggleRow } from "./ui/toggle-row";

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

export function NodeConnectivitySettings() {
	const { t, i18n } = useTranslation();
	const client = useQueryClient();
	const id = useId();
	const query = useQuery({
		queryKey,
		queryFn: () => apiFetch<ConnectivityStatus>("/settings/node-connectivity"),
		refetchInterval: (state) => (state.state.data?.problem ? 5000 : false),
	});
	const [draft, setDraft] = useState<ConnectivityInput>();
	const [saved, setSaved] = useState(false);
	const [showOptions, setShowOptions] = useState<boolean>();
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
			void client.invalidateQueries({ queryKey: ["node-creation-settings"] });
			setDraft(undefined);
			setSaved(true);
		},
	});

	const change = <K extends keyof ConnectivityInput>(
		key: K,
		value: ConnectivityInput[K],
	) => {
		if (!input) return;
		const {
			enabled,
			mode,
			primary_host,
			custom_host,
			public_port,
			listen_port,
			bind_host,
			certificate,
			revision,
		} = input;
		setDraft({
			enabled,
			mode,
			primary_host,
			custom_host,
			public_port,
			listen_port,
			bind_host,
			certificate,
			revision,
			[key]: value,
		});
		setSaved(false);
		if (apply.isError) apply.reset();
	};

	const managedByEnv = data?.source === "environment";
	const automatic = input?.mode === "automatic";
	const certificate = data?.certificate_info;
	const stale = draft && data && draft.revision !== data.revision;
	const problem = stale
		? "settings_changed"
		: apply.isError
			? getAPIErrorMessage(apply.error)
			: data?.problem;
	const optionsOpen =
		showOptions ??
		Boolean(data?.problem || draft || data?.status === "disabled");
	const primary = data?.detected_primary_host ?? "";

	return (
		<SettingsCard
			title={t("nodeConnectivity.listenerTitle")}
			description={t("nodeConnectivity.description")}
			actions={
				data && (
					<>
						<output
							className={
								data.reverse_available
									? "rounded-full bg-emerald-500/10 px-2.5 py-1 text-xs font-medium text-emerald-700 dark:text-emerald-300"
									: "rounded-full bg-muted px-2.5 py-1 text-xs font-medium text-muted-foreground"
							}
						>
							{t(`nodeConnectivity.status.${data.status}`)}
						</output>
						<Button
							type="button"
							size="sm"
							variant="outline"
							loading={query.isFetching}
							onClick={() => query.refetch()}
						>
							<RefreshCw className="size-4" aria-hidden="true" />
							{t("refresh")}
						</Button>
					</>
				)
			}
		>
			{query.isPending && (
				<output className="text-sm text-muted-foreground">
					{t("common.loading")}
				</output>
			)}
			{query.isError && (
				<div className="flex items-center justify-between gap-3">
					<p role="alert" className="text-sm text-destructive">
						{t("nodeConnectivity.loadError")}
					</p>
					{!data && (
						<Button
							type="button"
							size="sm"
							variant="outline"
							onClick={() => query.refetch()}
						>
							{t("nodeConnectivity.retry")}
						</Button>
					)}
				</div>
			)}
			{data && input && (
				<>
					{problem && (
						<Alert variant="destructive">
							<TriangleAlert className="size-4" aria-hidden="true" />
							<AlertTitle>{t("nodeConnectivity.attention")}</AlertTitle>
							<AlertDescription className="text-foreground!">
								{t(`nodeConnectivity.problem.${problem}`, {
									defaultValue: t(
										"nodeConnectivity.problem.configuration_error",
									),
								})}
							</AlertDescription>
						</Alert>
					)}
					<dl className="grid grid-cols-2 gap-2 sm:gap-3 xl:grid-cols-[repeat(auto-fit,minmax(12rem,1fr))]">
						{data.endpoint && (
							<StatusValue
								label={t("nodeConnectivity.endpoint")}
								wide
								value={data.endpoint}
							/>
						)}
						{!data.endpoint && primary && (
							<StatusValue
								label={t("nodeConnectivity.primaryHost")}
								value={primary}
							/>
						)}
						<StatusValue
							label={t("nodeConnectivity.listenPort")}
							value={String(data.listen_port)}
						/>
						{certificate && (
							<>
								<StatusValue
									label={t("nodeConnectivity.tlsCertificate")}
									value={
										certificate.name === "@gateway"
											? t("nodeConnectivity.gatewayCertificate")
											: certificate.name
									}
								/>
								<StatusValue
									label={t("nodeConnectivity.expires")}
									value={new Intl.DateTimeFormat(i18n.language, {
										dateStyle: "medium",
									}).format(new Date(certificate.expires))}
								/>
								<StatusValue
									label={t("nodeConnectivity.renewal")}
									value={t(
										certificate.auto_renew
											? "nodeConnectivity.renewalManaged"
											: "nodeConnectivity.renewalExternal",
									)}
								/>
							</>
						)}
					</dl>
					{!managedByEnv && data.status === "disabled" && (
						<p className="text-sm text-muted-foreground">
							{t("nodeConnectivity.disabledHint")}
						</p>
					)}
					{managedByEnv ? (
						<p className="text-sm text-muted-foreground">
							{t("nodeConnectivity.environment")}
						</p>
					) : (
						<div className="space-y-4 border-t pt-4">
							<div className="flex flex-wrap items-center justify-between gap-3">
								<Button
									type="button"
									variant="outline"
									size="sm"
									aria-expanded={optionsOpen}
									aria-controls={`${id}-options`}
									onClick={() => setShowOptions(!optionsOpen)}
								>
									{t("nodeConnectivity.options")}
									<ChevronDown
										className={optionsOpen ? "size-4 rotate-180" : "size-4"}
										aria-hidden="true"
									/>
								</Button>
								<Link
									to="/ssl"
									className="inline-flex items-center gap-1.5 rounded-sm text-sm font-medium text-primary underline-offset-4 hover:underline focus-visible:outline-ring"
								>
									{t("nodeConnectivity.manageCertificates")}
									<ExternalLink className="size-3.5" aria-hidden="true" />
								</Link>
							</div>
							{optionsOpen && (
								<form
									id={`${id}-options`}
									className="space-y-4"
									onSubmit={(event) => {
										event.preventDefault();
										if (!stale && !apply.isPending) apply.mutate(input);
									}}
								>
									<fieldset disabled={apply.isPending} className="space-y-4">
										<ToggleRow
											title={t("nodeConnectivity.enable")}
											hint={t("nodeConnectivity.enabledHint")}
											checked={input.enabled}
											onChange={(value) => change("enabled", value)}
										/>
										{input.enabled && (
											<>
												<FormField label={t("nodeConnectivity.mode")}>
													<SegmentedControl<ConnectivityInput["mode"]>
														label={t("nodeConnectivity.mode")}
														value={input.mode}
														options={[
															{
																value: "automatic",
																label: t("nodeConnectivity.automatic"),
															},
															{
																value: "custom",
																label: t("nodeConnectivity.custom"),
															},
														]}
														onChange={(value) => change("mode", value)}
													/>
												</FormField>
												{automatic ? (
													<div className="max-w-lg">
														<FormField
															label={t("nodeConnectivity.primaryHost")}
															htmlFor={`${id}-primary`}
															description={t(
																"nodeConnectivity.primaryHostHint",
															)}
														>
															<Input
																id={`${id}-primary`}
																dir="ltr"
																value={input.primary_host}
																placeholder={primary}
																onChange={(event) =>
																	change("primary_host", event.target.value)
																}
															/>
														</FormField>
													</div>
												) : (
													<div className="grid gap-4 sm:grid-cols-2">
														<FormField
															label={t("nodeConnectivity.host")}
															htmlFor={`${id}-host`}
														>
															<Input
																id={`${id}-host`}
																dir="ltr"
																value={input.custom_host}
																placeholder={primary}
																onChange={(event) =>
																	change("custom_host", event.target.value)
																}
																required
															/>
														</FormField>
														<FormField
															label={t("nodeConnectivity.tlsCertificate")}
															htmlFor={`${id}-cert`}
														>
															<select
																id={`${id}-cert`}
																className="h-9 w-full rounded-md border bg-background px-3 text-sm"
																value={input.certificate}
																onChange={(event) =>
																	change("certificate", event.target.value)
																}
																required
															>
																<option value="" disabled>
																	{t("nodeConnectivity.selectCertificate")}
																</option>
																{data.gateway_certificate && (
																	<option value="@gateway">
																		{t("nodeConnectivity.gatewayCertificate")}
																	</option>
																)}
																{data.certificates.map((name) => (
																	<option key={name} value={name}>
																		{name}
																	</option>
																))}
															</select>
														</FormField>
														<FormField
															label={t("nodeConnectivity.publicPort")}
															htmlFor={`${id}-public-port`}
														>
															<Input
																id={`${id}-public-port`}
																dir="ltr"
																type="number"
																min={1}
																max={65535}
																value={input.public_port || ""}
																onChange={(event) =>
																	change(
																		"public_port",
																		Number(event.target.value),
																	)
																}
																required
															/>
														</FormField>
														<FormField
															label={t("nodeConnectivity.listenPort")}
															htmlFor={`${id}-listen-port`}
														>
															<Input
																id={`${id}-listen-port`}
																dir="ltr"
																type="number"
																min={1}
																max={65535}
																value={input.listen_port || ""}
																onChange={(event) =>
																	change(
																		"listen_port",
																		Number(event.target.value),
																	)
																}
																required
															/>
														</FormField>
														<FormField
															label={t("nodeConnectivity.bindAddress")}
															htmlFor={`${id}-bind`}
														>
															<Input
																id={`${id}-bind`}
																dir="ltr"
																placeholder={t(
																	"nodeConnectivity.allInterfaces",
																)}
																value={input.bind_host}
																onChange={(event) =>
																	change("bind_host", event.target.value)
																}
															/>
														</FormField>
													</div>
												)}
											</>
										)}
									</fieldset>
									{data.dependent_nodes > 0 && (
										<p className="text-sm text-muted-foreground">
											{t("nodeConnectivity.dependencies", {
												count: data.dependent_nodes,
											})}
										</p>
									)}
									<div className="flex flex-wrap items-center justify-end gap-2">
										{draft && (
											<Button
												type="button"
												variant="ghost"
												disabled={apply.isPending}
												onClick={() => {
													setDraft(undefined);
													apply.reset();
												}}
											>
												{t("cancel")}
											</Button>
										)}
										<Button
											type="submit"
											loading={apply.isPending}
											disabled={Boolean(stale || (!draft && !data.problem))}
										>
											{t("nodeConnectivity.apply")}
										</Button>
									</div>
								</form>
							)}
						</div>
					)}
					{data.listener_bound && (
						<div className="flex items-start gap-2 rounded-md bg-muted/60 p-3 text-sm text-muted-foreground">
							<Info className="mt-0.5 size-4 shrink-0" aria-hidden="true" />
							<p>{t("nodeConnectivity.reachability")}</p>
						</div>
					)}
					{saved && (
						<output className="text-sm">{t("nodeConnectivity.saved")}</output>
					)}
				</>
			)}
		</SettingsCard>
	);
}

function StatusValue({
	label,
	value,
	wide,
}: {
	label: string;
	value: string;
	wide?: boolean;
}) {
	return (
		<div
			className={cn(
				"min-w-0 rounded-lg bg-muted/50 px-3 py-2.5 text-sm",
				wide && "col-span-2 xl:col-span-1",
			)}
		>
			<dt className="text-xs text-muted-foreground">{label}</dt>
			<dd className="mt-1 [overflow-wrap:anywhere]">
				<bdi>{value}</bdi>
			</dd>
		</div>
	);
}
