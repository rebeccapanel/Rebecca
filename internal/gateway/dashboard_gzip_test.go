package gateway

import (
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
)

func TestDashboardGzipNegotiationAndValidation(t *testing.T) {
	content := strings.Repeat("const dashboard = true;\n", 100)
	dashboard := &dashboardFiles{root: "/dashboard", fs: fstest.MapFS{
		"statics/app-abcdefgh.js": {Data: []byte(content)},
	}}
	for _, test := range []struct {
		header string
		gzip   bool
	}{
		{"", false}, {"br", false}, {"gzip;q=0", false},
		{"gzip;q=0.0, br", false}, {"notgzip", false},
		{"gzip", true}, {"br, gzip;q=0.5", true}, {"GZIP", true},
	} {
		t.Run(test.header, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/statics/app-abcdefgh.js", nil)
			req.Header.Set("Accept-Encoding", test.header)
			rec := httptest.NewRecorder()
			dashboard.serve(rec, req)
			if rec.Code != http.StatusOK || (rec.Header().Get("Content-Encoding") == "gzip") != test.gzip {
				t.Fatalf("status=%d encoding=%q", rec.Code, rec.Header().Get("Content-Encoding"))
			}
			body := rec.Body.Bytes()
			if test.gzip {
				reader, err := gzip.NewReader(rec.Body)
				if err != nil {
					t.Fatal(err)
				}
				defer reader.Close()
				body, err = io.ReadAll(reader)
				if err != nil {
					t.Fatal(err)
				}
			}
			if string(body) != content {
				t.Fatal("dashboard content changed")
			}
			conditional := httptest.NewRecorder()
			req.Header.Set("If-None-Match", rec.Header().Get("ETag"))
			dashboard.serve(conditional, req)
			if conditional.Code != http.StatusNotModified || conditional.Body.Len() != 0 {
				t.Fatalf("conditional status=%d body=%s", conditional.Code, conditional.Body)
			}
		})
	}
}
