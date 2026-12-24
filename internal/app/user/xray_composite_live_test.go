package user

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/rebeccapanel/rebecca/internal/app/compositehost"
	"github.com/rebeccapanel/rebecca/internal/app/jsonvalue"
	"github.com/rebeccapanel/rebecca/internal/app/xrayconfig"
)

func TestXrayCompositeWithOfficialXray(t *testing.T) {
	for _, tc := range []struct {
		env     string
		current bool
	}{
		{"REBECCA_XRAY_STABLE_TEST_BINARY", false},
		{"REBECCA_XRAY_CURRENT_TEST_BINARY", true},
	} {
		t.Run(tc.env, func(t *testing.T) {
			binary := strings.TrimSpace(os.Getenv(tc.env))
			if binary == "" {
				t.Skipf("set %s to the official Xray binary", tc.env)
			}
			service, req := newCompositeSubscriptionTestService(t)
			format := "v2ray-json"
			if tc.current {
				format = "xray-json"
			}
			for _, strategy := range []string{
				compositehost.StrategyRandom, compositehost.StrategyRoundRobin,
				compositehost.StrategyLeastPing, compositehost.StrategyLeastLoad,
			} {
				t.Run(strategy, func(t *testing.T) {
					if _, err := service.repo.db.Exec(`UPDATE service_composite_hosts SET strategy = ?, monitoring = '{}' WHERE id = 10`, strategy); err != nil {
						t.Fatal(err)
					}
					body := compositeSubscriptionBody(t, service, req, format)
					var configs []map[string]any
					if err := json.Unmarshal([]byte(body), &configs); err != nil || len(configs) != 1 {
						t.Fatalf("expected one composite profile, got %d: %v", len(configs), err)
					}
					balancers := listOfMaps(mapValue(configs[0]["routing"])["balancers"])
					if len(balancers) != 1 || mapValue(balancers[0]["strategy"])["type"] != strategy {
						t.Fatalf("expected a %s balancer, got %v", strategy, balancers)
					}
					assertOfficialXraySubscription(t, binary, body)
				})
			}
			t.Run("live", func(t *testing.T) { testCompositeRouting(t, binary, tc.current) })
		})
	}
}

func testCompositeRouting(t *testing.T, binary string, current bool) {
	// Reserve distinct loopback ports for the HTTP client proxy and three
	// VLESS receivers. Release them just before starting the local core.
	var listeners []net.Listener
	var ports []int
	for range 4 {
		l, err := net.Listen("tcp4", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		defer l.Close()
		listeners = append(listeners, l)
		ports = append(ports, l.Addr().(*net.TCPAddr).Port)
	}

	const destination = "http://127.0.0.1:8080"
	profile := compositehost.Group{
		ID: new(int64(7)), Name: "Auto", Strategy: compositehost.StrategyRoundRobin, FallbackHostID: new(int64(12)),
		Monitoring: compositehost.Monitoring{URL: destination + "/health", IntervalSeconds: new(1)},
	}
	config, err := buildXrayCompositeProfile(defaultV2RayClientConfig(), profile, compositeTestRoutes(t, ports[1:], current))
	if err != nil {
		t.Fatal(err)
	}
	if current {
		config, _ = xrayconfig.NormalizePayloadForXrayVersion(config, "26.9.9")
	}
	body, err := marshalPretty([]map[string]any{config})
	if err != nil {
		t.Fatal(err)
	}
	assertOfficialXraySubscription(t, binary, body)

	// Run both ends in the same process. Only VLESS receiver traffic is
	// redirected to the marker servers. The HTTP proxy uses the generated rule.
	var failedProbes atomic.Value
	failedProbes.Store("")
	inbounds := []any{map[string]any{"listen": "127.0.0.1", "port": ports[0], "protocol": "http"}}
	outbounds := jsonvalue.ListAny(config["outbounds"])
	var serverRules []any
	for i, port := range ports[1:] {
		marker := string("ABC"[i])
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/health" && strings.Contains(failedProbes.Load().(string), marker) {
				// The observatory accepts any HTTP status, so fail the transport.
				panic(http.ErrAbortHandler)
			}
			w.Header().Set("X-Route", marker)
			w.WriteHeader(http.StatusNoContent)
		}))
		defer server.Close()
		inbounds = append(inbounds, map[string]any{
			"tag": "in-" + marker, "listen": "127.0.0.1", "port": port, "protocol": "vless",
			"settings": map[string]any{"decryption": "none", "clients": []any{map[string]any{"id": compositeTestUUID}}},
		})
		// Newer cores block private destinations by default on the receiver.
		// Only allow the local test server's exact address and port.
		address := server.Listener.Addr().(*net.TCPAddr)
		outbounds = append(outbounds, map[string]any{
			"tag": "out-" + marker, "protocol": "freedom",
			"settings": map[string]any{
				"redirect":   address.String(),
				"finalRules": []any{map[string]any{"action": "allow", "ip": []string{address.IP.String()}, "port": address.Port}},
			},
		})
		serverRules = append(serverRules, map[string]any{"inboundTag": []string{"in-" + marker}, "outboundTag": "out-" + marker})
	}
	config["inbounds"], config["outbounds"] = inbounds, outbounds
	delete(config, "dns")
	routing := mapValue(config["routing"])
	routing["rules"] = append(serverRules, jsonvalue.ListAny(routing["rules"])...)
	data, err := json.Marshal(config)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "local.json")
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	for _, l := range listeners {
		_ = l.Close()
	}
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, binary, "run", "-config", path)
	var log bytes.Buffer
	cmd.Stdout, cmd.Stderr = &log, &log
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
	proxy := &url.URL{Scheme: "http", Host: fmt.Sprintf("127.0.0.1:%d", ports[0])}
	client := &http.Client{Timeout: time.Second, Transport: &http.Transport{
		Proxy: http.ProxyURL(proxy), DisableKeepAlives: true,
	}}
	// Startup and changes to probe results are asynchronous. Only count
	// consecutive successful requests with an unambiguous route marker.
	expectRoutes := func(want string) {
		t.Helper()
		var got string
		var lastErr error
		for deadline := time.Now().Add(4 * time.Second); time.Now().Before(deadline); {
			response, err := client.Get(destination + "/test")
			lastErr = err
			if err != nil {
				got = ""
			} else {
				_ = response.Body.Close()
				marker := response.Header.Get("X-Route")
				if response.StatusCode != http.StatusNoContent || len(marker) != 1 || !strings.Contains("ABC", marker) {
					t.Fatalf("unexpected response: status %d, route %q", response.StatusCode, marker)
				}
				got += marker
				if strings.HasSuffix(got, want) {
					return
				}
			}
			time.Sleep(25 * time.Millisecond)
		}
		t.Fatalf("expected routes %s, got %q (last error: %v)", want, got, lastErr)
	}
	expectRoutes("ABCABC")
	// First prove that the configured fallback is no longer a healthy
	// candidate. Its reappearance when all probes fail must be fallback.
	failedProbes.Store("B")
	expectRoutes("ACACAC")
	failedProbes.Store("ABC")
	expectRoutes("BBBBBB")
	failedProbes.Store("")
	expectRoutes("ABCABC")
}
