// Package middleware protects routes with Keycloak access tokens.
package middleware

import (
	"context"
	"net/http"
	"os"
	"strings"

	"github.com/MrZoz/mymodules/model"
	"github.com/coreos/go-oidc/v3/oidc"
)

// The Client ID in keycloak
const clientID = "course-api"

// Read Env(.env or docker) or Use deafult.
func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

// kcIssuer is the realm URL written inside every token
var kcIssuer = env("KEYCLOAK_ISSUER", "http://localhost:8080/realms/MoodleProject")

// It implements OpenID Connect client logic
var kcVerifier = oidc.NewVerifier(
	kcIssuer,
	//Keycloak publishes its public keys
	oidc.NewRemoteKeySet(context.Background(), env("KEYCLOAK_JWKS_URL", kcIssuer+"/protocol/openid-connect/certs")),
	&oidc.Config{SkipClientIDCheck: true},
)

// RequireRole allows only users with these roles + Bad token: 401. Wrong role: 403.
func RequireRole(next http.HandlerFunc, roles ...string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Authorization: Bearer eyJhbGci.eyJpc3Mi.SflKxwRJ -> it removes the "Authorization:"
		rawToken, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")

		if !ok {
			http.Error(w, "missing token", http.StatusUnauthorized)
			return
		}

		token, err := kcVerifier.Verify(r.Context(), rawToken)
		if err != nil {
			http.Error(w, "invalid token", http.StatusUnauthorized)
			return
		}

		var kcClaims model.Claims
		if err := token.Claims(&kcClaims); err != nil || kcClaims.AuthorizedParty != clientID {
			http.Error(w, "invalid token", http.StatusUnauthorized)
			return
		}

		if !kcClaims.HasRole(roles...) {
			http.Error(w, "you are not allowed to do this", http.StatusForbidden)
			return
		}

		next(w, r)
	}
}

// AllUsers lets admins and users through.
func AllUsers(next http.HandlerFunc) http.HandlerFunc {
	return RequireRole(next, model.RoleAdmin, model.RoleUser)
}

// AdminOnly lets only admins through.
func AdminOnly(next http.HandlerFunc) http.HandlerFunc {
	return RequireRole(next, model.RoleAdmin)
}
