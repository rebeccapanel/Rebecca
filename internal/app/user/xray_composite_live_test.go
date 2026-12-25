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
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/rebeccapanel/rebecca/internal/app/compositehost"
	"github.com/rebeccapanel/rebecca/internal/app/jsonvalue"
	"github.com/rebeccapanel/rebecca/internal/app/xrayconfig"
)

func TestXrayCompositeWithOfficialXray(t *testing.T) {
	var startup sync.Mutex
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
			t.Parallel()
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
			for _, test := range []struct {
				strategy string
				mode     string
			}{
				{compositehost.StrategyRandom, "unmonitored"},
				{compositehost.StrategyRandom, "monitored"},
				{compositehost.StrategyRoundRobin, "unmonitored"},
				{compositehost.StrategyRoundRobin, "monitored"},
				{compositehost.StrategyLeastPing, "monitored"},
				{compositehost.StrategyLeastLoad, "monitored"},
				{compositehost.StrategyLeastLoad, "jitter"},
			} {
				t.Run("live/"+test.strategy+"/"+test.mode, func(t *testing.T) {
					t.Parallel()
					testCompositeRouting(t, binary, tc.current, test.strategy, test.mode, &startup)
				})
			}
		})
	}
}

// Each phase has its own counters. A late response from the previous phase
// must not be mistaken for a fresh observation after a failure or recovery.
type compositeProbePhase struct {
	failed            string
	delay             [3]time.Duration
	jitter            [3]time.Duration
	started, finished [3]atomic.Int32
}

func (p *compositeProbePhase) probe(i int) {
	defer p.finished[i].Add(1)
	if strings.Contains(p.failed, string("ABC"[i])) {
		// Both observatories can measure an HTTP error response as a success.
		panic(http.ErrAbortHandler)
	}
	d := p.delay[i]
	if p.started[i].Add(1)%2 == 0 {
		d += p.jitter[i]
	}
	time.Sleep(d)
}

func testCompositeRouting(t *testing.T, binary string, current bool, strategy, mode string, startup *sync.Mutex) {
	// Another case could reserve a port between closing our listeners and
	// Xray binding them. Serialize startup across both binaries until traffic
	// succeeds, then let the longer probe and recovery phases run in parallel.
	startup.Lock()
	ready := sync.OnceFunc(startup.Unlock)
	defer ready()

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
	profile := compositehost.Group{ID: new(int64(7)), Name: "Auto", Strategy: strategy}
	probeTimeout := 5 * time.Second
	if mode != "unmonitored" {
		profile.FallbackHostID = new(int64(12)) // B
		profile.Monitoring = compositehost.Monitoring{URL: destination + "/health", IntervalSeconds: new(1)}
		if strategy == compositehost.StrategyLeastLoad {
			samples := 1
			if mode == "jitter" {
				samples = 2
			}
			profile.Monitoring.IntervalSeconds = new(10)
			profile.Monitoring.Sampling = &samples
			profile.Monitoring.TimeoutSeconds = new(3)
			// Burst probes are scheduled randomly in a 10s window per sample.
			// A transition may occur immediately after the last probe in a window.
			probeTimeout = time.Duration(20*samples+5) * time.Second
		}
	}
	template := defaultV2RayClientConfig()
	if strategy == compositehost.StrategyRoundRobin && mode == "unmonitored" {
		// The first rule covers every TCP port. The later default must not
		// intercept the requests that should cycle through A, B and C.
		template["outbounds"] = []any{map[string]any{"tag": "block", "protocol": "blackhole"}}
		template["routing"] = jsonMap(`{"rules":[
			{"network":"tcp","port":"1-1023,1024-65535","outboundTag":"proxy"},
			{"network":"tcp,udp","outboundTag":"block"}
		]}`)
	}
	config, err := buildXrayCompositeProfileForDialect(template, profile, compositeTestRoutes(t, ports[1:], current), current)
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
	var probes atomic.Pointer[compositeProbePhase]
	initial := &compositeProbePhase{}
	switch strategy {
	case compositehost.StrategyLeastPing, compositehost.StrategyLeastLoad:
		initial.delay = [3]time.Duration{10 * time.Millisecond, 120 * time.Millisecond, 240 * time.Millisecond}
		if mode == "jitter" {
			// A has a lower mean latency than C. Only C is stable.
			initial.jitter = [3]time.Duration{300 * time.Millisecond, 400 * time.Millisecond, 0}
		}
	}
	probes.Store(initial)
	// Hold probes until we have observed the no-sample routing decision.
	gate, release := context.WithCancel(t.Context())
	defer release()
	inbounds := []any{map[string]any{"listen": "127.0.0.1", "port": ports[0], "protocol": "http"}}
	outbounds := jsonvalue.ListAny(config["outbounds"])
	var serverRules []any
	for i, port := range ports[1:] {
		marker := string("ABC"[i])
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/health" {
				select {
				case <-gate.Done():
					probes.Load().probe(i)
				case <-r.Context().Done():
					return
				}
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
	ctx, cancel := context.WithTimeout(t.Context(), 6*probeTimeout+15*time.Second)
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
	// Wait on the actual probes instead of assuming a fixed scheduler offset.
	awaitProbes := func(phase *compositeProbePhase, count int32) {
		t.Helper()
		probes.Store(phase)
		for deadline := time.Now().Add(probeTimeout); time.Now().Before(deadline); {
			if phase.finished[0].Load() >= count && phase.finished[1].Load() >= count && phase.finished[2].Load() >= count {
				return
			}
			time.Sleep(25 * time.Millisecond)
		}
		t.Fatalf("waiting for %d probes per route: A=%d B=%d C=%d", count,
			phase.finished[0].Load(), phase.finished[1].Load(), phase.finished[2].Load())
	}
	// Count only consecutive successful requests with a valid member marker.
	// An empty sequence asks for membership only, never a random distribution.
	routeTimeout := 4 * time.Second
	expectRoutes := func(want string) {
		t.Helper()
		var got string
		var lastErr error
		for deadline := time.Now().Add(routeTimeout); time.Now().Before(deadline); {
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
				if (want == "" && len(got) >= 12) || (want != "" && strings.HasSuffix(got, want)) {
					return
				}
			}
			time.Sleep(25 * time.Millisecond)
		}
		t.Fatalf("expected routes %s, got %q (last error: %v)", want, got, lastErr)
	}

	switch strategy {
	case compositehost.StrategyRandom:
		expectRoutes("")
	case compositehost.StrategyRoundRobin:
		expectRoutes("ABCABC")
	default:
		expectRoutes("BBB") // No observation yet, even for the first route.
	}
	release()
	ready()
	if mode == "unmonitored" {
		return
	}
	if strategy == compositehost.StrategyLeastLoad {
		// Finishing an HTTP probe does not mean Xray recorded its result.
		// A burst near the window boundary can be canceled by the next round.
		routeTimeout = probeTimeout
	}
	if mode == "jitter" {
		// One immediate plus two scheduled measurements per member fill
		// the rolling two-sample window, even if the first probe overlaps.
		awaitProbes(initial, 3)
		expectRoutes("CCCCCC")
		return
	}
	awaitProbes(initial, 1)
	switch strategy {
	case compositehost.StrategyRoundRobin:
		awaitProbes(&compositeProbePhase{failed: "B"}, 1)
		expectRoutes("ACACAC")
	case compositehost.StrategyRandom:
		awaitProbes(&compositeProbePhase{failed: "BC"}, 1)
		expectRoutes("AAAAAA")
	case compositehost.StrategyLeastPing:
		expectRoutes("AAAAAA")
		// All remain healthy, but now C has the lowest latency.
		awaitProbes(&compositeProbePhase{delay: [3]time.Duration{240 * time.Millisecond, 120 * time.Millisecond, 10 * time.Millisecond}}, 1)
		expectRoutes("CCCCCC")
	case compositehost.StrategyLeastLoad:
		expectRoutes("AAAAAA")
	}
	awaitProbes(&compositeProbePhase{failed: "ABC"}, 1)
	expectRoutes("BBBBBB")
	awaitProbes(&compositeProbePhase{failed: "AB"}, 1)
	expectRoutes("CCCCCC")
	if strategy == compositehost.StrategyRoundRobin {
		awaitProbes(&compositeProbePhase{}, 1)
		expectRoutes("ABCABC")
	}
}
