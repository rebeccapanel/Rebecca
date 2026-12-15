package user

import (
	"encoding/base64"
	"strings"
	"testing"
)

func TestSubscriptionHeadersIncludeFormattedAnnounce(t *testing.T) {
	limit := int64(1000)
	user := UserDetail{Username: "alice", Status: "active", UsedTraffic: 100, DataLimit: &limit}
	settings := SubscriptionSettings{
		SubscriptionProfileTitle: "Title",
		SubscriptionAnnounce:     "Hi {USERNAME}",
		SubscriptionAnnounceURL:  "https://status.example.com/{USERNAME}",
	}
	headers := subscriptionHeaders(user, SubscriptionRenderRequest{URL: "https://sub.example.com/sub/token"}, settings)
	encoded, ok := headers["announce"]
	if !ok || !strings.HasPrefix(encoded, "base64:") {
		t.Fatalf("announce header missing or not encoded: %q", encoded)
	}
	decoded, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(encoded, "base64:"))
	if err != nil {
		t.Fatal(err)
	}
	if string(decoded) != "Hi alice" {
		t.Fatalf("announce = %q", decoded)
	}
	if headers["announce-url"] != "https://status.example.com/alice" {
		t.Fatalf("announce-url = %q", headers["announce-url"])
	}
}

func TestSubscriptionHeadersOmitEmptyAnnounce(t *testing.T) {
	headers := subscriptionHeaders(UserDetail{Username: "alice"}, SubscriptionRenderRequest{}, SubscriptionSettings{})
	if _, ok := headers["announce"]; ok {
		t.Fatal("announce header must be absent when no announcement is configured")
	}
	if _, ok := headers["announce-url"]; ok {
		t.Fatal("announce-url header must be absent when no announcement is configured")
	}
}

func TestEffectiveSubscriptionSettingsAnnounceOverride(t *testing.T) {
	base := SubscriptionSettings{SubscriptionAnnounce: "global", SubscriptionAnnounceURL: "https://g.example.com"}
	admin := AdminLinkSettings{SubscriptionSettings: []byte(`{"subscription_announce":"admin note"}`)}
	got := effectiveSubscriptionSettings(base, admin)
	if got.SubscriptionAnnounce != "admin note" || got.SubscriptionAnnounceURL != "https://g.example.com" {
		t.Fatalf("unexpected effective announce %q %q", got.SubscriptionAnnounce, got.SubscriptionAnnounceURL)
	}
}
