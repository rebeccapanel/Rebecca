package user

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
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
)

// Both generated clients share one receiver and one accounting identity.
// An unmatched route goes to blackhole so a default cannot mask a bad ID.
func TestHostClientLoopbackVLESSRoutes(t *testing.T) {
	binary := os.Getenv("REBECCA_XRAY_CURRENT_TEST_BINARY")
	if binary == "" {
		t.Skip("set REBECCA_XRAY_CURRENT_TEST_BINARY")
	}
	var sockets []net.Listener
	port := func() int {
		l, e := net.Listen("tcp4", "127.0.0.1:0")
		if e != nil {
			t.Fatal(e)
		}
		sockets = append(sockets, l)
		t.Cleanup(func() { l.Close() })
		return l.Addr().(*net.TCPAddr).Port
	}
	receiver, stats := port(), port()
	id := "11111111-1111-4111-8111-111111111111"
	inbound := map[string]any{"listen": "127.0.0.1", "port": receiver, "tag": "receiver", "protocol": "vless", "settings": map[string]any{"decryption": "none", "clients": []any{map[string]any{"id": id, "email": "shared"}}}}
	resolved, e := resolveInbound(inbound)
	if e != nil {
		t.Fatal(e)
	}
	sid := int64(1)
	user := ConfigLinkUser{ID: 1, Username: "local", ServiceID: &sid, Proxies: []StoredProxy{{Type: "vless", Settings: map[string]any{"id": id}}}}
	host := Host{ID: 1, InboundTag: "receiver", Remark: "test {ROUTE_ID}", Address: "127.0.0.1", ServiceIDs: []int64{sid}, ClientSettings: map[string]any{"vlessRoutes": []any{map[string]any{"id": 1}, map[string]any{"id": 14}}}}
	links, e := BuildConfigLinks(user, map[string]ResolvedInbound{"receiver": resolved}, []string{"receiver"}, []Host{host}, nil, false)
	if e != nil || len(links.Links) != 2 {
		t.Fatalf("links: %d %v", len(links.Links), e)
	}
	body, e := renderXrayJSONSubscriptionWithMetadata(links.Links, links.Metadata, false, "", "", true)
	if e != nil {
		t.Fatal(e)
	}
	body, e = flattenXrayJSONSubscription(body)
	if e != nil {
		t.Fatal(e)
	}
	var profiles []map[string]any
	if json.Unmarshal([]byte(body), &profiles) != nil || len(profiles) != 2 {
		t.Fatal("expected two profiles")
	}
	ins := []any{inbound}
	outs := []any{map[string]any{"tag": "deny", "protocol": "blackhole"}}
	var rules []any
	var clients []*http.Client
	for i, rid := range []int{1, 14} {
		label := fmt.Sprint(rid)
		dst := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { io.WriteString(w, label) }))
		defer dst.Close()
		addr := dst.Listener.Addr().(*net.TCPAddr)
		p := port()
		ins = append(ins, map[string]any{"tag": "http" + label, "listen": "127.0.0.1", "port": p, "protocol": "http"})
		outbound := listOfMaps(profiles[i]["outbounds"])[0]
		outbound["tag"] = "client" + label
		outs = append(outs, outbound, map[string]any{"tag": "exit" + label, "protocol": "freedom", "settings": map[string]any{"redirect": addr.String(), "finalRules": []any{map[string]any{"action": "allow", "ip": []string{"127.0.0.1"}, "port": addr.Port}}}})
		rules = append(rules, map[string]any{"inboundTag": []string{"http" + label}, "outboundTag": "client" + label}, map[string]any{"inboundTag": []string{"receiver"}, "vlessRoute": label, "outboundTag": "exit" + label})
		clients = append(clients, &http.Client{Timeout: 2 * time.Second, Transport: &http.Transport{DisableKeepAlives: true, Proxy: http.ProxyURL(&url.URL{Scheme: "http", Host: fmt.Sprint("127.0.0.1:", p)})}})
	}
	api := fmt.Sprint("127.0.0.1:", stats)
	config := map[string]any{"inbounds": ins, "outbounds": outs, "routing": map[string]any{"rules": rules}, "api": map[string]any{"tag": "api", "listen": api, "services": []string{"StatsService"}}, "stats": map[string]any{}, "policy": map[string]any{"levels": map[string]any{"0": map[string]any{"statsUserUplink": true}}}}
	data, e := json.Marshal(config)
	if e != nil {
		t.Fatal(e)
	}
	path := filepath.Join(t.TempDir(), "routes.json")
	if e = os.WriteFile(path, data, 0600); e != nil {
		t.Fatal(e)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, binary, "run", "-config", path)
	var logs bytes.Buffer
	cmd.Stdout = &logs
	cmd.Stderr = &logs
	for _, l := range sockets {
		l.Close()
	}
	if e = cmd.Start(); e != nil {
		t.Fatal(e)
	}
	defer func() {
		cancel()
		cmd.Wait()
		if t.Failed() {
			t.Log(logs.String())
		}
	}()
	var previous int64
	for i, want := range []string{"1", "14"} {
		var resp *http.Response
		for deadline := time.Now().Add(4 * time.Second); time.Now().Before(deadline); {
			resp, e = clients[i].Get("http://127.0.0.1:1/test")
			if e == nil {
				break
			}
			time.Sleep(40 * time.Millisecond)
		}
		if e != nil {
			t.Fatal(e)
		}
		got, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if string(got) != want {
			t.Fatalf("expected exit %s, got HTTP %d: %s", want, resp.StatusCode, got)
		}
		raw, err := exec.CommandContext(ctx, binary, "api", "stats", "--server="+api, "-name", "user>>>shared>>>traffic>>>uplink").CombinedOutput()
		if err != nil {
			t.Fatalf("stats %v: %s", err, raw)
		}
		var stats struct{ Stat struct{ Value any } }
		if json.Unmarshal(raw, &stats) != nil {
			t.Fatalf("stats: %s", raw)
		}
		var n int64
		fmt.Sscan(strings.TrimSpace(fmt.Sprint(stats.Stat.Value)), &n)
		if n <= previous {
			t.Fatalf("counter did not increase: %s", raw)
		}
		previous = n
	}
}
