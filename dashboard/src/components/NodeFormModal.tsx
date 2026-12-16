import {
	NodeTransportIdentityActions,
	NodeTransportStatus,
	useNodeControlTransport,
	type NodeTransportSettings,
	type NodeTransportUpdate,
} from "./NodeControlTransport";
import { Link } from "react-router-dom";
import { nodeConnectivitySettingsPath } from "utils/settingsTabs";
import { Alert, AlertDescription } from "components/ui/alert";
import { NodeInstallCommand } from "./NodeInstallCommand";
import { useQuery } from "@tanstack/react-query";
import { fetch as apiFetch, getAPIErrorMessage } from "service/http";
import { useEffectiveDefaults } from "service/defaults";
import { TagsSelect } from "components/labels/TagsSelect";
import {
	saveLabels,
	useInvalidateLabels,
	useLabelItems,
	useTags,
} from "service/labels";
import { AppleEmojiText } from "components/common/AppleEmojiText";
import { Button } from "components/ui/button";
import { Tooltip, TooltipContent, TooltipTrigger } from "components/ui/tooltip";
import { Collapsible, CollapsibleContent } from "components/ui/collapsible";
import { Textarea } from "components/ui/textarea";
import { toast } from "components/ui/sonner";
import { withClass } from "lib/withClass";

import { useSubmitTimers } from "hooks/useSubmitTimers";
import { useClipboard } from "hooks/useClipboard";

import {
	Dialog,
	DialogContent,
	DialogDescription,
	DialogFooter,
	DialogHeader,
	DialogTitle,
} from "components/ui/dialog";
import { nodeEntityPage } from "components/entityPage/EntityOverviews";
import { FormField } from "components/ui/form-field";
import { Input as UiInput } from "components/ui/input";
import { DataSizeField } from "components/ui/data-size-field";
import { NumberField } from "components/ui/number-field";
import { SegmentedControl } from "components/ui/segmented-control";
import { Switch as UiSwitch } from "components/ui/switch";
import { zodResolver } from "@hookform/resolvers/zod";
import { Server, Download, Copy, Eye, EyeOff, TriangleAlert } from "lucide-react";
import {
	getNodeDefaultValues,
	type NodeMutationPayload,
	type NodeType,
} from "contexts/NodesContext";
import {
	type FC,
	useCallback,
	useEffect,
	useId,
	useMemo,
	useState,
} from "react";
import { type Resolver, Controller, useForm } from "react-hook-form";
import { EmojiShortcodeInput } from "components/common/EmojiShortcodeInput";
import { useTranslation } from "react-i18next";
import { z } from "zod";
import {
	AnimatedSubmitButton,
	type AnimatedSubmitStatus,
} from "./common/AnimatedSubmitButton";

const EyeIconStyled = withClass(Eye, "w-4 h-4");
const EyeSlashIconStyled = withClass(EyeOff, "w-4 h-4");
const CopyIconStyled = withClass(Copy, "w-4 h-4");
const DownloadIconStyled = withClass(Download, "w-4 h-4");

const BYTES_IN_GB = 1024 * 1024 * 1024;
const getInputError = (error: unknown): string | undefined => {
	if (error && typeof error === "object" && "message" in error) {
		const message = (error as { message?: unknown }).message;
		return typeof message === "string" ? message : undefined;
	}
	return undefined;
};

const getFirstInputError = (value: unknown): string | undefined => {
	const direct = getInputError(value);
	if (direct) return direct;
	if (!value || typeof value !== "object") return undefined;
	for (const nested of Object.values(value as Record<string, unknown>)) {
		const message = getFirstInputError(nested);
		if (message) return message;
	}
	return undefined;
};

const isValidPort = (port: number | null) =>
	port != null && Number.isInteger(port) && port > 0 && port <= 65535;

const buildNodeInstallBundle = (
	certificate?: string | null,
	certificateKey?: string | null,
) => {
	const cert = certificate?.trim() ?? "";
	const key = certificateKey?.trim() ?? "";
	if (cert && key) {
		return `${cert}\n${key}\n`;
	}
	return cert;
};

const ProxyFormSchema = z.object({
	enabled: z.boolean(),
	type: z.enum(["http", "socks5"]),
	host: z.string(),
	port: z.number().nullable(),
	username: z.string(),
	password: z.string(),
	clearPassword: z.boolean(),
});

const EditableNodeSchema = z
	.object({
		direction: z.enum(["master_to_node", "node_to_master"]),
		name: z.string().trim().min(1).max(120),
		note: z.string().max(500),
		address: z.string().trim(),
		port: z.number().nullable(),
		usage_coefficient: z.coerce.number().positive(),
		data_limit: z.number().finite().nonnegative().nullable(),
		directProxy: ProxyFormSchema,
		reverseProxy: ProxyFormSchema,
		reverseCertificate: z.string().max(8192),
	})
	.superRefine((value, ctx) => {
		const direct = value.direction === "master_to_node";
		if (direct && !value.address) {
			ctx.addIssue({
				code: "custom",
				path: ["address"],
				message: "Node address is required",
			});
		}
		if (direct && !isValidPort(value.port)) {
			ctx.addIssue({
				code: "custom",
				path: ["port"],
				message: "Control port is required",
			});
		}
		const path = direct ? "directProxy" : "reverseProxy";
		const proxy = value[path];
		if (!proxy.enabled) return;
		if (!proxy.host.trim()) {
			ctx.addIssue({
				code: "custom",
				path: [path, "host"],
				message: "Proxy host is required",
			});
		}
		if (!isValidPort(proxy.port)) {
			ctx.addIssue({
				code: "custom",
				path: [path, "port"],
				message: "Proxy port is required",
			});
		}
	});
type NodeFormValues = z.output<typeof EditableNodeSchema>;
type ReverseProxyValues = NodeFormValues["reverseProxy"];

function reverseProxyChanged(proxy: ReverseProxyValues, saved: ReverseProxyValues) {
	return (
		proxy.enabled !== saved.enabled ||
		(proxy.enabled &&
			(proxy.type !== saved.type ||
				proxy.host.trim() !== saved.host ||
				proxy.port !== saved.port ||
				proxy.username !== saved.username ||
				proxy.clearPassword ||
				!!proxy.password))
	);
}

interface NodeFormModalProps {
	open: boolean;
	onClose: () => void;
	node?: NodeType;
	mutate: (
		data: NodeMutationPayload,
		options?: {
			onError?: (error: unknown) => void;
			onSuccess?: (data: NodeType) => void;
		},
	) => void;
	loading: boolean;
	isAddMode?: boolean;
	canConfigureConnectivity?: boolean;
	onSubmitSuccess?: (node: NodeType) => void;
}

export const NodeFormModal: FC<NodeFormModalProps> = ({
	open: isOpen,
	onClose,
	node,
	mutate,
	loading: isLoading,
	isAddMode = false,
	canConfigureConnectivity = false,
	onSubmitSuccess,
}) => {
	const { t } = useTranslation();

	const [showCertificate, setShowCertificate] = useState(false);
	const [submitStatus, setSubmitStatus] =
		useState<AnimatedSubmitStatus>("idle");
	const {
		closeTimerRef: successCloseTimerRef,
		clearSubmitTimers,
		showSubmitError,
	} = useSubmitTimers(setSubmitStatus);

	const formatDataLimitForInput = useCallback((value?: number | null) => {
		if (value == null || value <= 0) {
			return null;
		}
		const gbValue = value / BYTES_IN_GB;
		if (!Number.isFinite(gbValue)) {
			return null;
		}
		const rounded = Math.round(gbValue * 100) / 100;
		return rounded;
	}, []);

	const convertLimitToBytes = (value?: number | null) =>
		value === null || value === undefined
			? null
			: Math.round(value * BYTES_IN_GB);

	const directionId = useId();
	const proxyId = useId();
	const certificateId = useId();
	const nodeId = node?.id ?? undefined;
	const transport = useNodeControlTransport(nodeId, isOpen && !isAddMode);
	const [initialTransport, setInitialTransport] =
		useState<NodeTransportSettings>();
	const ready = isAddMode || !!initialTransport;

	const { data: effectiveDefaults } = useEffectiveDefaults(isOpen && isAddMode);
	const nodeDefaults = isAddMode ? effectiveDefaults?.nodes : undefined;

	const getDefaults = useCallback(
		(settings?: NodeTransportSettings): NodeFormValues => {
			const suggested: Partial<NodeType> = {};
			if (nodeDefaults?.port) suggested.port = nodeDefaults.port;
			if (nodeDefaults?.usage_coefficient) suggested.usage_coefficient = nodeDefaults.usage_coefficient;
			if (nodeDefaults?.data_limit_gb) suggested.data_limit = Math.round(nodeDefaults.data_limit_gb * BYTES_IN_GB);
			if (nodeDefaults?.note) suggested.note = nodeDefaults.note;
			const defaults = { ...getNodeDefaultValues(), ...suggested, ...node };
			return {
				direction: settings?.direction ?? "master_to_node",
				name: defaults.name,
				note: defaults.note ?? "",
				address: defaults.address,
				port: defaults.port ?? null,
				usage_coefficient: defaults.usage_coefficient,
				data_limit: formatDataLimitForInput(defaults.data_limit),
				directProxy: {
					enabled: !!defaults.proxy_enabled,
					type: defaults.proxy_type ?? "http",
					host: defaults.proxy_host ?? "",
					port: defaults.proxy_port ?? null,
					username: defaults.proxy_username ?? "",
					password: "",
					clearPassword: false,
				},
				reverseProxy: {
					enabled: !!settings?.reverse_proxy.type,
					type: settings?.reverse_proxy.type || "http",
					host: settings?.reverse_proxy.host ?? "",
					port: settings?.reverse_proxy.port || null,
					username: settings?.reverse_proxy.username ?? "",
					password: "",
					clearPassword: false,
				},
				reverseCertificate: "",
			};
		},
		[node, formatDataLimitForInput, nodeDefaults],
	);

	const form = useForm<NodeFormValues>({
		resolver: zodResolver(EditableNodeSchema) as Resolver<NodeFormValues>,
		defaultValues: getDefaults(),
	});
	const savedReverseProxy = useMemo(
		() => getDefaults(initialTransport).reverseProxy,
		[getDefaults, initialTransport],
	);

	const buildMutationPayload = (data: NodeFormValues): NodeMutationPayload => {
		const direct = data.direction === "master_to_node";
		const directionChanged =
			!!initialTransport && data.direction !== initialTransport.direction;
		const update: NodeTransportUpdate = {
			direction: data.direction,
			generation: initialTransport?.generation ?? 0,
		};
		const reverse = data.reverseProxy;
		const reverseChanged =
			!direct && reverseProxyChanged(reverse, savedReverseProxy);
		if (!direct && (isAddMode || reverseChanged)) {
			update.reverse_proxy = reverse.enabled
				? {
						type: reverse.type,
						host: reverse.host.trim(),
						port: reverse.port ?? 0,
						username: reverse.username,
					}
				: { type: "", host: "", port: 0, username: "" };
			if (reverse.enabled && reverse.username) {
				if (reverse.clearPassword) update.reverse_proxy_password = "";
				else if (reverse.password)
					update.reverse_proxy_password = reverse.password;
			}
		}
		const certificate = direct ? "" : data.reverseCertificate.trim();
		if (certificate) update.node_certificate_pem = certificate;
		const forward = data.directProxy;
		const forwardPassword = forward.clearPassword ? "" : forward.password || undefined;
		return {
			id: nodeId,
			name: data.name,
			note: data.note,
			usage_coefficient: data.usage_coefficient,
			data_limit:
				convertLimitToBytes(data.data_limit) ?? (isAddMode ? null : 0),
			...(direct
				? {
						address: data.address,
						control_port: data.port ?? undefined,
						proxy_enabled: forward.enabled,
						proxy_type: forward.enabled ? forward.type : null,
						proxy_host: forward.enabled ? forward.host.trim() : null,
						proxy_port: forward.enabled ? forward.port : null,
						proxy_username: forward.enabled ? forward.username : null,
						proxy_password:
							forward.enabled && forward.username ? forwardPassword : undefined,
					}
				: {}),
			...(isAddMode || directionChanged || reverseChanged || certificate
				? { transport: update }
				: {}),
		};
	};

	const { data: nodeLabels } = useLabelItems("node", isOpen);
	const { data: knownNodeTags = [] } = useTags("node", isOpen);
	const invalidateLabels = useInvalidateLabels();
	const originalTags = useMemo(
		() =>
			!isAddMode && node?.id != null
				? (nodeLabels?.items[String(node.id)]?.tags ?? [])
				: [],
		[isAddMode, node?.id, nodeLabels],
	);
	const [tags, setTags] = useState<string[]>([]);
	useEffect(() => {
		if (isOpen) setTags(originalTags);
	}, [originalTags, isOpen]);

	const nodeCertificateValue = !isAddMode
		? buildNodeInstallBundle(node?.node_certificate, node?.node_certificate_key)
		: "";
	const { onCopy: copyNodeCertificate, hasCopied: nodeCertificateCopied } =
		useClipboard(nodeCertificateValue);
	const direction = form.watch("direction");
	const direct = direction === "master_to_node";
	const nodeSettings = useQuery({
		queryKey: ["node-creation-settings"],
		queryFn: () => apiFetch<{ reverse_available: boolean; reverse_problem?: string }>("/node/settings"),
		enabled: isOpen && !direct,
		refetchInterval: (query) => isOpen && !direct && query.state.data?.reverse_available === false ? 5000 : false,
	});
	const reverseAvailable = nodeSettings.data?.reverse_available;
	const waitingForListener = !direct && reverseAvailable !== true;
	const [reverseProxy, reverseCertificate] = form.watch([
		"reverseProxy",
		"reverseCertificate",
	]);
	const blockedTransportUpdate =
		waitingForListener &&
		(isAddMode ||
			initialTransport?.direction !== "node_to_master" ||
			reverseProxyChanged(reverseProxy, savedReverseProxy) ||
			!!reverseCertificate.trim());

	const proxyPath = direct ? "directProxy" : "reverseProxy";
	const proxyEnabled = form.watch(`${proxyPath}.enabled`);
	const clearProxyPassword = form.watch(`${proxyPath}.clearPassword`);
	const hasProxyPassword = direct ? node?.proxy_has_password : initialTransport?.has_password;

	useEffect(() => {
		setInitialTransport(undefined);
		if (isOpen) {
			clearSubmitTimers();
			setSubmitStatus("idle");
			form.reset(getDefaults());
			setShowCertificate(false);
		}
	}, [isOpen, getDefaults, form, clearSubmitTimers]);

	useEffect(() => {
		if (isOpen && !isAddMode && transport.data && !initialTransport) {
			form.reset(getDefaults(transport.data));
			setInitialTransport(transport.data);
		}
	}, [isOpen, isAddMode, transport.data, initialTransport, form, getDefaults]);

	const handleSubmit = form.handleSubmit(
		(data) => {
			if (submitStatus !== "idle" || isLoading || !ready) return;
			const payload = buildMutationPayload(data);
			if (payload.transport?.direction === "node_to_master" && reverseAvailable !== true) return;
			clearSubmitTimers();
			setSubmitStatus("loading");
			mutate(payload, {
				onError: () => {
					if (payload.transport?.direction === "node_to_master") void nodeSettings.refetch();
					showSubmitError();
				},
				onSuccess: async (createdOrUpdatedNode) => {
					if (
						tags.join("\n") !== originalTags.join("\n") &&
						createdOrUpdatedNode?.id != null
					) {
						try {
							await saveLabels("node", createdOrUpdatedNode.id, { tags });
							await invalidateLabels();
						} catch {
							toast.error(t("labels.saveFailed"), { duration: 3500 });
						}
					}
					setSubmitStatus("success");
					successCloseTimerRef.current = window.setTimeout(() => {
						successCloseTimerRef.current = null;
						handleClose();
						window.setTimeout(() => {
							onSubmitSuccess?.(createdOrUpdatedNode);
						}, 0);
					}, 1000);
				},
			});
		},
		(errors) => {
			if (submitStatus !== "idle") return;
			const message =
				getFirstInputError(errors) || "Please fix the node form fields.";
			toast.error(message, { duration: 3500 });
			showSubmitError();
		},
	);

	const handleCopyNodeCertificate = () => {
		if (!nodeCertificateValue) return;
		copyNodeCertificate();
		toast.success(t("copied"), { duration: 2000 });
	};

	const handleDownloadNodeCertificate = () => {
		if (!nodeCertificateValue) return;
		const blob = new Blob([nodeCertificateValue], { type: "text/plain" });
		const url = URL.createObjectURL(blob);
		const anchor = document.createElement("a");
		anchor.href = url;
		anchor.download = "node_install_bundle.pem";
		anchor.click();
		URL.revokeObjectURL(url);
	};

	function handleClose() {
		clearSubmitTimers();
		setSubmitStatus("idle");
		setShowCertificate(false);
		onClose();
	}

	const { errors, isDirty } = form.formState;
	const proxyErrors = errors[proxyPath];
	const proxyTypeOptions: Array<{ value: "http" | "socks5"; label: string }> = [
		{ value: "http", label: "HTTP CONNECT" },
		{ value: "socks5", label: "SOCKS5" },
	];

	return (
		<Dialog
			section="nodes"
			page={!isAddMode && node ? nodeEntityPage(node) : undefined}
			open={isOpen}
			onOpenChange={(open) => {
				if (!open && !isLoading) handleClose();
			}}
		>
			<DialogContent className="flex max-h-[min(820px,calc(100dvh-8rem))] flex-col gap-0 overflow-hidden p-0 sm:max-w-2xl max-md:inset-x-3 max-md:w-auto max-md:top-[4.5rem] max-md:bottom-24 max-md:max-h-none max-md:max-w-none max-md:translate-x-0 max-md:translate-y-0">
				<form onSubmit={handleSubmit} className="flex min-h-0 flex-1 flex-col">
					<DialogHeader className="flex-row items-center gap-3 border-b px-5 py-3.5 pe-12 text-start sm:text-start">
						<div className="flex size-8 shrink-0 items-center justify-center rounded-full bg-primary text-primary-foreground">
							<Server className="size-4" />
						</div>
						<div className="min-w-0">
							<DialogTitle className="truncate text-base">
								{isAddMode ? t("nodes.addNewRebeccaNode") : t("nodes.editNode")}
							</DialogTitle>
							{!isAddMode && node?.name ? (
								<DialogDescription className="truncate">
									<AppleEmojiText>{node.name}</AppleEmojiText>
								</DialogDescription>
							) : null}
						</div>
					</DialogHeader>

					<div className="min-h-0 flex-1 overflow-y-auto px-5 py-4">
						{!ready ? (
							<p
								role={transport.isError ? "alert" : "status"}
								className="text-sm text-muted-foreground"
							>
								{transport.isError
									? getAPIErrorMessage(transport.error)
									: t("common.loading")}
							</p>
						) : (
							<div className="flex flex-col gap-5">
								<section className="space-y-2 rounded-lg border p-4">
									<FormField
										label={t("nodes.controlDirection")}
										htmlFor={directionId}
									>
										<select
											id={directionId}
											{...form.register("direction")}
											className="h-9 w-full rounded-md border bg-background px-3 text-sm"
										>
											<option value="master_to_node">
												{t("nodes.controlMasterToNode")}
											</option>
											<option
												value="node_to_master"
											>
												{t("nodes.controlNodeToMaster")}
											</option>
										</select>
									</FormField>
									<p className="text-xs text-muted-foreground">
										{t(
											direct
												? "nodes.directionDirectHint"
												: "nodes.directionReverseHint",
										)}
									</p>
									{waitingForListener && (
										nodeSettings.isPending ? (
											<output className="block text-xs text-muted-foreground">
												{t("nodeConnectivity.checking")}
											</output>
										) : (
											<Alert variant="destructive">
												<TriangleAlert className="size-4" aria-hidden="true" />
												<AlertDescription className="text-foreground!">
													<p>{nodeSettings.isError ? t("nodeConnectivity.loadError") : t("nodeConnectivity.unavailable")}</p>
													{canConfigureConnectivity ? (
														<Link to={nodeConnectivitySettingsPath} target="_blank" rel="noopener noreferrer" className="font-medium text-primary underline underline-offset-4">
															{t("nodeConnectivity.openSettings")}
														</Link>
													) : <p>{t("nodeConnectivity.contactAdmin")}</p>}
												</AlertDescription>
											</Alert>
										)
									)}
									{transport.data && (
										<NodeTransportStatus nodeId={nodeId} settings={transport.data} />
									)}
								</section>
								<section className="flex flex-col gap-4">
									<div className="grid grid-cols-1 gap-4 md:grid-cols-2">
										<FormField
											label={t("nodes.nodeName")}
											error={getInputError(errors?.name)}
										>
											<Controller
												control={form.control}
												name="name"
												render={({ field }) => (
													<EmojiShortcodeInput
														ref={field.ref}
														value={field.value ?? ""}
														onChange={field.onChange}
														onBlur={field.onBlur}
														placeholder="Rebecca-S2"
														maxLength={120}
														aria-invalid={Boolean(errors?.name) || undefined}
													/>
												)}
											/>
										</FormField>
										{direct && (
											<>
												<FormField
													label={t("nodes.nodeAddress")}
													error={getInputError(errors?.address)}
												>
													<UiInput
														dir="ltr"
														placeholder="192.168.1.1 or 2001:db8::1"
														aria-invalid={Boolean(errors?.address) || undefined}
														{...form.register("address")}
													/>
												</FormField>
												<FormField
													label={t("nodes.controlPort")}
													error={getInputError(errors?.port)}
												>
													<Controller
														control={form.control}
														name="port"
														render={({ field }) => (
															<NumberField
																inputMode="numeric"
																min={1}
																max={65535}
																placeholder="62050"
																doneLabel={t("common.done")}
																value={
																	field.value === undefined ||
																	field.value === null
																		? ""
																		: String(field.value)
																}
																onChange={(raw) =>
																	field.onChange(
																		raw.trim() === "" ? null : Number(raw),
																	)
																}
																invalid={Boolean(errors?.port)}
															/>
														)}
													/>
												</FormField>
											</>
										)}
										<FormField
											label={t("nodes.usageCoefficient")}
											error={getInputError(errors?.usage_coefficient)}
										>
											<Controller
												control={form.control}
												name="usage_coefficient"
												render={({ field }) => (
													<NumberField
														inputMode="decimal"
														step={0.01}
														min={0}
														placeholder="1"
														doneLabel={t("common.done")}
														value={
															field.value === undefined || field.value === null
																? ""
																: String(field.value)
														}
														onChange={(raw) => field.onChange(raw)}
														invalid={Boolean(errors?.usage_coefficient)}
													/>
												)}
											/>
										</FormField>
										<FormField
											label={t("nodes.dataLimitField")}
											description={t("nodes.dataLimitHint")}
											error={getInputError(errors?.data_limit)}
										>
											<Controller
												control={form.control}
												name="data_limit"
												render={({ field }) => (
													<DataSizeField
														placeholder={t("nodes.dataLimitPlaceholder")}
														valueGb={
															field.value === undefined || field.value === null
																? ""
																: String(field.value)
														}
														onChangeGb={(next) =>
															field.onChange(
																next.trim() === "" ? null : Number(next),
															)
														}
														invalid={Boolean(errors?.data_limit)}
													/>
												)}
											/>
										</FormField>
									</div>
									<FormField label={t("tags.title")}>
										<TagsSelect
											value={tags}
											onChange={setTags}
											options={knownNodeTags.map((item) => item.tag)}
										/>
									</FormField>
									<FormField
										label={t("fields.note")}
										error={getInputError(errors?.note)}
									>
										<Textarea
											rows={2}
											maxLength={500}
											{...form.register("note")}
										/>
									</FormField>
								</section>

								<section
									aria-labelledby={`${proxyId}-title`}
									className="flex flex-col gap-3 rounded-lg border p-4"
								>
									<div className="flex items-start justify-between gap-4">
										<div>
											<h3
												id={`${proxyId}-title`}
												className="text-sm font-semibold"
											>
												{t("nodes.proxySettings")}
											</h3>
											<p className="mt-1 text-xs text-muted-foreground">
												{t(
													direct ? "nodes.proxyHint" : "nodes.proxyReverseHint",
												)}
											</p>
										</div>
										<Controller
											key={proxyPath}
											control={form.control}
											name={`${proxyPath}.enabled`}
											render={({ field }) => (
												<UiSwitch
													aria-label={t("nodes.useProxy")}
													checked={field.value}
													onCheckedChange={field.onChange}
												/>
											)}
										/>
									</div>
									{proxyEnabled && (
										<div key={proxyPath} className="grid gap-3 sm:grid-cols-2">
											<FormField
												className="sm:col-span-2"
												label={t("nodes.proxyType")}
											>
												<Controller
													control={form.control}
													name={`${proxyPath}.type`}
													render={({ field }) => (
														<SegmentedControl<"http" | "socks5">
															label={t("nodes.proxyType")}
															value={field.value}
															options={proxyTypeOptions}
															onChange={field.onChange}
														/>
													)}
												/>
											</FormField>
											<FormField
												htmlFor={`${proxyId}-host`}
												label={t("nodes.proxyHost")}
												error={getInputError(proxyErrors?.host)}
											>
												<UiInput
													id={`${proxyId}-host`}
													dir="ltr"
													placeholder="proxy.example.com"
													{...form.register(`${proxyPath}.host`)}
												/>
											</FormField>
											<FormField
												label={t("nodes.proxyPort")}
												error={getInputError(proxyErrors?.port)}
											>
												<Controller
													control={form.control}
													name={`${proxyPath}.port`}
													render={({ field }) => (
														<NumberField
															inputMode="numeric"
															min={1}
															max={65535}
															placeholder="8080"
															doneLabel={t("common.done")}
															value={
																field.value == null ? "" : String(field.value)
															}
															onChange={(raw) =>
																field.onChange(
																	raw.trim() === "" ? null : Number(raw),
																)
															}
															invalid={Boolean(proxyErrors?.port)}
														/>
													)}
												/>
											</FormField>
											<FormField
												htmlFor={`${proxyId}-username`}
												label={t("nodes.proxyUsername")}
											>
												<UiInput
													id={`${proxyId}-username`}
													dir="ltr"
													autoComplete="off"
													{...form.register(`${proxyPath}.username`)}
												/>
											</FormField>
											<FormField
												htmlFor={`${proxyId}-password`}
												label={t("nodes.proxyPassword")}
											description={hasProxyPassword ? t("admins.passwordOptionalHint") : undefined}
											>
												<UiInput
													id={`${proxyId}-password`}
													dir="ltr"
													type="password"
													autoComplete="new-password"
												disabled={clearProxyPassword}
													{...form.register(`${proxyPath}.password`)}
												/>
											</FormField>
										{hasProxyPassword && (
												<label className="flex items-center gap-2 text-sm sm:col-span-2">
													<input
														type="checkbox"
													{...form.register(`${proxyPath}.clearPassword`)}
													/>
													{t("nodes.controlClearPassword")}
												</label>
											)}
										</div>
									)}
								</section>

								{nodeId != null && transport.data?.can_install && !isDirty && (
									<NodeInstallCommand
										key={transport.data.generation}
										nodeId={nodeId}
										generation={transport.data.generation}
										direction={transport.data.direction}
									/>
								)}

								{!isAddMode &&
									nodeId != null &&
									transport.data &&
									(nodeCertificateValue ||
										!direct ||
										transport.data.has_certificate) && (
										<details className="rounded-lg border p-4">
											<summary className="cursor-pointer text-sm font-medium">
												{t("nodes.controlAdvanced")}
											</summary>
											<div className="mt-4 flex flex-col gap-4">
												{nodeCertificateValue && (
													<section className="rounded-lg border bg-card/40 p-3.5">
														<div className="flex flex-wrap items-center justify-between gap-2">
															<p className="text-sm font-semibold">
																{t("nodes.certificate")}
															</p>
															<div className="flex flex-wrap items-center gap-1.5">
																<Button
																	type="button"
																	onClick={handleCopyNodeCertificate}
																	variant="outline"
																	size="xs"
																>
																	{<CopyIconStyled />}
																	{nodeCertificateCopied
																		? t("copied")
																		: t("copy")}
																</Button>
																<Button
																	type="button"
																	onClick={handleDownloadNodeCertificate}
																	variant="outline"
																	size="xs"
																>
																	{<DownloadIconStyled />}
																	{t("nodes.download-certificate")}
																</Button>
																<Tooltip>
																	<TooltipTrigger asChild>
																		<Button
																			type="button"
																			aria-label={t(
																				showCertificate
																					? "nodes.hide-certificate"
																					: "nodes.show-certificate",
																			)}
																			onClick={() =>
																				setShowCertificate((prev) => !prev)
																			}
																			variant="ghost"
																			size="xs"
																			className="size-7 p-0"
																		>
																			{showCertificate ? (
																				<EyeSlashIconStyled />
																			) : (
																				<EyeIconStyled />
																			)}
																		</Button>
																	</TooltipTrigger>
																	<TooltipContent>
																		{t(
																			showCertificate
																				? "nodes.hide-certificate"
																				: "nodes.show-certificate",
																		)}
																	</TooltipContent>
																</Tooltip>
															</div>
														</div>
														<Collapsible open={showCertificate}>
															<CollapsibleContent
																forceMount
																className="data-[state=closed]:hidden"
															>
																<div className="mt-3 max-h-[220px] overflow-auto rounded-md border bg-muted/40 p-3 font-mono text-[0.75rem] break-all">
																	{nodeCertificateValue}
																</div>
															</CollapsibleContent>
														</Collapsible>
													</section>
												)}
												{!direct && (
													<FormField
														htmlFor={certificateId}
														label={t("nodes.controlIdentity")}
													>
														<Textarea
															id={certificateId}
															dir="ltr"
															rows={3}
															{...form.register("reverseCertificate")}
														/>
														<p className="text-xs text-muted-foreground">
															{t("nodes.controlIdentityHint")}
														</p>
													</FormField>
												)}
												<NodeTransportIdentityActions
													nodeId={nodeId}
													settings={transport.data}
												/>
											</div>
										</details>
									)}
							</div>
						)}
					</div>

					<DialogFooter className="flex-row flex-wrap items-center justify-end gap-2 border-t px-5 py-3">
						<Button onClick={handleClose} variant="outline" size="sm">
							{t("cancel")}
						</Button>
						<div className="w-full sm:w-[180px]">
							<AnimatedSubmitButton
								status={submitStatus}
								idleContent={
									isAddMode ? t("nodes.addNode") : t("nodes.editNode")
								}
								successLabel={t("userDialog.submitSuccess")}
							disabled={isLoading || !ready || blockedTransportUpdate}
								type="submit"
							/>
						</div>
					</DialogFooter>
				</form>
			</DialogContent>

		</Dialog>
	);
};
