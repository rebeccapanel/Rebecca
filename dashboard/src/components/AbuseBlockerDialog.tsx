import { useQuery, useQueryClient } from "@tanstack/react-query";
import { AppDialog } from "components/dialogs/AppDialog";
import { Alert, AlertDescription } from "components/ui/alert";
import { Button } from "components/ui/button";
import { Field, FieldDescription, FieldLabel } from "components/ui/field";
import { toast } from "components/ui/sonner";
import { Switch } from "components/ui/switch";
import { Textarea } from "components/ui/textarea";
import { TriangleAlert } from "lucide-react";
import { useEffect, useState } from "react";
import { useTranslation } from "react-i18next";
import { fetch as apiFetch } from "service/http";
import {
	generateErrorMessage,
	generateSuccessMessage,
} from "utils/toastHandler";

type Blocklist = { enabled: boolean; ips: string[]; domains: string[] };

type BlocklistResponse = Blocklist & { defaults: Blocklist };

const QUERY_KEY = ["abuse-blocker"];

const toLines = (value: string) =>
	value
		.split(/[\s,]+/)
		.map((item) => item.trim())
		.filter(Boolean);

export const AbuseBlockerDialog = ({
	open,
	onClose,
}: {
	open: boolean;
	onClose: () => void;
}) => {
	const { t } = useTranslation();
	const queryClient = useQueryClient();
	const [enabled, setEnabled] = useState(false);
	const [ips, setIps] = useState("");
	const [domains, setDomains] = useState("");
	const [saving, setSaving] = useState(false);
	const { data, isError } = useQuery({
		queryKey: QUERY_KEY,
		queryFn: () => apiFetch<BlocklistResponse>("/core/abuse-blocker"),
		enabled: open,
		refetchOnWindowFocus: false,
	});

	useEffect(() => {
		if (!open || !data) return;
		setEnabled(data.enabled);
		setIps(data.ips.join("\n"));
		setDomains(data.domains.join("\n"));
	}, [open, data]);

	const save = async () => {
		setSaving(true);
		try {
			const saved = await apiFetch<BlocklistResponse>("/core/abuse-blocker", {
				method: "PUT",
				body: { enabled, ips: toLines(ips), domains: toLines(domains) },
			});
			queryClient.setQueryData(QUERY_KEY, saved);
			generateSuccessMessage(t("nodes.abuseBlocker.saved"), toast);
			onClose();
		} catch (error) {
			generateErrorMessage(error, toast);
		} finally {
			setSaving(false);
		}
	};

	return (
		<AppDialog
			open={open}
			onClose={onClose}
			size="lg"
			title={t("nodes.abuseBlocker.title")}
			footer={
				<>
					<Button
						variant="outline"
						className="me-auto"
						disabled={!data}
						onClick={() => {
							setIps(data?.defaults.ips.join("\n") ?? "");
							setDomains(data?.defaults.domains.join("\n") ?? "");
						}}
					>
						{t("nodes.abuseBlocker.reset")}
					</Button>
					<Button variant="ghost" onClick={onClose}>
						{t("cancel")}
					</Button>
					<Button onClick={save} loading={saving} disabled={!data}>
						{t("save")}
					</Button>
				</>
			}
		>
			<div className="flex flex-col gap-4">
				{isError && (
					<Alert variant="destructive">
						<TriangleAlert />
						<AlertDescription>
							{t("nodes.abuseBlocker.loadError")}
						</AlertDescription>
					</Alert>
				)}
				<div className="flex items-center gap-2">
					<Switch
						id="abuse-blocker-enabled"
						checked={enabled}
						onCheckedChange={setEnabled}
						disabled={!data}
					/>
					<FieldLabel htmlFor="abuse-blocker-enabled">
						{t("nodes.abuseBlocker.enable")}
					</FieldLabel>
				</div>
				<Alert>
					<TriangleAlert />
					<AlertDescription>{t("nodes.abuseBlocker.warning")}</AlertDescription>
				</Alert>
				<Field>
					<FieldLabel htmlFor="abuse-blocker-ips">
						{t("nodes.abuseBlocker.ips", { count: toLines(ips).length })}
					</FieldLabel>
					<Textarea
						id="abuse-blocker-ips"
						dir="ltr"
						rows={10}
						spellCheck={false}
						className="max-h-64 font-mono"
						value={ips}
						onChange={(event) => setIps(event.target.value)}
						disabled={!data}
					/>
				</Field>
				<Field>
					<FieldLabel htmlFor="abuse-blocker-domains">
						{t("nodes.abuseBlocker.domains")}
					</FieldLabel>
					<Textarea
						id="abuse-blocker-domains"
						dir="ltr"
						rows={3}
						spellCheck={false}
						className="font-mono"
						value={domains}
						onChange={(event) => setDomains(event.target.value)}
						disabled={!data}
					/>
					<FieldDescription>{t("nodes.abuseBlocker.source")}</FieldDescription>
				</Field>
			</div>
		</AppDialog>
	);
};
