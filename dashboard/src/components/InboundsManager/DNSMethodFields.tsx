import { SearchableTagSelect } from "components/common/SearchableTagSelect";
import { Alert, AlertDescription } from "components/ui/alert";
import { Button } from "components/ui/button";
import { FieldError } from "components/ui/field";
import { Input } from "components/ui/input";
import { Plus, Sparkles, Trash2, TriangleAlert } from "lucide-react";
import type { UseFormReturn } from "react-hook-form";
import { Controller, useFieldArray, useWatch } from "react-hook-form";
import { useTranslation } from "react-i18next";
import {
	type InboundFormValues,
	isMasterDNSCore,
	newDNSUser,
	type RawInbound,
} from "utils/inbounds";
import { FormControl, FormLabel } from "../xray/ProxyForm";

type Props = {
	form: UseFormReturn<InboundFormValues>;
	protocol: string;
	errors: Record<string, string | undefined>;
	existingInbounds: RawInbound[];
};

export const DNSMethodFields = ({
	form,
	protocol,
	errors,
	existingInbounds,
}: Props) => {
	const { t } = useTranslation();
	const { control, register, setValue } = form;
	const method = useWatch({ control, name: "dnsMethod" }) || "socks5";
	const xrayInbound = useWatch({ control, name: "dnsXrayInbound" }) || "";
	const users = useFieldArray({ control, name: "dnsUsers" });
	const master = isMasterDNSCore(protocol);
	const needsUsers = method === "ssh" || (method === "socks5" && !master);
	const xrayOptions = existingInbounds
		.filter((inbound) =>
			["socks", "mixed"].includes(String(inbound.protocol).toLowerCase()),
		)
		.map((inbound) => ({
			value: String(inbound.tag),
			label: `${inbound.tag} (${inbound.protocol}, ${inbound.port})`,
		}));
	const options = [
		{
			value: "socks5",
			label: master
				? t("inbounds.dns.methodBuiltinMaster")
				: t("inbounds.dns.methodSocks5"),
		},
		{ value: "ssh", label: t("inbounds.dns.methodSSH") },
		{ value: "xray", label: t("inbounds.dns.methodXray") },
		{ value: "custom", label: t("inbounds.dns.methodCustom") },
	];
	return (
		<div className="flex flex-col gap-4">
			<FormControl>
				<FormLabel helpKey="inbounds.dns.methodHelp">
					{t("inbounds.dns.method")}
				</FormLabel>
				<SearchableTagSelect
					value={method}
					options={options}
					placeholder={t("inbounds.dns.method")}
					onChange={(value) =>
						setValue("dnsMethod", String(value), {
							shouldDirty: true,
							shouldValidate: true,
						})
					}
				/>
			</FormControl>
			{method === "ssh" && (
				<Alert className="rounded-md">
					<TriangleAlert className="size-4" aria-hidden="true" />
					<AlertDescription className="text-[0.875rem]">
						{t("inbounds.dns.sshNote")}
					</AlertDescription>
				</Alert>
			)}
			{method === "xray" && (
				<FormControl isInvalid={Boolean(errors.dnsXrayInbound)}>
					<FormLabel helpKey="inbounds.dns.xrayInboundHelp">
						{t("inbounds.dns.xrayInbound")}
					</FormLabel>
					<SearchableTagSelect
						value={xrayInbound}
						options={xrayOptions}
						placeholder={
							xrayOptions.length
								? t("inbounds.dns.xrayInbound")
								: t("inbounds.dns.xrayInboundNone")
						}
						onChange={(value) =>
							setValue("dnsXrayInbound", String(value), {
								shouldDirty: true,
								shouldValidate: true,
							})
						}
					/>
					<FieldError>{errors.dnsXrayInbound}</FieldError>
				</FormControl>
			)}
			{method === "custom" && !master && (
				<FormControl isInvalid={Boolean(errors.vayDNSUpstream)}>
					<FormLabel helpKey="inbounds.vaydns.upstreamHelp">
						{t("inbounds.vaydns.upstream")}
					</FormLabel>
					<Input
						{...register("vayDNSUpstream")}
						placeholder="127.0.0.1:22"
						dir="ltr"
					/>
					<FieldError>{errors.vayDNSUpstream}</FieldError>
				</FormControl>
			)}
			{needsUsers && (
				<FormControl isInvalid={Boolean(errors.dnsUsers)}>
					<FormLabel helpKey="inbounds.dns.usersHelp">
						{t("inbounds.dns.users")}
					</FormLabel>
					<div className="flex flex-col gap-2">
						{users.fields.map((field, index) => (
							<div key={field.id} className="flex flex-row items-center gap-2">
								<Input
									{...register(`dnsUsers.${index}.username` as const)}
									placeholder={t("inbounds.dns.username")}
									dir="ltr"
									className="font-mono"
								/>
								<Input
									{...register(`dnsUsers.${index}.password` as const)}
									placeholder={t("inbounds.dns.password")}
									dir="ltr"
									className="font-mono"
								/>
								<Controller
									control={control}
									name={`dnsUsers.${index}.password` as const}
									render={() => (
										<Button
											type="button"
											size="sm"
											className="size-8 shrink-0 p-0"
											aria-label={t("inbounds.generateSecret")}
											onClick={() =>
												setValue(
													`dnsUsers.${index}.password` as const,
													newDNSUser().password,
													{ shouldDirty: true, shouldValidate: true },
												)
											}
										>
											<Sparkles className="w-[16px]" />
										</Button>
									)}
								/>
								<Button
									type="button"
									size="sm"
									variant="ghost"
									className="size-8 shrink-0 p-0"
									aria-label={t("inbounds.dns.removeUser")}
									onClick={() => users.remove(index)}
								>
									<Trash2 className="w-[16px]" />
								</Button>
							</div>
						))}
						<div>
							<Button
								type="button"
								size="sm"
								variant="outline"
								onClick={() => users.append(newDNSUser())}
							>
								<Plus className="w-[16px]" />
								{t("inbounds.dns.addUser")}
							</Button>
						</div>
					</div>
					<FieldError>{errors.dnsUsers}</FieldError>
				</FormControl>
			)}
		</div>
	);
};
