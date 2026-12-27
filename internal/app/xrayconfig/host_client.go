package xrayconfig

import "strings"

// ValidClientFingerprint checks the names accepted by Xray's client TLS
// settings. REALITY additionally excludes unsafe and hellogolang.
func ValidClientFingerprint(value string) bool {
	switch strings.ToLower(value) {
	case "", "chrome", "firefox", "safari", "ios", "android", "edge", "360", "qq", "random", "randomized", "randomizednoalpn", "unsafe",
		"hellofirefox_120", "hellofirefox_148", "hellochrome_120", "hellochrome_131", "hellochrome_133", "hellochrome_155", "helloios_13", "helloios_14", "helloedge_106", "hellosafari_26_3", "hello360_11_0", "helloqq_11_1",
		"hellogolang", "hellorandomized", "hellorandomizedalpn", "hellorandomizednoalpn", "hellofirefox_auto", "hellofirefox_55", "hellofirefox_56", "hellofirefox_63", "hellofirefox_65", "hellofirefox_99", "hellofirefox_102", "hellofirefox_105",
		"hellochrome_auto", "hellochrome_58", "hellochrome_62", "hellochrome_70", "hellochrome_72", "hellochrome_83", "hellochrome_87", "hellochrome_96", "hellochrome_100", "hellochrome_102", "hellochrome_106_shuffle",
		"helloios_auto", "helloios_11_1", "helloios_12_1", "helloandroid_11_okhttp", "helloedge_85", "helloedge_auto", "hellosafari_16_0", "hellosafari_auto", "hello360_auto", "hello360_7_5", "helloqq_auto",
		"hellochrome_100_psk", "hellochrome_112_psk_shuf", "hellochrome_114_padding_psk_shuf", "hellochrome_115_pq", "hellochrome_115_pq_psk", "hellochrome_120_pq":
		return true
	}
	return false
}

// ValidXHTTPSessionID shares Core's predefined table sizes and minimum number
// of possible IDs with the inbound configuration validator.
func ValidXHTTPSessionID(table string, minimum, maximum int64) bool {
	if predefined, ok := xhttpSessionTables[table]; ok {
		table = predefined
	}
	for i := 0; i < len(table); i++ {
		if table[i] >= 0x80 {
			return false
		}
	}
	return xhttpSessionRoomIsLargeEnough(len(table), minimum, maximum)
}
