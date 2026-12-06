package nodecontroller

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net"

	"github.com/rebeccapanel/rebecca/internal/controltransport"
)

type NodeProxy controltransport.Proxy

func (p NodeProxy) enabled() bool { return p.Type != "" }

func (p NodeProxy) cacheKey() string {
	if !p.enabled() {
		return ""
	}
	fields, _ := json.Marshal(p)
	return fmt.Sprintf("%x", sha256.Sum256(fields))
}

func (p NodeProxy) dialer() func(context.Context, string) (net.Conn, error) {
	return controltransport.Proxy(p).Dial
}
