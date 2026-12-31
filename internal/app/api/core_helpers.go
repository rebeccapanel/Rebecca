package api

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/rebeccapanel/rebecca/internal/app/nodecontroller"
)

const (
	outboundTestDefaultURL = "https://www.google.com/generate_204"
	outboundTestTimeout    = 30 * time.Second
)

const maxConcurrentOutboundTests = 2

func (s *Server) handleCoreIPs(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	target := firstNonEmpty(r.URL.Query().Get("target"), r.URL.Query().Get("target_id"))
	nodeID, isNode, err := nodeIDFromTarget(target, r.URL.Query().Get("node_id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if !isNode {
		writeJSON(w, http.StatusOK, map[string]string{
			"ipv4": masterPublicIPv4(r.Context()),
			"ipv6": masterPublicIPv6(r.Context()),
		})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()
	result, err := s.nodeController.PublicIPs(ctx, nodecontroller.Request{NodeID: nodeID})
	if err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"ipv4": result.IPv4, "ipv6": result.IPv6})
}

func (s *Server) handleOutboundTest(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	var payload map[string]any
	if err := decodeOptionalJSON(r, &payload); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	outbound, allOutbounds, err := outboundTestPayload(payload)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	target := stringFromAny(payload["target_id"])
	if target == "" {
		target = stringFromAny(payload["target"])
	}
	nodeID, isNode, err := nodeIDFromTarget(target, stringFromAny(payload["node_id"]))
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if !isNode || nodeID <= 0 {
		writeError(w, http.StatusBadRequest, "Outbound tests run on nodes only. Change the target to a node before testing this outbound.")
		return
	}
	testType := outboundTestType(payload)
	if err := validateOutboundTestRequest(outbound, testType); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	testURL := firstNonEmpty(stringFromAny(payload["test_url"]), stringFromAny(payload["testUrl"]), outboundTestDefaultURL)
	ctx, cancel := context.WithTimeout(r.Context(), outboundTestTimeout)
	defer cancel()
	result := s.runOutboundTest(ctx, nodeID, outbound, allOutbounds, testType, testURL)
	writeJSON(w, http.StatusOK, outboundTestEnvelope(result))
}

func (s *Server) handleOutboundHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	var payload map[string]any
	if err := decodeOptionalJSON(r, &payload); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	outbound, allOutbounds, err := outboundTestPayload(payload)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if provider := managedOutboundProvider(outbound); provider == "" {
		writeError(w, http.StatusBadRequest, "health checks are available for Tor, Windscribe, and Psiphon outbounds only")
		return
	}
	target := firstNonEmpty(stringFromAny(payload["target_id"]), stringFromAny(payload["target"]))
	nodeID, isNode, err := nodeIDFromTarget(target, stringFromAny(payload["node_id"]))
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if !isNode || nodeID <= 0 {
		writeError(w, http.StatusBadRequest, "Outbound health checks run on nodes only. Change the target to a node before checking this service.")
		return
	}
	if err := validateOutboundTestRequest(outbound, "latency"); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	testURL := firstNonEmpty(stringFromAny(payload["test_url"]), stringFromAny(payload["testUrl"]), outboundTestDefaultURL)
	ctx, cancel := context.WithTimeout(r.Context(), outboundTestTimeout)
	defer cancel()
	result := s.runOutboundTest(ctx, nodeID, outbound, allOutbounds, "latency", testURL)
	response := outboundTestEnvelope(result)
	response["provider"] = managedOutboundProvider(outbound)
	writeJSON(w, http.StatusOK, response)
}

func (s *Server) handleOutboundTests(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	var payload map[string]any
	if err := decodeOptionalJSON(r, &payload); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	outbounds, allOutbounds, err := outboundTestsPayload(payload)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	target := stringFromAny(payload["target_id"])
	if target == "" {
		target = stringFromAny(payload["target"])
	}
	nodeID, isNode, err := nodeIDFromTarget(target, stringFromAny(payload["node_id"]))
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if !isNode || nodeID <= 0 {
		writeError(w, http.StatusBadRequest, "Outbound tests run on nodes only. Change the target to a node before testing this outbound.")
		return
	}
	testType := outboundTestType(payload)
	testURL := firstNonEmpty(stringFromAny(payload["test_url"]), stringFromAny(payload["testUrl"]), outboundTestDefaultURL)
	batches := (len(outbounds) + maxConcurrentOutboundTests - 1) / maxConcurrentOutboundTests
	ctx, cancel := context.WithTimeout(r.Context(), time.Duration(batches)*outboundTestTimeout)
	defer cancel()
	results := make([]map[string]any, len(outbounds))
	type outboundTestJob struct {
		index    int
		outbound map[string]any
	}
	jobs := make([]outboundTestJob, 0, len(outbounds))
	for index, outbound := range outbounds {
		if err := validateOutboundTestRequest(outbound, testType); err != nil {
			results[index] = outboundTestObject(nodecontroller.OutboundTestResult{
				Success:  false,
				Error:    err.Error(),
				TestType: testType,
			})
			continue
		}
		jobs = append(jobs, outboundTestJob{index: index, outbound: outbound})
	}
	queue := make(chan outboundTestJob)
	var workers sync.WaitGroup
	for range min(maxConcurrentOutboundTests, len(jobs)) {
		workers.Add(1)
		go func() {
			defer workers.Done()
			for job := range queue {
				results[job.index] = outboundTestObject(s.runOutboundTest(ctx, nodeID, job.outbound, allOutbounds, testType, testURL))
			}
		}()
	}
	for _, job := range jobs {
		queue <- job
	}
	close(queue)
	workers.Wait()
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "obj": results})
}

func (s *Server) handleRouteTest(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	var payload map[string]any
	if err := decodeOptionalJSON(r, &payload); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	target := stringFromAny(payload["target_id"])
	if target == "" {
		target = stringFromAny(payload["target"])
	}
	nodeID, isNode, err := nodeIDFromTarget(target, stringFromAny(payload["node_id"]))
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if !isNode || nodeID <= 0 {
		writeError(w, http.StatusBadRequest, "Route tests run on nodes only. Change the target to a node before testing this route.")
		return
	}

	testURL := firstNonEmpty(stringFromAny(payload["test_url"]), stringFromAny(payload["testUrl"]))
	domain, ip, port, protocol, err := routeTestTarget(testURL)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	configJSON := strings.TrimSpace(stringFromAny(payload["config"]))
	if configJSON == "" || !json.Valid([]byte(configJSON)) {
		writeError(w, http.StatusBadRequest, "valid Xray config is required")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 35*time.Second)
	defer cancel()
	result, err := s.nodeController.TestRoute(ctx, nodecontroller.Request{
		NodeID:          nodeID,
		RouteInboundTag: firstNonEmpty(stringFromAny(payload["inboundTag"]), stringFromAny(payload["inbound_tag"])),
		RouteDomain:     domain,
		RouteIP:         ip,
		RoutePort:       port,
		RouteNetwork:    "tcp",
		RouteProtocol:   protocol,
		RouteConfigJSON: configJSON,
		RouteTestURL:    testURL,
	})
	if err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "obj": routeTestObject(result)})
}

// effectiveOutboundTestType keeps latency tests away from WireGuard outbounds. A latency test
// starts a second Xray with the outbound, which is a second session with the same WireGuard key:
// the remote peer moves to it and the running tunnel stalls for a few seconds. Those outbounds are
// measured with ICMP to their endpoint instead.
func effectiveOutboundTestType(outbound map[string]any, testType string) string {
	protocol := strings.ToLower(strings.TrimSpace(stringFromAny(outbound["protocol"])))
	if protocol == "wireguard" && testType == "latency" && outboundHasAddress(outbound) {
		return "icmp"
	}
	return testType
}

func (s *Server) runOutboundTest(ctx context.Context, nodeID int64, outbound map[string]any, allOutbounds []map[string]any, testType string, testURL string) nodecontroller.OutboundTestResult {
	outboundTag := strings.TrimSpace(stringFromAny(outbound["tag"]))
	outboundProtocol := strings.ToLower(strings.TrimSpace(stringFromAny(outbound["protocol"])))
	testType = effectiveOutboundTestType(outbound, testType)
	if outboundTag == "" {
		return nodecontroller.OutboundTestResult{
			Success:  false,
			Error:    "Outbound has no tag",
			TestType: testType,
		}
	}
	if outboundProtocol == "blackhole" || outboundProtocol == "block" || strings.EqualFold(outboundTag, "blocked") {
		return nodecontroller.OutboundTestResult{
			Success:  false,
			Error:    "Blocked/blackhole outbound cannot be tested",
			TestType: testType,
		}
	}
	allOutboundsJSON, err := json.Marshal(allOutbounds)
	if err != nil {
		return nodecontroller.OutboundTestResult{Success: false, Error: "invalid allOutbounds payload", TestType: testType}
	}
	result, err := s.nodeController.TestOutbound(ctx, nodecontroller.Request{
		NodeID:           nodeID,
		OutboundTag:      outboundTag,
		OutboundProtocol: outboundProtocol,
		AllOutboundsJSON: string(allOutboundsJSON),
		OutboundTestURL:  testURL,
		OutboundTestType: testType,
	})
	if err != nil {
		return nodecontroller.OutboundTestResult{
			Success:  false,
			Error:    err.Error(),
			TestType: testType,
		}
	}
	return result
}

func routeTestObject(result nodecontroller.RouteTestResult) map[string]any {
	obj := map[string]any{
		"matched": result.Matched,
		"success": result.Success,
	}
	if strings.TrimSpace(result.OutboundTag) != "" {
		obj["outboundTag"] = result.OutboundTag
		obj["outbound_tag"] = result.OutboundTag
	}
	if len(result.GroupTags) > 0 {
		obj["groupTags"] = result.GroupTags
		obj["group_tags"] = result.GroupTags
	}
	if result.Delay != 0 {
		obj["delay"] = result.Delay
	}
	if result.StatusCode != 0 {
		obj["statusCode"] = result.StatusCode
	}
	if len(result.OutboundTraffic) > 0 {
		obj["outboundTraffic"] = result.OutboundTraffic
	}
	if strings.TrimSpace(result.Error) != "" {
		obj["error"] = result.Error
	}
	return obj
}

func routeTestTarget(rawURL string) (domain, ip string, port uint32, protocol string, err error) {
	parsed, err := url.ParseRequestURI(strings.TrimSpace(rawURL))
	scheme := ""
	if parsed != nil {
		scheme = strings.ToLower(parsed.Scheme)
	}
	if err != nil || parsed == nil || (scheme != "http" && scheme != "https") || parsed.Hostname() == "" {
		return "", "", 0, "", fmt.Errorf("test URL must be a valid HTTP or HTTPS URL")
	}
	portValue := uint32(80)
	protocol = "http"
	if scheme == "https" {
		portValue = 443
		protocol = "tls"
	}
	if rawPort := parsed.Port(); rawPort != "" {
		parsedPort, parseErr := strconv.ParseUint(rawPort, 10, 16)
		if parseErr != nil || parsedPort == 0 {
			return "", "", 0, "", fmt.Errorf("test URL contains an invalid port")
		}
		portValue = uint32(parsedPort)
	}
	host := strings.TrimSpace(parsed.Hostname())
	if net.ParseIP(host) != nil {
		return "", host, portValue, protocol, nil
	}
	return host, "", portValue, protocol, nil
}

func uint32FromAny(value any) (uint32, error) {
	switch v := value.(type) {
	case nil:
		return 0, nil
	case float64:
		if v < 0 || v != float64(uint32(v)) {
			return 0, fmt.Errorf("invalid uint32")
		}
		return uint32(v), nil
	case int:
		if v < 0 {
			return 0, fmt.Errorf("invalid uint32")
		}
		return uint32(v), nil
	case int64:
		if v < 0 {
			return 0, fmt.Errorf("invalid uint32")
		}
		return uint32(v), nil
	case string:
		text := strings.TrimSpace(v)
		if text == "" {
			return 0, nil
		}
		parsed, err := strconv.ParseUint(text, 10, 32)
		return uint32(parsed), err
	default:
		return 0, fmt.Errorf("invalid uint32")
	}
}

func validateOutboundTestRequest(outbound map[string]any, testType string) error {
	if (testType == "tcp" || testType == "icmp") && !outboundHasAddress(outbound) {
		return fmt.Errorf("TCP and ICMP outbound tests require an outbound address. Use latency test or configure an address for this outbound")
	}
	return nil
}

func outboundTestEnvelope(result nodecontroller.OutboundTestResult) map[string]any {
	return map[string]any{"success": true, "obj": outboundTestObject(result)}
}

func outboundTestObject(result nodecontroller.OutboundTestResult) map[string]any {
	obj := map[string]any{"success": result.Success}
	if strings.TrimSpace(result.TestType) != "" {
		obj["test_type"] = result.TestType
	}
	if strings.TrimSpace(result.Address) != "" {
		obj["address"] = result.Address
	}
	if result.Port > 0 {
		obj["port"] = result.Port
	}
	if strings.TrimSpace(result.Output) != "" {
		obj["output"] = result.Output
	}
	if result.Success {
		obj["delay"] = result.Delay
		obj["statusCode"] = result.StatusCode
	} else if strings.TrimSpace(result.Error) != "" {
		obj["error"] = result.Error
	} else {
		obj["error"] = "Outbound test failed"
	}
	return obj
}

func outboundTestType(payload map[string]any) string {
	value := strings.ToLower(strings.TrimSpace(firstNonEmpty(
		stringFromAny(payload["test_type"]),
		stringFromAny(payload["testType"]),
		stringFromAny(payload["type"]),
	)))
	switch value {
	case "", "latency", "http":
		return "latency"
	case "tcp":
		return "tcp"
	case "icmp", "ping":
		return "icmp"
	default:
		return "latency"
	}
}

func outboundTestsPayload(payload map[string]any) ([]map[string]any, []map[string]any, error) {
	outboundsValue, ok := payload["outbounds"]
	if !ok || outboundsValue == nil {
		return nil, nil, fmt.Errorf("outbounds parameter is required")
	}
	decodedOutbounds, err := decodeDynamicJSON(outboundsValue)
	if err != nil {
		return nil, nil, fmt.Errorf("invalid outbounds JSON: %w", err)
	}
	outbounds, err := mapListFromAny(decodedOutbounds)
	if err != nil {
		return nil, nil, err
	}
	if len(outbounds) == 0 {
		return nil, nil, fmt.Errorf("outbounds must not be empty")
	}
	if len(outbounds) > 50 {
		return nil, nil, fmt.Errorf("too many outbounds in one request (max 50)")
	}
	allOutboundsValue, exists := payload["allOutbounds"]
	var allOutbounds []map[string]any
	if !exists || allOutboundsValue == nil || strings.TrimSpace(stringFromAny(allOutboundsValue)) == "" {
		allOutbounds = append([]map[string]any(nil), outbounds...)
	} else {
		decodedAllOutbounds, err := decodeDynamicJSON(allOutboundsValue)
		if err != nil {
			return nil, nil, fmt.Errorf("invalid allOutbounds JSON: %w", err)
		}
		allOutbounds, err = mapListFromAny(decodedAllOutbounds)
		if err != nil {
			return nil, nil, err
		}
	}
	for _, outbound := range outbounds {
		outboundTag := strings.TrimSpace(stringFromAny(outbound["tag"]))
		if outboundTag != "" && !outboundListHasTag(allOutbounds, outboundTag) {
			allOutbounds = append(allOutbounds, outbound)
		}
	}
	return outbounds, allOutbounds, nil
}

func outboundHasAddress(outbound map[string]any) bool {
	for _, address := range outboundAddressCandidates(outbound) {
		if strings.TrimSpace(address) != "" {
			return true
		}
	}
	return false
}

func outboundAddressCandidates(outbound map[string]any) []string {
	protocol := strings.ToLower(strings.TrimSpace(stringFromAny(outbound["protocol"])))
	settings := mapFromAny(outbound["settings"])
	switch protocol {
	case "vmess", "vless":
		if _, nested := settings["vnext"]; !nested {
			return []string{stringFromAny(settings["address"])}
		}
		return addressesFromServerList(settings["vnext"])
	case "http", "socks", "shadowsocks", "trojan":
		if _, nested := settings["servers"]; !nested {
			return []string{stringFromAny(settings["address"])}
		}
		return addressesFromServerList(settings["servers"])
	case "dns":
		if stringFromAny(settings["address"]) == "" {
			return []string{stringFromAny(settings["rewriteAddress"])}
		}
		fallthrough
	case "masque", "hysteria":
		return []string{stringFromAny(settings["address"])}
	case "wireguard":
		return wireguardPeerEndpoints(settings["peers"])
	default:
		return nil
	}
}

func addressesFromServerList(value any) []string {
	items, err := mapListFromAny(value)
	if err != nil {
		return nil
	}
	result := make([]string, 0, len(items))
	for _, item := range items {
		result = append(result, stringFromAny(item["address"]))
	}
	return result
}

func wireguardPeerEndpoints(value any) []string {
	items, err := mapListFromAny(value)
	if err != nil {
		return nil
	}
	result := make([]string, 0, len(items))
	for _, item := range items {
		endpoint := strings.TrimSpace(stringFromAny(item["endpoint"]))
		if host, _, err := net.SplitHostPort(endpoint); err == nil {
			result = append(result, host)
			continue
		}
		result = append(result, endpoint)
	}
	return result
}

func outboundTestPayload(payload map[string]any) (map[string]any, []map[string]any, error) {
	outboundValue, ok := payload["outbound"]
	if !ok || outboundValue == nil {
		return nil, nil, fmt.Errorf("outbound parameter is required")
	}
	decodedOutbound, err := decodeDynamicJSON(outboundValue)
	if err != nil {
		return nil, nil, fmt.Errorf("invalid outbound JSON: %w", err)
	}
	outbound, ok := decodedOutbound.(map[string]any)
	if !ok {
		return nil, nil, fmt.Errorf("outbound must be a JSON object")
	}

	allOutboundsValue, exists := payload["allOutbounds"]
	var allOutbounds []map[string]any
	if !exists || allOutboundsValue == nil || strings.TrimSpace(stringFromAny(allOutboundsValue)) == "" {
		allOutbounds = []map[string]any{outbound}
	} else {
		decodedAllOutbounds, err := decodeDynamicJSON(allOutboundsValue)
		if err != nil {
			return nil, nil, fmt.Errorf("invalid allOutbounds JSON: %w", err)
		}
		allOutbounds, err = mapListFromAny(decodedAllOutbounds)
		if err != nil {
			return nil, nil, err
		}
		if len(allOutbounds) == 0 {
			allOutbounds = []map[string]any{outbound}
		}
	}
	outboundTag := strings.TrimSpace(stringFromAny(outbound["tag"]))
	if outboundTag != "" && !outboundListHasTag(allOutbounds, outboundTag) {
		allOutbounds = append(allOutbounds, outbound)
	}
	return outbound, allOutbounds, nil
}

func decodeDynamicJSON(value any) (any, error) {
	if raw, ok := value.(string); ok {
		raw = strings.TrimSpace(raw)
		if raw == "" {
			return nil, fmt.Errorf("empty JSON")
		}
		var decoded any
		if err := json.Unmarshal([]byte(raw), &decoded); err != nil {
			return nil, err
		}
		return decoded, nil
	}
	return value, nil
}

func mapListFromAny(value any) ([]map[string]any, error) {
	items, ok := value.([]any)
	if !ok {
		return nil, fmt.Errorf("allOutbounds must be a JSON array")
	}
	result := make([]map[string]any, 0, len(items))
	for _, item := range items {
		mapped, ok := item.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("allOutbounds must contain JSON objects")
		}
		result = append(result, mapped)
	}
	return result, nil
}

func mapFromAny(value any) map[string]any {
	mapped, ok := value.(map[string]any)
	if !ok || mapped == nil {
		return map[string]any{}
	}
	return mapped
}

func outboundListHasTag(outbounds []map[string]any, tag string) bool {
	for _, candidate := range outbounds {
		if strings.TrimSpace(stringFromAny(candidate["tag"])) == tag {
			return true
		}
	}
	return false
}

func nodeIDFromTarget(target string, nodeIDValue string) (int64, bool, error) {
	nodeIDValue = strings.TrimSpace(nodeIDValue)
	if nodeIDValue != "" {
		id, err := strconv.ParseInt(nodeIDValue, 10, 64)
		if err != nil || id <= 0 {
			return 0, false, fmt.Errorf("invalid node_id")
		}
		return id, true, nil
	}
	target = strings.TrimSpace(target)
	if target == "" || target == "master" {
		return 0, false, nil
	}
	if strings.HasPrefix(target, "node:") {
		id, err := strconv.ParseInt(strings.TrimPrefix(target, "node:"), 10, 64)
		if err != nil || id <= 0 {
			return 0, false, fmt.Errorf("invalid node target")
		}
		return id, true, nil
	}
	id, err := strconv.ParseInt(target, 10, 64)
	if err != nil || id <= 0 {
		return 0, false, fmt.Errorf("invalid target")
	}
	return id, true, nil
}

func masterPublicIPv4(ctx context.Context) string {
	for _, endpoint := range []string{
		"http://api4.ipify.org/",
		"http://ipv4.icanhazip.com/",
		"https://ifconfig.io/ip",
	} {
		if ip := fetchPublicIP(ctx, endpoint, true); ip != "" {
			return ip
		}
	}
	if ip := localOutboundIPv4(); ip != "" {
		return ip
	}
	return "127.0.0.1"
}

func masterPublicIPv6(ctx context.Context) string {
	for _, endpoint := range []string{
		"http://api6.ipify.org/",
		"http://ipv6.icanhazip.com/",
	} {
		if ip := fetchPublicIP(ctx, endpoint, false); ip != "" {
			return "[" + ip + "]"
		}
	}
	return "[::1]"
}

func fetchPublicIP(ctx context.Context, endpoint string, wantIPv4 bool) string {
	requestCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	request, err := http.NewRequestWithContext(requestCtx, http.MethodGet, endpoint, nil)
	if err != nil {
		return ""
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return ""
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return ""
	}
	body, err := io.ReadAll(io.LimitReader(response.Body, 128))
	if err != nil {
		return ""
	}
	candidate := strings.TrimSpace(string(body))
	if isGlobalIP(candidate, wantIPv4) {
		return strings.Trim(candidate, "[]")
	}
	return ""
}

func isGlobalIP(value string, wantIPv4 bool) bool {
	addr, err := netip.ParseAddr(strings.Trim(strings.TrimSpace(value), "[]"))
	if err != nil {
		return false
	}
	if wantIPv4 && !addr.Is4() {
		return false
	}
	if !wantIPv4 && !addr.Is6() {
		return false
	}
	return addr.IsGlobalUnicast() &&
		!addr.IsPrivate() &&
		!addr.IsLoopback() &&
		!addr.IsLinkLocalUnicast() &&
		!addr.IsMulticast() &&
		!addr.IsUnspecified()
}

func localOutboundIPv4() string {
	conn, err := net.DialTimeout("udp4", "8.8.8.8:80", 2*time.Second)
	if err != nil {
		return ""
	}
	defer conn.Close()
	addr, ok := conn.LocalAddr().(*net.UDPAddr)
	if !ok || addr.IP == nil {
		return ""
	}
	if isGlobalIP(addr.IP.String(), true) {
		return addr.IP.String()
	}
	return ""
}

func stringFromAny(value any) string {
	switch typed := value.(type) {
	case string:
		return strings.TrimSpace(typed)
	case json.Number:
		return strings.TrimSpace(typed.String())
	case float64:
		if typed == float64(int64(typed)) {
			return strconv.FormatInt(int64(typed), 10)
		}
		return strings.TrimSpace(fmt.Sprint(typed))
	case float32:
		if typed == float32(int64(typed)) {
			return strconv.FormatInt(int64(typed), 10)
		}
		return strings.TrimSpace(fmt.Sprint(typed))
	case int:
		return strconv.Itoa(typed)
	case int64:
		return strconv.FormatInt(typed, 10)
	case nil:
		return ""
	default:
		return strings.TrimSpace(fmt.Sprint(typed))
	}
}
