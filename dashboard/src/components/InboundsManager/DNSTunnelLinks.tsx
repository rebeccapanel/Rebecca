import { Button } from "components/ui/button";
import { FieldHint } from "components/ui/field-hint";
import { Input } from "components/ui/input";
import { toast } from "components/ui/sonner";
import { Copy } from "lucide-react";
import { useTranslation } from "react-i18next";
import { copyTextToClipboard } from "utils/clipboard";
import { buildDNSTunnelLinks } from "utils/dnsTunnelLinks";
import type { InboundFormValues } from "utils/inbounds";

export const DNSTunnelLinks = ({ values }: { values: InboundFormValues }) => {
	const { t } = useTranslation();
	const core =
		values.protocol === "masterdns" || values.protocol === "cottendns";
	const master = core;
	const perUser =
		!master &&
		values.protocol !== "soar" &&
		(values.dnsMethod === "socks5" || values.dnsMethod === "ssh");
	const logins = perUser ? values.dnsUsers : [undefined];
	const links = logins.flatMap((login) =>
		buildDNSTunnelLinks({
			protocol: values.protocol,
			name: values.tag,
			domain: (core ? values.masterDNSDomain : values.vayDNSDomain) || "",
			masterDNSKey: values.masterDNSKey || "",
			masterDNSEncryption: values.masterDNSEncryption,
			publicKey: values.vayDNSPublicKey || "",
			soarPublicKey: values.soarPublicKey || "",
			method: values.dnsMethod,
			login: login?.username ? login : undefined,
			dnsttCompat: values.vayDNSDnsttCompat,
			recordType: values.vayDNSRecordType || "",
			idleTimeout: values.vayDNSIdleTimeout || "",
			keepalive: values.vayDNSKeepalive || "",
			clientIDSize: values.vayDNSClientIDSize || "",
		}).map((item) => ({
			...item,
			label: login?.username ? `${login.username} · ${item.label}` : item.label,
		})),
	);
	if (!links.length) return null;
	return (
		<div className="flex flex-col gap-2">
			<div className="flex items-center gap-1.5">
				<span className="text-sm font-medium">
					{t("inbounds.dnsLinks.title")}
				</span>
				<FieldHint>{t("inbounds.dnsLinks.help")}</FieldHint>
			</div>
			{links.map((item) => (
				<div key={item.label} className="flex items-center gap-2">
					<span className="w-36 shrink-0 text-xs text-muted-foreground">
						{item.app} · {item.label}
					</span>
					<Input value={item.link} readOnly className="font-mono" dir="ltr" />
					<Button
						type="button"
						size="sm"
						className="size-8 p-0"
						aria-label={t("inbounds.dnsLinks.copy")}
						onClick={async () => {
							await copyTextToClipboard(item.link);
							toast.success(t("inbounds.dnsLinks.copied"));
						}}
					>
						<Copy className="w-4" />
					</Button>
				</div>
			))}
		</div>
	);
};
