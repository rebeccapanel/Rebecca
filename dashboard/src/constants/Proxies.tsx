import type { ProxyHostSecurity } from "types/ProxyHosts";

export const proxyHostSecurity: { title: string; value: ProxyHostSecurity }[] = [
	{
		title: "Inbound's default",
		value: "inbound_default",
	},
	{
		title: "TLS",
		value: "tls",
	},
	{
		title: "None",
		value: "force_none",
	},
];

export const proxyALPN: { title: string; value: string }[] = [
	{
		title: "",
		value: "",
	},
	{
		title: "h3",
		value: "h3",
	},
	{
		title: "h2",
		value: "h2",
	},
	{
		title: "http/1.1",
		value: "http/1.1",
	},
	{
		title: "h3,h2,http/1.1",
		value: "h3,h2,http/1.1",
	},
	{
		title: "h3,h2",
		value: "h3,h2",
	},
	{
		title: "h2,http/1.1",
		value: "h2,http/1.1",
	},
];

export const proxyFingerprint: { title: string; value: string }[] = [
	{
		title: "",
		value: "",
	},
	...[
		"chrome",
		"firefox",
		"safari",
		"ios",
		"android",
		"edge",
		"360",
		"qq",
		"random",
		"randomized",
		"randomizednoalpn",
		"unsafe",
		"hellofirefox_120",
		"hellofirefox_148",
		"hellochrome_120",
		"hellochrome_131",
		"hellochrome_133",
		"hellochrome_155",
		"helloios_13",
		"helloios_14",
		"helloedge_106",
		"hellosafari_26_3",
		"hello360_11_0",
		"helloqq_11_1",
		"hellogolang",
		"hellorandomized",
		"hellorandomizedalpn",
		"hellorandomizednoalpn",
		"hellofirefox_auto",
		"hellofirefox_55",
		"hellofirefox_56",
		"hellofirefox_63",
		"hellofirefox_65",
		"hellofirefox_99",
		"hellofirefox_102",
		"hellofirefox_105",
		"hellochrome_auto",
		"hellochrome_58",
		"hellochrome_62",
		"hellochrome_70",
		"hellochrome_72",
		"hellochrome_83",
		"hellochrome_87",
		"hellochrome_96",
		"hellochrome_100",
		"hellochrome_102",
		"hellochrome_106_shuffle",
		"helloios_auto",
		"helloios_11_1",
		"helloios_12_1",
		"helloandroid_11_okhttp",
		"helloedge_85",
		"helloedge_auto",
		"hellosafari_16_0",
		"hellosafari_auto",
		"hello360_auto",
		"hello360_7_5",
		"helloqq_auto",
		"hellochrome_100_psk",
		"hellochrome_112_psk_shuf",
		"hellochrome_114_padding_psk_shuf",
		"hellochrome_115_pq",
		"hellochrome_115_pq_psk",
		"hellochrome_120_pq",
	].map((key) => ({ title: key, value: key })),
];

export const XTLSFlows = [
	{ title: "none", value: "" },
	{ title: "xtls-rprx-vision", value: "xtls-rprx-vision" },
	{ title: "xtls-rprx-vision-udp443", value: "xtls-rprx-vision-udp443" },
];

export const shadowsocksMethods = [
	"aes-128-gcm",
	"aes-256-gcm",
	"chacha20-poly1305",
	"chacha20-ietf-poly1305",
	"xchacha20-poly1305",
	"xchacha20-ietf-poly1305",
	"2022-blake3-aes-128-gcm",
	"2022-blake3-aes-256-gcm",
	"2022-blake3-chacha20-poly1305",
];
