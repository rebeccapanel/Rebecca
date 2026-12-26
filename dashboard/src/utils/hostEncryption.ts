// Legacy host_encryption values can be retained or cleared while migrating
// VMess to client_settings.vmessSecurity. The inbound determines VLESS and SS.
export const HOST_ENCRYPTION_MAX_LENGTH = 8192;

export const normalizeHostEncryption = (value: string | null | undefined): string => {
	const trimmed = (value ?? "").trim();
	return trimmed.toLowerCase() === "none" ? "" : trimmed;
};

export const hostEncryptionValid = (value: string | null | undefined): boolean => {
	const normalized = normalizeHostEncryption(value);
	if (!normalized) return true;
	if (normalized.length > HOST_ENCRYPTION_MAX_LENGTH) return false;
	for (const char of normalized) {
		const code = char.charCodeAt(0);
		if (code <= 0x20 || code === 0x7f || char === "&" || char === "#" || char === "?") {
			return false;
		}
	}
	return true;
};
