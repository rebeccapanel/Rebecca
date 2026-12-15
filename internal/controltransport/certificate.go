package controltransport

import (
	"bytes"
	"crypto/tls"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"time"
)

func CertificateCurrent(cert *x509.Certificate) bool {
	now := time.Now()
	return cert != nil && !now.Before(cert.NotBefore) && now.Before(cert.NotAfter)
}

func VerifyServerCertificate(pair *tls.Certificate, host, trustPEM string) error {
	roots := x509.NewCertPool()
	if len(trustPEM) > 64<<10 || !roots.AppendCertsFromPEM([]byte(trustPEM)) {
		return errors.New("control listener trust has no usable certificates")
	}
	_, err := verifyServerChain(pair, host, roots)
	return err
}

// ServerTrust exports the verified trust anchors for node agents. It uses
// system roots first. A private root must be included with the certificate, or
// the leaf must be self-signed. An intermediate alone cannot establish trust.
func ServerTrust(pair *tls.Certificate, host string) (string, error) {
	chains, err := verifyServerChain(pair, host, nil)
	if err != nil {
		var unknownAuthority x509.UnknownAuthorityError
		if !errors.As(err, &unknownAuthority) {
			return "", err
		}
		roots := x509.NewCertPool()
		for i, der := range pair.Certificate {
			cert, parseErr := x509.ParseCertificate(der)
			if parseErr != nil {
				return "", parseErr
			}
			if !bytes.Equal(cert.RawIssuer, cert.RawSubject) {
				continue
			}
			if i != 0 && !cert.IsCA {
				continue
			}
			if cert.CheckSignature(cert.SignatureAlgorithm, cert.RawTBSCertificate, cert.Signature) == nil {
				roots.AddCert(cert)
			}
		}
		chains, err = verifyServerChain(pair, host, roots)
		if err != nil {
			return "", err
		}
	}
	var trust bytes.Buffer
	seen := map[string]bool{}
	for _, chain := range chains {
		root := chain[len(chain)-1]
		if !seen[string(root.Raw)] {
			_ = pem.Encode(&trust, &pem.Block{Type: "CERTIFICATE", Bytes: root.Raw})
			seen[string(root.Raw)] = true
		}
	}
	if trust.Len() > 64<<10 {
		return "", errors.New("control listener trust bundle is too large")
	}
	return trust.String(), nil
}

func verifyServerChain(pair *tls.Certificate, host string, roots *x509.CertPool) ([][]*x509.Certificate, error) {
	if pair == nil || !CertificateCurrent(pair.Leaf) || len(pair.Certificate) == 0 {
		return nil, errors.New("control listener certificate is missing or outside its validity period")
	}
	if err := pair.Leaf.VerifyHostname(host); err != nil {
		return nil, err
	}
	intermediates := x509.NewCertPool()
	for _, der := range pair.Certificate[1:] {
		cert, err := x509.ParseCertificate(der)
		if err != nil {
			return nil, err
		}
		intermediates.AddCert(cert)
	}
	return pair.Leaf.Verify(x509.VerifyOptions{DNSName: host, Roots: roots, Intermediates: intermediates})
}
