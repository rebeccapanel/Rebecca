package externalapps

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"os"
	"strings"
	"testing"
)

func TestAmoBotReleaseManifestMustBeSigned(t *testing.T) {
	public, private, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	key := base64.StdEncoding.EncodeToString(public)
	raw := []byte(`{"version":"1.2.3","file":"amobot-1.2.3.zip","size":10,"sha256":"` + strings.Repeat("a", 64) + `"}`)
	signature := base64.StdEncoding.EncodeToString(ed25519.Sign(private, raw))
	if manifest, err := parseAmoBotManifest(raw, signature+"\n", key); err != nil || manifest.Version != "1.2.3" {
		t.Fatalf("signed manifest: %v", err)
	}
	if _, err := parseAmoBotManifest(append(raw, ' '), signature, key); err == nil {
		t.Fatal("a changed manifest must be refused")
	}
	escaping := []byte(`{"version":"1.2.3","file":"../x.zip","size":10,"sha256":"` + strings.Repeat("a", 64) + `"}`)
	if _, err := parseAmoBotManifest(escaping, base64.StdEncoding.EncodeToString(ed25519.Sign(private, escaping)), key); err == nil {
		t.Fatal("an unexpected archive name must be refused")
	}
}

func TestAmoBotPHPAccepted(t *testing.T) {
	minimums := map[string]string{"8.3": "8.3.36", "8.4": "8.4.27", "8.5": "8.5.12"}
	for version, want := range map[string]bool{
		"8.2.40": false, "8.3.6": false, "8.3.36": true, "8.4.26": false, "8.4.28": true,
		"8.4.27-1+ubuntu": true, "8.5.11": false, "8.6.0": true,
	} {
		if got := amoBotPHPAccepted(version, minimums); got != want {
			t.Errorf("%s accepted=%v want %v", version, got, want)
		}
	}
}

func TestAmoBotPublishedRelease(t *testing.T) {
	dir := os.Getenv("REBECCA_AMOBOT_RELEASE_DIR")
	if dir == "" {
		t.Skip("set REBECCA_AMOBOT_RELEASE_DIR to check a downloaded release")
	}
	read := func(name string) []byte {
		data, err := os.ReadFile(dir + "/" + name)
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	manifest, err := parseAmoBotManifest(read("release.json"), string(read("release.json.sig")), amoBotReleaseKey)
	if err != nil {
		t.Fatal(err)
	}
	archive := read(manifest.File)
	if sha256Hex(archive) != manifest.SHA256 || int64(len(archive)) != manifest.Size {
		t.Fatal("archive does not match the manifest")
	}
	if _, err := extractAmoBotArchive(archive, t.TempDir()); err != nil {
		t.Fatal(err)
	}
}
