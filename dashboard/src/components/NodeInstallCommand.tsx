import type { NodeDirection } from "./NodeControlTransport";
import { installCommand } from "utils/nodeInstallCommand";
import { useEffect, useRef, useState } from "react";
import { Check, Copy, Terminal } from "lucide-react";
import { useTranslation } from "react-i18next";
import { Button } from "components/ui/button";
import {
	apiBaseURL,
	fetch as apiFetch,
	getAPIErrorMessage,
} from "service/http";

type Ticket = { token: string; expires: number };
export function NodeInstallCommand({
	nodeId,
	generation,
	direction,
}: {
	nodeId: number;
	generation: number;
	direction: NodeDirection;
}) {
	const { t, i18n } = useTranslation();
	const [ticket, setTicket] = useState<Ticket>();
	const [pending, setPending] = useState(false);
	const [copied, setCopied] = useState(false);
	const [error, setError] = useState("");
	const code = useRef<HTMLTextAreaElement>(null);
	const request = useRef<AbortController>(undefined);
	useEffect(() => () => request.current?.abort(), []);
	useEffect(() => {
		if (!ticket) return;
		const timer = window.setTimeout(
			() => setTicket(undefined),
			Math.max(0, ticket.expires * 1000 - Date.now()),
		);
		return () => window.clearTimeout(timer);
	}, [ticket]);
	const https =
		new URL(apiBaseURL || "/api", window.location.origin).protocol === "https:";
	const command = ticket
		? installCommand(apiBaseURL, nodeId, ticket.token, window.location.origin)
		: "";
	async function issue() {
		setError("");
		setPending(true);
		setCopied(false);
		setTicket(undefined);
		request.current = new AbortController();
		try {
			const result = await apiFetch<Ticket>(
				`/node/${nodeId}/transport/install-token`,
				{
					method: "POST",
					body: { generation },
					signal: request.current.signal,
					retry: 0,
				},
			);
			setTicket(result);
		} catch (err) {
			setError(getAPIErrorMessage(err) || t("nodes.installError"));
		} finally {
			setPending(false);
		}
	}
	async function copy() {
		try {
			await navigator.clipboard.writeText(command);
			setCopied(true);
		} catch {
			code.current?.focus();
			code.current?.select();
			setError(t("nodes.installCopyManual"));
		}
	}
	return (
		<section className="space-y-3 rounded-lg border bg-muted/25 p-4">
			<h3 className="flex items-center gap-2 text-sm font-semibold">
				<Terminal size={16} aria-hidden />
				{t("nodes.installQuick")}
			</h3>
			<p className="text-sm text-muted-foreground">
				{t(
					https
						? direction === "master_to_node"
							? "nodes.installDirectHint"
							: "nodes.installHint"
						: "nodes.installHTTPS",
				)}
			</p>
			{command && ticket && (
				<>
					<textarea
						ref={code}
						readOnly
						dir="ltr"
						spellCheck={false}
						aria-label={t("nodes.installQuick")}
						rows={3}
						className="w-full resize-y rounded-md border bg-background p-2 text-left font-mono text-xs"
						value={command}
					/>
					<p className="text-xs text-muted-foreground">
						{t("nodes.installExpires", {
							time: new Date(ticket.expires * 1000).toLocaleTimeString(
								i18n.language,
								{ hour: "2-digit", minute: "2-digit" },
							),
						})}
					</p>
				</>
			)}
			<div className="flex flex-wrap gap-2">
				{command && (
					<Button type="button" onClick={copy}>
						{copied ? <Check /> : <Copy />}
						{t(copied ? "copied" : "nodes.installCopyCommand")}
					</Button>
				)}
				<Button
					type="button"
					variant={command ? "outline" : "default"}
					disabled={!https || pending}
					onClick={issue}
				>
					{t(
						pending
							? "common.loading"
							: command
								? "nodes.installReplace"
								: "nodes.installGenerate",
					)}
				</Button>
			</div>
			{error && (
				<p role="alert" className="text-sm text-destructive">
					{error}
				</p>
			)}
		</section>
	);
}
