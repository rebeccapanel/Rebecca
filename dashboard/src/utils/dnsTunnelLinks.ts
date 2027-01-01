export type DNSTunnelLinkInput = {
	protocol: string;
	name: string;
	domain: string;
	masterDNSKey: string;
	masterDNSEncryption: string;
	publicKey: string;
	soarPublicKey: string;
	method: string;
	login?: { username: string; password: string };
	dnsttCompat: boolean;
	recordType: string;
	idleTimeout: string;
	keepalive: string;
	clientIDSize: string;
};

export type DNSTunnelLink = {
	app: "WhiteDNS" | "SlipNet" | "Unbar";
	label: string;
	link: string;
};

type SlipNetType = "dnstt" | "sayedns" | "vaydns" | "ss";

const bytesToBase64 = (text: string): string => {
	let binary = "";
	for (const byte of new TextEncoder().encode(text)) {
		binary += String.fromCharCode(byte);
	}
	return btoa(binary);
};

const encodedLink = (scheme: string, payload: unknown): string => {
	const encoded = bytesToBase64(JSON.stringify(payload))
		.replace(/\+/g, "-")
		.replace(/\//g, "_")
		.replace(/=+$/, "");
	return `${scheme}://${encoded}`;
};

const durationSeconds = (value: string): string => {
	const units: Record<string, number> = { ms: 0.001, s: 1, m: 60, h: 3600 };
	let total = 0;
	for (const match of value.matchAll(/(\d+)(ms|s|m|h)/g)) {
		total += Number(match[1]) * units[match[2]];
	}
	return String(Math.round(total));
};

const slipNetDefaults: Record<number, string> = {
	0: "22",
	4: "8.8.8.8:53:0",
	5: "0",
	6: "5000",
	7: "bbr",
	8: "1080",
	9: "127.0.0.1",
	10: "0",
	14: "0",
	17: "22",
	18: "0",
	19: "127.0.0.1",
	20: "0",
	22: "udp",
	23: "password",
	27: "0",
	28: "443",
	31: "0",
	33: "0",
	34: "0",
	36: "0",
	38: "0",
	39: "0",
	40: "1080",
	41: "0",
	42: "txt",
	43: "101",
	44: "0",
	45: "0",
	46: "0",
	47: "0",
	48: "0",
	49: "0",
	50: "0",
	55: "0",
	56: "/",
	57: "1",
};

const slipNetLink = (
	type: SlipNetType,
	name: string,
	domain: string,
	input: DNSTunnelLinkInput,
): string => {
	const fields = Array<string>(60).fill("");
	const set = (index: number, value: string) => {
		fields[index] = value.replace(/\|/g, "-");
	};
	for (const [index, value] of Object.entries(slipNetDefaults)) {
		set(Number(index), value);
	}
	const ssh = input.method === "ssh" && Boolean(input.login);
	set(1, ssh ? `${type}_ssh` : type);
	set(2, name);
	set(3, domain);
	if (type !== "ss") set(11, input.publicKey);
	if (input.login && ssh) {
		set(14, "1");
		set(15, input.login.username);
		set(16, input.login.password);
	} else if (input.login && input.method === "socks5") {
		set(12, input.login.username);
		set(13, input.login.password);
	}
	if (type === "vaydns") {
		set(41, input.dnsttCompat ? "1" : "0");
		set(42, input.recordType || "txt");
		set(45, durationSeconds(input.idleTimeout));
		set(46, durationSeconds(input.keepalive));
		set(49, input.clientIDSize || "0");
	}
	return `slipnet://${bytesToBase64(fields.join("|"))}`;
};

export const buildDNSTunnelLinks = (
	input: DNSTunnelLinkInput,
): DNSTunnelLink[] => {
	const domain = input.domain.split(",")[0].trim().toLowerCase();
	if (!domain) return [];
	const name = input.name.trim() || domain;
	const whiteDNS = (
		scheme: string,
		server: Record<string, unknown>,
	): DNSTunnelLink => ({
		app: "WhiteDNS",
		label: `${scheme}://`,
		link: encodedLink(scheme, {
			schema: "whitedns.profile",
			version: 1,
			profile: { name, server },
		}),
	});
	const slipNet = (type: SlipNetType, label: string): DNSTunnelLink => ({
		app: "SlipNet",
		label,
		link: slipNetLink(type, name, domain, input),
	});
	switch (input.protocol) {
		case "masterdns":
		case "cottendns":
			if (!input.masterDNSKey.trim()) return [];
			return [
				whiteDNS(input.protocol, {
					domain,
					encryption_key: input.masterDNSKey.trim(),
					encryption_method: Number(input.masterDNSEncryption),
				}),
			];
		case "soar":
			if (!input.soarPublicKey) return [];
			return [
				whiteDNS("soar", { domain, public_key: input.soarPublicKey }),
				{
					app: "Unbar",
					label: "unbar://",
					link: encodedLink("unbar", {
						v: 1,
						name,
						zone: domain,
						pubkey: input.soarPublicKey,
						resolverMode: "DISCOVERY",
						resolvers: [],
						country: "IR",
					}),
				},
			];
		case "dnstt":
			if (!input.publicKey) return [];
			return [slipNet("dnstt", "DNSTT"), slipNet("sayedns", "NoizDNS")];
		case "vaydns":
			if (!input.publicKey) return [];
			return [slipNet("vaydns", "VayDNS")];
		case "slipstream":
			return [slipNet("ss", "Slipstream")];
		default:
			return [];
	}
};
