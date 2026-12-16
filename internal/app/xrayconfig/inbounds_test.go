package xrayconfig

import (
	"errors"
	"testing"
)

func TestReservedAPIInboundTagIsRejectedOnCreate(t *testing.T) {
	repo := Repository{}
	if _, err := repo.prepareInboundPayload(map[string]any{"tag": "api_inbound", "protocol": "vless", "port": 1234}, ""); !errors.Is(err, ErrReservedInboundTag) {
		t.Fatalf("err = %v", err)
	}
}
