package crl

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"math/big"
	"testing"
	"time"
)

func testCA(t *testing.T) (*x509.Certificate, *rsa.PrivateKey) {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{
		SerialNumber:          big.NewInt(1),
		Subject:               pkix.Name{CommonName: "test CA"},
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().Add(time.Hour),
		IsCA:                  true,
		BasicConstraintsValid: true,
		KeyUsage:              x509.KeyUsageCertSign | x509.KeyUsageCRLSign,
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	cert, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	return cert, key
}

func testCRL(t *testing.T, ca *x509.Certificate, key *rsa.PrivateKey) []byte {
	t.Helper()
	der, err := x509.CreateRevocationList(rand.Reader, &x509.RevocationList{
		Number:     big.NewInt(7),
		ThisUpdate: time.Now(),
		NextUpdate: time.Now().Add(time.Hour),
		RevokedCertificateEntries: []x509.RevocationListEntry{
			{SerialNumber: big.NewInt(42), RevocationTime: time.Now()},
		},
	}, ca, key)
	if err != nil {
		t.Fatal(err)
	}
	return der
}

func TestParseRequiresIssuerSignature(t *testing.T) {
	ca, key := testCA(t)
	other, _ := testCA(t)
	der := testCRL(t, ca, key)

	parsed, err := parseSignedBy(der, ca)
	if err != nil {
		t.Fatal("valid list rejected:", err)
	}
	if len(parsed.RevokedSerials) != 1 || parsed.RevokedSerials[0].Int64() != 42 {
		t.Fatalf("unexpected serials: %v", parsed.RevokedSerials)
	}

	if _, err := parseSignedBy(der, other); err == nil {
		t.Fatal("list signed by another CA accepted")
	}

	tampered := append([]byte(nil), der...)
	tampered[len(tampered)-1] ^= 1
	if _, err := parseSignedBy(tampered, ca); err == nil {
		t.Fatal("tampered list accepted")
	}

	// The public entry point trusts only the pinned MOICA certificates.
	for _, id := range []string{"g2", "g3", "unknown"} {
		if _, err := ParseDER(der, id); err == nil {
			t.Fatalf("ParseDER(%q) accepted a list MOICA did not sign", id)
		}
	}
}

func TestPinnedIssuers(t *testing.T) {
	for id := range pinnedIssuers {
		if _, err := issuerCert(id); err != nil {
			t.Fatal(err)
		}
	}
}
