package auth

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/gin-gonic/gin"
)

type Principal struct {
	Subject  string
	Issuer   string
	ClientID string
	Roles    []string
}

type Verifier struct{ tokenVerifier *oidc.IDTokenVerifier }

func NewVerifier(issuer, jwksURL, audience string) *Verifier {
	if issuer == "" || jwksURL == "" || audience == "" {
		return nil
	}
	client := &http.Client{Timeout: 5 * time.Second}
	ctx := oidc.ClientContext(context.Background(), client)
	keys := oidc.NewRemoteKeySet(ctx, jwksURL)
	return &Verifier{tokenVerifier: oidc.NewVerifier(issuer, keys, &oidc.Config{ClientID: audience, SupportedSigningAlgs: []string{"RS256"}})}
}

func (v *Verifier) Verify(ctx context.Context, token string) (Principal, error) {
	if v == nil || token == "" {
		return Principal{}, errors.New("authentication unavailable")
	}
	verified, err := v.tokenVerifier.Verify(ctx, token)
	if err != nil {
		return Principal{}, err
	}
	var claims struct {
		Type        string `json:"typ"`
		ClientID    string `json:"azp"`
		RealmAccess struct {
			Roles []string `json:"roles"`
		} `json:"realm_access"`
	}
	if err = verified.Claims(&claims); err != nil {
		return Principal{}, err
	}
	if verified.Subject == "" {
		return Principal{}, errors.New("access token subject missing")
	}
	if claims.Type != "Bearer" {
		return Principal{}, errors.New("invalid access token type")
	}
	return Principal{Subject: verified.Subject, Issuer: verified.Issuer, ClientID: claims.ClientID, Roles: claims.RealmAccess.Roles}, nil
}

const principalKey = "authenticatedPrincipal"

func (p Principal) HasRole(role string) bool {
	for _, r := range p.Roles {
		if r == role {
			return true
		}
	}
	return false
}
func Current(c *gin.Context) Principal {
	value, _ := c.Get(principalKey)
	principal, _ := value.(Principal)
	return principal
}
func Authenticate(verifier *Verifier) gin.HandlerFunc {
	return func(c *gin.Context) {
		if verifier == nil {
			c.AbortWithStatusJSON(http.StatusServiceUnavailable, gin.H{"error": "Authentication unavailable"})
			return
		}
		parts := strings.Fields(c.GetHeader("Authorization"))
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			c.Header("WWW-Authenticate", "Bearer")
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Authentication required"})
			return
		}
		principal, err := verifier.Verify(c.Request.Context(), parts[1])
		if err != nil {
			c.Header("WWW-Authenticate", "Bearer error=\"invalid_token\"")
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Invalid or expired access token"})
			return
		}
		c.Set(principalKey, principal)
		c.Next()
	}
}
func RequireRole(role string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !Current(c).HasRole(role) {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "Insufficient permissions"})
			return
		}
		c.Next()
	}
}
