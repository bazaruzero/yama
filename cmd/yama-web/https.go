package main

import (
	"bytes"
	"crypto/tls"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"os"
	"slices"
	"time"

	webconfig "github.com/bazaruzero/yama/internal/web/config"
)

// loadTLS returns only safe diagnostics. File and TLS errors may contain
// private paths, certificate names or values supplied by the operator.
func loadTLS(h *webconfig.HTTPSConfig) (*tls.Config, error) {
	if h == nil {
		return nil, nil
	}
	certPEM, err := os.ReadFile(h.ServerCert)
	if err != nil {
		return nil, errors.New("cannot read https.server_cert")
	}
	chain := parseCertificates(certPEM)
	if len(chain) == 0 {
		return nil, errors.New("https.server_cert requires a valid PEM certificate chain")
	}
	leaf := chain[0]
	restricted := len(leaf.ExtKeyUsage) > 0 || len(leaf.UnknownExtKeyUsage) > 0
	serverUse := !restricted || slices.Contains(leaf.ExtKeyUsage, x509.ExtKeyUsageAny) ||
		slices.Contains(leaf.ExtKeyUsage, x509.ExtKeyUsageServerAuth)
	if leaf.IsCA || !serverUse {
		return nil, errors.New("https.server_cert must start with an end-entity certificate for server use")
	}
	now := time.Now()
	if now.Before(leaf.NotBefore) || now.After(leaf.NotAfter) {
		return nil, errors.New("https.server_cert is outside its validity period")
	}
	keyPEM, err := os.ReadFile(h.ServerKey)
	if err != nil {
		return nil, errors.New("cannot read https.server_key")
	}
	// PEM decoding can skip a malformed prefix, and X509KeyPair stops
	// after the first key. Require one complete block in the whole file.
	keyPEM = bytes.TrimSpace(keyPEM)
	block, rest := pem.Decode(keyPEM)
	if block == nil || len(rest) != 0 || !bytes.HasPrefix(keyPEM, []byte("-----BEGIN ")) ||
		bytes.Count(keyPEM, []byte("-----BEGIN ")) != 1 {
		return nil, errors.New("https.server_key requires a single PEM private key")
	}
	pair, err := tls.X509KeyPair(certPEM, keyPEM)
	if err != nil {
		return nil, errors.New("https.server_key must be an unencrypted PEM key matching https.server_cert")
	}
	// X509KeyPair can skip indented PEM blocks. Only serve the exact
	// certificates checked here, in the same order.
	if !slices.EqualFunc(pair.Certificate, chain, func(der []byte, cert *x509.Certificate) bool {
		return bytes.Equal(der, cert.Raw)
	}) {
		return nil, errors.New("https.server_cert requires a complete, unindented PEM chain")
	}
	if h.CACert != "" {
		data, err := os.ReadFile(h.CACert)
		if err != nil {
			return nil, errors.New("cannot read https.ca_cert")
		}
		anchors := parseCertificates(data)
		if len(anchors) == 0 {
			return nil, errors.New("https.ca_cert requires PEM CA certificates")
		}
		roots, intermediates := x509.NewCertPool(), x509.NewCertPool()
		for _, cert := range anchors {
			if !cert.IsCA {
				return nil, errors.New("https.ca_cert requires CA certificates")
			}
			roots.AddCert(cert)
		}
		for _, cert := range chain[1:] {
			intermediates.AddCert(cert)
		}
		_, err = leaf.Verify(x509.VerifyOptions{
			Roots: roots, Intermediates: intermediates, CurrentTime: now,
			KeyUsages: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		})
		if err != nil {
			return nil, errors.New("cannot verify https.server_cert for server use against https.ca_cert")
		}
	}
	return &tls.Config{Certificates: []tls.Certificate{pair}, MinVersion: tls.VersionTLS12}, nil
}

// Reject a partially malformed chain or CA bundle. The standard PEM
// helpers otherwise skip unrecognized data between valid certificates.
func parseCertificates(data []byte) []*x509.Certificate {
	var certs []*x509.Certificate
	for data = bytes.TrimSpace(data); len(data) > 0; {
		block, rest := pem.Decode(data)
		if block == nil || block.Type != "CERTIFICATE" {
			return nil
		}
		consumed := data[:len(data)-len(rest)]
		if !bytes.HasPrefix(consumed, []byte("-----BEGIN CERTIFICATE-----")) || bytes.Count(consumed, []byte("-----BEGIN ")) != 1 {
			return nil
		}
		cert, err := x509.ParseCertificate(block.Bytes)
		if err != nil {
			return nil
		}
		certs = append(certs, cert)
		data = bytes.TrimSpace(rest)
	}
	return certs
}
