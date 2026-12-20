// Package casdoorauth 在本地校验 Casdoor 签发的 JWT（access token），不需要每次请求 Casdoor。
package casdoorauth

import (
	"crypto"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// Claims 是 Casdoor access token 中 SDK 关心的字段。
type Claims struct {
	Owner     string `json:"owner"`
	Name      string `json:"name"`
	TokenType string `json:"tokenType,omitempty"`
	jwt.RegisteredClaims
}

// UserID 返回 Casdoor 用户 ID（组织/用户名），即判定时的 subject。
func (c *Claims) UserID() string {
	return c.Owner + "/" + c.Name
}

// Config 是校验配置。Issuer、Audience 非空时才校验对应字段。
type Config struct {
	CertificatePEM []byte        // Casdoor 应用所用证书（或公钥）的 PEM
	Issuer         string        // 期望的 iss，一般是 Casdoor 对外地址
	Audience       string        // 期望的 aud，一般是本系统应用的 ClientId
	Leeway         time.Duration // 允许的时钟误差，默认 30 秒
}

// Verifier 校验 Casdoor JWT，可并发使用。
type Verifier struct {
	key    crypto.PublicKey
	parser *jwt.Parser
}

// NewVerifier 解析证书并创建校验器。
func NewVerifier(cfg Config) (*Verifier, error) {
	key, err := parsePublicKey(cfg.CertificatePEM)
	if err != nil {
		return nil, fmt.Errorf("casdoorauth: %w", err)
	}
	leeway := cfg.Leeway
	if leeway <= 0 {
		leeway = 30 * time.Second
	}
	opts := []jwt.ParserOption{
		jwt.WithValidMethods([]string{"RS256", "RS384", "RS512", "ES256", "ES384", "ES512"}),
		jwt.WithExpirationRequired(),
		jwt.WithLeeway(leeway),
	}
	if cfg.Issuer != "" {
		opts = append(opts, jwt.WithIssuer(cfg.Issuer))
	}
	if cfg.Audience != "" {
		opts = append(opts, jwt.WithAudience(cfg.Audience))
	}
	return &Verifier{key: key, parser: jwt.NewParser(opts...)}, nil
}

// Verify 校验签名、有效期、iss、aud 和令牌类型，返回其中的用户信息。
func (v *Verifier) Verify(token string) (*Claims, error) {
	claims := &Claims{}
	_, err := v.parser.ParseWithClaims(token, claims, func(*jwt.Token) (any, error) {
		return v.key, nil
	})
	if err != nil {
		return nil, fmt.Errorf("casdoorauth: %w", err)
	}
	if claims.TokenType != "" && claims.TokenType != "access-token" {
		return nil, fmt.Errorf("casdoorauth: unexpected token type %q", claims.TokenType)
	}
	if claims.Owner == "" || claims.Name == "" {
		return nil, errors.New("casdoorauth: token has no owner or name")
	}
	return claims, nil
}

func parsePublicKey(pemBytes []byte) (crypto.PublicKey, error) {
	block, _ := pem.Decode(pemBytes)
	if block == nil {
		return nil, errors.New("no PEM block in certificate")
	}
	switch block.Type {
	case "CERTIFICATE":
		cert, err := x509.ParseCertificate(block.Bytes)
		if err != nil {
			return nil, fmt.Errorf("parse certificate: %w", err)
		}
		return cert.PublicKey, nil
	case "PUBLIC KEY":
		key, err := x509.ParsePKIXPublicKey(block.Bytes)
		if err != nil {
			return nil, fmt.Errorf("parse public key: %w", err)
		}
		return key, nil
	default:
		return nil, fmt.Errorf("unsupported PEM block type %q", block.Type)
	}
}
