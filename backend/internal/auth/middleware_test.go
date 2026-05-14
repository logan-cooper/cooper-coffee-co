package auth_test

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"math/big"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/logancooper/roastery/backend/internal/auth"
	apimiddleware "github.com/logancooper/roastery/backend/internal/middleware"
)

// testFixture holds RSA key pair + in-process JWKS/OIDC server.
type testFixture struct {
	privateKey *rsa.PrivateKey
	keyID      string
	issuerURL  string
	server     *httptest.Server
}

func newTestFixture(t *testing.T) *testFixture {
	t.Helper()

	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}

	keyID := uuid.New().String()
	fix := &testFixture{privateKey: privateKey, keyID: keyID}

	mux := http.NewServeMux()
	mux.HandleFunc("/.well-known/openid-configuration", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"issuer":   fix.issuerURL,
			"jwks_uri": fix.issuerURL + "/.well-known/jwks.json",
		})
	})
	mux.HandleFunc("/.well-known/jwks.json", func(w http.ResponseWriter, r *http.Request) {
		pub := &privateKey.PublicKey
		_ = json.NewEncoder(w).Encode(map[string]any{
			"keys": []map[string]any{
				{
					"kty": "RSA",
					"use": "sig",
					"kid": keyID,
					"alg": "RS256",
					"n":   base64.RawURLEncoding.EncodeToString(pub.N.Bytes()),
					"e":   base64.RawURLEncoding.EncodeToString(big.NewInt(int64(pub.E)).Bytes()),
				},
			},
		})
	})

	fix.server = httptest.NewServer(mux)
	fix.issuerURL = fix.server.URL
	t.Cleanup(fix.server.Close)

	return fix
}

type jwtPayload struct {
	Sub    string   `json:"sub"`
	Iss    string   `json:"iss"`
	Aud    []string `json:"aud"`
	Exp    int64    `json:"exp"`
	Iat    int64    `json:"iat"`
	Groups []string `json:"cognito:groups,omitempty"`
}

func (fix *testFixture) signToken(t *testing.T, payload jwtPayload) string {
	t.Helper()

	headerJSON, _ := json.Marshal(map[string]string{
		"alg": "RS256",
		"typ": "JWT",
		"kid": fix.keyID,
	})
	payloadJSON, _ := json.Marshal(payload)

	h := base64.RawURLEncoding.EncodeToString(headerJSON)
	p := base64.RawURLEncoding.EncodeToString(payloadJSON)
	signingInput := h + "." + p

	digest := sha256.Sum256([]byte(signingInput))
	sig, err := rsa.SignPKCS1v15(rand.Reader, fix.privateKey, crypto.SHA256, digest[:])
	if err != nil {
		t.Fatalf("sign token: %v", err)
	}

	return signingInput + "." + base64.RawURLEncoding.EncodeToString(sig)
}

var okHandler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	fmt.Fprint(w, "ok")
})

func TestRequireAuth_ValidToken(t *testing.T) {
	fix := newTestFixture(t)
	provider := auth.NewProvider(fix.issuerURL)

	now := time.Now()
	token := fix.signToken(t, jwtPayload{
		Sub:    "user-123",
		Iss:    fix.issuerURL,
		Aud:    []string{""},
		Exp:    now.Add(time.Hour).Unix(),
		Iat:    now.Unix(),
		Groups: []string{"admins"},
	})

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()

	auth.RequireAuth(provider)(okHandler).ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d — body: %s", w.Code, w.Body.String())
	}
}

func TestRequireAuth_ExpiredToken(t *testing.T) {
	fix := newTestFixture(t)
	provider := auth.NewProvider(fix.issuerURL)

	past := time.Now().Add(-2 * time.Hour)
	token := fix.signToken(t, jwtPayload{
		Sub: "user-123",
		Iss: fix.issuerURL,
		Aud: []string{""},
		Exp: past.Unix(),
		Iat: past.Add(-time.Hour).Unix(),
	})

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()

	auth.RequireAuth(provider)(okHandler).ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", w.Code)
	}
	assertErrorCode(t, w.Body.String(), "UNAUTHORIZED")
}

func TestRequireAuth_TamperedToken(t *testing.T) {
	fix := newTestFixture(t)
	provider := auth.NewProvider(fix.issuerURL)

	now := time.Now()
	token := fix.signToken(t, jwtPayload{
		Sub: "user-123",
		Iss: fix.issuerURL,
		Aud: []string{""},
		Exp: now.Add(time.Hour).Unix(),
		Iat: now.Unix(),
	})

	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		t.Fatal("expected 3-part JWT")
	}
	// Replace payload with a different sub — signature no longer matches
	tamperedPayload, _ := json.Marshal(jwtPayload{
		Sub: "attacker",
		Iss: fix.issuerURL,
		Exp: now.Add(time.Hour).Unix(),
		Iat: now.Unix(),
	})
	tamperedToken := parts[0] + "." + base64.RawURLEncoding.EncodeToString(tamperedPayload) + "." + parts[2]

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Bearer "+tamperedToken)
	w := httptest.NewRecorder()

	auth.RequireAuth(provider)(okHandler).ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d — body: %s", w.Code, w.Body.String())
	}
	assertErrorCode(t, w.Body.String(), "UNAUTHORIZED")
}

func TestRequireAdmin_MissingAdminsGroup(t *testing.T) {
	fix := newTestFixture(t)
	provider := auth.NewProvider(fix.issuerURL)

	now := time.Now()
	// Valid token, but not in admins group
	token := fix.signToken(t, jwtPayload{
		Sub:    "user-456",
		Iss:    fix.issuerURL,
		Aud:    []string{""},
		Exp:    now.Add(time.Hour).Unix(),
		Iat:    now.Unix(),
		Groups: []string{"customers"},
	})

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()

	handler := auth.RequireAuth(provider)(auth.RequireAdmin(okHandler))
	handler.ServeHTTP(w, req)

	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403, got %d — body: %s", w.Code, w.Body.String())
	}
	assertErrorCode(t, w.Body.String(), "FORBIDDEN")
}

func assertErrorCode(t *testing.T, body, expectedCode string) {
	t.Helper()
	var resp apimiddleware.ErrorResponse
	if err := json.Unmarshal([]byte(strings.TrimSpace(body)), &resp); err != nil {
		t.Fatalf("failed to parse error response %q: %v", body, err)
	}
	if resp.Error.Code != expectedCode {
		t.Fatalf("expected error code %q, got %q", expectedCode, resp.Error.Code)
	}
}
