import type { ExternalAppRecord } from "service/settings";
import { matchesAnySearch, type SearchMatchOptions } from "utils/searchMatch";

export const EXTERNAL_APP_BOT_NAMES: Record<string, string> = {
	mirzabot: "MirzaBot",
	faoxima: "Faoxima",
	amobot: "AmoBot",
	rebeccasellbot: "RebeccaSellBot",
};

export interface ExternalAppUpdateCopyKeys {
	confirm: string;
	success: string;
	failed: string;
}

export const externalAppUpdateCopyKeys = (
	template?: ExternalAppRecord["template"],
): ExternalAppUpdateCopyKeys => {
	if (template === "rebeccasellbot") {
		return {
			confirm: "externalApps.rebeccaSellBotUpdateConfirm",
			success: "externalApps.rebeccaSellBotUpdateSuccess",
			failed: "externalApps.rebeccaSellBotUpdateFailed",
		};
	}
	return {
		confirm: "externalApps.updateConfirm",
		success: "externalApps.updateSuccess",
		failed: "externalApps.updateFailed",
	};
};

export const filterExternalApps = (
	apps: ExternalAppRecord[],
	query: string,
	options?: SearchMatchOptions,
): ExternalAppRecord[] =>
	apps.filter((app) =>
		matchesAnySearch(
			[
				app.name,
				EXTERNAL_APP_BOT_NAMES[app.template],
				app.bot_username,
				app.domain,
				app.path,
				app.id,
			],
			query,
			options,
		),
	);
