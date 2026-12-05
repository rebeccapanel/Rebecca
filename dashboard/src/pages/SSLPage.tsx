import { toneClass } from "lib/tone";
import { Badge } from "components/ui/badge";
import { Switch } from "components/ui/switch";
import { Button } from "components/ui/button";
import { Spinner } from "components/ui/spinner";
import { Alert } from "components/ui/alert";
import { Textarea } from "components/ui/textarea";
import { toast } from "components/ui/sonner";
import { withClass } from "lib/withClass";
import type { SortingState } from "@tanstack/react-table";
import { buildSortOptions, DataTableSortMenu } from "components/ui/DataTableSortMenu";
import { cn } from "lib/cn";
import { PanelSelect as Select } from "components/common/PanelSelect";
import { FormField } from "components/ui/form-field";
import { Input as UiInput } from "components/ui/input";
import { SegmentedControl } from "components/ui/segmented-control";
import { ListCard } from "components/ui/list-card";
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from "components/ui/dialog";
import { Ban, Info, Plus, RefreshCw, ShieldCheck, Trash2 } from "lucide-react";
import { SearchInput } from "components/common/SearchInput";
import useGetUser from "hooks/useGetUser";
import { useMemo, useState } from "react";
import { useTranslation } from "react-i18next";
import { useNodesQuery } from "contexts/NodesContext";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import {
	deleteSubscriptionCertificate,
	getSubscriptionSettings,
	importSubscriptionCertificate,
	issueNodeSubscriptionCertificate,
	issueSubscriptionCertificate,
	renewSubscriptionCertificate,
	type SubscriptionCertificate,
	type SubscriptionSettingsBundle,
	updateSubscriptionCertificateAutoRenew,
	updateSubscriptionCertificateServing,
	revokeSubscriptionCertificate,
} from "service/settings";
import { generateErrorMessage } from "utils/toastHandler";
import {
	DEFAULT_SEARCH_MATCH_OPTIONS,
	matchesAnySearch,
} from "utils/searchMatch";
import { ConfirmDialog } from "../components/dialogs/ConfirmDialog";
import {
	DataTable,
	PageLoadingSkeleton,
	type DataTableColumn,
	type DataTableRowAction,
} from "../components/ui";

const RefreshIcon = withClass(RefreshCw, "w-4 h-4");

export const SSLPage = () => {
	const { t } = useTranslation();
	const { userData, getUserIsSuccess } = useGetUser();
	const canManageIntegrations =
		getUserIsSuccess &&
		(userData?.role === "sudo" ||
			userData?.role === "full_access" ||
			Boolean(userData.permissions?.sections.integrations));
	const queryClient = useQueryClient();
	const {
		data: subscriptionBundle,
		isLoading: isSubscriptionLoading,
		isFetching: isSubscriptionFetching,
		refetch: refetchSubscriptionSettings,
	} = useQuery<SubscriptionSettingsBundle>({ queryKey: ["subscription-settings"], queryFn: getSubscriptionSettings, refetchOnWindowFocus: false,
			enabled: canManageIntegrations, });
	const [certificateForm, setCertificateForm] = useState<{
		provider: "letsencrypt" | "zerossl" | "manual" | "node";
		email: string;
		nodeId: string;
		nodeDomain: string;
		domains: string;
		fullchain: string;
		privateKey: string;
	}>({
		provider: "letsencrypt",
		email: "",
		nodeId: "",
		nodeDomain: "",
		domains: "",
		fullchain: "",
		privateKey: "",
	});
	const [isCertificateDialogOpen, setCertificateDialogOpen] = useState(false);
	const [certificateSearch, setCertificateSearch] = useState("");
	const [certificateSearchMatch, setCertificateSearchMatch] = useState(
		DEFAULT_SEARCH_MATCH_OPTIONS,
	);
	const [certificateFilter, setCertificateFilter] = useState<
		"all" | "expiring_7d"
	>("all");
	const [renewingDomain, setRenewingDomain] = useState<string | null>(null);
	const [certificateAction, setCertificateAction] = useState<{
		type: "revoke" | "delete";
		domain: string;
	} | null>(null);
	const updateCertificateCache = (cert: SubscriptionCertificate) => {
		queryClient.setQueryData<SubscriptionSettingsBundle | undefined>(["subscription-settings"],
			(prev) =>
				prev
					? {
							...prev,
							certificates: [
								cert,
								...(prev.certificates || []).filter(
									(existing) => existing.domain !== cert.domain,
								),
							],
						}
					: prev,
		);
		void queryClient.invalidateQueries({ queryKey: ["subscription-settings"] });
	};

	const issueCertificateMutation = useMutation({ mutationFn: issueSubscriptionCertificate, onSuccess: (cert) => {
			updateCertificateCache(cert);
			setCertificateDialogOpen(false);
			setCertificateForm((prev) => ({
				...prev,
				domains: "",
			}));
			toast.success(t("settings.subscriptions.certificateIssued"), { duration: 3000 });
		},
		onError: (error) => {
			generateErrorMessage(error, toast);
		}, });
	const { data: nodeList = [] } = useNodesQuery({
		enabled: isCertificateDialogOpen,
	});
	const issueNodeCertificateMutation = useMutation({ mutationFn: issueNodeSubscriptionCertificate, onSuccess: (cert) => {
			updateCertificateCache(cert);
			setCertificateDialogOpen(false);
			setCertificateForm((prev) => ({
				...prev,
				nodeId: "",
				nodeDomain: "",
			}));
			toast.success(t("settings.subscriptions.nodeCertificateIssued"), { duration: 3000 });
		},
		onError: (error) => {
			generateErrorMessage(error, toast);
		}, });
	const importCertificateMutation = useMutation({ mutationFn: importSubscriptionCertificate, onSuccess: (cert) => {
			updateCertificateCache(cert);
			setCertificateDialogOpen(false);
			setCertificateForm((prev) => ({
				...prev,
				domains: "",
				fullchain: "",
				privateKey: "",
			}));
			toast.success(t("settings.subscriptions.certificateImported"), { duration: 3000 });
		},
		onError: (error) => {
			generateErrorMessage(error, toast);
		}, });

	const renewCertificateMutation = useMutation({ mutationFn: renewSubscriptionCertificate, onMutate: (payload) => setRenewingDomain(payload?.domain || null),
		onSuccess: (cert) => {
			if (cert) {
				updateCertificateCache(cert);
			}
			toast.success(t("settings.subscriptions.certificateRenewed"), { duration: 3000 });
		},
		onError: (error) => {
			generateErrorMessage(error, toast);
		},
		onSettled: () => setRenewingDomain(null), });
	const revokeCertificateMutation = useMutation({ mutationFn: revokeSubscriptionCertificate, onSuccess: (cert) => {
			updateCertificateCache(cert);
			setCertificateAction(null);
			toast.success(t("settings.subscriptions.certificateRevoked"), { duration: 3000 });
		},
		onError: (error) => {
			generateErrorMessage(error, toast);
		}, });
	const deleteCertificateMutation = useMutation({ mutationFn: deleteSubscriptionCertificate, onSuccess: (_, domain) => {
			queryClient.setQueryData<SubscriptionSettingsBundle | undefined>(["subscription-settings"],
				(prev) =>
					prev
						? {
								...prev,
								certificates: prev.certificates.filter(
									(cert) => cert.domain !== domain,
								),
							}
						: prev,
			);
			setCertificateAction(null);
			void queryClient.invalidateQueries({ queryKey: ["subscription-settings"] });
			toast.success(t("settings.subscriptions.certificateDeleted"), { duration: 3000 });
		},
		onError: (error) => {
			generateErrorMessage(error, toast);
		}, });
	const certificateAutoRenewMutation = useMutation({ mutationFn: ({ domain, enabled }: { domain: string; enabled: boolean }) =>
			updateSubscriptionCertificateAutoRenew(domain, enabled), onSuccess: (cert) => {
				updateCertificateCache(cert);
				toast.success(t("settings.subscriptions.certificateAutoRenewUpdated"), { duration: 3000 });
			},
			onError: (error) => {
				generateErrorMessage(error, toast);
			}, });
	const certificateServingMutation = useMutation({ mutationFn: ({ domain, enabled }: { domain: string; enabled: boolean }) =>
			updateSubscriptionCertificateServing(domain, enabled), onSuccess: (cert) => {
				updateCertificateCache(cert);
				toast.success(t("settings.subscriptions.certificateServingUpdated"), { duration: 3000 });
			},
			onError: (error) => {
				generateErrorMessage(error, toast);
			}, });

	const handleIssueCertificate = () => {
		const domains = Array.from(
			new Set(
				certificateForm.domains
					.split(/[,\s]+/)
					.map((domain) => domain.trim())
					.filter(Boolean),
			),
		);
		if (certificateForm.provider === "manual") {
			if (
				domains.length !== 1 ||
				!certificateForm.fullchain.trim() ||
				!certificateForm.privateKey.trim()
			) {
				toast.warning(t("settings.subscriptions.certificateMissingInput"), { duration: 2500 });
				return;
			}
			importCertificateMutation.mutate({
				domain: domains[0],
				fullchain: certificateForm.fullchain,
				private_key: certificateForm.privateKey,
			});
			return;
		}
		if (certificateForm.provider === "node") {
			if (!certificateForm.email.trim() || !certificateForm.nodeId) {
				toast.warning(t("settings.subscriptions.certificateMissingInput"), { duration: 2500 });
				return;
			}
			issueNodeCertificateMutation.mutate({
				node_id: Number(certificateForm.nodeId),
				domain: certificateForm.nodeDomain.trim(),
				email: certificateForm.email.trim(),
			});
			return;
		}
		if (!certificateForm.email.trim() || domains.length === 0) {
			toast.warning(t("settings.subscriptions.certificateMissingInput"), { duration: 2500 });
			return;
		}
		issueCertificateMutation.mutate({
			email: certificateForm.email.trim(),
			domains,
			provider: certificateForm.provider,
		});
	};

	const handleRenewCertificate = (domain: string) => {
		if (!domain) {
			return;
		}
		renewCertificateMutation.mutate({ domain });
	};

	const certificates = subscriptionBundle?.certificates ?? [];
	const filteredCertificates = useMemo(() => {
		const now = Date.now();
		const sevenDaysFromNow = now + 7 * 24 * 60 * 60 * 1000;

		return certificates.filter((certificate) => {
			const matchesSearch = matchesAnySearch(
				[
					certificate.domain,
					...(certificate.alt_names || []),
					certificate.provider || "",
					certificate.status || "",
				],
				certificateSearch,
				certificateSearchMatch,
			);
			if (!matchesSearch || certificateFilter === "all") {
				return matchesSearch;
			}

			const expiresAt = certificate.not_after
				? new Date(certificate.not_after).getTime()
				: Number.NaN;
			return expiresAt >= now && expiresAt <= sevenDaysFromNow;
		});
	}, [
		certificateFilter,
		certificateSearch,
		certificateSearchMatch,
		certificates,
	]);
	const [certificateSorting, setCertificateSorting] = useState<SortingState>([]);
	const certificateColumns = useMemo<
		DataTableColumn<SubscriptionCertificate>[]
	>(
		() => [
			{
				id: "domain",
				sortValue: (certificate) => certificate.domain ?? "",
				header: t("settings.subscriptions.domain"),
				isPrimary: true,
				priority: "primary",
				mobilePriority: 0,
				cell: (certificate) => (
					<div className="flex flex-col gap-0 min-w-0! items-start">
						<p dir="ltr" className="font-semibold truncate">
							{certificate.domain}
						</p>
						{certificate.alt_names?.length ? (
							<p dir="ltr" className="text-[0.75rem] text-panel-text-muted truncate">
								SAN: {certificate.alt_names.join(", ")}
							</p>
						) : null}
					</div>
				),
			},
			{
				id: "status",
				sortValue: (certificate) => certificate.status ?? "",
				header: t("status"),
				priority: "high",
				mobilePriority: 1,
				mobileMetaLabel: t("status"),
				cell: (certificate) => (
					<div className="flex flex-row items-center gap-1.5 flex-wrap">
						<Badge className={toneClass(
								certificate.status === "active"
									? "green"
									: certificate.status === "expiring"
										? "orange"
										: "red"
							)}>
							{certificate.status}
						</Badge>
						<Badge className="bg-blue-100 text-blue-800 hover:bg-blue-200 dark:bg-blue-500/20 dark:text-blue-200">
							{certificate.provider || "unknown"}
						</Badge>
						{certificate.node_id ? (
							<Badge className="bg-purple-100 text-purple-800 hover:bg-purple-200 dark:bg-purple-500/20 dark:text-purple-200">
								{t("settings.subscriptions.viaNode")} #{certificate.node_id}
							</Badge>
						) : null}
					</div>
				),
			},
			{
				id: "expires",
				sortValue: (certificate) => Date.parse(certificate.not_after ?? "") || 0,
				header: t("settings.subscriptions.expiresAt"),
				priority: "high",
				mobilePriority: 2,
				mobileMetaLabel: t("settings.subscriptions.expiresAt"),
				cell: (certificate) => (
					<p className="text-[0.875rem]">
						{certificate.not_after
							? new Date(certificate.not_after).toLocaleString()
							: t("settings.subscriptions.never")}
					</p>
				),
			},
			{
				id: "updated",
				sortValue: (certificate) => Date.parse(certificate.last_renewed_at ?? "") || 0,
				header: t("settings.subscriptions.lastRenewed"),
				priority: "low",
				hideBelow: "xl",
				mobileMetaLabel: t("settings.subscriptions.lastRenewed"),
				cell: (certificate) => (
					<div className="flex flex-col gap-0">
						<p className="text-[0.875rem]">
							{certificate.last_renewed_at
								? new Date(certificate.last_renewed_at).toLocaleString()
								: t("settings.subscriptions.never")}
						</p>
						<p className="text-[0.75rem] text-panel-text-muted">
							{t("settings.subscriptions.lastIssued")}:{" "}
							{certificate.last_issued_at
								? new Date(certificate.last_issued_at).toLocaleString()
								: t("settings.subscriptions.never")}
						</p>
					</div>
				),
			},
			{
				id: "serving",
				sortValue: (certificate) => (certificate.serve_tls !== false ? 1 : 0),
				header: t("settings.subscriptions.serveTLS"),
				priority: "high",
				mobilePriority: 3,
				mobileMetaLabel: t("settings.subscriptions.serveTLS"),
				cell: (certificate) => (
					<div className="flex flex-row items-center gap-2">
						<Switch aria-label={t("settings.subscriptions.serveTLS")} checked={certificate.serve_tls !== false} disabled={
								certificateServingMutation.isPending ||
								(certificate.serve_tls === false &&
									certificate.status !== "active" &&
									certificate.status !== "expiring")
							} onCheckedChange={(checked: boolean) => certificateServingMutation.mutate({
									domain: certificate.domain,
									enabled: checked,
								})} />
					</div>
				),
			},
			{
				id: "auto-renew",
				sortValue: (certificate) => (certificate.auto_renew ? 1 : 0),
				header: t("settings.subscriptions.autoRenew"),
				priority: "high",
				mobilePriority: 4,
				mobileMetaLabel: t("settings.subscriptions.autoRenew"),
				cell: (certificate) => (
					<Switch aria-label={t("settings.subscriptions.autoRenew")} checked={certificate.auto_renew} disabled={
							certificateAutoRenewMutation.isPending ||
							!certificate.auto_renew_supported ||
							certificate.status === "revoked"
						} onCheckedChange={(checked: boolean) => certificateAutoRenewMutation.mutate({
								domain: certificate.domain,
								enabled: checked,
							})} />
				),
			},
		],
		[certificateAutoRenewMutation, certificateServingMutation, t],
	);
	const certificateRowActions = (
		certificate: SubscriptionCertificate,
	): DataTableRowAction<SubscriptionCertificate>[] => {
		const actions: DataTableRowAction<SubscriptionCertificate>[] = [];
		if (certificate.auto_renew_supported && certificate.status !== "revoked") {
			actions.push({
				id: "renew",
				label: t("settings.subscriptions.renewAction"),
				icon: <RefreshCw className="w-[16px] h-[16px]" />,
				onClick: () => handleRenewCertificate(certificate.domain),
				disabled:
					renewCertificateMutation.isPending &&
					renewingDomain === certificate.domain,
			});
		}
		if (certificate.provider !== "manual" && certificate.status !== "revoked") {
			actions.push({
				id: "revoke",
				label: t("settings.subscriptions.revokeAction"),
				icon: <Ban className="w-[16px] h-[16px]" />,
				onClick: () =>
					setCertificateAction({ type: "revoke", domain: certificate.domain }),
				isDanger: true,
			});
		}
		actions.push({
			id: "delete",
			label: t("delete"),
			icon: <Trash2 className="w-[16px] h-[16px]" />,
			onClick: () =>
				setCertificateAction({ type: "delete", domain: certificate.domain }),
			isDanger: true,
		});
		return actions;
	};
	const isCertificateMutationLoading =
		issueCertificateMutation.isPending ||
		issueNodeCertificateMutation.isPending ||
		importCertificateMutation.isPending;
	const certificateManager = (
		<div className="flex flex-col gap-4 items-stretch">
			<ListCard
				overview={{
					total: { label: t("settings.subscriptions.certificateTitle"), value: certificates.length },
					rows: [
						{
							key: "active",
							label: t("active"),
							value: certificates.filter((certificate) => certificate.status === "active").length,
							tone: "bg-panel-success",
						},
						{
							key: "serve",
							label: t("settings.subscriptions.serveTLS"),
							value: certificates.filter((certificate) => certificate.serve_tls !== false).length,
							tone: "bg-panel-info",
						},
					],
				}}
				toolbar={
					<div className="flex flex-col gap-2 md:flex-row md:items-center">
						<div className="flex flex-row items-center gap-2">
							<SearchInput
							containerProps={{ className: "min-w-0 flex-1 md:w-[280px] md:flex-none" }}
							value={certificateSearch}
							onChange={(event) => setCertificateSearch(event.target.value)}
							placeholder={t("settings.subscriptions.searchCertificates")}
							matchOptions={certificateSearchMatch}
							onMatchOptionsChange={setCertificateSearchMatch}
							onClear={() => setCertificateSearch("")}
							/>
							<DataTableSortMenu
									options={buildSortOptions(certificateColumns, filteredCertificates)}
									sorting={certificateSorting}
									onSortingChange={setCertificateSorting}
							/>
						</div>
						<div className="flex flex-row flex-wrap items-center gap-2">
							<SegmentedControl<"all" | "expiring_7d">
								label={t("settings.subscriptions.certificateList")}
								value={certificateFilter}
								options={[
									{ value: "all", label: t("settings.subscriptions.allCertificates") },
									{ value: "expiring_7d", label: t("settings.subscriptions.expiringInSevenDays") },
								]}
								onChange={(next) => setCertificateFilter(next)}
							/>
						</div>
						<div className="flex flex-row flex-wrap items-center gap-2 md:ms-auto">
							<Button onClick={() => refetchSubscriptionSettings()} loading={isSubscriptionLoading || isSubscriptionFetching} variant="outline" size="sm">{<RefreshIcon />}
								{t("refresh")}
							</Button>
							<Button onClick={() => setCertificateDialogOpen(true)} size="sm">{<Plus className="w-[16px] h-[16px]" />}
								{t("settings.subscriptions.getNewSSL")}
							</Button>
						</div>
					</div>
				}
			/>
			<DataTable
				ariaLabel={t("settings.subscriptions.certificateList")}
				data={filteredCertificates}
				columns={certificateColumns}
				sorting={certificateSorting}
				onSortingChange={setCertificateSorting}
				showSortMenu={false}
				getRowId={(certificate) => certificate.domain}
				loading={isSubscriptionLoading}
				emptyState={
					<p className="text-panel-text-muted">
						{certificateSearch || certificateFilter !== "all"
							? t("settings.subscriptions.noMatchingCertificates")
							: t("settings.subscriptions.noCertificates")}
					</p>
				}
				rowActions={certificateRowActions}

				actionsPlacement="end"
				actionsColumnWidth="60px"

				mobileBreakpoint="md"
			/>
		</div>
	);

	if (!getUserIsSuccess) {
		return <PageLoadingSkeleton variant="settings" />;
	}

	if (!canManageIntegrations) {
		return (
			<p className="text-[0.875rem] text-gray-500 dark:text-gray-400">
				{t("integrations.noPermission")}
			</p>
		);
	}

	return (
		<div className="px-4 md:px-8 py-6 md:py-8">
			{isSubscriptionLoading && !subscriptionBundle ? (
				<div className="flex items-center justify-center py-12">
					<Spinner />
				</div>
			) : (
				certificateManager
			)}
				<Dialog
					open={isCertificateDialogOpen}
					onOpenChange={(next) => {
						if (!next && !isCertificateMutationLoading) setCertificateDialogOpen(false);
					}}
				>
					<DialogContent className={cn(
							"flex max-h-[min(860px,calc(100dvh-4rem))] flex-col gap-0 overflow-hidden p-0 max-md:inset-x-3 max-md:w-auto max-md:top-[4.5rem] max-md:bottom-24 max-md:max-h-none max-md:max-w-none max-md:translate-x-0 max-md:translate-y-0",
							certificateForm.provider === "manual" ? "sm:max-w-3xl" : "sm:max-w-xl",
						)}>
						<form
							onSubmit={(event) => {
								event.preventDefault();
								handleIssueCertificate();
							}}
							className="flex min-h-0 flex-1 flex-col"
						>
							<DialogHeader className="flex-row items-center gap-3 border-b px-5 py-3.5 pe-12 text-start sm:text-start">
								<div className="flex size-8 shrink-0 items-center justify-center rounded-full bg-primary text-primary-foreground">
									<ShieldCheck className="size-4" />
								</div>
								<div className="min-w-0">
									<DialogTitle className="truncate text-base">{t("settings.subscriptions.getNewSSL")}</DialogTitle>
									<DialogDescription className="truncate">{t("settings.subscriptions.certificateTitle")}</DialogDescription>
								</div>
							</DialogHeader>
							<div className="min-h-0 flex-1 overflow-y-auto px-5 py-4">
								<div className="flex flex-col gap-5">
									<Alert className="rounded-lg">
										<Info className="size-4" aria-hidden="true" />
										<p className="text-[0.875rem]">
											{t("settings.subscriptions.certificateSNIHint")}
										</p>
									</Alert>

									<FormField
										label={t("settings.subscriptions.certificateProvider")}
										description={certificateForm.provider === "zerossl" ? t("settings.subscriptions.zeroSSLNoKeyHint") : undefined}
									>
										<SegmentedControl<"letsencrypt" | "zerossl" | "manual" | "node">
											label={t("settings.subscriptions.certificateProvider")}
											value={certificateForm.provider}
											options={[
												{ value: "letsencrypt", label: "Certbot / Let's Encrypt" },
												{ value: "zerossl", label: "ZeroSSL" },
												{ value: "node", label: t("settings.subscriptions.nodeCertificate") },
												{ value: "manual", label: t("settings.subscriptions.manualCertificate") },
											]}
											onChange={(next) =>
												setCertificateForm((previous) => ({
													...previous,
													provider: next,
												}))
											}
										/>
									</FormField>

									<div className="grid grid-cols-1 gap-4 md:grid-cols-2">
										{certificateForm.provider !== "manual" ? (
											<FormField label={t("settings.subscriptions.email")}>
												<UiInput
													type="email"
													placeholder="admin@example.com"
													value={certificateForm.email}
													onChange={(event) =>
														setCertificateForm((previous) => ({
															...previous,
															email: event.target.value,
														}))
													}
												/>
											</FormField>
										) : null}
										{certificateForm.provider === "node" ? (
											<FormField label={t("settings.subscriptions.nodeCertificateNode")} description={t("settings.subscriptions.nodeCertificateHint")}>
												<Select
													value={certificateForm.nodeId}
													showSearch={false}
													onChange={(event) =>
														setCertificateForm((previous) => ({
															...previous,
															nodeId: event.target.value,
														}))
													}
												>
													<option value="">{t("settings.subscriptions.selectNode")}</option>
													{nodeList
														.filter((node) => node.id != null)
														.map((node) => (
															<option key={node.id} value={String(node.id)}>
																{node.name} ({node.address})
															</option>
														))}
												</Select>
											</FormField>
										) : null}
										{certificateForm.provider === "node" ? (
											<FormField label={t("settings.subscriptions.domain")} description={t("settings.subscriptions.nodeDomainHint")}>
												<UiInput
													placeholder="api.example.com"
													value={certificateForm.nodeDomain}
													onChange={(event) =>
														setCertificateForm((previous) => ({
															...previous,
															nodeDomain: event.target.value,
														}))
													}
												/>
											</FormField>
										) : null}
										{certificateForm.provider !== "node" ? (
											<FormField
												label={
													certificateForm.provider === "manual"
														? t("settings.subscriptions.domain")
														: t("settings.subscriptions.domains")
												}
												description={certificateForm.provider !== "manual" ? t("settings.subscriptions.domainsHint") : undefined}
											>
												<UiInput
													placeholder={
														certificateForm.provider === "manual"
															? "example.com"
															: "example.com,sub.example.com"
													}
													value={certificateForm.domains}
													onChange={(event) =>
														setCertificateForm((previous) => ({
															...previous,
															domains: event.target.value,
														}))
													}
												/>
											</FormField>
										) : null}
									</div>

									{certificateForm.provider === "manual" ? (
										<div className="grid grid-cols-1 gap-4 md:grid-cols-2">
											<FormField label="fullchain.pem">
												<Textarea dir="ltr" value={certificateForm.fullchain} onChange={(event) =>
														setCertificateForm((previous) => ({
															...previous,
															fullchain: event.target.value,
														}))
													} className="font-mono min-h-[180px]" />
											</FormField>
											<FormField label="privkey.pem">
												<Textarea dir="ltr" value={certificateForm.privateKey} onChange={(event) =>
														setCertificateForm((previous) => ({
															...previous,
															privateKey: event.target.value,
														}))
													} className="font-mono min-h-[180px]" />
											</FormField>
										</div>
									) : null}
								</div>
							</div>
							<DialogFooter className="flex-row flex-wrap items-center justify-end gap-2 border-t px-5 py-3">
								<Button onClick={() => setCertificateDialogOpen(false)} disabled={isCertificateMutationLoading} variant="outline" size="sm">
									{t("cancel")}
								</Button>
								<Button type="submit" size="sm" loading={isCertificateMutationLoading}>
									{certificateForm.provider === "manual"
										? t("settings.subscriptions.importAction")
										: t("settings.subscriptions.issueAction")}
								</Button>
							</DialogFooter>
						</form>
					</DialogContent>
				</Dialog>
				<ConfirmDialog
				open={Boolean(certificateAction)}
				onClose={() => setCertificateAction(null)}
				onConfirm={() => {
					if (!certificateAction) return;
					if (certificateAction.type === "revoke") {
						revokeCertificateMutation.mutate(certificateAction.domain);
						return;
					}
					deleteCertificateMutation.mutate(certificateAction.domain);
				}}
				title={
					certificateAction?.type === "revoke"
						? t("settings.subscriptions.revokeTitle")
						: t("settings.subscriptions.deleteTitle")
				}
				description={t("settings.subscriptions.certificateActionWarning")}
				confirmLabel={
					certificateAction?.type === "revoke"
						? t("settings.subscriptions.revokeAction")
						: t("delete")
				}
				colorScheme={certificateAction?.type === "revoke" ? "orange" : "red"}
				loading={
					revokeCertificateMutation.isPending ||
					deleteCertificateMutation.isPending
				}
			/>
		</div>
	);
};
