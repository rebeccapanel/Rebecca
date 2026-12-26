package xrayconfig

import (
	"crypto/ecdh"
	"crypto/mlkem"
	"encoding/base64"
	"slices"
	"strings"

	"github.com/cloudflare/circl/sign/mldsa/mldsa65"
	"github.com/rebeccapanel/rebecca/internal/app/jsonvalue"
)

// VLESSClientEncryption uses the panel's paired client value when available.
// A config imported from Core may only contain decryption. Rebuild the public
// key list with the same standard library APIs as the panel's key generator.
// Do not copy the server's lifetime, padding or private key material.
func VLESSClientEncryption(settings map[string]any) string {
	client := jsonvalue.String(settings["encryption"])
	server := jsonvalue.String(settings["decryption"])
	if server == "" {
		return client
	}
	if server == "none" {
		return "none"
	}
	parts := strings.Split(server, ".")
	if len(parts) < 4 || parts[0] != "mlkem768x25519plus" || !slices.Contains([]string{"native", "xorpub", "random"}, parts[1]) {
		return ""
	}
	var keys []string
	for _, part := range parts[3:] {
		if len(part) < 20 && len(keys) == 0 {
			continue
		}
		raw, err := base64.RawURLEncoding.DecodeString(part)
		if err != nil {
			return ""
		}
		var public []byte
		switch len(raw) {
		case 32:
			key, err := ecdh.X25519().NewPrivateKey(raw)
			if err != nil {
				return ""
			}
			public = key.PublicKey().Bytes()
		case mlkem.SeedSize:
			key, err := mlkem.NewDecapsulationKey768(raw)
			if err != nil {
				return ""
			}
			public = key.EncapsulationKey().Bytes()
		default:
			return ""
		}
		keys = append(keys, base64.RawURLEncoding.EncodeToString(public))
	}
	if len(keys) == 0 {
		// Legacy panel metadata may be present even on an incomplete server entry.
		if client != server && client != "none" {
			return client
		}
		return ""
	}
	configured := strings.Split(client, ".")
	if len(configured) >= len(keys)+3 && configured[0] == parts[0] && configured[1] == parts[1] && (configured[2] == "0rtt" || configured[2] == "1rtt") {
		start := len(configured) - len(keys)
		if slices.Equal(configured[start:], keys) && !slices.ContainsFunc(configured[3:start], func(part string) bool { return len(part) >= 20 }) {
			return client
		}
	}
	return parts[0] + "." + parts[1] + ".1rtt." + strings.Join(keys, ".")
}

func RealityVerificationKey(settings map[string]any) string {
	meta := mapValue(settings["settings"])
	if verify := jsonvalue.FirstNonEmpty(meta["mldsa65Verify"], settings["mldsa65Verify"]); verify != "" {
		return verify
	}
	seed, err := base64.RawURLEncoding.DecodeString(jsonvalue.String(settings["mldsa65Seed"]))
	if err != nil || len(seed) != mldsa65.SeedSize {
		return ""
	}
	public, _ := mldsa65.NewKeyFromSeed((*[mldsa65.SeedSize]byte)(seed))
	return base64.RawURLEncoding.EncodeToString(public.Bytes())
}
