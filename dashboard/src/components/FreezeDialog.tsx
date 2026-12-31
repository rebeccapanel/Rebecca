import { useQuery, useQueryClient } from "@tanstack/react-query";
import { DateTimePicker } from "components/DateTimePicker";
import { AppDialog } from "components/dialogs/AppDialog";
import { Button } from "components/ui/button";
import { Field, FieldDescription, FieldLabel } from "components/ui/field";
import { NativeSelect } from "components/ui/native-select";
import { toast } from "components/ui/sonner";
import { useState } from "react";
import { useTranslation } from "react-i18next";
import { fetch as apiFetch } from "service/http";
import {
	generateErrorMessage,
	generateSuccessMessage,
} from "utils/toastHandler";
import { FREEZE_QUERY_KEY, useFreezes } from "./freeze";

type ServiceName = { id: number; name: string };

export const FreezeDialog = ({
	open,
	onClose,
}: {
	open: boolean;
	onClose: () => void;
}) => {
	const { t, i18n } = useTranslation();
	const queryClient = useQueryClient();
	const [serviceId, setServiceId] = useState("");
	const [mode, setMode] = useState("time");
	const [endsAt, setEndsAt] = useState<Date | null>(null);
	const [busy, setBusy] = useState(false);
	const { data } = useFreezes(open);
	const { data: services } = useQuery({
		queryKey: ["freeze-services"],
		queryFn: () =>
			apiFetch<{ services: ServiceName[] }>("/v2/services", {
				query: { limit: "none", offset: 0 },
			}),
		enabled: open,
	});

	const serviceName = (id: number) =>
		services?.services.find((service) => service.id === id)?.name ?? `#${id}`;
	const date = (seconds: number) =>
		new Date(seconds * 1000).toLocaleString(i18n.language);

	const run = async (path: string, body: object, message: string) => {
		setBusy(true);
		try {
			await apiFetch(path, { method: "POST", body });
			generateSuccessMessage(t(message), toast);
			setEndsAt(null);
		} catch (error) {
			generateErrorMessage(error, toast);
		} finally {
			await queryClient.invalidateQueries({ queryKey: FREEZE_QUERY_KEY });
			setBusy(false);
		}
	};

	const active = data?.active ?? [];
	const history = (data?.history ?? []).filter((item) => item.ended_at);

	return (
		<AppDialog
			open={open}
			onClose={onClose}
			size="lg"
			title={t("freeze.title")}
			footer={
				<>
					<Button variant="ghost" onClick={onClose}>
						{t("cancel")}
					</Button>
					<Button
						loading={busy}
						onClick={() =>
							run(
								"/freeze",
								{
									scope: serviceId ? "service" : "panel",
									service_id: serviceId ? Number(serviceId) : null,
									mode,
									ends_at: endsAt
										? Math.floor(endsAt.getTime() / 1000)
										: null,
								},
								"freeze.started",
							)
						}
					>
						{t("freeze.start")}
					</Button>
				</>
			}
		>
			<div className="flex flex-col gap-4">
				{active.map((item) => (
					<div
						key={item.id}
						className="flex flex-wrap items-center justify-between gap-2 rounded-md border p-3 text-sm"
					>
						<div className="flex flex-col gap-1">
							<span className="font-medium">
								{item.service_id
									? serviceName(item.service_id)
									: t("freeze.wholePanel")}
								{" · "}
								{t(`freeze.mode.${item.mode}`)}
							</span>
							<span className="text-muted-foreground">
								{t("freeze.since", { date: date(item.started_at) })}
								{item.ends_at
									? ` · ${t("freeze.until", { date: date(item.ends_at) })}`
									: ""}
							</span>
						</div>
						<Button
							size="sm"
							variant="outline"
							disabled={busy}
							onClick={() =>
								run("/freeze/end", { id: item.id }, "freeze.ended")
							}
						>
							{t("freeze.end")}
						</Button>
					</div>
				))}
				<Field>
					<FieldLabel htmlFor="freeze-scope">{t("freeze.scope")}</FieldLabel>
					<NativeSelect
						id="freeze-scope"
						value={serviceId}
						onChange={(event) => setServiceId(event.target.value)}
					>
						<option value="">{t("freeze.wholePanel")}</option>
						{services?.services.map((service) => (
							<option key={service.id} value={service.id}>
								{service.name}
							</option>
						))}
					</NativeSelect>
					<FieldDescription>
						{t(serviceId ? "freeze.serviceHint" : "freeze.panelHint")}
					</FieldDescription>
				</Field>
				<Field>
					<FieldLabel htmlFor="freeze-mode">{t("freeze.modeLabel")}</FieldLabel>
					<NativeSelect
						id="freeze-mode"
						value={mode}
						onChange={(event) => setMode(event.target.value)}
					>
						<option value="time">{t("freeze.mode.time")}</option>
						<option value="full">{t("freeze.mode.full")}</option>
					</NativeSelect>
					<FieldDescription>{t(`freeze.modeHint.${mode}`)}</FieldDescription>
				</Field>
				<Field>
					<FieldLabel>{t("freeze.endsAt")}</FieldLabel>
					<DateTimePicker
						value={endsAt}
						onChange={setEndsAt}
						minDate={new Date()}
						placeholder={t("freeze.manualEnd")}
					/>
				</Field>
				{history.length > 0 && (
					<div className="flex flex-col gap-1 text-sm">
						<span className="font-medium">{t("freeze.history")}</span>
						{history.slice(0, 5).map((item) => (
							<span key={item.id} className="text-muted-foreground">
								{item.service_id
									? serviceName(item.service_id)
									: t("freeze.wholePanel")}
								{" · "}
								{date(item.started_at)} – {date(item.ended_at ?? 0)}
								{" · "}
								{t("freeze.affected", { users: item.affected_users })}
							</span>
						))}
					</div>
				)}
			</div>
		</AppDialog>
	);
};
