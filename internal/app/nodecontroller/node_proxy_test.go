package nodecontroller

import (
	"bufio"
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"

	nodev1 "github.com/rebeccapanel/rebecca/internal/proto/node/v1"
)

func TestNodeProxyHTTPConnectCarriesTheNodeConnection(t *testing.T) {
	target, _ := net.Listen("tcp", "127.0.0.1:0")
	defer target.Close()
	go func() {
		conn, err := target.Accept()
		if err == nil {
			_, _ = conn.Write([]byte("hello"))
			conn.Close()
		}
	}()
	gotAuth := make(chan string, 1)
	front, _ := net.Listen("tcp", "127.0.0.1:0")
	defer front.Close()
	go func() {
		conn, err := front.Accept()
		if err != nil {
			return
		}
		request, err := http.ReadRequest(bufio.NewReader(conn))
		if err != nil {
			return
		}
		gotAuth <- request.Header.Get("Proxy-Authorization")
		upstream, err := net.Dial("tcp", request.Host)
		if err != nil {
			return
		}
		_, _ = conn.Write([]byte("HTTP/1.1 200 Connection established\r\n\r\n"))
		buf := make([]byte, 5)
		_, _ = upstream.Read(buf)
		_, _ = conn.Write(buf)
	}()
	host, portText, _ := net.SplitHostPort(front.Addr().String())
	port := 0
	for _, c := range portText {
		port = port*10 + int(c-'0')
	}
	p := NodeProxy{Type: "http", Host: host, Port: port, Username: "u", Password: "p"}
	if !p.enabled() {
		t.Fatal("proxy should be enabled")
	}
	conn, err := p.dialer()(context.Background(), target.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	buf := make([]byte, 5)
	if _, err := conn.Read(buf); err != nil || string(buf) != "hello" {
		t.Fatalf("read %q err %v", buf, err)
	}
	if !strings.HasPrefix(<-gotAuth, "Basic ") {
		t.Fatal("proxy credentials were not sent")
	}
}

func TestAcknowledgedRuntimeRaisesAppliedRevisionToTheRequest(t *testing.T) {
	state := &nodev1.RuntimeState{AppliedRevision: 9}
	acknowledgedRuntime(state, &nodev1.RuntimeConfigRequest{DesiredRevision: 10})
	if state.GetAppliedRevision() != 10 {
		t.Fatalf("applied revision = %d, want 10", state.GetAppliedRevision())
	}
	acknowledgedRuntime(state, &nodev1.RuntimeConfigRequest{DesiredRevision: 4})
	if state.GetAppliedRevision() != 10 {
		t.Fatal("applied revision must never go down")
	}
	if acknowledgedRuntime(nil, nil) != nil {
		t.Fatal("nil state stays nil")
	}
}

func TestHostActionsAreRecognised(t *testing.T) {
	for _, kind := range []string{"update_runtime", "update_geo", "restart_service", "reboot_host"} {
		if !isHostActionOperation(kind) {
			t.Fatalf("%s must be a host action", kind)
		}
	}
	for _, kind := range []string{"add_user", "sync_config", "remove_user"} {
		if isHostActionOperation(kind) {
			t.Fatalf("%s must not be a host action", kind)
		}
	}
}

func TestProxyCancellationStopsConnectAndKeepsAdmittedSocket(t *testing.T) {
	for _, admit := range []bool{false, true} {
		t.Run(strconv.FormatBool(admit), func(t *testing.T) {
			listener, err := net.Listen("tcp", "127.0.0.1:0")
			if err != nil {
				t.Fatal(err)
			}
			defer listener.Close()
			received := make(chan struct{})
			go func() {
				conn, err := listener.Accept()
				if err != nil {
					return
				}
				defer conn.Close()
				_ = conn.SetDeadline(time.Now().Add(time.Second))
				reader := bufio.NewReader(conn)
				if _, err := http.ReadRequest(reader); err != nil {
					return
				}
				close(received)
				if admit {
					_, _ = io.WriteString(conn, "HTTP/1.1 103 Early Hints\r\n\r\nHTTP/1.1 200 Connection Established\r\n\r\nearly")
				}
				_, _ = io.Copy(conn, reader)
			}()
			proxy := NodeProxy{Type: "http", Host: "127.0.0.1", Port: listener.Addr().(*net.TCPAddr).Port}
			ctx, cancel := context.WithTimeout(t.Context(), time.Second)
			defer cancel()
			if admit {
				conn, err := proxy.dialer()(ctx, "127.0.0.1:12345")
				if err != nil {
					t.Fatal(err)
				}
				defer conn.Close()
				cancel()
				_ = conn.SetDeadline(time.Now().Add(time.Second))
				early := make([]byte, 5)
				if _, err := io.ReadFull(conn, early); err != nil || string(early) != "early" {
					t.Fatalf("admitted socket or buffered bytes were lost: %q %v", early, err)
				}
				return
			}
			result := make(chan error, 1)
			go func() {
				conn, err := proxy.dialer()(ctx, "127.0.0.1:12345")
				if conn != nil {
					_ = conn.Close()
				}
				result <- err
			}()
			select {
			case <-received:
			case <-ctx.Done():
				t.Fatal("proxy did not receive CONNECT")
			}
			cancel()
			select {
			case err := <-result:
				if !errors.Is(err, context.Canceled) {
					t.Fatalf("expected cancellation, got %v", err)
				}
			case <-time.After(150 * time.Millisecond):
				t.Fatal("proxy handshake ignored cancellation")
			}
		})
	}
}
