package user

import (
	"bytes"
	"context"
	"crypto/ecdh"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"io"
	"log"
	"math/big"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/rebeccapanel/rebecca/internal/app/xrayconfig"
)

// Both ends run in one local Core process. The destination and REALITY target
// are short-lived loopback servers. No system resolver or external site is used.
func TestHostClientLoopback(t *testing.T) {
	binary := os.Getenv("REBECCA_XRAY_CURRENT_TEST_BINARY")
	if binary == "" {
		t.Skip("set REBECCA_XRAY_CURRENT_TEST_BINARY to a local Xray executable")
	}
	for _, transport := range []string{"xhttp", "vision-tls", "vision-reality", "vision-reality-empty-id"} {
		t.Run(transport, func(t *testing.T) {
			testHostClientLoopback(t, binary, transport)
		})
	}
}

func testHostClientLoopback(t *testing.T, binary, transport string) {
	const loopback = "127.0.0.1"
	proxy, err := net.Listen("tcp4", loopback+":0")
	if err != nil {
		t.Fatal(err)
	}
	defer proxy.Close()
	receiver, err := net.Listen("tcp4", loopback+":0")
	if err != nil {
		t.Fatal(err)
	}
	defer receiver.Close()
	destination := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Loopback", transport)
		_, _ = io.Copy(w, r.Body)
	}))
	defer destination.Close()
	target := destination.Listener.Addr().(*net.TCPAddr)

	id := "11111111-1111-4111-8111-111111111111"
	settings := map[string]any{"decryption": "none", "clients": []any{map[string]any{"id": id}}}
	stream := map[string]any{"network": "raw"}
	inbound := map[string]any{
		"tag": "receiver", "listen": loopback, "port": receiver.Addr().(*net.TCPAddr).Port,
		"protocol": "vless", "settings": settings, "streamSettings": stream,
	}
	host := Host{ID: 1, InboundTag: "receiver", Remark: transport, Address: loopback, ServiceIDs: []int64{1}, ClientSettings: map[string]any{}}
	if transport == "xhttp" {
		stream["network"] = "xhttp"
		stream["xhttpSettings"] = map[string]any{
			"path": "/loopback", "host": "localhost", "mode": "auto",
			"extra": map[string]any{"xPaddingBytes": "150-450", "scMaxEachPostBytes": 8192},
		}
		host.ClientSettings["xhttpSettings"] = map[string]any{
			"mode": "packet-up", "xPaddingBytes": "200-300", "scMaxEachPostBytes": "2048-4096", "scMinPostsIntervalMs": 1,
		}
	} else {
		settings["flow"] = "xtls-rprx-vision"
		host.MuxEnable = true
		host.ClientSettings["visionUDP443"] = true
		host.ClientSettings["mux"] = map[string]any{"maxInnerConns": 0, "xudpMaxInnerConns": 4, "xudpProxyUDP443": "allow"}
		cert, key, der := hostLoopbackCertificate(t)
		if transport == "vision-tls" {
			stream["security"] = "tls"
			stream["tlsSettings"] = map[string]any{
				"serverName": "localhost", "minVersion": "1.3",
				"certificates": []any{map[string]any{"certificate": strings.Split(cert, "\n"), "key": strings.Split(key, "\n")}},
			}
			pin := sha256.Sum256(der)
			host.PinnedPeerCertSHA256 = hex.EncodeToString(pin[:])
		} else {
			pair, err := tls.X509KeyPair([]byte(cert), []byte(key))
			if err != nil {
				t.Fatal(err)
			}
			localTLS := httptest.NewUnstartedServer(http.NotFoundHandler())
			// REALITY opens auxiliary connections that need not complete a
			// handshake. Retain the local target's TLS log for failures only.
			var targetLog bytes.Buffer
			localTLS.Config.ErrorLog = log.New(&targetLog, "", 0)
			localTLS.TLS = &tls.Config{Certificates: []tls.Certificate{pair}, MinVersion: tls.VersionTLS13}
			localTLS.EnableHTTP2 = true
			localTLS.StartTLS()
			defer func() {
				localTLS.Close()
				if t.Failed() {
					t.Log(targetLog.String())
				}
			}()
			privateKey, err := ecdh.X25519().GenerateKey(rand.Reader)
			if err != nil {
				t.Fatal(err)
			}
			stream["security"] = "reality"
			stream["realitySettings"] = map[string]any{
				"target": localTLS.Listener.Addr().String(), "serverNames": []string{"localhost"},
				"privateKey": base64.RawURLEncoding.EncodeToString(privateKey.Bytes()), "shortIds": []string{"1122", "3344", ""},
			}
			sid := "3344"
			if transport == "vision-reality-empty-id" {
				sid = ""
			}
			host.ClientSettings["realitySettings"] = map[string]any{"shortId": sid, "spiderX": "/loopback"}
		}
	}
	resolved, err := resolveInbound(inbound)
	if err != nil {
		t.Fatal(err)
	}
	serviceID := int64(1)
	user := ConfigLinkUser{ID: 1, Username: "local", Status: "active", ServiceID: &serviceID,
		Proxies: []StoredProxy{{Type: "vless", Settings: map[string]any{"id": id}}}}
	links, err := BuildConfigLinks(user, map[string]ResolvedInbound{"receiver": resolved}, []string{"receiver"}, []Host{host}, nil, false)
	if err != nil || len(links.Links) != 1 {
		t.Fatalf("expected one host link, got %d: %v", len(links.Links), err)
	}
	body, err := renderXrayJSONSubscriptionWithMetadata(links.Links, links.Metadata, false, "", "", true)
	if err != nil {
		t.Fatal(err)
	}
	body, err = flattenXrayJSONSubscription(body)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(body, "privateKey") || strings.Contains(body, "PRIVATE KEY") {
		t.Fatal("server credentials copied to client")
	}
	assertOfficialXraySubscription(t, binary, body)
	var profiles []map[string]any
	if err := json.Unmarshal([]byte(body), &profiles); err != nil || len(profiles) != 1 {
		t.Fatalf("expected one profile: %v", err)
	}
	outbound := listOfMaps(profiles[0]["outbounds"])[0]
	clientStream := mapValue(outbound["streamSettings"])
	if transport == "xhttp" {
		_, opts := xrayconfig.HostTransport(clientStream)
		if opts["path"] != "/loopback" || opts["mode"] != "packet-up" || opts["xPaddingBytes"] != "200-300" || opts["scMaxEachPostBytes"] != "2048-4096" {
			t.Fatalf("wrong effective XHTTP settings: %v", opts)
		}
	} else {
		protocol := mapValue(outbound["settings"])
		mux := mapValue(protocol["multiplex"])
		if protocol["flow"] != "xtls-rprx-vision-udp443" || mux["maxInnerConns"] != float64(0) || mux["xudpMaxInnerConns"] != float64(4) || mux["xudpProxyUDP443"] != "allow" {
			t.Fatal("lost Vision flow or UDP-only multiplexing policy")
		}
		if stream["security"] == "reality" && mapValue(clientStream["realitySettings"])["shortId"] != mapValue(host.ClientSettings["realitySettings"])["shortId"] {
			t.Fatal("lost selected short ID")
		}
	}

	config := map[string]any{
		"inbounds": []any{
			map[string]any{"listen": loopback, "port": proxy.Addr().(*net.TCPAddr).Port, "protocol": "http"},
			inbound,
		},
		"outbounds": []any{outbound, map[string]any{"tag": "local", "protocol": "freedom", "settings": map[string]any{
			"redirect":   target.String(),
			"finalRules": []any{map[string]any{"action": "allow", "ip": []string{target.IP.String()}, "port": target.Port}},
		}}},
		"routing": map[string]any{"rules": []any{map[string]any{"inboundTag": []string{"receiver"}, "outboundTag": "local"}}},
	}
	var checkUDP func()
	if transport != "xhttp" {
		checkUDP = configureVisionDatagramTest(t, config)
	}
	data, err := json.Marshal(config)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "loopback.json")
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, binary, "run", "-config", path)
	var log bytes.Buffer
	cmd.Stdout, cmd.Stderr = &log, &log
	_ = receiver.Close()
	_ = proxy.Close()
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		cancel()
		_ = cmd.Wait()
		if t.Failed() {
			t.Log(log.String())
		}
	}()
	client := &http.Client{Timeout: 2 * time.Second, Transport: &http.Transport{
		Proxy: http.ProxyURL(&url.URL{Scheme: "http", Host: proxy.Addr().String()}), DisableKeepAlives: true,
	}}
	// Send enough data to require multiple posts with the chosen XHTTP range.
	payload := bytes.Repeat([]byte("test"), 4096)
	var lastErr error
	for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); {
		resp, err := client.Post(destination.URL+"/echo", "application/octet-stream", bytes.NewReader(payload))
		if err == nil {
			got, readErr := io.ReadAll(resp.Body)
			_ = resp.Body.Close()
			if readErr != nil || resp.Header.Get("X-Loopback") != transport || !bytes.Equal(payload, got) {
				t.Fatalf("failed loopback: HTTP %d, received %d bytes: %v", resp.StatusCode, len(got), readErr)
			}
			if checkUDP != nil {
				checkUDP()
			}
			return
		}
		lastErr = err
		time.Sleep(25 * time.Millisecond)
	}
	t.Fatalf("loopback did not complete: %v", lastErr)
}

// The client requests loopback UDP/443. The receiver redirects only this
// datagram to the test's ephemeral socket, so port 443 never needs to be bound.
func configureVisionDatagramTest(t *testing.T, config map[string]any) func() {
	t.Helper()
	listen := func() *net.UDPConn {
		conn, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = conn.Close() })
		return conn
	}
	source, destination, tunnel := listen(), listen(), listen()
	proxy := tunnel.LocalAddr().(*net.UDPAddr)
	target := destination.LocalAddr().(*net.UDPAddr)
	config["inbounds"] = append(config["inbounds"].([]any), map[string]any{
		"listen": "127.0.0.1", "port": proxy.Port, "protocol": "tunnel",
		"settings": map[string]any{"network": "udp", "address": "127.0.0.1", "port": 443},
	})
	config["outbounds"] = append(config["outbounds"].([]any), map[string]any{
		"tag": "udp-local", "protocol": "freedom", "settings": map[string]any{
			"redirect":   target.String(),
			"finalRules": []any{map[string]any{"action": "allow", "ip": []string{target.IP.String()}, "port": target.Port}},
		},
	})
	routing := mapValue(config["routing"])
	routing["rules"] = append([]any{map[string]any{"inboundTag": []string{"receiver"}, "network": "udp", "outboundTag": "udp-local"}}, routing["rules"].([]any)...)
	_ = tunnel.Close()
	return func() {
		t.Helper()
		deadline := time.Now().Add(2 * time.Second)
		_ = source.SetDeadline(deadline)
		_ = destination.SetDeadline(deadline)
		payload := []byte("local datagram")
		if _, err := source.WriteToUDP(payload, proxy); err != nil {
			t.Fatal(err)
		}
		var buffer [64]byte
		n, peer, err := destination.ReadFromUDP(buffer[:])
		if err != nil || !bytes.Equal(buffer[:n], payload) {
			t.Fatalf("UDP/443 request failed: %v", err)
		}
		if _, err := destination.WriteToUDP(payload, peer); err != nil {
			t.Fatal(err)
		}
		if n, _, err := source.ReadFromUDP(buffer[:]); err != nil || !bytes.Equal(buffer[:n], payload) {
			t.Fatalf("UDP/443 response failed: %v", err)
		}
	}
}

func hostLoopbackCertificate(t *testing.T) (string, string, []byte) {
	t.Helper()
	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	template := &x509.Certificate{
		SerialNumber: big.NewInt(1), DNSNames: []string{"localhost"}, IPAddresses: []net.IP{net.IPv4(127, 0, 0, 1)},
		NotBefore: time.Now().Add(-time.Minute), NotAfter: time.Now().Add(time.Hour),
		KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	der, err := x509.CreateCertificate(rand.Reader, template, template, &priv.PublicKey, priv)
	if err != nil {
		t.Fatal(err)
	}
	key, err := x509.MarshalPKCS8PrivateKey(priv)
	if err != nil {
		t.Fatal(err)
	}
	return string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})), string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: key})), der
}
