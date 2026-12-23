package api

import (
	"testing"

	"github.com/rebeccapanel/rebecca/internal/app/nodecontroller"
)

func TestReportedNodeUpdateChannelFallsBackToTheVersion(t *testing.T) {
	text := func(value string) *string { return &value }
	cases := []struct {
		name    string
		channel *string
		version *string
		want    string
	}{
		{"reported dev channel", text("dev"), text("v1.10.0"), "dev"},
		{"reported latest channel", text("latest"), nil, "latest"},
		{"install mode instead of a channel with a release version", text("binary"), text("v1.10.1"), "latest"},
		{"unknown channel with a dev build", text("unknown"), text("dev-355754d"), "dev"},
		{"docker install with a plain version", text("docker"), text("1.9.0"), "latest"},
		{"no channel and no version", nil, nil, ""},
		{"unknown channel and an unknown version", text("unknown"), text("unknown"), ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := reportedNodeUpdateChannel(nodecontroller.NodeListItem{NodeUpdateChannel: tc.channel, NodeServiceVersion: tc.version})
			if got != tc.want {
				t.Fatalf("channel = %q, want %q", got, tc.want)
			}
		})
	}
}
