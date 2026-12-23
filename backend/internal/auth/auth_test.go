package auth_test

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Pana77/euprava/backend/internal/auth"
	"github.com/gin-gonic/gin"
	jose "github.com/go-jose/go-jose/v4"
	"github.com/go-jose/go-jose/v4/jwt"
)

func TestTokenVerificationAndRoles(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(jose.JSONWebKeySet{Keys: []jose.JSONWebKey{{Key: &key.PublicKey, KeyID: "test", Algorithm: "RS256", Use: "sig"}}})
	}))
	defer server.Close()
	verifier := auth.NewVerifier(server.URL, server.URL, "opengov-api")
	signer, err := jose.NewSigner(jose.SigningKey{Algorithm: jose.RS256, Key: key}, new(jose.SignerOptions).WithType("JWT").WithHeader("kid", "test"))
	if err != nil {
		t.Fatal(err)
	}
	sign := func(issuer, audience, kind string, expiry time.Time) string {
		token, err := jwt.Signed(signer).Claims(map[string]any{
			"iss": issuer, "sub": "user", "aud": audience, "typ": kind, "exp": expiry.Unix(),
			"realm_access": map[string]any{"roles": []string{"citizen"}},
		}).Serialize()
		if err != nil {
			t.Fatal(err)
		}
		return token
	}
	valid := sign(server.URL, "opengov-api", "Bearer", time.Now().Add(time.Minute))
	for _, token := range []string{sign("wrong", "opengov-api", "Bearer", time.Now().Add(time.Minute)),
		sign(server.URL, "wrong", "Bearer", time.Now().Add(time.Minute)),
		sign(server.URL, "opengov-api", "Bearer", time.Now().Add(-time.Minute)),
		sign(server.URL, "opengov-api", "ID", time.Now().Add(time.Minute)), "invalid"} {
		if _, err := verifier.Verify(context.Background(), token); err == nil {
			t.Error("invalid token accepted")
		}
	}
	if _, err := verifier.Verify(context.Background(), valid); err != nil {
		t.Fatal(err)
	}
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.GET("/citizen", auth.Authenticate(verifier), auth.RequireRole("citizen"), func(c *gin.Context) { c.Status(204) })
	router.GET("/admin", auth.Authenticate(verifier), auth.RequireRole("administrator"), func(c *gin.Context) { c.Status(204) })
	for _, tc := range []struct {
		path, token string
		status      int
	}{
		{"/citizen", valid, 204}, {"/admin", valid, 403}, {"/citizen", "", 401}, {"/citizen", "invalid", 401},
	} {
		req := httptest.NewRequest(http.MethodGet, tc.path, nil)
		if tc.token != "" {
			req.Header.Set("Authorization", "Bearer "+tc.token)
		}
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		if w.Code != tc.status {
			t.Errorf("%s: got %d want %d", tc.path, w.Code, tc.status)
		}
	}
}
