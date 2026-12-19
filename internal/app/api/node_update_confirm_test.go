package api

import "testing"

func TestNodeVersionHelpers(t *testing.T) {
	if normalizeNodeVersion(" V1.10.0 ") != "1.10.0" {
		t.Fatal("version prefix and case must be ignored")
	}
	for _, version := range []string{"", "latest", "dev", "Current"} {
		if concreteNodeVersion(version) {
			t.Fatalf("%q is a channel, not a version", version)
		}
	}
	if !concreteNodeVersion("v1.10.1") {
		t.Fatal("a tag is a concrete version")
	}
}
