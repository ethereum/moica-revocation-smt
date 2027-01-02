package crl

import (
	"crypto/x509"
	"fmt"
	"math/big"
)

// ParsedCRL holds the extracted data from a DER-encoded CRL.
type ParsedCRL struct {
	CRLNumber      *big.Int
	RevokedSerials []*big.Int
}

// ParseDER parses a DER-encoded X.509 CRL and extracts serial numbers. It
// fails unless the list is signed by the MOICA CA for issuerID ("g2" or "g3").
func ParseDER(derBytes []byte, issuerID string) (*ParsedCRL, error) {
	issuer, err := issuerCert(issuerID)
	if err != nil {
		return nil, err
	}
	return parseSignedBy(derBytes, issuer)
}

func parseSignedBy(derBytes []byte, issuer *x509.Certificate) (*ParsedCRL, error) {
	rl, err := x509.ParseRevocationList(derBytes)
	if err != nil {
		return nil, fmt.Errorf("parse CRL: %w", err)
	}
	if err := rl.CheckSignatureFrom(issuer); err != nil {
		return nil, fmt.Errorf("verify CRL signature: %w", err)
	}

	serials := make([]*big.Int, 0, len(rl.RevokedCertificateEntries))
	for _, entry := range rl.RevokedCertificateEntries {
		serials = append(serials, new(big.Int).Set(entry.SerialNumber))
	}

	return &ParsedCRL{
		CRLNumber:      rl.Number,
		RevokedSerials: serials,
	}, nil
}
