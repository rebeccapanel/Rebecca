import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useTranslation } from "react-i18next";
import { Button } from "components/ui/button";
import { fetch as apiFetch, getAPIErrorMessage } from "service/http";

export type NodeDirection = "master_to_node" | "node_to_master";
export type NodeProxyType = "http" | "socks5";
type Profile = {
	type: NodeProxyType | "";
	host: string;
	port: number;
	username: string;
};

export type NodeTransportUpdate = {
	direction: NodeDirection;
	generation: number;
	reverse_proxy?: Profile;
	reverse_proxy_password?: string;
	node_certificate_pem?: string;
};

export type NodeTransportSettings = {
	direction: NodeDirection;
	active_direction: NodeDirection;
	generation: number;
	active_generation: number;
	activating: boolean;
	identity_revoked: boolean;
	reverse_proxy: Profile;
	has_password: boolean;
	has_certificate: boolean;
	reverse_available: boolean;
	connected: boolean;
	can_install: boolean;
	last_error: string;
};

const transportPath = (nodeId?: number) => `/node/${nodeId}/transport`;
const transportKey = (nodeId?: number) => ["node-control-transport", nodeId];

export function useNodeControlTransport(nodeId?: number, open = true) {
	return useQuery({
		queryKey: transportKey(nodeId),
		queryFn: () => apiFetch<NodeTransportSettings>(transportPath(nodeId)),
		enabled: open && nodeId != null,
		refetchInterval: open && nodeId != null ? 2500 : false,
	});
}

export function NodeTransportStatus({
	nodeId,
	settings,
}: {
	nodeId?: number;
	settings: NodeTransportSettings;
}) {
	const { t } = useTranslation();
	const labels = {
		master_to_node: t("nodes.controlMasterToNode"),
		node_to_master: t("nodes.controlNodeToMaster"),
	};
	const pending = settings.generation !== settings.active_generation;
	return (
		<div className="space-y-1 text-sm">
			<output className="block">
				{t("nodes.controlActive", {
					direction: labels[settings.active_direction],
				})}
				{" · "}
				{t(
					settings.connected
						? "nodes.installConnected"
						: "nodes.controlWaiting",
				)}
			</output>
			{pending && (
				<output className="block text-muted-foreground">
					{t("nodes.controlPending", { direction: labels[settings.direction] })}
				</output>
			)}
			{settings.activating && (
				<p className="text-muted-foreground">{t("nodes.controlActivating")}</p>
			)}
			{settings.last_error && !settings.can_install && (
				<p className="text-muted-foreground">{settings.last_error}</p>
			)}
			{nodeId != null && (
				<NodeConnectionDiagnostics
					key={`${nodeId}:${settings.active_generation}`}
					nodeId={nodeId}
				/>
			)}
		</div>
	);
}

type ConnectionDiagnostic = {
	active_direction: NodeDirection;
	status: "ok" | "failed" | "waiting" | "skipped";
	code: string;
	duration_ms: number;
	runtime_running?: boolean;
};

function NodeConnectionDiagnostics({ nodeId }: { nodeId: number }) {
	const { t } = useTranslation();
	const check = useMutation({
		mutationFn: () =>
			apiFetch<ConnectionDiagnostic>(`${transportPath(nodeId)}/diagnostics`, {
				method: "POST",
			}),
	});
	const result = check.data;
	return (
		<div className="space-y-2 pt-2">
			<Button
				type="button"
				variant="outline"
				size="sm"
				disabled={check.isPending}
				onClick={() => check.mutate()}
			>
				{t(
					check.isPending ? "nodes.diagnostics.checking" : "nodes.diagnostics.check",
				)}
			</Button>
			{check.isError && (
				<p className="text-destructive" role="alert">
					{getAPIErrorMessage(check.error)}
				</p>
			)}
			<output className="block space-y-1 empty:hidden">
				{result && (
					<>
						<span className={result.status === "failed" ? "block text-destructive" : "block"}>
							{t([`nodes.diagnostics.${result.code}`, "nodes.diagnostics.unknown"])}
						</span>
						{result.runtime_running === false && (
							<span className="block text-muted-foreground">
								{t("nodes.diagnostics.runtime_stopped")}
							</span>
						)}
						<span className="block text-xs text-muted-foreground">
							{t("nodes.diagnostics.duration", {
								duration: result.duration_ms,
								direction: t(
									result.active_direction === "master_to_node"
										? "nodes.controlMasterToNode"
										: "nodes.controlNodeToMaster",
								),
							})}
						</span>
					</>
				)}
			</output>
		</div>
	);
}

export function NodeTransportIdentityActions({
	nodeId,
	settings,
}: {
	nodeId: number;
	settings: NodeTransportSettings;
}) {
	const { t } = useTranslation();
	const queries = useQueryClient();
	const path = transportPath(nodeId);
	const bootstrap = useMutation({
		mutationFn: async () => {
			const content = await apiFetch<Record<string, unknown>>(
				`${path}/bootstrap`,
			);
			const url = URL.createObjectURL(
				new Blob([JSON.stringify(content, null, 2)], {
					type: "application/json",
				}),
			);
			const link = document.createElement("a");
			link.href = url;
			link.download = "rebecca-control-bootstrap.json";
			link.click();
			window.setTimeout(() => URL.revokeObjectURL(url), 2000);
		},
	});
	const revoke = useMutation({
		mutationFn: () => apiFetch(`${path}/identity`, { method: "DELETE" }),
		onSuccess: () =>
			queries.invalidateQueries({ queryKey: transportKey(nodeId) }),
	});
	if (!settings.has_certificate || !settings.reverse_available) return null;
	return (
		<>
			<div className="flex flex-wrap gap-2">
				{settings.direction === "node_to_master" && (
					<Button
						type="button"
						variant="outline"
						disabled={bootstrap.isPending}
						onClick={() => bootstrap.mutate()}
					>
						{t("nodes.controlBootstrap")}
					</Button>
				)}
				<Button
					type="button"
					variant="outline"
					disabled={revoke.isPending}
					onClick={() => {
						if (window.confirm(t("nodes.controlRevokeConfirm")))
							revoke.mutate();
					}}
				>
					{t("nodes.controlRevoke")}
				</Button>
			</div>
			{(bootstrap.isError || revoke.isError) && (
				<p className="text-sm text-destructive" role="alert">
					{getAPIErrorMessage(bootstrap.error ?? revoke.error)}
				</p>
			)}
		</>
	);
}
