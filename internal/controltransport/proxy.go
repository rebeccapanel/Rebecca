package controltransport

import (
	"bufio"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strconv"
	"strings"

	"golang.org/x/net/proxy"
)

const (
	Direct  = "master_to_node"
	Reverse = "node_to_master"
	ALPN    = "rebecca-control-reverse/1"
)

type Proxy struct {
	Type     string `json:"type"`
	Host     string `json:"host"`
	Port     int    `json:"port"`
	Username string `json:"username"`
	Password string `json:"password,omitempty"`
}

type ProxyAuthenticationError struct {
	Type string
}

func (e *ProxyAuthenticationError) Error() string {
	return e.Type + " proxy authentication was rejected"
}

func (e *ProxyAuthenticationError) Temporary() bool { return false }

func (p Proxy) Validate() error {
	if p.Type == "" {
		if p.Host != "" || p.Port != 0 || p.Username != "" || p.Password != "" {
			return errors.New("direct connection cannot contain proxy settings")
		}
		return nil
	}
	if p.Type != "http" && p.Type != "socks5" {
		return errors.New("proxy type must be http or socks5")
	}
	if err := ValidateEndpoint(JoinEndpoint(p.Host, p.Port)); err != nil {
		return errors.New("proxy host and port are invalid")
	}
	if len(p.Username) > 255 || len(p.Password) > 255 || (p.Username == "" && p.Password != "") ||
		(p.Type == "http" && strings.Contains(p.Username, ":")) {
		return errors.New("proxy credentials are invalid")
	}
	return nil
}

// JoinEndpoint accepts a host field containing either a bare or bracketed IPv6 literal.
func JoinEndpoint(host string, port int) string {
	if len(host) > 2 && host[0] == '[' && host[len(host)-1] == ']' {
		literal := host[1 : len(host)-1]
		if strings.Contains(literal, ":") && net.ParseIP(literal) != nil {
			host = literal
		}
	}
	return net.JoinHostPort(host, strconv.Itoa(port))
}

func ValidateEndpoint(endpoint string) error {
	host, portText, err := net.SplitHostPort(endpoint)
	port, portErr := strconv.Atoi(portText)
	if err != nil || portErr != nil || port < 1 || port > 65535 || host == "" {
		return errors.New("endpoint must be a host and TCP port")
	}
	if strings.HasPrefix(endpoint, "[") && !strings.Contains(host, ":") {
		return errors.New("brackets are only valid around an IPv6 address")
	}
	if net.ParseIP(host) != nil {
		return nil
	}
	if len(host) > 253 || strings.ContainsAny(host, "[]:/") {
		return errors.New("endpoint contains an invalid hostname")
	}
	for _, r := range host {
		if (r < 'a' || r > 'z') && (r < 'A' || r > 'Z') && (r < '0' || r > '9') && r != '-' && r != '.' {
			return errors.New("endpoint contains an invalid hostname")
		}
	}
	return nil
}

func (p Proxy) Dial(ctx context.Context, address string) (net.Conn, error) {
	if err := p.Validate(); err != nil {
		return nil, err
	}
	if err := ValidateEndpoint(address); err != nil {
		return nil, err
	}
	base := &net.Dialer{}
	if p.Type == "" {
		return base.DialContext(ctx, "tcp", address)
	}
	upstream := JoinEndpoint(p.Host, p.Port)
	if p.Type == "socks5" {
		var auth *proxy.Auth
		if p.Username != "" {
			auth = &proxy.Auth{User: p.Username, Password: p.Password}
		}
		dialer, err := proxy.SOCKS5("tcp", upstream, auth, base)
		if err != nil {
			return nil, err
		}
		conn, err := dialer.(proxy.ContextDialer).DialContext(ctx, "tcp", address)
		if err != nil && ctx.Err() != nil {
			return nil, ctx.Err()
		}
		var opErr *net.OpError
		if errors.As(err, &opErr) && opErr.Op == "socks connect" {
			// x/net returns these SOCKS5 authentication failures without exported error types.
			switch opErr.Err.Error() {
			case "username/password authentication failed", "no acceptable authentication methods":
				return nil, &ProxyAuthenticationError{Type: "SOCKS5"}
			}
		}
		return conn, err
	}
	return dialHTTP(ctx, base, upstream, address, p)
}

func dialHTTP(ctx context.Context, dialer *net.Dialer, proxyAddress, address string, profile Proxy) (net.Conn, error) {
	conn, err := dialer.DialContext(ctx, "tcp", proxyAddress)
	if err != nil {
		return nil, err
	}
	stop := context.AfterFunc(ctx, func() { _ = conn.Close() })
	defer stop()

	fail := func(err error) (net.Conn, error) {
		_ = conn.Close()
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, err
	}
	request := "CONNECT " + address + " HTTP/1.1\r\nHost: " + address + "\r\n"
	if profile.Username != "" {
		credentials := base64.StdEncoding.EncodeToString([]byte(profile.Username + ":" + profile.Password))
		request += "Proxy-Authorization: Basic " + credentials + "\r\n"
	}
	if _, err := io.WriteString(conn, request+"\r\n"); err != nil {
		return fail(err)
	}
	header := &io.LimitedReader{R: conn, N: 16 << 10}
	reader := bufio.NewReader(header)
	var response *http.Response
	for {
		response, err = http.ReadResponse(reader, &http.Request{Method: http.MethodConnect})
		if err != nil {
			return fail(errors.New("invalid or incomplete HTTP CONNECT response"))
		}
		if response.StatusCode < 100 || response.StatusCode >= 200 || response.StatusCode == http.StatusSwitchingProtocols {
			break
		}
	}
	if response.StatusCode == http.StatusProxyAuthRequired {
		return fail(&ProxyAuthenticationError{Type: "HTTP CONNECT"})
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return fail(fmt.Errorf("proxy refused CONNECT (HTTP %d)", response.StatusCode))
	}
	if !stop() || ctx.Err() != nil {
		return fail(context.Canceled)
	}
	if reader.Buffered() > 0 {
		return &bufferedConnection{Conn: conn, reader: io.MultiReader(io.LimitReader(reader, int64(reader.Buffered())), conn)}, nil
	}
	return conn, nil
}

type bufferedConnection struct {
	net.Conn
	reader io.Reader
}

func (c *bufferedConnection) Read(p []byte) (int, error) { return c.reader.Read(p) }
