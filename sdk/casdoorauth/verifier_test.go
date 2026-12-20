package casdoorauth

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func newKeyAndCert(t *testing.T) (*rsa.PrivateKey, []byte) {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	tpl := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: "casdoor-test"},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(time.Hour),
	}
	der, err := x509.CreateCertificate(rand.Reader, tpl, tpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	return key, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
}

func sign(t *testing.T, key *rsa.PrivateKey, method jwt.SigningMethod, c *Claims) string {
	t.Helper()
	s, err := jwt.NewWithClaims(method, c).SignedString(key)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func validClaims() *Claims {
	return &Claims{
		Owner:     "zamloan",
		Name:      "alice",
		TokenType: "access-token",
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    "http://casdoor",
			Audience:  jwt.ClaimStrings{"credit-client"},
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		},
	}
}

func TestVerify(t *testing.T) {
	key, certPEM := newKeyAndCert(t)
	v, err := NewVerifier(Config{CertificatePEM: certPEM, Issuer: "http://casdoor", Audience: "credit-client"})
	if err != nil {
		t.Fatal(err)
	}

	c, err := v.Verify(sign(t, key, jwt.SigningMethodRS256, validClaims()))
	if err != nil {
		t.Fatal(err)
	}
	if c.UserID() != "zamloan/alice" {
		t.Fatalf("UserID = %s", c.UserID())
	}

	otherKey, _ := newKeyAndCert(t)
	cases := map[string]func() string{
		"过期": func() string {
			c := validClaims()
			c.ExpiresAt = jwt.NewNumericDate(time.Now().Add(-time.Hour))
			return sign(t, key, jwt.SigningMethodRS256, c)
		},
		"没有过期时间": func() string {
			c := validClaims()
			c.ExpiresAt = nil
			return sign(t, key, jwt.SigningMethodRS256, c)
		},
		"签发方不对": func() string {
			c := validClaims()
			c.Issuer = "http://evil"
			return sign(t, key, jwt.SigningMethodRS256, c)
		},
		"受众不对": func() string {
			c := validClaims()
			c.Audience = jwt.ClaimStrings{"manager-client"}
			return sign(t, key, jwt.SigningMethodRS256, c)
		},
		"别的密钥签名": func() string { return sign(t, otherKey, jwt.SigningMethodRS256, validClaims()) },
		"refresh token": func() string {
			c := validClaims()
			c.TokenType = "refresh-token"
			return sign(t, key, jwt.SigningMethodRS256, c)
		},
		"缺少用户名": func() string {
			c := validClaims()
			c.Name = ""
			return sign(t, key, jwt.SigningMethodRS256, c)
		},
		"HS256 算法": func() string {
			s, _ := jwt.NewWithClaims(jwt.SigningMethodHS256, validClaims()).SignedString([]byte("secret"))
			return s
		},
		"不是 JWT": func() string { return "abc" },
	}
	for name, tok := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := v.Verify(tok()); err == nil {
				t.Fatal("should be rejected")
			}
		})
	}
}

func TestVerifyWithoutIssuerAudienceAndPublicKeyPEM(t *testing.T) {
	key, _ := newKeyAndCert(t)
	der, err := x509.MarshalPKIXPublicKey(&key.PublicKey)
	if err != nil {
		t.Fatal(err)
	}
	v, err := NewVerifier(Config{CertificatePEM: pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: der})})
	if err != nil {
		t.Fatal(err)
	}
	c := validClaims()
	c.Issuer, c.Audience = "any", nil
	if _, err := v.Verify(sign(t, key, jwt.SigningMethodRS512, c)); err != nil {
		t.Fatal(err)
	}
}

func TestNewVerifierBadPEM(t *testing.T) {
	for _, in := range []string{"", "not pem", "-----BEGIN RSA PRIVATE KEY-----\nAAAA\n-----END RSA PRIVATE KEY-----\n"} {
		if _, err := NewVerifier(Config{CertificatePEM: []byte(in)}); err == nil || !strings.Contains(err.Error(), "casdoorauth") {
			t.Fatalf("input %q should fail, got %v", in, err)
		}
	}
}
