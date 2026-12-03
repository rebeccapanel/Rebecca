package main

import (
	"net"
	"net/http"
	"net/http/pprof"
	"os"
	"strings"

	"github.com/rebeccapanel/rebecca/internal/app/logging"
)

func startPprof() {
	addr := strings.TrimSpace(os.Getenv("REBECCA_PPROF_ADDR"))
	if addr == "" {
		return
	}
	host, _, err := net.SplitHostPort(addr)
	if err != nil || (host != "127.0.0.1" && host != "::1" && host != "localhost") {
		logging.Warnf(logging.ComponentRuntime, "REBECCA_PPROF_ADDR must be a loopback host:port, got %q", addr)
		return
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/debug/pprof/", pprof.Index)
	mux.HandleFunc("/debug/pprof/profile", pprof.Profile)
	mux.HandleFunc("/debug/pprof/trace", pprof.Trace)
	go func() {
		if err := http.ListenAndServe(addr, mux); err != nil {
			logging.Warnf(logging.ComponentRuntime, "pprof listener stopped: %v", err)
		}
	}()
}
