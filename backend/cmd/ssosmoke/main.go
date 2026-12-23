// Command ssosmoke exercises a local development Keycloak realm.
// It creates and deletes a temporary user. Never run it against production.
package main

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"os"
	"regexp"
	"strings"
	"time"

	"github.com/Pana77/euprava/backend/internal/auth"
)

const redirect = "http://localhost:5173/"

func random() string {
	b := make([]byte, 24)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return hex.EncodeToString(b)
}
func request(client *http.Client, method, address, token, contentType string, body io.Reader) (*http.Response, error) {
	req, err := http.NewRequest(method, address, body)
	if err != nil {
		return nil, err
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	return client.Do(req)
}
func jsonCall(client *http.Client, method, address, token string, body any, out any) error {
	var reader io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return err
		}
		reader = strings.NewReader(string(data))
	}
	res, err := request(client, method, address, token, "application/json", reader)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return fmt.Errorf("%s %s returned HTTP %d", method, address, res.StatusCode)
	}
	if out != nil {
		return json.NewDecoder(res.Body).Decode(out)
	}
	return nil
}
func formCall(client *http.Client, address string, values url.Values, out any) error {
	res, err := request(client, "POST", address, "", "application/x-www-form-urlencoded", strings.NewReader(values.Encode()))
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return fmt.Errorf("token request returned HTTP %d", res.StatusCode)
	}
	return json.NewDecoder(res.Body).Decode(out)
}
func run() error {
	base := os.Getenv("KEYCLOAK_URL")
	if base == "" {
		base = "http://localhost:8081"
	}
	api := os.Getenv("TEST_API_URL")
	if api == "" {
		api = "http://localhost:8080"
	}
	username, password := os.Getenv("KEYCLOAK_ADMIN_USERNAME"), os.Getenv("KEYCLOAK_ADMIN_PASSWORD")
	if username == "" || password == "" {
		return fmt.Errorf("Keycloak development admin credentials are required")
	}
	jar, _ := cookiejar.New(nil)
	client := &http.Client{Jar: jar, Timeout: 30 * time.Second, CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if strings.HasPrefix(req.URL.String(), redirect) {
			return http.ErrUseLastResponse
		}
		if len(via) > 10 {
			return fmt.Errorf("too many redirects")
		}
		return nil
	}}
	var adminToken struct {
		AccessToken string `json:"access_token"`
	}
	err := formCall(client, base+"/realms/master/protocol/openid-connect/token", url.Values{
		"grant_type": {"password"}, "client_id": {"admin-cli"}, "username": {username}, "password": {password},
	}, &adminToken)
	if err != nil {
		return err
	}
	admin := base + "/admin/realms/opengov"
	userName, userPassword := "sso-test-"+random(), random()
	body := map[string]any{"username": userName, "enabled": true, "emailVerified": true,
		"email": userName + "@example.invalid", "firstName": "Test", "lastName": "User",
		"credentials": []map[string]any{{"type": "password", "value": userPassword, "temporary": false}}}
	data, _ := json.Marshal(body)
	res, err := request(client, "POST", admin+"/users", adminToken.AccessToken, "application/json", strings.NewReader(string(data)))
	if err != nil {
		return err
	}
	res.Body.Close()
	if res.StatusCode != 201 {
		return fmt.Errorf("create user returned HTTP %d", res.StatusCode)
	}
	id := res.Header.Get("Location")
	if id == "" {
		return fmt.Errorf("missing user location")
	}
	defer func() { _ = jsonCall(client, "DELETE", id, adminToken.AccessToken, nil, nil) }()
	var role map[string]any
	if err = jsonCall(client, "GET", admin+"/roles/citizen", adminToken.AccessToken, nil, &role); err != nil {
		return err
	}
	if err = jsonCall(client, "POST", id+"/role-mappings/realm", adminToken.AccessToken, []any{role}, nil); err != nil {
		return err
	}
	verifier := random()
	digest := sha256.Sum256([]byte(verifier))
	state := random()
	endpoint := base + "/realms/opengov/protocol/openid-connect/"
	params := url.Values{"client_id": {"opengov-frontend"}, "redirect_uri": {redirect}, "response_type": {"code"},
		"scope": {"openid"}, "state": {state}, "code_challenge": {base64.RawURLEncoding.EncodeToString(digest[:])}, "code_challenge_method": {"S256"}}
	res, err = client.Get(endpoint + "auth?" + params.Encode())
	if err != nil {
		return err
	}
	page, err := io.ReadAll(res.Body)
	res.Body.Close()
	if err != nil {
		return err
	}
	form := regexp.MustCompile(`<form[^>]*id="kc-form-login"[^>]*>`).FindString(string(page))
	action := regexp.MustCompile(`action="([^"]+)"`).FindStringSubmatch(form)
	if len(action) != 2 {
		return fmt.Errorf("login form not found")
	}
	login := url.Values{"username": {userName}, "password": {userPassword}}
	res, err = request(client, "POST", html.UnescapeString(action[1]), "", "application/x-www-form-urlencoded", strings.NewReader(login.Encode()))
	if err != nil {
		return err
	}
	res.Body.Close()
	location, err := url.Parse(res.Header.Get("Location"))
	if err != nil {
		return err
	}
	if res.StatusCode != 302 && res.StatusCode != 303 {
		return fmt.Errorf("login returned HTTP %d", res.StatusCode)
	}
	query := location.Query()
	if query.Get("state") != state || query.Get("code") == "" {
		return fmt.Errorf("invalid authorization response")
	}
	var tokens struct {
		AccessToken string `json:"access_token"`
		IDToken     string `json:"id_token"`
	}
	err = formCall(client, endpoint+"token", url.Values{"grant_type": {"authorization_code"}, "client_id": {"opengov-frontend"},
		"redirect_uri": {redirect}, "code": {query.Get("code")}, "code_verifier": {verifier}}, &tokens)
	if err != nil {
		return err
	}
	verifierService := auth.NewVerifier(base+"/realms/opengov", endpoint+"certs", "opengov-api")
	if _, err = verifierService.Verify(context.Background(), tokens.AccessToken); err != nil {
		return fmt.Errorf("access token verification failed: %w", err)
	}
	var me struct {
		Roles []string `json:"roles"`
	}
	if err = jsonCall(client, "GET", api+"/api/v1/me", tokens.AccessToken, nil, &me); err != nil {
		return err
	}
	found := false
	for _, role := range me.Roles {
		if role == "citizen" {
			found = true
		}
	}
	if !found {
		return fmt.Errorf("citizen role missing")
	}
	res, err = request(client, "GET", api+"/api/v1/admin/datasets", tokens.AccessToken, "", nil)
	if err != nil {
		return err
	}
	res.Body.Close()
	if res.StatusCode != 403 {
		return fmt.Errorf("expected 403, got %d", res.StatusCode)
	}
	logout := url.Values{"id_token_hint": {tokens.IDToken}, "post_logout_redirect_uri": {redirect}}
	res, err = client.Get(endpoint + "logout?" + logout.Encode())
	if err != nil {
		return err
	}
	res.Body.Close()
	if res.StatusCode != 302 && res.StatusCode != 303 {
		return fmt.Errorf("logout returned HTTP %d", res.StatusCode)
	}
	res, err = client.Get(endpoint + "auth?" + params.Encode())
	if err != nil {
		return err
	}
	page, err = io.ReadAll(res.Body)
	res.Body.Close()
	if err != nil {
		return err
	}
	if !strings.Contains(string(page), "kc-form-login") {
		return fmt.Errorf("logout did not end session")
	}
	return nil
}
func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println("PKCE login, API verification, role rejection and logout passed")
}
