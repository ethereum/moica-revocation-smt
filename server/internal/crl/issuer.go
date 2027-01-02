package crl

import (
	"crypto/sha256"
	"crypto/x509"
	_ "embed"
	"encoding/hex"
	"fmt"
)

// The MOICA CA certificates that sign the revocation lists, issued under the
// government root CAs and pinned by SHA-256.

//go:embed certs/moica-g2.cer
var moicaG2DER []byte

//go:embed certs/moica-g3.cer
var moicaG3DER []byte

var pinnedIssuers = map[string]struct {
	der    []byte
	sha256 string
}{
	"g2": {moicaG2DER, "c4c462de463f856804dc898338d2cecb55fba74155851599d8fb7d70218fd1be"},
	"g3": {moicaG3DER, "ed793fd0d50a2a398049d598982cf01e75f873b532066caec238f800a06ca9da"},
}

// issuerCert returns the pinned CA certificate for an issuer ID ("g2" or "g3").
func issuerCert(id string) (*x509.Certificate, error) {
	pinned, ok := pinnedIssuers[id]
	if !ok {
		return nil, fmt.Errorf("unknown CRL issuer %q", id)
	}
	sum := sha256.Sum256(pinned.der)
	if got := hex.EncodeToString(sum[:]); got != pinned.sha256 {
		return nil, fmt.Errorf("issuer %q certificate fingerprint mismatch: got %s", id, got)
	}
	return x509.ParseCertificate(pinned.der)
}
