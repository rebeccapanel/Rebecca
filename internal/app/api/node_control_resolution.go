package api

import (
	"context"
	"crypto/sha256"
	"crypto/tls"
	"encoding/hex"
	"errors"
	"net"
	"net/netip"
	"os"
	"strconv"
	"strings"

	certificateapp "github.com/rebeccapanel/rebecca/internal/app/certificates"
	"github.com/rebeccapanel/rebecca/internal/app/nodecontroller"
	settingsapp "github.com/rebeccapanel/rebecca/internal/app/settings"
	"github.com/rebeccapanel/rebecca/internal/controltransport"
	"github.com/rebeccapanel/rebecca/internal/platform/keyfile"
	"golang.org/x/net/idna"
)

func controlDefaults(input settingsapp.NodeControlInput) settingsapp.NodeControlInput {
	if input.Mode == "" {
		input.Mode = "automatic"
	}
	if input.PublicPort == 0 {
		input.PublicPort = defaultControlPort
	}
	if input.ListenPort == 0 {
		input.ListenPort = defaultControlPort
	}
	return input
}

func controlBind(input settingsapp.NodeControlInput) (string, error) {
	ip := strings.TrimSpace(input.BindHost)
	if ip != "" {
		addr, err := netip.ParseAddr(ip)
		if err != nil || addr.Zone() != "" {
			return "", controlBadEndpoint
		}
		ip = addr.String()
	}
	if input.ListenPort < 1 || input.ListenPort > 65535 {
		return "", controlBadEndpoint
	}
	return controltransport.JoinEndpoint(ip, input.ListenPort), nil
}

func controlEndpointPort(endpoint string) int {
	_, raw, _ := net.SplitHostPort(endpoint)
	port, _ := strconv.Atoi(raw)
	return port
}

func normalizeControlHost(raw string) (string, error) {
	host := strings.ToLower(strings.TrimSpace(raw))
	if strings.HasPrefix(host, "[") && strings.HasSuffix(host, "]") {
		host = host[1 : len(host)-1]
		if ip, err := netip.ParseAddr(host); err != nil || !ip.Is6() {
			return "", controlBadEndpoint
		}
	}
	if ip, err := netip.ParseAddr(host); err == nil {
		if ip.Zone() != "" || !ip.Unmap().IsGlobalUnicast() {
			return "", controlBadEndpoint
		}
		return ip.String(), nil
	}
	host, err := idna.Lookup.ToASCII(strings.TrimSuffix(host, "."))
	if err != nil || len(host) > 253 || !strings.Contains(host, ".") || strings.HasSuffix(host, ".localhost") {
		return "", controlBadEndpoint
	}
	allNumeric := true
	for _, label := range strings.Split(host, ".") {
		if len(label) == 0 || len(label) > 63 || label[0] == '-' || label[len(label)-1] == '-' {
			return "", controlBadEndpoint
		}
		for _, ch := range label {
			if ch >= '0' && ch <= '9' {
				continue
			}
			allNumeric = false
			if (ch < 'a' || ch > 'z') && ch != '-' {
				return "", controlBadEndpoint
			}
		}
	}
	if allNumeric {
		return "", controlBadEndpoint
	}
	return host, nil
}

func (s *Server) detectPanelHost(ctx context.Context, records []certificateapp.Record) (string, error) {
	if s.cfg.PanelDomain != "" {
		return normalizeControlHost(s.cfg.PanelDomain)
	}
	if s.cfg.PanelTLSCert != "" || s.cfg.PanelTLSKey != "" {
		pair, err := certificateapp.LoadCertificate(s.cfg.PanelTLSCert, s.cfg.PanelTLSKey)
		if err != nil {
			return "", controlNoCertificate
		}
		return controlCertificateHost(pair)
	}
	if records == nil {
		var err error
		records, err = s.certificateManager.List(ctx)
		if err != nil {
			return "", err
		}
	}
	var host string
	for _, record := range records {
		if !controlPanelCertificate(record) {
			continue
		}
		pair, _, err := s.certificateManager.ControlCertificate(ctx, record.Domain)
		if err != nil {
			return "", controlNoCertificate
		}
		name, err := controlCertificateHost(pair)
		if err != nil || (host != "" && host != name) {
			return "", controlPrimaryRequired
		}
		host = name
	}
	if host == "" {
		return "", controlPrimaryRequired
	}
	return host, nil
}

func controlPanelCertificate(record certificateapp.Record) bool {
	return record.ServeTLS && record.NodeID == nil && record.Status != "revoked" && record.Status != "revoking"
}

func controlCertificateHost(pair *tls.Certificate) (string, error) {
	if len(pair.Leaf.DNSNames)+len(pair.Leaf.IPAddresses) != 1 {
		return "", controlPrimaryRequired
	}
	var host string
	if len(pair.Leaf.IPAddresses) == 1 {
		host = pair.Leaf.IPAddresses[0].String()
	} else {
		host = pair.Leaf.DNSNames[0]
	}
	host, err := normalizeControlHost(host)
	if err != nil {
		return "", controlPrimaryRequired
	}
	return host, nil
}

func (s *Server) nodeControlHost(ctx context.Context, next *settingsapp.NodeControlSettings, current settingsapp.NodeControlSettings) (string, error) {
	if next.PublicPort < 1 || next.PublicPort > 65535 {
		return "", controlBadEndpoint
	}
	if next.Mode == "custom" {
		return normalizeControlHost(next.CustomHost)
	}
	if next.PrimaryHost == "" {
		if current.Enabled && current.Mode == next.Mode && current.PrimaryHost == "" {
			host, _, _ := net.SplitHostPort(current.Endpoint)
			if host != "" {
				return normalizeControlHost(host)
			}
		}
		host, err := s.detectPanelHost(ctx, nil)
		if err != nil {
			return "", err
		}
		next.PrimaryHost = host
	}
	host, err := normalizeControlHost(next.PrimaryHost)
	if err == nil {
		next.PrimaryHost = host
	}
	return host, err
}

func (s *Server) selectControlCertificate(ctx context.Context, next, current settingsapp.NodeControlSettings, host string) (string, error) {
	if next.Mode == "custom" {
		if next.Certificate == "" {
			return "", controlNoCertificate
		}
		return next.Certificate, nil
	}
	if current.Enabled && next.Endpoint == current.Endpoint && next.Mode == current.Mode && current.CertificateID != "" {
		return current.CertificateID, nil
	}
	if pair, err := certificateapp.LoadCertificate(s.cfg.PanelTLSCert, s.cfg.PanelTLSKey); err == nil && pair.Leaf.VerifyHostname(host) == nil {
		return gatewayControlCertificate, nil
	}
	records, err := s.certificateManager.List(ctx)
	if err != nil {
		return "", err
	}
	match := ""
	for _, record := range records {
		if !controlPanelCertificate(record) {
			continue
		}
		pair, _, err := s.certificateManager.ControlCertificate(ctx, record.Domain)
		if err != nil || pair.Leaf.VerifyHostname(host) != nil {
			continue
		}
		if match != "" {
			return "", controlNoCertificate
		}
		match = record.Domain
	}
	if match == "" {
		return "", controlNoCertificate
	}
	return match, nil
}

func (s *Server) loadControlCertificate(ctx context.Context, id, host string) (*tls.Certificate, *nodeControlCertificateInfo, error) {
	var pair *tls.Certificate
	var record certificateapp.Record
	var err error
	if id == gatewayControlCertificate {
		pair, err = certificateapp.LoadCertificate(s.cfg.PanelTLSCert, s.cfg.PanelTLSKey)
		if name := s.certificateManager.ControlCertificateName(s.cfg.PanelTLSCert); name != "" {
			record, _ = s.certificateManager.Get(ctx, name)
			if record.Status == "revoked" || record.Status == "revoking" || record.NodeID != nil {
				return nil, nil, controlNoCertificate
			}
		}
	} else {
		pair, record, err = s.certificateManager.ControlCertificate(ctx, id)
	}
	if err != nil {
		return nil, nil, controlNoCertificate
	}
	if !controltransport.CertificateCurrent(pair.Leaf) {
		return nil, nil, controlCertExpired
	}
	if err := pair.Leaf.VerifyHostname(host); err != nil {
		return nil, nil, controlCertName
	}
	return pair, &nodeControlCertificateInfo{Name: id, Expires: pair.Leaf.NotAfter, AutoRenew: record.AutoRenew}, nil
}

func (s *Server) nodeControlKey(ctx context.Context, savedDigest string, initialized bool) ([]byte, string, error) {
	var key []byte
	var err error
	if s.cfg.ControlTransport.StateKey != "" {
		key, err = nodecontroller.DecodeControlStateKey(s.cfg.ControlTransport.StateKey)
	} else {
		path := s.cfg.NodeControlKeyFile
		key, err = keyfile.Read(path)
		if errors.Is(err, os.ErrNotExist) && !initialized && savedDigest == "" {
			exists, checkErr := s.nodeController.VerifyControlStateKey(ctx, nil)
			if checkErr != nil || exists {
				return nil, "", controlKeyError
			}
			if err = keyfile.Create(path); err == nil {
				key, err = keyfile.Read(path)
			}
		}
	}
	if err != nil {
		return nil, "", controlKeyError
	}
	hash := sha256.Sum256(key)
	digest := hex.EncodeToString(hash[:])
	if savedDigest != "" && savedDigest != digest {
		return nil, "", controlKeyError
	}
	if _, err := s.nodeController.VerifyControlStateKey(ctx, key); err != nil {
		return nil, "", controlKeyError
	}
	return key, digest, nil
}
