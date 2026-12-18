package coinbase

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"encoding/hex"
	"encoding/pem"
	"strings"
	"testing"

	"github.com/golang-jwt/jwt/v5"
)

func testECPrivateKeyPEM(t *testing.T) (*ecdsa.PrivateKey, string) {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}
	der, err := x509.MarshalECPrivateKey(key)
	if err != nil {
		t.Fatalf("marshal key: %v", err)
	}
	return key, string(pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: der}))
}

func TestGenerateJWTIncludesCoinbaseClaimsAndNonce(t *testing.T) {
	key, pemKey := testECPrivateKeyPEM(t)
	t.Setenv("COINBASE_CLOUD_API_KEY_NAME", "organizations/test/apiKeys/key-1")
	t.Setenv("COINBASE_CLOUD_API_SECRET", strings.ReplaceAll(pemKey, "\n", "\\n"))

	tokenString, err := generateJWT("GET", "/api/v3/brokerage/products")
	if err != nil {
		t.Fatalf("generateJWT: %v", err)
	}

	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if token.Method.Alg() != jwt.SigningMethodES256.Alg() {
			t.Fatalf("unexpected signing method: %s", token.Method.Alg())
		}
		return &key.PublicKey, nil
	})
	if err != nil || !token.Valid {
		t.Fatalf("parse token: valid=%v err=%v", token.Valid, err)
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		t.Fatalf("unexpected claims type %T", token.Claims)
	}
	if claims["sub"] != "organizations/test/apiKeys/key-1" {
		t.Errorf("sub = %v", claims["sub"])
	}
	if claims["iss"] != "cdp" {
		t.Errorf("iss = %v", claims["iss"])
	}
	if claims["uri"] != "GET api.coinbase.com/api/v3/brokerage/products" {
		t.Errorf("uri = %v", claims["uri"])
	}
	if token.Header["kid"] != "organizations/test/apiKeys/key-1" {
		t.Errorf("kid = %v", token.Header["kid"])
	}
	if token.Header["typ"] != "JWT" {
		t.Errorf("typ = %v", token.Header["typ"])
	}
	nonce, ok := token.Header["nonce"].(string)
	if !ok || nonce == "" {
		t.Fatalf("nonce missing or not a string: %v", token.Header["nonce"])
	}
	if _, err := hex.DecodeString(nonce); err != nil {
		t.Errorf("nonce is not hex: %q", nonce)
	}
}

func TestGenerateJWTRequiresCredentials(t *testing.T) {
	t.Setenv("COINBASE_CLOUD_API_KEY_NAME", "")
	t.Setenv("COINBASE_CLOUD_API_SECRET", "")
	if _, err := generateJWT("GET", "/api/v3/brokerage/products"); err == nil {
		t.Fatal("expected error when credentials are missing")
	}
}

func TestGenerateNonceIsRandomHex(t *testing.T) {
	first, err := generateNonce()
	if err != nil {
		t.Fatalf("generateNonce: %v", err)
	}
	second, err := generateNonce()
	if err != nil {
		t.Fatalf("generateNonce: %v", err)
	}
	if first == second {
		t.Fatalf("nonces should differ: %q", first)
	}
	if _, err := hex.DecodeString(first); err != nil {
		t.Fatalf("nonce is not hex: %q", first)
	}
}
