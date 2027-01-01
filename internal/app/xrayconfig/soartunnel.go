package xrayconfig

import (
	"crypto/ed25519"
	"crypto/tls"
	"encoding/base64"
	"fmt"
	"net"
	"strconv"
	"strings"

	"github.com/rebeccapanel/rebecca/internal/app/jsonvalue"
)

const (
	CottenDNSProtocol  = "cottendns"
	SlipstreamProtocol = "slipstream"
	SoarProtocol       = "soar"
)

func validateSlipstreamSettings(tag string, port int, settings map[string]any) error {
	fail := func(reason string) error { return fmt.Errorf("invalid inbound %q: Slipstream %s", tag, reason) }
	if port != MasterDNSPort {
		return fail("requires port 53")
	}
	if err := validateTunnelDomains(settings); err != nil {
		return fail(err.Error())
	}
	if err := validateTunnelUpstream(settings); err != nil {
		return fail(err.Error())
	}
	certificate := strings.TrimSpace(jsonvalue.String(settings["certificate"]))
	key := strings.TrimSpace(jsonvalue.String(settings["certificate_key"]))
	if certificate != "" || key != "" {
		if _, err := tls.X509KeyPair([]byte(certificate), []byte(key)); err != nil {
			return fail("certificate and key must be a matching PEM pair")
		}
	}
	if jsonvalue.Int(settings["max_connections"]) < 0 || jsonvalue.Int(settings["idle_timeout_seconds"]) < 0 {
		return fail("limits must not be negative")
	}
	if err := validateTunnelFallback(settings); err != nil {
		return fail(err.Error())
	}
	return nil
}

func validateSoarSettings(tag string, port int, settings map[string]any) error {
	fail := func(reason string) error { return fmt.Errorf("invalid inbound %q: Soar %s", tag, reason) }
	if port != MasterDNSPort {
		return fail("requires port 53")
	}
	if !isValidPublicHostname(strings.ToLower(strings.TrimSpace(jsonvalue.String(settings["domain"])))) {
		return fail("requires a single delegated domain name")
	}
	seed, err := base64.StdEncoding.DecodeString(jsonvalue.String(settings["private_key"]))
	if err != nil || len(seed) != ed25519.SeedSize {
		return fail("private key must be a base64 32-byte seed")
	}
	public := base64.StdEncoding.EncodeToString(ed25519.NewKeyFromSeed(seed).Public().(ed25519.PublicKey))
	if jsonvalue.String(settings["public_key"]) != public {
		return fail("public key does not match the private key")
	}
	if ports := strings.ReplaceAll(jsonvalue.String(settings["allow_ports"]), " ", ""); ports != "" && ports != "any" {
		for _, item := range strings.Split(ports, ",") {
			if number, err := strconv.Atoi(item); err != nil || number < 1 || number > 65535 {
				return fail(`allowed ports must be "any" or a list of ports`)
			}
		}
	}
	if sessions := jsonvalue.Int(settings["max_sessions"]); sessions < 0 || sessions > 32768 {
		return fail("sessions must be between 1 and 32768")
	}
	if limit := jsonvalue.Int(settings["memory_limit_mb"]); limit != 0 && limit < 64 {
		return fail("memory limit must be at least 64 MB")
	}
	if access := jsonvalue.String(settings["access"]); access != "" && access != "iran" && access != "iran_public" {
		return fail("access must be empty, iran or iran_public")
	}
	return nil
}

func validateTunnelFallback(settings map[string]any) error {
	fallback := strings.TrimSpace(jsonvalue.String(settings["fallback"]))
	if fallback == "" {
		return nil
	}
	host, port, err := net.SplitHostPort(fallback)
	if number, _ := strconv.Atoi(port); err != nil || host == "" || number < 1 || number > 65535 || number == MasterDNSPort {
		return fmt.Errorf("fallback must be host:port on a port other than 53")
	}
	return nil
}
