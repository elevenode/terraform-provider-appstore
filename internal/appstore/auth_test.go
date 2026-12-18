package openapi

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"encoding/pem"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func testKeyPEM(t *testing.T) (string, *ecdsa.PrivateKey) {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	der, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	return string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der})), key
}

func parseClaims(t *testing.T, token string, key *ecdsa.PrivateKey) jwt.MapClaims {
	t.Helper()
	claims := jwt.MapClaims{}
	_, err := jwt.ParseWithClaims(token, claims, func(*jwt.Token) (any, error) { return &key.PublicKey, nil },
		jwt.WithValidMethods([]string{"ES256"}), jwt.WithoutClaimsValidation())
	if err != nil {
		t.Fatalf("token does not verify: %v", err)
	}
	return claims
}

func TestTokenSourceReusesTokenUntilNearExpiry(t *testing.T) {
	keyPEM, key := testKeyPEM(t)
	source, err := NewTokenSource(keyPEM, "KEYID", "ISSUER")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Unix(1_700_000_000, 0)
	source.now = func() time.Time { return now }

	first, err := source.Token()
	if err != nil {
		t.Fatal(err)
	}
	claims := parseClaims(t, first, key)
	if claims["iss"] != "ISSUER" || claims["aud"] != "appstoreconnect-v1" {
		t.Fatalf("unexpected claims: %v", claims)
	}

	now = now.Add(tokenLifetime - tokenRefreshMargin - time.Second)
	second, _ := source.Token()
	if second != first {
		t.Fatal("expected the token to be reused while it is still fresh")
	}

	now = now.Add(2 * time.Second)
	third, _ := source.Token()
	if third == first {
		t.Fatal("expected a new token once inside the refresh margin")
	}
	if exp, _ := parseClaims(t, third, key).GetExpirationTime(); !exp.Time.Equal(now.Add(tokenLifetime)) {
		t.Fatalf("unexpected expiry %v", exp)
	}
}

func TestNewTokenSourceRejectsBadKey(t *testing.T) {
	if _, err := NewTokenSource("not a key", "KEYID", "ISSUER"); err == nil {
		t.Fatal("expected an error for an invalid key")
	}
}

func TestAuthenticatedClientSetsBearerTokenWithoutMutatingRequest(t *testing.T) {
	keyPEM, _ := testKeyPEM(t)
	source, err := NewTokenSource(keyPEM, "KEYID", "ISSUER")
	if err != nil {
		t.Fatal(err)
	}

	var gotAuth string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
	}))
	defer server.Close()

	client := NewAuthenticatedHTTPClient(source, time.Second)
	req, _ := http.NewRequest(http.MethodGet, server.URL, nil)
	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()

	if !strings.HasPrefix(gotAuth, "Bearer ") || len(gotAuth) < 20 {
		t.Fatalf("expected a bearer token, got %q", gotAuth)
	}
	if req.Header.Get("Authorization") != "" {
		t.Fatal("the caller's request must not be modified")
	}
	if client.Timeout != time.Second {
		t.Fatalf("expected the timeout to be set, got %v", client.Timeout)
	}
}

func TestNewConfigurationWithTokenSourceHasNoStaticToken(t *testing.T) {
	keyPEM, _ := testKeyPEM(t)
	source, _ := NewTokenSource(keyPEM, "KEYID", "ISSUER")
	cfg := NewConfigurationWithTokenSource(source)
	if _, ok := cfg.DefaultHeader["Authorization"]; ok {
		t.Fatal("expected no static Authorization header")
	}
	if cfg.HTTPClient == nil || cfg.HTTPClient.Timeout != DefaultHTTPTimeout {
		t.Fatal("expected an HTTP client with the default timeout")
	}
}
