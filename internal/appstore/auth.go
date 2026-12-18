package openapi

import (
	"crypto/ecdsa"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const (
	// tokenLifetime is the longest lifetime App Store Connect accepts for a JWT.
	tokenLifetime = 20 * time.Minute
	// tokenRefreshMargin renews a token this long before it expires, so a
	// request never goes out with a token that lapses in flight.
	tokenRefreshMargin = 2 * time.Minute
	// DefaultHTTPTimeout bounds every App Store Connect request.
	DefaultHTTPTimeout = 60 * time.Second
)

// GenerateToken signs a single App Store Connect JWT valid for 20 minutes.
// Prefer NewTokenSource for anything that may run longer than that.
func GenerateToken(keyData string, keyId string, issuerId string) (*string, error) {
	key, err := parsePrivateKey(keyData)
	if err != nil {
		return nil, err
	}
	signedToken, err := signToken(key, keyId, issuerId, time.Now())
	if err != nil {
		return nil, err
	}
	return &signedToken, nil
}

func parsePrivateKey(keyData string) (*ecdsa.PrivateKey, error) {
	block, _ := pem.Decode([]byte(keyData))
	if block == nil || block.Type != "PRIVATE KEY" {
		return nil, fmt.Errorf("failed to decode PEM block containing private key")
	}

	privateKey, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return nil, err
	}

	ecdsaKey, ok := privateKey.(*ecdsa.PrivateKey)
	if !ok {
		return nil, fmt.Errorf("not ECDSA private key")
	}
	return ecdsaKey, nil
}

func signToken(key *ecdsa.PrivateKey, keyId string, issuerId string, now time.Time) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodES256, jwt.MapClaims{
		"iss": issuerId,
		"iat": now.Unix(),
		"exp": now.Add(tokenLifetime).Unix(),
		"aud": "appstoreconnect-v1",
	})

	token.Header["alg"] = "ES256"
	token.Header["kid"] = keyId
	token.Header["typ"] = "JWT"

	return token.SignedString(key)
}

// TokenSource hands out App Store Connect JWTs, signing a new one shortly
// before the current one expires. It is safe for concurrent use.
type TokenSource struct {
	key      *ecdsa.PrivateKey
	keyID    string
	issuerID string
	now      func() time.Time

	mu     sync.Mutex
	token  string
	expiry time.Time
}

// NewTokenSource parses the private key once and returns a TokenSource for it.
func NewTokenSource(keyData string, keyID string, issuerID string) (*TokenSource, error) {
	key, err := parsePrivateKey(keyData)
	if err != nil {
		return nil, err
	}
	return &TokenSource{key: key, keyID: keyID, issuerID: issuerID, now: time.Now}, nil
}

// Token returns a JWT that is valid for at least tokenRefreshMargin.
func (s *TokenSource) Token() (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := s.now()
	if s.token != "" && now.Before(s.expiry.Add(-tokenRefreshMargin)) {
		return s.token, nil
	}

	token, err := signToken(s.key, s.keyID, s.issuerID, now)
	if err != nil {
		return "", err
	}
	s.token = token
	s.expiry = now.Add(tokenLifetime)
	return s.token, nil
}

// authTransport sets a current bearer token on every request.
type authTransport struct {
	source *TokenSource
	base   http.RoundTripper
}

func (t *authTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	token, err := t.source.Token()
	if err != nil {
		return nil, fmt.Errorf("signing App Store Connect token: %w", err)
	}
	// A RoundTripper must not modify the caller's request.
	clone := req.Clone(req.Context())
	clone.Header.Set("Authorization", "Bearer "+token)
	return t.base.RoundTrip(clone)
}

// NewAuthenticatedHTTPClient returns an HTTP client with a request timeout
// that signs each request with a token from source.
func NewAuthenticatedHTTPClient(source *TokenSource, timeout time.Duration) *http.Client {
	return &http.Client{
		Timeout:   timeout,
		Transport: &authTransport{source: source, base: http.DefaultTransport},
	}
}

// NewConfigurationWithTokenSource returns a Configuration whose HTTP client
// refreshes the App Store Connect token as needed and times out requests.
func NewConfigurationWithTokenSource(source *TokenSource) *Configuration {
	cfg := NewConfiguration("")
	delete(cfg.DefaultHeader, "Authorization")
	cfg.HTTPClient = NewAuthenticatedHTTPClient(source, DefaultHTTPTimeout)
	return cfg
}
