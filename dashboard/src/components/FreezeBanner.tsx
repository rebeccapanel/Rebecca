import { Alert, AlertDescription } from "components/ui/alert";
import { Snowflake } from "lucide-react";
import { useTranslation } from "react-i18next";
import { useFreezes } from "./freeze";

export const FreezeBanner = () => {
	const { t } = useTranslation();
	const { data } = useFreezes();
	const active = data?.active ?? [];
	if (active.length === 0) return null;
	const panel = active.find((item) => item.scope === "panel");
	const message = panel
		? t(`freeze.banner.${panel.mode}`)
		: t("freeze.banner.services", { count: active.length });
	return (
		<Alert className="mb-3">
			<Snowflake />
			<AlertDescription>{message}</AlertDescription>
		</Alert>
	);
};
