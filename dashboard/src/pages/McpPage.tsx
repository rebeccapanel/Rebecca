import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Alert, AlertDescription } from "components/ui/alert";
import { Button } from "components/ui/button";
import { Checkbox } from "components/ui/checkbox";
import { FormField } from "components/ui/form-field";
import { Input } from "components/ui/input";
import { PageLoadingSkeleton } from "components/ui";
import { SettingsCard } from "components/ui/settings-card";
import { toast } from "components/ui/sonner";
import { Switch } from "components/ui/switch";
import { SegmentedControl } from "components/ui/segmented-control";
import { Textarea } from "components/ui/textarea";
import { ToggleRow } from "components/ui/toggle-row";
import { Copy, Plus, RotateCcw, Trash2 } from "lucide-react";
import { useState } from "react";
import { useTranslation } from "react-i18next";
import {
	createMcpToken,
	deleteMcpMemory,
	deleteMcpToken,
	getMcpMemory,
	getMcpSettings,
	getMcpTokens,
	type McpCategory,
	type McpMemory,
	type McpRule,
	type McpSettings,
	mcpEndpointURL,
	saveMcpMemory,
	saveMcpSettings,
} from "service/mcp";
import { copyTextToClipboard } from "utils/clipboard";
import { generateErrorMessage } from "utils/toastHandler";
import { ConfirmDialog } from "../components/dialogs/ConfirmDialog";

const ACTIONS = ["read", "write", "destructive"] as const;
const TABS = ["connection", "permissions", "rules", "memory"] as const;

type PendingDelete = {
	label: string;
	run: () => Promise<unknown>;
	key: string;
};

export const McpPage = () => {
	const { t } = useTranslation();
	const queryClient = useQueryClient();
	const settingsQuery = useQuery({
		queryKey: ["mcp-settings"],
		queryFn: getMcpSettings,
		refetchOnWindowFocus: false,
		retry: false,
	});
	const tokensQuery = useQuery({
		queryKey: ["mcp-tokens"],
		queryFn: getMcpTokens,
		enabled: settingsQuery.isSuccess,
	});
	// The AI writes memory too, so always show the stored state when the page opens.
	const memoryQuery = useQuery({
		queryKey: ["mcp-memory"],
		queryFn: getMcpMemory,
		enabled: settingsQuery.isSuccess,
		refetchOnMount: "always",
	});
	const [tab, setTab] = useState<(typeof TABS)[number]>("connection");
	const [edited, setEdited] = useState<McpSettings | null>(null);
	const [tokenName, setTokenName] = useState("");
	const [tokenDays, setTokenDays] = useState("90");
	const [secret, setSecret] = useState("");
	const [memory, setMemory] = useState<{
		id?: number;
		title: string;
		content: string;
	}>({ title: "", content: "" });
	const [pendingDelete, setPendingDelete] = useState<PendingDelete | null>(
		null,
	);

	const onError = (error: unknown) => generateErrorMessage(error, toast);
	const save = useMutation({
		mutationFn: saveMcpSettings,
		onSuccess: (bundle) => {
			queryClient.setQueryData(["mcp-settings"], bundle);
			setEdited(null);
			toast.success(t("mcp.saved"));
		},
		onError,
	});
	const createToken = useMutation({
		mutationFn: createMcpToken,
		onSuccess: (result) => {
			setSecret(result.secret);
			setTokenName("");
			queryClient.invalidateQueries({ queryKey: ["mcp-tokens"] });
		},
		onError,
	});
	const storeMemory = useMutation({
		mutationFn: saveMcpMemory,
		onSuccess: () => {
			setMemory({ title: "", content: "" });
			queryClient.invalidateQueries({ queryKey: ["mcp-memory"] });
		},
		onError,
	});
	const remove = useMutation({
		mutationFn: (item: PendingDelete) => item.run(),
		onSuccess: (_, item) => {
			setPendingDelete(null);
			queryClient.invalidateQueries({ queryKey: [item.key] });
		},
		onError,
	});

	if (settingsQuery.isLoading) return <PageLoadingSkeleton />;
	if (!settingsQuery.data)
		return (
			<Alert variant="destructive">
				<AlertDescription>{t("mcp.unavailable")}</AlertDescription>
			</Alert>
		);

	const { settings: stored, defaults } = settingsQuery.data;
	const draft = edited ?? stored;
	const patch = (change: Partial<McpSettings>) =>
		setEdited({ ...draft, ...change });
	const patchCategory = (key: string, change: Partial<McpCategory>) =>
		patch({
			categories: draft.categories.map((item) =>
				item.key === key ? { ...item, ...change } : item,
			),
		});
	const patchRule = (index: number, change: Partial<McpRule>) =>
		patch({
			rules: draft.rules.map((item, i) =>
				i === index ? { ...item, ...change } : item,
			),
		});

	const endpoint = mcpEndpointURL();
	const command = `claude mcp add --transport http rebecca ${endpoint} --header "Authorization: Bearer ${secret || "<token>"}"`;
	const copy = (text: string) =>
		copyTextToClipboard(text)
			.then(() => toast.success(t("copied")))
			.catch(onError);
	const date = (value: number | null) =>
		value ? new Date(value * 1000).toLocaleString() : "—";

	const saveBar = edited ? (
		<div className="sticky bottom-3 flex flex-row flex-wrap items-center justify-end gap-2 rounded-lg border bg-card p-3 shadow-md">
			<span className="me-auto text-sm text-muted-foreground">
				{t("mcp.unsaved")}
			</span>
			<Button variant="outline" size="sm" onClick={() => setEdited(null)}>
				{t("cancel")}
			</Button>
			<Button
				size="sm"
				loading={save.isPending}
				onClick={() => save.mutate(draft)}
			>
				{t("save")}
			</Button>
		</div>
	) : null;

	return (
		<div className="flex flex-col gap-4">
			<div>
				<h1 className="text-xl font-semibold">{t("mcp.title")}</h1>
				<p className="text-sm text-muted-foreground">{t("mcp.description")}</p>
			</div>
			<ToggleRow
				title={t("mcp.enabled")}
				hint={t("mcp.enabledHint")}
				checked={draft.enabled}
				disabled={save.isPending}
				onChange={(enabled) => patch({ enabled })}
			/>
			<div className="max-w-full self-start overflow-x-auto">
				<SegmentedControl
					label={t("mcp.title")}
					value={tab}
					options={TABS.map((value) => ({
						value,
						label: t(`mcp.tabs.${value}`),
					}))}
					onChange={setTab}
				/>
			</div>
			{tab === "connection" ? (
				<div className="flex flex-col gap-4">
					<SettingsCard
						title={t("mcp.endpoint")}
						description={t("mcp.endpointHint")}
					>
						{[endpoint, command].map((text) => (
							<div key={text} className="flex flex-row items-start gap-2">
								<code
									dir="ltr"
									className="min-w-0 flex-1 break-all rounded-md border bg-muted/40 p-2 text-xs"
								>
									{text}
								</code>
								<Button
									variant="outline"
									size="sm"
									aria-label={t("copy")}
									onClick={() => copy(text)}
								>
									<Copy className="size-4" />
								</Button>
							</div>
						))}
					</SettingsCard>
					<SettingsCard
						title={t("mcp.tokens")}
						description={t("mcp.tokensHint")}
					>
						<form
							className="flex flex-col gap-3 md:flex-row md:items-end"
							onSubmit={(event) => {
								event.preventDefault();
								createToken.mutate({
									name: tokenName,
									days: Number(tokenDays) || 0,
								});
							}}
						>
							<FormField
								label={t("mcp.tokenName")}
								htmlFor="mcp-token-name"
								className="md:flex-1"
							>
								<Input
									id="mcp-token-name"
									value={tokenName}
									maxLength={64}
									onChange={(event) => setTokenName(event.target.value)}
								/>
							</FormField>
							<FormField
								label={t("mcp.tokenDays")}
								htmlFor="mcp-token-days"
								className="md:w-40"
							>
								<Input
									id="mcp-token-days"
									type="number"
									min={0}
									max={3650}
									value={tokenDays}
									onChange={(event) => setTokenDays(event.target.value)}
								/>
							</FormField>
							<Button
								type="submit"
								loading={createToken.isPending}
								disabled={!tokenName.trim()}
							>
								<Plus className="size-4" />
								{t("mcp.createToken")}
							</Button>
						</form>
						{secret ? (
							<Alert>
								<AlertDescription className="min-w-0 gap-2">
									<span>{t("mcp.secretOnce")}</span>
									<code dir="ltr" className="break-all text-xs">
										{secret}
									</code>
									<Button
										variant="outline"
										size="sm"
										className="self-start"
										onClick={() => copy(secret)}
									>
										<Copy className="size-4" />
										{t("copy")}
									</Button>
								</AlertDescription>
							</Alert>
						) : null}
						{tokensQuery.data?.length ? (
							tokensQuery.data.map((token) => (
								<div
									key={token.id}
									className="flex flex-row items-center gap-3 rounded-lg border px-3 py-2"
								>
									<div className="min-w-0 flex-1">
										<p className="truncate text-sm font-medium">
											{token.name}{" "}
											<span dir="ltr" className="text-muted-foreground">
												…{token.hint}
											</span>
										</p>
										<p className="text-xs text-muted-foreground">
											{token.admin} · {t("mcp.lastUsed")}:{" "}
											{date(token.last_used_at)} · {t("mcp.expires")}:{" "}
											{date(token.expires_at)}
										</p>
									</div>
									<Button
										variant="ghost"
										size="sm"
										aria-label={t("delete")}
										onClick={() =>
											setPendingDelete({
												label: token.name,
												key: "mcp-tokens",
												run: () => deleteMcpToken(token.id),
											})
										}
									>
										<Trash2 className="size-4" />
									</Button>
								</div>
							))
						) : (
							<p className="text-sm text-muted-foreground">
								{t("mcp.noTokens")}
							</p>
						)}
					</SettingsCard>
				</div>
			) : null}

			{tab === "permissions" ? (
				<div className="flex flex-col gap-4">
					<ToggleRow
						title={t("mcp.confirmDestructive")}
						hint={t("mcp.confirmDestructiveHint")}
						checked={draft.confirm_destructive}
						onChange={(confirm_destructive) => patch({ confirm_destructive })}
					/>
					<SettingsCard
						title={t("mcp.tabs.permissions")}
						description={t("mcp.permissionsHint")}
					>
						{draft.categories.map((category) => (
							<div
								key={category.key}
								className="flex flex-col gap-2 rounded-lg border p-3"
							>
								<div className="flex flex-col gap-2 md:flex-row md:items-center md:justify-between">
									<span className="text-sm font-medium">
										{t(`mcp.category.${category.key}`, category.key)}
									</span>
									<div className="flex flex-row flex-wrap gap-4">
										{ACTIONS.map((action) => (
											<label
												key={action}
												className="flex flex-row items-center gap-2 text-sm"
											>
												<Checkbox
													checked={category[action]}
													onCheckedChange={(next) =>
														patchCategory(category.key, {
															[action]: next === true,
														})
													}
												/>
												{t(`mcp.action.${action}`)}
											</label>
										))}
									</div>
								</div>
								<Input
									dir="auto"
									aria-label={t("mcp.categoryDescription")}
									value={category.description}
									maxLength={1000}
									onChange={(event) =>
										patchCategory(category.key, {
											description: event.target.value,
										})
									}
								/>
							</div>
						))}
					</SettingsCard>
				</div>
			) : null}

			{tab === "rules" ? (
				<div className="flex flex-col gap-4">
					<SettingsCard
						title={t("mcp.instructions")}
						description={t("mcp.instructionsHint")}
						actions={
							<Button
								variant="outline"
								size="sm"
								onClick={() =>
									patch({
										instructions: defaults.instructions,
										rules: defaults.rules,
										categories: defaults.categories,
										confirm_destructive: defaults.confirm_destructive,
										memory_write: defaults.memory_write,
									})
								}
							>
								<RotateCcw className="size-4" />
								{t("mcp.restoreDefaults")}
							</Button>
						}
					>
						<Textarea
							dir="auto"
							rows={5}
							aria-label={t("mcp.instructions")}
							value={draft.instructions}
							maxLength={8000}
							onChange={(event) => patch({ instructions: event.target.value })}
						/>
					</SettingsCard>
					<SettingsCard
						title={t("mcp.rules")}
						description={t("mcp.rulesHint")}
						actions={
							<Button
								variant="outline"
								size="sm"
								disabled={draft.rules.length >= 100}
								onClick={() =>
									patch({
										rules: [...draft.rules, { text: "", enabled: true }],
									})
								}
							>
								<Plus className="size-4" />
								{t("mcp.addRule")}
							</Button>
						}
					>
						{draft.rules.map((rule, index) => (
							// biome-ignore lint/suspicious/noArrayIndexKey: rules have no id and inputs are fully controlled
							<div key={index} className="flex flex-row items-start gap-2">
								<Switch
									className="mt-2"
									aria-label={t("mcp.ruleEnabled")}
									checked={rule.enabled}
									onCheckedChange={(enabled) => patchRule(index, { enabled })}
								/>
								<Textarea
									dir="auto"
									rows={2}
									className="min-w-0 flex-1"
									aria-label={t("mcp.rules")}
									value={rule.text}
									maxLength={1000}
									onChange={(event) =>
										patchRule(index, { text: event.target.value })
									}
								/>
								<Button
									variant="ghost"
									size="sm"
									aria-label={t("delete")}
									onClick={() =>
										patch({ rules: draft.rules.filter((_, i) => i !== index) })
									}
								>
									<Trash2 className="size-4" />
								</Button>
							</div>
						))}
					</SettingsCard>
				</div>
			) : null}

			{tab === "memory" ? (
				<div className="flex flex-col gap-4">
					<ToggleRow
						title={t("mcp.memoryWrite")}
						hint={t("mcp.memoryWriteHint")}
						checked={draft.memory_write}
						onChange={(memory_write) => patch({ memory_write })}
					/>
					<SettingsCard
						title={t("mcp.tabs.memory")}
						description={t("mcp.memoryHint")}
					>
						<form
							className="flex flex-col gap-2"
							onSubmit={(event) => {
								event.preventDefault();
								storeMemory.mutate(memory);
							}}
						>
							<Input
								dir="auto"
								placeholder={t("mcp.memoryTitle")}
								aria-label={t("mcp.memoryTitle")}
								value={memory.title}
								maxLength={160}
								onChange={(event) =>
									setMemory({ ...memory, title: event.target.value })
								}
							/>
							<Textarea
								dir="auto"
								rows={3}
								placeholder={t("mcp.memoryContent")}
								aria-label={t("mcp.memoryContent")}
								value={memory.content}
								maxLength={4000}
								onChange={(event) =>
									setMemory({ ...memory, content: event.target.value })
								}
							/>
							<div className="flex flex-row justify-end gap-2">
								{memory.id ? (
									<Button
										type="button"
										variant="outline"
										size="sm"
										onClick={() => setMemory({ title: "", content: "" })}
									>
										{t("cancel")}
									</Button>
								) : null}
								<Button
									type="submit"
									size="sm"
									loading={storeMemory.isPending}
									disabled={!memory.title.trim() || !memory.content.trim()}
								>
									{memory.id ? t("save") : t("mcp.addMemory")}
								</Button>
							</div>
						</form>
						{memoryQuery.data?.length ? (
							memoryQuery.data.map((item: McpMemory) => (
								<div
									key={item.id}
									className="flex flex-row items-start gap-2 rounded-lg border px-3 py-2"
								>
									<button
										type="button"
										className="min-w-0 flex-1 text-start"
										onClick={() =>
											setMemory({
												id: item.id,
												title: item.title,
												content: item.content,
											})
										}
									>
										<span dir="auto" className="block text-sm font-medium">
											{item.title}
										</span>
										<span
											dir="auto"
											className="block whitespace-pre-wrap break-words text-xs text-muted-foreground"
										>
											{item.content}
										</span>
									</button>
									<Button
										variant="ghost"
										size="sm"
										aria-label={t("delete")}
										onClick={() =>
											setPendingDelete({
												label: item.title,
												key: "mcp-memory",
												run: () => deleteMcpMemory(item.id),
											})
										}
									>
										<Trash2 className="size-4" />
									</Button>
								</div>
							))
						) : (
							<p className="text-sm text-muted-foreground">
								{t("mcp.noMemory")}
							</p>
						)}
					</SettingsCard>
				</div>
			) : null}
			{saveBar}
			<ConfirmDialog
				open={Boolean(pendingDelete)}
				title={t("delete")}
				description={t("mcp.deleteConfirm", {
					name: pendingDelete?.label ?? "",
				})}
				confirmLabel={t("delete")}
				colorScheme="red"
				loading={remove.isPending}
				onClose={() => setPendingDelete(null)}
				onConfirm={() => {
					if (pendingDelete) remove.mutate(pendingDelete);
				}}
			/>
		</div>
	);
};
