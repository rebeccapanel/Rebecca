import { OutboundOptions } from "./OutboundOptions";
import {
	applyOptions,
	optionGroups,
	type Edits,
} from "../utils/outboundOptions";
import {
	transportWarning,
	validateOutbound,
} from "../utils/outboundValidation";
import {
	type ProtocolValue,
	type OutboundFormValues,
	type OutboundSecurityValue,
	defaultValues,
	STREAM_NETWORK_OPTIONS_BY_PROTOCOL,
	mapJsonToFormValues,
	buildOutboundJson,
} from "../utils/outboundForm";
import { Button } from "components/ui/button";
import { Textarea } from "components/ui/textarea";
import { toast } from "components/ui/sonner";
import { withClass } from "lib/withClass";
import { Dialog, DialogContent, DialogFooter } from "components/ui/dialog";
import {
	ProxyField as FormField,
	ProxyFormHeader,
	ProxySection as FormSection,
	proxyDialogClass,
	FormControl,
	FormLabel,
} from "./xray/ProxyForm";
import { Switch } from "./ui/switch";
import { Alert, AlertDescription } from "./ui/alert";
import { CircleAlert, TriangleAlert } from "lucide-react";
import type { OptionSlot } from "./OutboundOptions";
import { Input as UiInput } from "components/ui/input";
import { NumberField } from "components/ui/number-field";
import { SegmentedControl } from "components/ui/segmented-control";
import { Tabs, TabsContent } from "components/ui/tabs";

import { SquarePen, Minus as MinusIconOutline, Plus } from "lucide-react";
import type { ReactNode } from "react";

import { cn } from "lib/cn";
import { type FC, useEffect, useMemo, useRef, useState } from "react";
import { Controller, useFieldArray, useForm, useWatch } from "react-hook-form";
import { EmojiShortcodeInput } from "components/common/EmojiShortcodeInput";
import { useTranslation } from "react-i18next";
import {
	ALPN_OPTION,
	Address_Port_Strategy,
	MODE_OPTION,
	Outbound,
	Protocols,
	SSMethods,
	StreamSettings,
	UTLS_FINGERPRINT,
	WireguardDomainStrategy,
} from "../utils/outbound";
import {
	parseWireguardImport,
	splitWireguardConfigs,
} from "utils/wireguardImport";
import { JsonEditor } from "./JsonEditor";
import { SearchableTagSelect } from "./common/SearchableTagSelect";
import { PropagationTargets } from "./xray/PropagationTargets";

const AddIcon = withClass(Plus, "");
const MinusIcon = withClass(MinusIconOutline, "");

interface OutboundModalProps {
	open: boolean;
	onClose: () => void;
	mode: "create" | "edit";
	initialOutbound?: Record<string, unknown> | null;
	existingTags: string[];
	sourceTarget: string;
	propagationBase: Record<string, unknown> | null;
	onSubmitOutbound: (
		outboundJson: unknown,
		targetIds: string[],
	) => Promise<void> | void;
}

const KCP_HEADER_TYPE_OPTIONS = [
	"none",
	"srtp",
	"utp",
	"wechat-video",
	"dtls",
	"wireguard",
	"dns",
] as const;

const XHTTP_MODE_OPTIONS = Object.values(MODE_OPTION);
const TLS_FINGERPRINT_OPTIONS = Object.values(UTLS_FINGERPRINT);
const TLS_ALPN_OPTIONS = Object.values(ALPN_OPTION);

export const OutboundModal: FC<OutboundModalProps> = ({
	open: isOpen,
	onClose,
	mode,
	initialOutbound,
	existingTags,
	sourceTarget,
	propagationBase,
	onSubmitOutbound,
}) => {
	const { t } = useTranslation();

	const [targetIds, setTargetIds] = useState<string[]>([]);
	const bgSubtle = "bg-gray-50 dark:bg-whiteAlpha-100";
	const {
		control,
		register,
		reset,
		handleSubmit,
		watch,
		getValues,
		setValue,
		formState: { errors, isValid },
	} = useForm<OutboundFormValues>({
		defaultValues,
		mode: "onChange",
		reValidateMode: "onChange",
		criteriaMode: "all",
	});
	useEffect(() => {
		register("tlsEnabled");
		register("realityEnabled");
	}, [register]);

	const { fields, append, remove } = useFieldArray({
		control,
		name: "wireguardPeers",
	});
	const protocol = watch("protocol");
	const currentTag = watch("tag");
	const network = watch("network");
	const tlsEnabled = watch("tlsEnabled");
	const realityEnabled = watch("realityEnabled");
	const tcpType = watch("tcpType");

	const muxEnabled = watch("muxEnabled");
	const sockoptEnabled = watch("sockoptEnabled");
	const requiredMessage = t("validation.required");
	const invalidPortMessage = t("validation.invalidPort");
	const typedProtocol = (protocol as ProtocolValue) || Protocols.VLESS;

	const requiresEndpoint = !(
		[
			Protocols.Freedom,
			Protocols.Loopback,
			Protocols.Direct,
			Protocols.Block,
			Protocols.Blackhole,
			Protocols.DNS,
			Protocols.Wireguard,
		] as ProtocolValue[]
	).includes(typedProtocol);
	const requiresId = (
		[Protocols.VMess, Protocols.VLESS] as ProtocolValue[]
	).includes(typedProtocol);
	const requiresPassword = (
		[Protocols.Trojan, Protocols.Shadowsocks] as ProtocolValue[]
	).includes(typedProtocol);
	const supportsUserPass = (
		[Protocols.Socks, Protocols.HTTP] as ProtocolValue[]
	).includes(typedProtocol);
	const requiresMethod = typedProtocol === Protocols.Shadowsocks;

	const formValues = useWatch({ control }) as OutboundFormValues;
	const formBodyRef = useRef<HTMLDivElement | null>(null);
	const [activeTab, setActiveTab] = useState(0);
	const [source, setSource] = useState<Record<string, any> | null>(null);
	const [edits, setEdits] = useState<Edits>({});
	const [jsonText, setJsonText] = useState("");
	const groups = optionGroups(
		formValues,
		source?.protocol === protocol ? source : {},
	);
	const serialize = (values: OutboundFormValues) =>
		applyOptions(buildOutboundJson(values, source), groups, edits);
	const warning = transportWarning({
		protocol,
		settings: {
			address: formValues.address,
			encryption: formValues.encryption,
		},
		streamSettings: {
			security: tlsEnabled ? "tls" : realityEnabled ? "reality" : "none",
		},
	});
	const [jsonError, setJsonError] = useState<string | null>(null);
	const [configInput, setConfigInput] = useState("");

	const streamNetworkOptions = useMemo(
		() => STREAM_NETWORK_OPTIONS_BY_PROTOCOL[typedProtocol] ?? [],
		[typedProtocol],
	);

	const capabilityProbe = new Outbound(
		"probe",
		typedProtocol,
		{},
		new StreamSettings(network),
	);
	const canStream = capabilityProbe.canEnableStream();
	const canTls = capabilityProbe.canEnableTls();
	const canReality = capabilityProbe.canEnableReality();
	const canMux = capabilityProbe.canEnableMux();
	const canTlsFlow = capabilityProbe.canEnableTlsFlow();
	const canAnySecurity = canTls || canReality;

	useEffect(() => {
		if (!isOpen) {
			return;
		}
		setActiveTab(0);
		setTargetIds([]);
		setJsonError(null);
		setConfigInput("");
		const baseValues = initialOutbound
			? mapJsonToFormValues(initialOutbound)
			: defaultValues;
		setSource(initialOutbound ?? null);
		setEdits({});
		reset(baseValues);
		setJsonText("");
	}, [initialOutbound, isOpen, reset]);

	const protocolOptions = Object.values(Protocols);
	const changeProtocol = (value: string) => {
		if (value === protocol) return;
		const fixed = value === "masque" || value === "hysteria";
		setEdits({});
		reset({
			...defaultValues,
			tag: getValues("tag"),
			sendThrough: getValues("sendThrough"),
			protocol: value,
			network: fixed ? value : "tcp",
			tlsEnabled: fixed,
		});
		setSource(null);
	};
	const handleJsonEditorChange = (value: string) => {
		setJsonText(value);
		try {
			const parsed = JSON.parse(value);
			setJsonError(null);
			if (
				!parsed ||
				typeof parsed !== "object" ||
				Array.isArray(parsed) ||
				typeof parsed.protocol !== "string" ||
				!parsed.protocol.trim()
			)
				throw Error("Expected an outbound with a protocol");
			const mapped = mapJsonToFormValues(parsed);
			buildOutboundJson(mapped, parsed);
			setSource(parsed);
			setEdits({});
			reset(mapped);
		} catch (error: any) {
			setJsonError(error.message);
		}
	};

	const handleConfigToJson = () => {
		const trimmed = configInput.trim();
		if (!trimmed) {
			toast.error(t("pages.outbound.configEmpty"));
			return;
		}
		const wgConfigs = splitWireguardConfigs(trimmed);
		const wg = parseWireguardImport(wgConfigs[0]);
		if (wg) {
			if (!wg.ok) {
				toast.error(t("pages.outbound.configParseFailedTitle"), {
					description: wg.error,
					duration: 4000,
				});
				return;
			}
			const formatted = JSON.stringify(wg.outbound, null, 2);
			const remaining = wgConfigs.slice(1);
			setConfigInput(remaining.join("\n\n"));
			handleJsonEditorChange(formatted);
			toast.success(t("pages.outbound.configConvertedTitle"), {
				description: t("pages.outbound.configConvertedDesc"),
				duration: 2000,
			});
			if (remaining.length > 0) {
				toast.info(
					t("pages.outbound.configMoreWireguard", { count: remaining.length }),
					{ duration: 5000 },
				);
			}
			if (wg.warnings.length > 0) {
				toast.warning(wg.warnings.join(" "), { duration: 5000 });
			}
			return;
		}
		const outboundFromLink = Outbound.fromLink(trimmed);
		if (!outboundFromLink) {
			toast.error(t("pages.outbound.configParseFailedTitle"), {
				description: t("pages.outbound.configParseFailedDesc"),
				duration: 2500,
			});
			return;
		}
		const json = outboundFromLink.toJson();
		const formatted = JSON.stringify(json, null, 2);
		setConfigInput("");
		handleJsonEditorChange(formatted);
		toast.success(t("pages.outbound.configConvertedTitle"), {
			description: t("pages.outbound.configConvertedDesc"),
			duration: 2000,
		});
	};

	const submitValues = async (values: OutboundFormValues) => {
		try {
			if (jsonError) throw Error(jsonError);
			const outboundJson =
				activeTab === 1 ? JSON.parse(jsonText) : serialize(values);
			validateOutbound(outboundJson);

			await onSubmitOutbound(outboundJson, targetIds);
			toast.success(
				mode === "edit"
					? t("pages.xray.outbound.updated")
					: t("pages.xray.outbound.addOutbound"),
				{ duration: 2000 },
			);
			onClose();
		} catch (error: any) {
			toast.error(
				error?.data?.detail ||
					error?.message ||
					t("pages.xray.outbound.saveFailed"),
				{ duration: 3000 },
			);
		}
	};
	const onSubmit =
		activeTab === 1
			? (event: React.FormEvent<HTMLFormElement>) => {
					event.preventDefault();
					return submitValues(getValues());
				}
			: handleSubmit(submitValues);
	const handleClose = () => {
		onClose();
	};

	const handleTabChange = (index: number) => {
		if (index === 1) {
			try {
				setJsonText(JSON.stringify(serialize(getValues()), null, 2));
				setJsonError(null);
			} catch (e) {
				toast.error((e as Error).message);
				return;
			}
		} else if (activeTab === 1 && jsonError) {
			toast.error(jsonError);
			return;
		}
		formBodyRef.current?.scrollTo({ top: 0 });
		setActiveTab(index);
	};

	const fieldError = (name: keyof OutboundFormValues) =>
		(errors as unknown as Record<string, { message?: string } | undefined>)[
			name
		]?.message;
	const textField = (
		name: keyof OutboundFormValues,
		label: ReactNode,
		placeholder?: string,
		rules?: Parameters<typeof register>[1],
	) => (
		<FormField label={label} error={fieldError(name)}>
			<UiInput placeholder={placeholder} {...register(name, rules as never)} />
		</FormField>
	);
	const shortcodeTextField = (
		name: keyof OutboundFormValues,
		label: ReactNode,
		placeholder?: string,
		rules?: Parameters<typeof register>[1],
	) => (
		<FormField label={label} error={fieldError(name)}>
			<Controller
				control={control}
				name={name}
				rules={rules as never}
				render={({ field }) => (
					<EmojiShortcodeInput
						ref={field.ref}
						value={String(field.value ?? "")}
						onChange={field.onChange}
						onBlur={field.onBlur}
						placeholder={placeholder}
					/>
				)}
			/>
		</FormField>
	);
	const numberField = (
		name: keyof OutboundFormValues,
		label: ReactNode,
		options: {
			min?: number;
			max?: number;
			placeholder?: string;
			required?: boolean;
		} = {},
	) => (
		<FormField label={label} error={fieldError(name)}>
			<Controller
				control={control}
				name={name}
				rules={{
					required: options.required ? requiredMessage : false,
					min:
						options.min === undefined
							? undefined
							: { value: options.min, message: invalidPortMessage },
					max:
						options.max === undefined
							? undefined
							: { value: options.max, message: invalidPortMessage },
				}}
				render={({ field }) => (
					<NumberField
						inputMode="numeric"
						min={options.min}
						max={options.max}
						placeholder={options.placeholder}
						doneLabel={t("common.done")}
						value={
							field.value === undefined ||
							field.value === null ||
							Number.isNaN(field.value)
								? ""
								: String(field.value)
						}
						onChange={(raw) =>
							field.onChange(raw.trim() === "" ? undefined : Number(raw))
						}
						invalid={Boolean(fieldError(name))}
					/>
				)}
			/>
		</FormField>
	);
	const optionsFor = (slot: OptionSlot) => (
		<OutboundOptions
			slot={slot}
			form={formValues}
			groups={groups}
			edits={edits}
			onEdit={(path, value) => setEdits((prev) => ({ ...prev, [path]: value }))}
		/>
	);
	const switchRow = (name: keyof OutboundFormValues, title: string) => (
		<FormControl className="flex items-center">
			<FormLabel
				className="mb-0"
				helpKey={
					name === "sockoptEnabled" ? "inbounds.sockopt.enableHelp" : undefined
				}
			>
				{title}
			</FormLabel>
			<Controller
				control={control}
				name={name}
				render={({ field }) => (
					<Switch
						aria-label={title}
						checked={Boolean(field.value)}
						onCheckedChange={field.onChange}
					/>
				)}
			/>
		</FormControl>
	);
	const selectField = (
		name: keyof OutboundFormValues,
		label: ReactNode,
		options: (string | { value: string; label?: string; disabled?: boolean })[],
		placeholder?: string,
	) => (
		<FormField
			helpKey={name === "network" ? "inbounds.networkHelp" : undefined}
			label={label}
			error={fieldError(name)}
		>
			<Controller
				control={control}
				name={name}
				render={({ field }) => (
					<SearchableTagSelect
						mode="single"
						options={options}
						value={(field.value as string | undefined) ?? ""}
						onChange={(value) => {
							if (name === "network" && value === "xdrive")
								setValue("flow", "");
							if (name === "protocol") {
								changeProtocol(String(value));
								return;
							}
							if (
								name === "network" &&
								realityEnabled &&
								!["tcp", "grpc", "xhttp"].includes(String(value))
							)
								setValue("realityEnabled", false);
							field.onChange(value as string);
						}}
						placeholder={placeholder ?? ""}
						searchPlaceholder={t("search")}
					/>
				)}
			/>
		</FormField>
	);

	return (
		<Dialog
			open={isOpen}
			onOpenChange={(next) => {
				if (!next) handleClose();
			}}
		>
			<DialogContent
				className={proxyDialogClass}
				onOpenAutoFocus={() => {
					// Start at Basic settings after the dialog has placed focus.
					requestAnimationFrame(() => formBodyRef.current?.scrollTo({ top: 0 }));
				}}
			>
				<form onSubmit={onSubmit} className="flex min-h-0 flex-1 flex-col">
					<Tabs
						value={String(activeTab)}
						onValueChange={(value) => handleTabChange(Number(value))}
						className="flex min-h-0 flex-1 flex-col"
					>
						<ProxyFormHeader
							activeTab={activeTab}
							formBodyRef={formBodyRef}
							title={
								mode === "edit"
									? t("pages.xray.outbound.editOutbound")
									: t("pages.xray.outbound.addOutbound")
							}
							protocol={typedProtocol.toUpperCase()}
							targetsLabel={t("pages.xray.propagate.tab")}
						/>
						<div
							ref={formBodyRef}
							className="min-h-0 flex-1 overflow-y-auto px-4 py-3 md:px-5 md:py-4"
						>
							<TabsContent
								value="0"
								forceMount
								className="mt-0 data-[state=inactive]:hidden"
							>
								<div className="flex flex-col items-stretch gap-6">
									<FormSection
										id="basic"
										title={t("pages.outbound.basicSettings")}
									>
										<div className="grid grid-cols-1 gap-4 md:grid-cols-2">
											{shortcodeTextField(
												"tag",
												t("pages.xray.outbound.tag"),
												"outbound-tag",
												{
													validate: (value: string) => {
														const tag = value.trim();
														if (!tag) return requiredMessage;
														const originalTag = String(
															initialOutbound?.tag ?? "",
														);
														return (
															!existingTags.includes(tag) ||
															(mode === "edit" && tag === originalTag) ||
															t("pages.xray.outbound.tagExists")
														);
													},
												} as never,
											)}
											{selectField(
												"protocol",
												t("protocol"),
												protocolOptions,
												t("protocol"),
											)}
											{textField(
												"sendThrough",
												t("pages.xray.outbound.sendThrough"),
												"0.0.0.0",
											)}
											{optionsFor("basic")}
										</div>
									</FormSection>
									{typedProtocol === Protocols.Loopback && (
										<FormSection id="loopback" title="Loopback">
											{optionsFor("account")}
										</FormSection>
									)}

									{requiresEndpoint ? (
										<FormSection
											id="endpoint"
											title={t("pages.outbound.endpoint")}
										>
											<div className="grid grid-cols-1 gap-4 md:grid-cols-2">
												{textField(
													"address",
													t("pages.outbound.address"),
													"example.com",
													{
														required: requiresEndpoint
															? requiredMessage
															: false,
													},
												)}
												{numberField("port", t("port"), {
													min: 1,
													max: 65535,
													required: requiresEndpoint,
												})}
											</div>
											<div className="grid grid-cols-1 gap-4 md:grid-cols-2">
												{requiresId
													? textField("id", "ID", "UUID", {
															required: requiresId ? requiredMessage : false,
														})
													: requiresPassword
														? textField("password", t("password"), "password", {
																required: requiresPassword
																	? requiredMessage
																	: false,
															})
														: typedProtocol === Protocols.Hysteria
															? textField(
																	"hysteriaAuth",
																	t("pages.outbound.hysteriaAuth"),
																	"auth",
																)
															: supportsUserPass
																? textField("user", t("username"), "username")
																: null}
												{supportsUserPass &&
													textField("pass", t("password"), "password")}
											</div>
											{typedProtocol === Protocols.Shadowsocks ? (
												<div className="grid grid-cols-1 gap-4 md:grid-cols-2">
													<FormField
														label={t("pages.outbound.method")}
														error={fieldError("method")}
													>
														<Controller
															control={control}
															name="method"
															rules={{
																required: requiresMethod
																	? requiredMessage
																	: false,
															}}
															render={({ field }) => (
																<SearchableTagSelect
																	mode="single"
																	options={Object.values(SSMethods)}
																	value={field.value ?? ""}
																	onChange={(value) =>
																		field.onChange(value as string)
																	}
																	placeholder={t("pages.outbound.method")}
																	searchPlaceholder={t("search")}
																/>
															)}
														/>
													</FormField>
													{switchRow(
														"ssIvCheck",
														`${t("pages.outbound.ivCheck")} (legacy)`,
													)}
												</div>
											) : null}
											{typedProtocol === Protocols.Hysteria ? (
												<div className="grid grid-cols-1 gap-4 md:grid-cols-2">
													{numberField("hysteriaVersion", t("redisVersion"), {
														min: 2,
														max: 2,
													})}
													{numberField(
														"hysteriaUdpIdleTimeout",
														t("inbounds.hysteria.udpIdleTimeout"),
														{ min: 0, max: 600 },
													)}
												</div>
											) : null}
											{typedProtocol === Protocols.VLESS ? (
												<div className="grid grid-cols-1 gap-4 md:grid-cols-2">
													{textField("reverseTag", "Reverse tag")}
													{textField(
														"encryption",
														t("pages.outbound.encryption"),
														"none",
													)}
													{canTlsFlow
														? textField("flow", "Flow", "xtls-rprx-vision")
														: null}
												</div>
											) : null}
											{typedProtocol === Protocols.VMess
												? textField(
														"vnextEncryption",
														t("pages.outbound.security"),
														"auto",
													)
												: null}
											{optionsFor("account")}
										</FormSection>
									) : null}

									{typedProtocol === Protocols.DNS ? (
										<FormSection
											id="dns"
											title={t("pages.outbound.dnsSettings")}
										>
											<div className="grid grid-cols-1 gap-4 md:grid-cols-3">
												{selectField(
													"dnsNetwork",
													"rewriteNetwork",
													["udp", "tcp"],
													t("pages.outbound.network"),
												)}
												{numberField("dnsPort", "rewritePort", {
													min: 1,
													max: 65535,
												})}
												{textField("dnsAddress", "rewriteAddress", "8.8.8.8")}
											</div>
											{optionsFor("account")}
										</FormSection>
									) : null}

									{typedProtocol === Protocols.Freedom ||
									typedProtocol === Protocols.Direct ? (
										<FormSection
											id="freedom"
											title={t("pages.outbound.freedom")}
										>
											{textField(
												"freedomStrategy",
												t("pages.outbound.strategy"),
												"UseIP",
											)}
											{optionsFor("account")}
										</FormSection>
									) : null}

									{typedProtocol === Protocols.Blackhole ||
									typedProtocol === Protocols.Block ? (
										<FormSection
											id="blackhole"
											title={t("pages.outbound.blackhole")}
										>
											<div className="grid grid-cols-1 gap-4 md:grid-cols-2">
												{textField(
													"blackholeResponse",
													t("pages.outbound.response"),
													"none",
												)}
												{(watch("blackholeResponse") || "").toLowerCase() ===
												"custom"
													? textField(
															"blackholeCustomResponseData",
															"Custom response data (Base64, Xray 26.9.8+)",
															undefined,
															{
																validate: (value) =>
																	/^(?:[A-Za-z0-9+/]{4})*(?:[A-Za-z0-9+/]{2}==|[A-Za-z0-9+/]{3}=)?$/.test(
																		String(value ?? ""),
																	) || "Use standard Base64.",
															},
														)
													: null}
											</div>
										</FormSection>
									) : null}

									{typedProtocol === Protocols.Wireguard ? (
										<FormSection
											id="wireguard"
											title={t("pages.outbound.wireguard")}
										>
											<div className="grid grid-cols-1 gap-4 md:grid-cols-2">
												{textField(
													"wireguardSecret",
													t("pages.outbound.secretKey"),
												)}
												{textField(
													"wireguardAddress",
													t("pages.outbound.address"),
													"10.0.0.1/32",
												)}
												{numberField("wireguardMtu", "MTU")}
												{numberField("wireguardWorkers", "Workers (legacy)")}
												<FormField label="Domain Strategy (legacy)">
													<Controller
														control={control}
														name="wireguardDomainStrategy"
														render={({ field }) => (
															<SearchableTagSelect
																mode="single"
																options={[
																	{
																		value: "",
																		label: t("userDialog.flow.none"),
																	},
																	...WireguardDomainStrategy,
																]}
																value={field.value ?? ""}
																onChange={(value) =>
																	field.onChange(value as string)
																}
																placeholder={t("userDialog.flow.none")}
																searchPlaceholder={t("search")}
															/>
														)}
													/>
												</FormField>
												{textField(
													"wireguardRemoteDNS",
													"Remote DNS (Xray 26.9.8+)",
													"1.1.1.1,8.8.8.8",
												)}
												{textField("wireguardReserved", "Reserved", "1,2,3")}
											</div>
											{switchRow("wireguardNoKernelTun", "No Kernel Tun")}
											<div className="flex flex-col gap-3">
												<div className="flex flex-row items-center justify-between gap-2">
													<p className="text-sm font-semibold">
														{t("pages.outbound.peer")}
													</p>
													<Button
														type="button"
														aria-label={t("add")}
														onClick={() =>
															append({
																publicKey: "",
																allowedIPs: "0.0.0.0/0,::/0",
																endpoint: "",
																keepAlive: 0,
																presharedKey: "",
															})
														}
														variant="outline"
														size="sm"
														className="size-8 p-0"
													>
														<AddIcon className="size-3" />
													</Button>
												</div>
												{fields.map((field, index) => (
													<div
														key={field.id}
														className={cn(
															"flex flex-col gap-3 rounded-lg border border-panel-border! bg-card/40 p-3",
															bgSubtle,
														)}
													>
														<div className="flex flex-row items-end gap-2">
															<div className="min-w-0 flex-1">
																<FormField
																	label={t("pages.outbound.publicKey")}
																>
																	<UiInput
																		{...register(
																			`wireguardPeers.${index}.publicKey` as const,
																		)}
																	/>
																</FormField>
															</div>
															{fields.length > 1 ? (
																<Button
																	type="button"
																	aria-label={t("delete")}
																	onClick={() => remove(index)}
																	variant="ghost"
																	size="sm"
																	className="size-8 p-0"
																>
																	<MinusIcon className="size-3" />
																</Button>
															) : null}
														</div>
														<div className="grid grid-cols-1 gap-3 md:grid-cols-2">
															<FormField label={t("pages.outbound.allowedIPs")}>
																<UiInput
																	{...register(
																		`wireguardPeers.${index}.allowedIPs` as const,
																	)}
																/>
															</FormField>
															<FormField label={t("pages.outbound.endpoint")}>
																<UiInput
																	{...register(
																		`wireguardPeers.${index}.endpoint` as const,
																	)}
																/>
															</FormField>
															<FormField label="Email">
																<UiInput
																	{...register(
																		`wireguardPeers.${index}.email` as const,
																	)}
																/>
															</FormField>
															<FormField label="Level">
																<UiInput
																	type="number"
																	min={0}
																	{...register(
																		`wireguardPeers.${index}.level` as const,
																		{ valueAsNumber: true },
																	)}
																/>
															</FormField>
															<FormField label={t("pages.outbound.keepAlive")}>
																<UiInput
																	type="number"
																	{...register(
																		`wireguardPeers.${index}.keepAlive` as const,
																		{ valueAsNumber: true },
																	)}
																/>
															</FormField>
															<FormField
																label={t("pages.outbound.presharedKey")}
															>
																<UiInput
																	{...register(
																		`wireguardPeers.${index}.presharedKey` as const,
																	)}
																/>
															</FormField>
														</div>
													</div>
												))}
											</div>
										</FormSection>
									) : null}

									{canStream ? (
										<FormSection
											id="stream"
											title={t("inbounds.streamSettings")}
										>
											<div className="grid grid-cols-1 gap-4 md:grid-cols-2">
												{selectField(
													"network",
													t("pages.outbound.network"),
													streamNetworkOptions,
													t("pages.outbound.network"),
												)}
												<FormField
													helpKey="inbounds.securityHelp"
													label={t("pages.outbound.security")}
												>
													<SegmentedControl<string>
														label={t("pages.outbound.security")}
														value={
															realityEnabled && canReality
																? "reality"
																: tlsEnabled && canTls
																	? "tls"
																	: "none"
														}
														options={[
															{
																value: "none",
																label: t("userDialog.flow.none"),
																disabled: typedProtocol === Protocols.Hysteria,
															},
															{ value: "tls", label: "TLS", disabled: !canTls },
															{
																value: "reality",
																label: "Reality",
																disabled: !canReality,
															},
														]}
														onChange={(next) => {
															const security = next as OutboundSecurityValue;
															setValue("tlsEnabled", security === "tls");
															setValue(
																"realityEnabled",
																security === "reality",
															);
															if (
																security === "reality" &&
																!getValues("realityFingerprint")
															)
																setValue("realityFingerprint", "chrome");
															if (security !== "tls") {
																setValue("tlsServerName", "");
																setValue("tlsFingerprint", "");
																setValue("tlsAlpn", "");
																setValue("tlsEchConfigList", "");
																setValue("tlsPinnedPeerCertSha256", "");
																setValue("tlsVerifyPeerCertByName", "");
															}
															if (security !== "reality") {
																setValue("realityServerName", "");
																setValue("realityFingerprint", "");
																setValue("realityPublicKey", "");
																setValue("realityShortId", "");
																setValue("realitySpiderX", "");
																setValue("realityMldsa65Verify", "");
															}
														}}
													/>
												</FormField>
												{network === "tcp"
													? selectField(
															"tcpType",
															t("pages.outbound.tcpHeader"),
															["none", "http"],
															t("pages.outbound.tcpHeader"),
														)
													: null}
												{network === "kcp"
													? selectField(
															"kcpType",
															t("pages.outbound.kcpHeader"),
															[...KCP_HEADER_TYPE_OPTIONS],
															t("pages.outbound.kcpHeader"),
														)
													: null}
												{network === "xhttp"
													? selectField(
															"xhttpMode",
															"Mode",
															[
																{ value: "", label: t("userDialog.flow.none") },
																...XHTTP_MODE_OPTIONS,
															],
															t("userDialog.flow.none"),
														)
													: null}
											</div>
											{network === "tcp" && tcpType === "http" ? (
												<div className="grid grid-cols-1 gap-4 md:grid-cols-2">
													{textField("tcpHost", t("host"))}
													{textField("tcpPath", t("path"))}
												</div>
											) : null}
											{network === "kcp" ? (
												<div className="grid grid-cols-1 gap-4 md:grid-cols-2">
													{textField("kcpSeed", t("inbounds.kcp.seed"))}
												</div>
											) : null}
											{network === "ws" ? (
												<div className="grid grid-cols-1 gap-4 md:grid-cols-2">
													{textField("wsHost", t("host"))}
													{textField("wsPath", t("path"))}
												</div>
											) : null}
											{network === "grpc" ? (
												<>
													<div className="grid grid-cols-1 gap-4 md:grid-cols-2">
														{textField("grpcServiceName", t("serviceName"))}
														{textField("grpcAuthority", "Authority")}
													</div>
													{switchRow(
														"grpcMultiMode",
														t("inbounds.grpc.multiMode"),
													)}
												</>
											) : null}
											{network === "httpupgrade" ? (
												<div className="grid grid-cols-1 gap-4 md:grid-cols-2">
													{textField("httpupgradeHost", t("host"))}
													{textField("httpupgradePath", t("path"))}
												</div>
											) : null}
											{network === "xhttp" ? (
												<div className="flex flex-col gap-4">
													<div className="grid grid-cols-1 gap-4 md:grid-cols-2">
														{textField("xhttpHost", t("host"))}
														{textField("xhttpPath", t("path"))}
													</div>
													{formValues?.xhttpMode === "stream-up" ||
													formValues?.xhttpMode === "stream-one"
														? switchRow("xhttpNoGRPCHeader", "No gRPC Header")
														: null}
													{formValues?.xhttpMode === "packet-up"
														? textField(
																"xhttpScMinPostsIntervalMs",
																"Min Upload Interval (Ms)",
															)
														: null}
													<div className="grid grid-cols-1 gap-4 md:grid-cols-2">
														{textField(
															"xhttpXmuxMaxConcurrency",
															"Max Concurrency",
														)}
														{textField(
															"xhttpXmuxMaxConnections",
															"Max Connections",
														)}
														{textField(
															"xhttpXmuxCMaxReuseTimes",
															"Max Reuse Times",
														)}
														{textField(
															"xhttpXmuxHMaxRequestTimes",
															"Max Request Times",
														)}
														{textField(
															"xhttpXmuxHMaxReusableSecs",
															"Max Reusable Secs",
														)}
														{numberField(
															"xhttpXmuxHKeepAlivePeriod",
															"Keep Alive Period",
														)}
													</div>
												</div>
											) : null}
											{warning && (
												<Alert className="rounded-md">
													<TriangleAlert className="size-4" />
													<AlertDescription>{warning}</AlertDescription>
												</Alert>
											)}
											{optionsFor("stream")}
										</FormSection>
									) : null}

									{canAnySecurity && (tlsEnabled || realityEnabled) ? (
										<FormSection
											id="security"
											title={
												realityEnabled
													? t("inbounds.reality.title")
													: t("inbounds.tls.title")
											}
										>
											{tlsEnabled && canTls ? (
												<div className="grid grid-cols-1 gap-4 md:grid-cols-2">
													{textField("tlsServerName", "SNI", "example.com")}
													{selectField(
														"tlsFingerprint",
														"uTLS",
														[
															{ value: "", label: t("userDialog.flow.none") },
															...TLS_FINGERPRINT_OPTIONS,
														],
														t("userDialog.flow.none"),
													)}
													{textField(
														"tlsAlpn",
														"ALPN",
														TLS_ALPN_OPTIONS.join(","),
													)}
													{textField("tlsEchConfigList", "ECH Config List")}
													{textField(
														"tlsPinnedPeerCertSha256",
														"Certificate SHA-256 pin",
													)}
													{textField(
														"tlsVerifyPeerCertByName",
														"Verify certificate name",
														"example.com",
													)}
												</div>
											) : null}
											{realityEnabled && canReality ? (
												<div className="grid grid-cols-1 gap-4 md:grid-cols-2">
													{textField("realityServerName", "SNI")}
													{selectField(
														"realityFingerprint",
														"uTLS",
														[
															{ value: "", label: t("userDialog.flow.none") },
															...TLS_FINGERPRINT_OPTIONS,
														],
														t("userDialog.flow.none"),
													)}
													{textField(
														"realityPublicKey",
														"Password / Public key",
													)}
													{textField(
														"realityShortId",
														t("pages.outbound.shortId"),
													)}
													{textField("realitySpiderX", "SpiderX")}
													<FormField
														label="mldsa65 Verify"
														error={fieldError("realityMldsa65Verify")}
													>
														<Textarea
															rows={3}
															{...register("realityMldsa65Verify")}
														/>
													</FormField>
												</div>
											) : null}
											{optionsFor("security")}
										</FormSection>
									) : null}

									{canMux ? (
										<FormSection
											id="multiplex"
											title={
												requiresId
													? "Multiplex"
													: `${t("pages.outbound.mux")} (legacy)`
											}
										>
											{switchRow("muxEnabled", t("pages.outbound.enableMux"))}
											{muxEnabled ? (
												<div className="grid grid-cols-1 gap-4 md:grid-cols-3">
													{numberField("muxConcurrency", "maxInnerConns", {
														min: source?.mux ? -1 : 0,
														max: 32767,
													})}
													{numberField(
														"muxXudpConcurrency",
														"xudpMaxInnerConns",
														{ min: source?.mux ? -1 : 0, max: 32767 },
													)}
													{selectField(
														"muxXudpProxyUdp443",
														"xudp UDP 443",
														["reject", "allow", "skip"],
														"reject",
													)}
												</div>
											) : null}
											{optionsFor("multiplex")}
										</FormSection>
									) : null}

									<FormSection id="sockopt" title={t("hostsDialog.sockopt")}>
										{switchRow("sockoptEnabled", t("inbounds.sockopt.enable"))}
										{sockoptEnabled ? (
											<div className="flex flex-col gap-3">
												<div className="grid grid-cols-1 gap-3 md:grid-cols-2">
													{switchRow(
														"sockoptTcpFastOpen",
														t("inbounds.sockopt.tcpFastOpen"),
													)}
													{switchRow(
														"sockoptTcpMptcp",
														t("inbounds.sockopt.tcpMptcp"),
													)}
													{switchRow(
														"sockoptPenetrate",
														t("inbounds.sockopt.penetrate"),
													)}
												</div>
												<div className="grid grid-cols-1 gap-4 md:grid-cols-2">
													{textField(
														"sockoptDialerProxy",
														t("inbounds.sockopt.dialerProxy"),
													)}
													{numberField(
														"sockoptTcpKeepAliveInterval",
														t("inbounds.sockopt.tcpKeepAliveInterval"),
													)}
													{selectField(
														"sockoptAddressPortStrategy",
														"Address Port Strategy",
														Object.values(Address_Port_Strategy),
														Address_Port_Strategy.NONE,
													)}
												</div>
											</div>
										) : null}
										{optionsFor("sockopt")}
									</FormSection>
									{groups.some((g) => g.title === "FinalMask") && (
										<FormSection
											id="finalmask"
											title={t("hostsDialog.finalMask")}
										>
											{optionsFor("finalmask")}
										</FormSection>
									)}
								</div>
							</TabsContent>

							<TabsContent
								value="1"
								forceMount
								className="mt-0 data-[state=inactive]:hidden"
							>
								<div className="flex flex-col gap-4">
									<div className="flex h-11 items-center overflow-hidden rounded-lg border bg-card/40">
										<span className="shrink-0 border-e px-3 text-sm font-medium text-muted-foreground">
											Link
										</span>
										<UiInput
											value={configInput}
											onChange={(event) => setConfigInput(event.target.value)}
											placeholder={t("pages.outbound.configPlaceholder")}
											spellCheck={false}
											className="h-full min-w-0 flex-1 border-0 bg-transparent px-3 font-mono text-sm shadow-none focus-visible:ring-0"
										/>
										<Button
											type="button"
											aria-label={t("pages.outbound.convertConfig")}
											onClick={handleConfigToJson}
											variant="ghost"
											size="sm"
											className={cn("size-8 p-0", "me-1")}
										>
											<SquarePen className="w-[17px]" />
										</Button>
									</div>
									<div className="h-[420px]">
										<JsonEditor
											json={jsonText}
											canonicalContext="outbound"
											onChange={handleJsonEditorChange}
										/>
									</div>
									{jsonError ? (
										<Alert variant="destructive">
											<CircleAlert className="size-4" />
											{jsonError}
										</Alert>
									) : null}
								</div>
							</TabsContent>

							<TabsContent
								value="2"
								forceMount
								className="mt-0 data-[state=inactive]:hidden"
							>
								<PropagationTargets
									source={sourceTarget}
									section="outbounds"
									before={propagationBase}
									after={{ tag: currentTag }}
									selectedIds={targetIds}
									onChange={setTargetIds}
								/>
							</TabsContent>
						</div>
					</Tabs>

					<DialogFooter className="flex-row flex-wrap items-center justify-between gap-2 border-t px-5 py-3">
						<div className="ms-auto flex flex-row flex-wrap items-center gap-2">
							<Button
								type="button"
								onClick={handleClose}
								variant="ghost"
								size="sm"
							>
								{t("cancel")}
							</Button>
							<Button
								type="submit"
								disabled={(activeTab !== 1 && !isValid) || Boolean(jsonError)}
								size="sm"
							>
								{mode === "edit" ? t("save") : t("create")}
							</Button>
						</div>
					</DialogFooter>
				</form>
			</DialogContent>
		</Dialog>
	);
};
