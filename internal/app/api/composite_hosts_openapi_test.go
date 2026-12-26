package api

import (
	"encoding/json"
	"slices"
	"testing"

	"github.com/rebeccapanel/rebecca/internal/app/compositehost"
)

func TestOpenAPIServiceCompositeHosts(t *testing.T) {
	type schema struct {
		Ref        string `json:"$ref"`
		Type       string
		Required   []string
		Nullable   bool
		Properties map[string]schema
		AllOf      []schema
		Items      *schema
		MaxItems   int
	}
	type media struct {
		Schema   schema
		Example  json.RawMessage
		Examples map[string]struct{ Value json.RawMessage }
	}
	type body struct {
		Ref     string `json:"$ref"`
		Content map[string]media
	}
	var spec struct {
		Paths map[string]map[string]struct {
			RequestBody body
			Responses   map[string]body
		}
		Components struct {
			Schemas   map[string]schema
			Responses map[string]body
		}
	}
	if err := json.Unmarshal(openAPIJSON, &spec); err != nil {
		t.Fatal(err)
	}
	const root = "/api/v2/services"
	detail := spec.Paths[root+"/{service_id}"]
	post, put := spec.Paths[root]["post"], detail["put"]
	for _, response := range []body{post.Responses["201"], put.Responses["200"], detail["get"].Responses["200"]} {
		if response.Ref != "#/components/responses/ServiceDetail" {
			t.Fatalf("expected a service detail response, got %q", response.Ref)
		}
	}
	if spec.Components.Responses["ServiceDetail"].Content["application/json"].Schema.Ref != "#/components/schemas/ServiceDetail" {
		t.Fatal("missing service detail response schema")
	}
	for _, status := range []string{"400", "409"} {
		if post.Responses[status].Ref != "#/components/responses/Error" || put.Responses[status].Ref != "#/components/responses/Error" {
			t.Fatalf("missing service write error %s", status)
		}
	}
	create, update := post.RequestBody.Content["application/json"], put.RequestBody.Content["application/json"]
	if len(create.Schema.AllOf) != 2 || create.Schema.AllOf[0].Ref != "#/components/schemas/ServiceWrite" ||
		update.Schema.Ref != "#/components/schemas/ServiceWrite" || slices.Contains(create.Schema.AllOf[1].Required, "composite_hosts") {
		t.Fatal("service writes must accept the shared schema with optional composite_hosts")
	}
	for _, name := range []string{"ServiceWrite", "ServiceDetail"} {
		s := spec.Components.Schemas[name]
		groups := s.Properties["composite_hosts"]
		if groups.Type != "array" || groups.Nullable || slices.Contains(s.Required, "composite_hosts") {
			t.Fatalf("%s.composite_hosts must be an optional non-null array", name)
		}
		if groups.Items == nil || (groups.Items.Ref != "#/components/schemas/CompositeHost" &&
			(len(groups.Items.AllOf) == 0 || groups.Items.AllOf[0].Ref != "#/components/schemas/CompositeHost")) {
			t.Fatalf("%s.composite_hosts must describe composite host groups", name)
		}
	}
	if spec.Components.Schemas["CompositeHost"].Properties["members"].MaxItems != compositehost.MaxOutbounds {
		t.Fatal("documented group size differs from the outbound limit")
	}

	// Exercise the published request examples against the actual validation rules.
	hosts := map[int64]compositehost.HostOptions{
		11: {Addresses: []string{"192.0.2.1"}, SNIs: []string{"a.example"}, PortCount: 1},
		12: {Addresses: []string{"192.0.2.2", "192.0.2.3"}, SNIs: []string{"b.example", "c.example"}, PortCount: 1},
		13: {Addresses: []string{"192.0.2.4"}, PortCount: 1},
	}
	for name, example := range map[string]json.RawMessage{
		"create": create.Example, "replace": update.Examples["replace"].Value, "clear": update.Examples["clear"].Value,
	} {
		var payload struct {
			Groups []compositehost.Group `json:"composite_hosts"`
		}
		if err := json.Unmarshal(example, &payload); err != nil {
			t.Fatalf("%s example: %v", name, err)
		}
		var ids map[int64]struct{}
		if name != "create" {
			ids = map[int64]struct{}{7: {}}
		}
		got, err := compositehost.Normalize(payload.Groups, hosts, ids)
		if err != nil || (len(got) == 0) != (name == "clear") {
			t.Fatalf("%s example: got %d groups, error %v", name, len(got), err)
		}
	}
}
