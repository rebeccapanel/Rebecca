//go:build cgo

package api

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	adminapp "github.com/rebeccapanel/rebecca/internal/app/admin"
)

func TestHostFieldsAgainstStoredInbound(t *testing.T) {
	server, db := testAdminServer(t)
	insertMasterAPIAdmin(t, db, 1, "owner", "pass123", adminapp.RoleFullAccess, adminapp.StatusActive)
	token := adminBearerToken(t, server, "owner", "pass123")
	insertRawMasterXrayConfig(t, db, inboundConfig(
		`{"tag":"ws","protocol":"vless","port":443,"settings":{"decryption":"none"},"streamSettings":{"method":"websocket","network":"tcp","security":"tls","tlsSettings":{"serverName":"example.org"},"wsSettings":{"host":"inbound.example.org","path":"/ws"}}}`,
		`{"tag":"grpc","protocol":"vmess","port":444,"settings":{},"streamSettings":{"network":"grpc","security":"reality","realitySettings":{"serverNames":["example.org"],"shortIds":["1234",""],"password":"AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"},"grpcSettings":{"serviceName":"api.v1"}}}`,
		`{"tag":"http","protocol":"vless","port":445,"settings":{"decryption":"none"},"streamSettings":{"network":"splithttp","xhttpSettings":{"mode":"packet-up","xPaddingBytes":"1-100","extra":{"xPaddingBytes":"200-500","scMaxEachPostBytes":10000,"xmux":{"maxConcurrency":2}}}}}`,
	))
	put := func(body string, code int) map[string][]hostResponse {
		t.Helper()
		rec := adminJSONRequest(t, server, http.MethodPut, "/hosts", token, body)
		if rec.Code != code {
			t.Fatalf("PUT %s returned %d %s", body, rec.Code, rec.Body.String())
		}
		if code != http.StatusOK {
			return nil
		}
		var data map[string][]hostResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &data); err != nil {
			t.Fatal(err)
		}
		return data
	}
	data := put(`{"ws":[{"remark":"first","address":"one.example.org","path":"/custom","alpn":"h2, h3","fingerprint":"randomizednoalpn","client_settings":{"wsSettings":{"heartbeatPeriod":0,"ed":512},"sockopt":{"tcpFastOpen":false}}},{"remark":"second","address":"two.example.org"}]}`, 200)
	first := data["ws"][0]
	if first.Fingerprint != "randomizednoalpn" || first.ALPN != "h2,h3" || first.Path == nil || *first.Path != "/custom" || data["ws"][1].Path != nil {
		t.Fatalf("overrides were lost: %+v", data["ws"])
	}
	id := itoa(first.ID)
	partial := `{"ws":[{"id":` + id + `,"remark":"renamed","address":"one.example.org","path":null`
	result := put(partial+`}]}`, 200)["ws"][0]
	if result.Path != nil || result.ClientSettings["wsSettings"].(map[string]any)["heartbeatPeriod"] != float64(0) || result.ClientSettings["sockopt"].(map[string]any)["tcpFastOpen"] != false {
		t.Fatalf("omitted client_settings not preserved: %+v", result)
	}
	const legacy = "mlkem768x25519plus.native.0rtt.AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"
	const override = "mlkem768x25519plus.native.1rtt.AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"
	if _, err := db.Exec("UPDATE hosts SET host_encryption = ? WHERE id = ?", legacy, first.ID); err != nil {
		t.Fatal(err)
	}
	for _, change := range []string{`,"port":8443`, `,"host_encryption":"` + legacy + `","port":9443`} {
		got := put(partial+change+`}]}`, 200)["ws"][0]
		if got.HostEncryption != legacy || got.ClientSettings["clientEncryption"] != nil {
			t.Fatal("unrelated edit changed or activated legacy encryption")
		}
	}
	withOverride := partial + `,"client_settings":{"clientEncryption":"` + override + `"}}]}`
	for _, body := range []string{withOverride, partial + `}]}`} {
		got := put(body, 200)["ws"][0]
		if got.HostEncryption != legacy || got.ClientSettings["clientEncryption"] != override {
			t.Fatal("explicit override or dormant value was lost")
		}
	}
	if got := put(partial+`,"client_settings":{}}]}`, 200)["ws"][0]; got.HostEncryption != legacy || got.ClientSettings["clientEncryption"] != nil {
		t.Fatal("reset must remove only the explicit override")
	}
	for _, bad := range []string{
		`"client_settings":{"grpcSettings":{"multiMode":true}}`,
		`"client_settings":{"wsSettings":{"headers":{"hOST":"bad"}}}`,
		`"client_settings":{"tlsSettings":{"echServerKeys":"bad"}}`,
		`"client_settings":{"flow":"xtls-rprx-vision"}`,
		`"client_settings":{"visionUDP443":true}`,
		`"client_settings":{"clientEncryption":false}`, `"client_settings":{"clientEncryption":"other"}`,
		`"host_encryption":"other"`, `"alpn":"h2,fromMitm"`, `"fingerprint":"fake"`, `"allowinsecure":true`,
	} {
		put(partial+","+bad+`}]}`, 400)
	}
	if got := put(partial+`,"client_settings":{}}]}`, 200)["ws"][0]; len(got.ClientSettings) != 0 {
		t.Fatal("empty object must clear the overrides")
	}
	for _, mode := range []string{"none", "force_none", "inbound_default", "tls"} {
		got := put(`{"ws":[{"id":`+id+`,"remark":"test","address":"127.0.0.1","security":"`+mode+`"}]}`, 200)["ws"][0]
		if got.Security != mode {
			t.Fatalf("security %q returned as %q", mode, got.Security)
		}
	}
	put(partial+`,"security":"force_none"}]}`, 400)
	grpc := `{"grpc":[{"remark":"g","address":"g.example.org",`
	put(grpc+`"security":"force_none"}]}`, 400)
	put(grpc+`"client_settings":{"realitySettings":{"shortId":"","spiderX":"/"},"grpcSettings":{"multiMode":false}}}]}`, 200)
	for _, bad := range []string{
		`"path":"/other"`, `"security":"tls"`, `"sni":"example.org","sni_options":["other.example"]`, `"fingerprint":"unsafe"`, `"client_settings":{"realitySettings":{"shortId":"ab"}}`, `"client_settings":{"grpcSettings":{"serviceName":"override"}}`,
	} {
		put(grpc+bad+`}]}`, 400)
	}
	xhttp := `{"http":[{"remark":"h","address":"h.example.org","client_settings":{"xhttpSettings":{`
	put(xhttp+`"mode":"packet-up","scMaxEachPostBytes":"128-10000","xPaddingBytes":"200-500","xmux":{"maxConcurrency":0,"maxConnections":1}}}}]}`, 200)
	for _, bad := range []string{`"mode":"stream-one"`, `"xPaddingBytes":199`, `"scMaxEachPostBytes":10001`, `"scMaxEachPostBytes":"0-100"`, `"sessionIDKey":"overwrite"`, `"xmux":{"maxConnections":1}`} {
		put(xhttp+bad+`}}}]}`, 400)
	}
	// An old row may contain a Path override from before serviceName was
	// locked. Updating a sibling is safe, changing that old path is not.
	if _, err := db.Exec("UPDATE hosts SET path='/legacy' WHERE inbound_tag='grpc'"); err != nil {
		t.Fatal(err)
	}
	var siblings map[string][]hostResponse
	if err := json.Unmarshal(adminJSONRequest(t, server, http.MethodGet, "/hosts", token, "").Body.Bytes(), &siblings); err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(siblings["grpc"][0])
	if err != nil {
		t.Fatal(err)
	}
	batch := "{\"grpc\":[" + string(raw) + ",{\"remark\":\"new\",\"address\":\"new.example.org\"}]}"
	put(batch, 200)
	put(strings.Replace(batch, "/legacy", "/changed", 1), 400)
	rec := adminJSONRequest(t, server, http.MethodGet, "/api/inbounds", token, "")
	if rec.Code != 200 {
		t.Fatal(rec.Body.String())
	}
	for _, expected := range []string{`"sids":["1234",""]`, `"network":"ws"`, `"xPaddingBytes":"200-500"`, `"path":"api.v1"`} {
		if !strings.Contains(rec.Body.String(), expected) {
			t.Fatalf("missing inbound metadata %s in %s", expected, rec.Body.String())
		}
	}
}
