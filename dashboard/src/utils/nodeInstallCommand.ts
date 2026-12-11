const shellQuote = (value: string) =>
	"'" + value.replaceAll("'", "'\\''") + "'";

export function installCommand(
	base: string,
	id: number,
	token: string,
	origin: string,
) {
	const url = new URL(base || "/api", origin);
	if (
		url.protocol !== "https:" ||
		url.username ||
		url.password ||
		url.search ||
		url.hash ||
		!Number.isSafeInteger(id) ||
		id < 1 ||
		!/^[A-Za-z0-9_-]{43}$/.test(token)
	)
		return "";
	const api = url.href.replace(/\/$/, "");
	return `(umask 077; f=$(mktemp) || exit 1; trap 'rm -f -- "$f"' EXIT; curl -qfsS --proto '=https' ${shellQuote(api + "/node-install/installer.sh")} -o "$f" && printf '%s\\n' ${shellQuote(token)} | bash "$f" quick-install ${shellQuote(api)} ${id})`;
}
