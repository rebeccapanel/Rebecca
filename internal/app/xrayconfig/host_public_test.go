package xrayconfig

import (
	"crypto/ecdh"
	"crypto/mlkem"
	"crypto/rand"
	"encoding/base64"
	"strings"
	"testing"

	"github.com/cloudflare/circl/sign/mldsa/mldsa65"
)

func TestHostVLESSUsesMatchingPublicParameters(t *testing.T) {
	a, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	b, err := mlkem.GenerateKey768()
	if err != nil {
		t.Fatal(err)
	}
	encode := base64.RawURLEncoding.EncodeToString
	public := encode(a.PublicKey().Bytes()) + "." + encode(b.EncapsulationKey().Bytes())
	private := encode(a.Bytes()) + "." + encode(b.Bytes())
	settings := map[string]any{"decryption": "mlkem768x25519plus.native.600s." + private}
	auto := "mlkem768x25519plus.native.1rtt." + public
	if got := VLESSClientEncryption(settings); got != auto {
		t.Fatal("incorrect public parameters")
	}
	configured := "mlkem768x25519plus.native.0rtt." + public
	settings["encryption"] = configured
	if got := VLESSClientEncryption(settings); got != configured {
		t.Fatal("paired public value was ignored")
	}
	settings["encryption"] = "mlkem768x25519plus.native.0rtt." + private
	if got := VLESSClientEncryption(settings); got != auto {
		t.Fatal("incorrect key material in client settings")
	}
	settings["decryption"] = "none"
	if got := VLESSClientEncryption(settings); got != "none" {
		t.Fatal("stale metadata enabled encryption")
	}
}

func TestHostRealityVerificationUsesPublicValue(t *testing.T) {
	var seed [mldsa65.SeedSize]byte
	if _, err := rand.Read(seed[:]); err != nil {
		t.Fatal(err)
	}
	public, _ := mldsa65.NewKeyFromSeed(&seed)
	encoded := base64.RawURLEncoding.EncodeToString(seed[:])
	verification := RealityVerificationKey(map[string]any{"mldsa65Seed": encoded})
	if verification != base64.RawURLEncoding.EncodeToString(public.Bytes()) || strings.Contains(verification, encoded) {
		t.Fatal("incorrect REALITY verification key")
	}
}
