package xrayconfig

import (
	"encoding/json"
	"testing"
)

func TestVLESSRouteRanges(t *testing.T) {
	var cfg map[string]any
	if err := json.Unmarshal([]byte(`{"routing":{"rules":[
 {"vlessRoute":0,"outboundTag":"first"},
 {"inboundTag":["x"],"vlessRoute":"1, 10-20,65535","balancerTag":"pool"},
 {"inboundTag":["y"],"vlessRoute":"1","outboundTag":"other"},
 {"vlessRoute":"15","domain":["example.org"],"outboundTag":"conditional"},
 {"vlessRoute":"-1,30-10,65536","outboundTag":"invalid"}
 ]}}`), &cfg); err != nil {
		t.Fatal(err)
	}
	rows := VLESSRoutes(cfg, "x")
	if len(rows) != 5 || !rows[1].Balancer || !rows[4].Conditional {
		t.Fatalf("%+v", rows)
	}
	for id, want := range map[int]string{0: "first", 1: "pool", 14: "pool", 15: "", 20: "pool", 21: "", 65535: "pool"} {
		if VLESSRouteTag(rows, id) != want {
			t.Errorf("route %d", id)
		}
	}
}
