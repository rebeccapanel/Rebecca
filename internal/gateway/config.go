package gateway

import (
	"bufio"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

type Config struct {
	Addr                 string
	ExtraListenPorts     []int
	PprofAddr            string
	TLSCertFile          string
	TLSKeyFile           string
	CertificateBase      string
	DashboardPath        string
	APIHandler           http.Handler
	ProxyProtocol        bool
	ProxyProtocolPolicy  string
	ProxyProtocolTrusted []string
}

var defaultProxyProtocolTrusted = []string{"127.0.0.0/8", "::1/128", "10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16", "fc00::/7"}

func LoadConfig() Config {
	env := loadEnvFiles()
	proxyProtocol, proxyProtocolPolicy := parseProxyProtocolConfig(env)
	return Config{
		Addr:                 gatewayListenAddr(env),
		PprofAddr:            lookupEnv(env, "REBECCA_PPROF_ADDR", ""),
		TLSCertFile:          lookupEnv(env, "UVICORN_SSL_CERTFILE", ""),
		TLSKeyFile:           lookupEnv(env, "UVICORN_SSL_KEYFILE", ""),
		CertificateBase:      lookupEnv(env, "REBECCA_CERT_BASE", "/var/lib/rebecca/certificates"),
		DashboardPath:        "/dashboard/",
		ProxyProtocol:        proxyProtocol,
		ProxyProtocolPolicy:  proxyProtocolPolicy,
		ProxyProtocolTrusted: parseProxyProtocolTrusted(env),
	}
}

func parseProxyProtocolTrusted(env map[string]string) []string {
	var trusted []string
	for _, item := range strings.Split(lookupEnv(env, "REBECCA_PROXY_PROTOCOL_TRUSTED", ""), ",") {
		if item = strings.TrimSpace(item); item != "" {
			trusted = append(trusted, item)
		}
	}
	if len(trusted) == 0 {
		return defaultProxyProtocolTrusted
	}
	return trusted
}

func parseProxyProtocolConfig(env map[string]string) (bool, string) {
	val := strings.ToLower(strings.TrimSpace(lookupEnv(env, "REBECCA_PROXY_PROTOCOL", lookupEnv(env, "PROXY_PROTOCOL", ""))))
	policy := strings.ToLower(strings.TrimSpace(lookupEnv(env, "REBECCA_PROXY_PROTOCOL_POLICY", lookupEnv(env, "PROXY_PROTOCOL_POLICY", "use"))))
	if policy == "" {
		policy = "use"
	}
	switch val {
	case "require", "strict":
		return true, "require"
	case "1", "true", "yes", "on", "use":
		return true, policy
	case "0", "false", "no", "off":
		return false, policy
	default:
		return false, policy
	}
}

func gatewayListenAddr(env map[string]string) string {
	if addr := lookupEnv(env, "REBECCA_GATEWAY_ADDR", ""); addr != "" {
		return addr
	}
	host := lookupEnv(env, "UVICORN_HOST", "0.0.0.0")
	port := lookupEnv(env, "UVICORN_PORT", "8000")
	if strings.Contains(host, ":") && !strings.HasPrefix(host, "[") {
		return net.JoinHostPort(host, port)
	}
	if host == "" || host == "0.0.0.0" {
		return ":" + port
	}
	return net.JoinHostPort(host, port)
}

func lookupEnv(env map[string]string, key string, fallback string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value != "" {
		return value
	}
	if value := strings.TrimSpace(env[key]); value != "" {
		return value
	}
	return fallback
}

func loadEnvFiles() map[string]string {
	result := map[string]string{}
	for _, path := range candidateEnvFiles() {
		mergeEnvFile(result, path)
	}
	return result
}

func candidateEnvFiles() []string {
	seen := map[string]bool{}
	add := func(paths []string, path string) []string {
		path = strings.TrimSpace(path)
		if path == "" {
			return paths
		}
		if abs, err := filepath.Abs(path); err == nil {
			path = abs
		}
		if seen[path] {
			return paths
		}
		seen[path] = true
		return append(paths, path)
	}

	paths := []string{}
	paths = add(paths, os.Getenv("REBECCA_ENV_FILE"))
	if exe, err := os.Executable(); err == nil {
		dir := filepath.Dir(exe)
		paths = add(paths, filepath.Join(dir, ".env"))
		paths = add(paths, filepath.Join(filepath.Dir(dir), ".env"))
	}
	if cwd, err := os.Getwd(); err == nil {
		paths = add(paths, filepath.Join(cwd, ".env"))
		paths = add(paths, filepath.Join(filepath.Dir(cwd), ".env"))
	}
	return paths
}

func mergeEnvFile(dst map[string]string, path string) {
	file, err := os.Open(path)
	if err != nil {
		return
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(strings.TrimPrefix(key, "export "))
		value = strings.Trim(strings.TrimSpace(value), `"'`)
		if key != "" {
			if _, exists := dst[key]; !exists {
				dst[key] = value
			}
		}
	}
}
