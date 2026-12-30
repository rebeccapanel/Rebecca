package user

import (
	"encoding/json"
	"testing"
	"time"
)

func TestSubscriptionWarningRemarks(t *testing.T) {
	now := time.Now()
	limit := int64(1000)
	expire := now.Add(48 * time.Hour).Unix()
	settings := SubscriptionSettings{SubscriptionPlaceholderPolicy: &SubscriptionPlaceholderPolicy{Warnings: &SubscriptionWarnings{
		UsagePercent: 80, UsageRemark: "low {USERNAME}", ExpiryDays: 3, ExpiryRemark: "soon",
	}}}
	user := UserDetail{Username: "alice", Status: "active", UsedTraffic: 800, DataLimit: &limit, Expire: &expire}
	got := subscriptionWarningRemarks(user, settings, now)
	if len(got) != 2 || got[0] != "low alice" || got[1] != "soon" {
		t.Fatalf("remarks = %#v", got)
	}
	later := now.Add(10 * 24 * time.Hour).Unix()
	user.UsedTraffic, user.Expire = 799, &later
	if got := subscriptionWarningRemarks(user, settings, now); len(got) != 0 {
		t.Fatalf("thresholds were not reached: %#v", got)
	}
	user.UsedTraffic, user.Status = 900, "limited"
	if got := subscriptionWarningRemarks(user, settings, now); len(got) != 0 {
		t.Fatalf("inactive user got warnings: %#v", got)
	}
}

func TestAdminPlaceholderOverrideKeepsServiceWarnings(t *testing.T) {
	serviceID := int64(7)
	service := &SubscriptionPlaceholderPolicy{Warnings: &SubscriptionWarnings{UsagePercent: 90}}
	for raw, want := range map[string]int{
		`{"subscription_placeholders":{"7":{"enabled":true}}}`:                                90,
		`{"subscription_placeholders":{"7":{"enabled":true,"warnings":{"usage_percent":0}}}}`: 0,
	} {
		settings := applyServicePlaceholderPolicy(SubscriptionSettings{}, service, json.RawMessage(raw), &serviceID)
		if got := settings.SubscriptionPlaceholderPolicy.Warnings.UsagePercent; got != want {
			t.Fatalf("%s: usage percent = %d, want %d", raw, got, want)
		}
	}
}
