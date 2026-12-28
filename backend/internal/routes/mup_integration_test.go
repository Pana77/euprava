package routes_test

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/Pana77/euprava/backend/internal/auth"
	"github.com/Pana77/euprava/backend/internal/database"
	"github.com/Pana77/euprava/backend/internal/routes"
	"github.com/Pana77/euprava/backend/migrations"
	jose "github.com/go-jose/go-jose/v4"
	"github.com/go-jose/go-jose/v4/jwt"
)

func TestMUPWorkflows(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}
	db, err := database.Connect(url)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err = migrations.Apply(context.Background(), db); err != nil {
		t.Fatal(err)
	}
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	jwks := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(jose.JSONWebKeySet{Keys: []jose.JSONWebKey{{Key: &key.PublicKey, KeyID: "test", Algorithm: "RS256", Use: "sig"}}})
	}))
	defer jwks.Close()
	signer, err := jose.NewSigner(jose.SigningKey{Algorithm: jose.RS256, Key: key}, new(jose.SignerOptions).WithType("JWT").WithHeader("kid", "test"))
	if err != nil {
		t.Fatal(err)
	}
	token := func(client, role string) string {
		value, e := jwt.Signed(signer).Claims(map[string]any{"iss": jwks.URL, "sub": "test-service", "aud": "opengov-api",
			"exp": time.Now().Add(time.Minute).Unix(), "typ": "Bearer", "azp": client,
			"realm_access": map[string]any{"roles": []string{role}}}).Serialize()
		if e != nil {
			t.Fatal(e)
		}
		return value
	}
	api := httptest.NewServer(routes.New(db, auth.NewVerifier(jwks.URL, jwks.URL, "opengov-api")))
	defer api.Close()
	call := func(method, path, bearer, body string, want int) []byte {
		t.Helper()
		req, e := http.NewRequest(method, api.URL+path, strings.NewReader(body))
		if e != nil {
			t.Fatal(e)
		}
		if bearer != "" {
			req.Header.Set("Authorization", "Bearer "+bearer)
		}
		req.Header.Set("Content-Type", "application/json")
		res, e := http.DefaultClient.Do(req)
		if e != nil {
			t.Fatal(e)
		}
		defer res.Body.Close()
		data, e := io.ReadAll(res.Body)
		if e != nil || res.StatusCode != want {
			t.Fatalf("%s %s: status %d want %d, %v", method, path, res.StatusCode, want, e)
		}
		return data
	}
	path := "/api/v1/integrations/mup/submissions"
	body := `{"externalId":"94b472a2-24e5-4bda-9f32-c227c803e15a","series":"monthly_applications","records":[{"month":"2026-01","count":42}]}`
	// Isolate each run while retaining a valid UUID.
	var external string
	if err = db.QueryRow("SELECT gen_random_uuid()::text").Scan(&external); err != nil {
		t.Fatal(err)
	}
	body = strings.Replace(body, "94b472a2-24e5-4bda-9f32-c227c803e15a", external, 1)
	service := token("mup-service", "mup_submitter")
	// A controlled MUP caller exercises the real OpenGov HTTP endpoints.
	mup := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		target := "/api/v1/datasets"
		if r.URL.Path == "/submit" {
			target = path
		} else if r.URL.Path != "/catalog" {
			http.NotFound(w, r)
			return
		}
		req, e := http.NewRequest(r.Method, api.URL+target, r.Body)
		if e != nil {
			http.Error(w, "Invalid request", 400)
			return
		}
		if target == path {
			req.Header.Set("Authorization", "Bearer "+service)
		}
		res, e := http.DefaultClient.Do(req)
		if e != nil {
			http.Error(w, "Upstream unavailable", 502)
			return
		}
		defer res.Body.Close()
		w.WriteHeader(res.StatusCode)
		_, _ = io.Copy(w, res.Body)
	}))
	defer mup.Close()
	call("POST", path, "", body, 401)
	call("POST", path, token("other", "mup_submitter"), body, 403)
	call("POST", path, token("mup-service", "citizen"), body, 403)
	call("POST", path, service, strings.Replace(body, `"count":42`, `"count":2`, 1), 400)
	call("POST", path, service, strings.Replace(body, `"count":42`, `"count":42,"name":"private"`, 1), 400)
	res, err := http.Post(mup.URL+"/submit", "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	created, err := io.ReadAll(res.Body)
	res.Body.Close()
	if err != nil || res.StatusCode != 201 {
		t.Fatalf("MUP submission: %d %v", res.StatusCode, err)
	}
	catalog, err := http.Get(mup.URL + "/catalog")
	if err != nil {
		t.Fatal(err)
	}
	catalog.Body.Close()
	if catalog.StatusCode != 200 {
		t.Fatalf("MUP catalog: %d", catalog.StatusCode)
	}
	var submission struct {
		ID string `json:"submissionId"`
	}
	if err = json.Unmarshal(created, &submission); err != nil || submission.ID == "" {
		t.Fatal("missing submission", err)
	}
	call("POST", path, service, body, 200)
	call("POST", path, service, strings.Replace(body, `"count":42`, `"count":43`, 1), 409)
	admin := token("opengov-frontend", "administrator")
	call("GET", "/api/v1/admin/integrations/mup/submissions", admin, "", 200)
	result := call("POST", "/api/v1/admin/integrations/mup/submissions/"+submission.ID+"/publish", admin, "", 200)
	var published struct {
		ID string `json:"datasetId"`
	}
	if err = json.NewDecoder(bytes.NewReader(result)).Decode(&published); err != nil || published.ID == "" {
		t.Fatal("missing dataset", err)
	}
	dataset := "/api/v1/datasets/" + published.ID
	call("GET", "/api/v1/datasets", "", "", 200)
	for _, suffix := range []string{"", "/statistics", "/download-info", "/download?format=csv", "/download?format=json"} {
		call("GET", dataset+suffix, "", "", 200)
	}
}
