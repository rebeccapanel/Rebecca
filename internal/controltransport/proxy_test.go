package controltransport

import (
	"context"
	"errors"
	"io"
	"net"
	"testing"
	"time"
)

func TestJoinEndpointIPv6(t *testing.T) {
	for _, host := range []string{"::1", "[::1]", "2001:db8::1", "[2001:db8::1]"} {
		address := JoinEndpoint(host, 1080)
		if err := ValidateEndpoint(address); err != nil {
			t.Fatalf("invalid address %q for %q: %v", address, host, err)
		}
	}
	for _, host := range []string{"[example.com]", "[127.0.0.1]", "[[::1]]"} {
		if err := ValidateEndpoint(JoinEndpoint(host, 1080)); err == nil {
			t.Fatalf("accepted malformed host %q", host)
		}
	}
}

func TestSOCKS5CanceledDuringHandshake(t *testing.T) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	finished := make(chan error, 1)
	go func() {
		p := Proxy{Type: "socks5", Host: "127.0.0.1", Port: l.Addr().(*net.TCPAddr).Port}
		conn, err := p.Dial(ctx, "node.invalid:443")
		if conn != nil {
			_ = conn.Close()
		}
		finished <- err
	}()
	_ = l.(*net.TCPListener).SetDeadline(time.Now().Add(5 * time.Second))
	conn, err := l.Accept()
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(5 * time.Second))
	var greeting [3]byte
	if _, err := io.ReadFull(conn, greeting[:]); err != nil {
		t.Fatal(err)
	}
	cancel()
	select {
	case err := <-finished:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("expected cancellation during SOCKS5 handshake, got %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("canceled SOCKS5 dial still waiting for the proxy")
	}
}
