package certificates

import (
	"context"
	"crypto/tls"
	"errors"
	"path/filepath"
)

// LockControlSelection prevents the selected file pair from being replaced
// while the caller validates and persists a control listener configuration.
func (m *Manager) LockControlSelection() (func(), error) {
	if !m.operationMutex.TryLock() {
		return nil, ErrBusy
	}
	return m.operationMutex.Unlock, nil
}

func (m *Manager) SetControlCertificateGuard(guard func(context.Context, string, *tls.Certificate) error) {
	m.controlCertificateGuard = guard
}

func (m *Manager) ControlCertificate(ctx context.Context, domain string) (*tls.Certificate, Record, error) {
	record, err := m.Get(ctx, domain)
	if err != nil {
		return nil, Record{}, err
	}
	if record.NodeID != nil || record.Status == "revoked" || record.Status == "revoking" {
		return nil, record, errors.New("certificate is unavailable for node control")
	}
	cert, err := LoadCertificate(filepath.Join(record.Path, "fullchain.pem"), filepath.Join(record.Path, "privkey.pem"))
	return cert, record, err
}

// ControlCertificateName identifies an explicitly configured gateway pair
// whose certificate is stored by this manager.
func (m *Manager) ControlCertificateName(file string) string {
	path, err := filepath.Abs(file)
	if err != nil || file == "" {
		return ""
	}
	if resolved, err := filepath.EvalSymlinks(path); err == nil {
		path = resolved
	}
	base, err := filepath.Abs(m.baseDir)
	if err != nil {
		return ""
	}
	if resolved, err := filepath.EvalSymlinks(base); err == nil {
		base = resolved
	}
	dir := filepath.Dir(path)
	if filepath.Base(path) == "fullchain.pem" && filepath.Dir(dir) == base {
		return filepath.Base(dir)
	}
	return ""
}
