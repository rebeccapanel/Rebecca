package gateway

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"embed"
	"fmt"
	"io/fs"
	"mime"
	"net/http"
	"path"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

//go:embed static/dashboard/build/*
var embeddedDashboardBuild embed.FS

var hashedDashboardAsset = regexp.MustCompile(`^(?:assets|statics)/[^/]+[-.][A-Za-z0-9_-]{8,}\.[^./]+$`)

var compressibleDashboardAsset = map[string]bool{
	".html": true, ".js": true, ".css": true, ".json": true, ".svg": true,
	".txt": true, ".xml": true, ".map": true, ".webmanifest": true,
}

type dashboardAsset struct {
	etag string
	gzip []byte
}

type dashboardFiles struct {
	root   string
	fs     fs.FS
	assets sync.Map
}

func newDashboardFiles(cfg Config) *dashboardFiles {
	root := normalizeDashboardRoot(cfg.DashboardPath)
	return &dashboardFiles{root: root, fs: embeddedBuildFS()}
}

func embeddedBuildFS() fs.FS {
	sub, err := fs.Sub(embeddedDashboardBuild, "static/dashboard/build")
	if err != nil {
		return embeddedDashboardBuild
	}
	return sub
}

func normalizeDashboardRoot(value string) string {
	value = "/" + strings.Trim(strings.TrimSpace(value), "/")
	if value == "/" {
		return "/dashboard"
	}
	return value
}

func (d *dashboardFiles) matches(r *http.Request) bool {
	if d == nil || (r.Method != http.MethodGet && r.Method != http.MethodHead) {
		return false
	}
	cleaned := strings.TrimRight(r.URL.Path, "/")
	return cleaned == d.root ||
		strings.HasPrefix(r.URL.Path, d.root+"/") ||
		r.URL.Path == "/assets" ||
		strings.HasPrefix(r.URL.Path, "/assets/") ||
		r.URL.Path == "/statics" ||
		strings.HasPrefix(r.URL.Path, "/statics/")
}

func (d *dashboardFiles) serve(w http.ResponseWriter, r *http.Request) {
	if d == nil {
		http.NotFound(w, r)
		return
	}
	name := ""
	switch {
	case strings.HasPrefix(r.URL.Path, "/statics/"):
		name = strings.TrimPrefix(r.URL.Path, "/")
	case strings.HasPrefix(r.URL.Path, "/assets/"):
		name = strings.TrimPrefix(r.URL.Path, "/")
	case strings.TrimRight(r.URL.Path, "/") == d.root:
		name = "index.html"
	case strings.HasPrefix(r.URL.Path, d.root+"/"):
		name = strings.TrimPrefix(r.URL.Path, d.root+"/")
	default:
		http.NotFound(w, r)
		return
	}
	name = path.Clean(strings.TrimPrefix(name, "/"))
	if name == "." || name == "" {
		name = "index.html"
	}
	tutorialAsset := name == "tutorial-content" || strings.HasPrefix(name, "tutorial-content/")
	staticAsset := strings.HasPrefix(name, "assets/") || strings.HasPrefix(name, "statics/")
	if staticAsset && path.Ext(name) == "" {
		http.NotFound(w, r)
		return
	}
	resolved, found := resolveDashboardFile(d.fs, name)
	if !found && (tutorialAsset || staticAsset) {
		http.NotFound(w, r)
		return
	}
	if found {
		name = resolved
	} else {
		name = "index.html"
	}
	content, err := fs.ReadFile(d.fs, name)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	if path.Base(name) == "index.html" {
		w.Header().Set("Cache-Control", "no-store")
	} else if staticAsset && hashedDashboardAsset.MatchString(name) {
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	} else if staticAsset {
		w.Header().Set("Cache-Control", "no-cache")
	}
	asset := d.asset(name, content)
	w.Header().Add("Vary", "Accept-Encoding")
	if asset.gzip != nil && acceptsDashboardGzip(r.Header.Get("Accept-Encoding")) {
		w.Header().Set("Content-Encoding", "gzip")
		w.Header().Set("ETag", strings.TrimSuffix(asset.etag, `"`)+`-gz"`)
		content = asset.gzip
	} else {
		w.Header().Set("ETag", asset.etag)
	}
	http.ServeContent(w, r, path.Base(name), time.Time{}, bytes.NewReader(content))
}

func acceptsDashboardGzip(header string) bool {
	for _, value := range strings.Split(header, ",") {
		coding, params, err := mime.ParseMediaType(strings.TrimSpace(value))
		if err != nil || !strings.EqualFold(coding, "gzip") {
			continue
		}
		if q, ok := params["q"]; ok {
			quality, err := strconv.ParseFloat(q, 64)
			return err == nil && quality > 0 && quality <= 1
		}
		return true
	}
	return false
}

func (d *dashboardFiles) asset(name string, content []byte) *dashboardAsset {
	if cached, ok := d.assets.Load(name); ok {
		return cached.(*dashboardAsset)
	}
	sum := sha256.Sum256(content)
	asset := &dashboardAsset{etag: fmt.Sprintf(`"%x"`, sum[:12])}
	if compressibleDashboardAsset[path.Ext(name)] && len(content) > 1024 {
		var compressed bytes.Buffer
		writer, _ := gzip.NewWriterLevel(&compressed, gzip.BestCompression)
		if _, err := writer.Write(content); err == nil && writer.Close() == nil && compressed.Len() < len(content) {
			asset.gzip = compressed.Bytes()
		}
	}
	cached, _ := d.assets.LoadOrStore(name, asset)
	return cached.(*dashboardAsset)
}

func resolveDashboardFile(source fs.FS, name string) (string, bool) {
	if fileExists(source, name) {
		return name, true
	}
	if path.Ext(name) == "" {
		index := path.Join(name, "index.html")
		if fileExists(source, index) {
			return index, true
		}
	}
	return "", false
}

func fileExists(source fs.FS, name string) bool {
	info, err := fs.Stat(source, name)
	return err == nil && !info.IsDir()
}
