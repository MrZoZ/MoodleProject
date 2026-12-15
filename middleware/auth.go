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

// It implements OpenID Connect client logic & builds the checker
var kcVerifier = oidc.NewVerifier(
	kcIssuer,
	oidc.NewRemoteKeySet(context.Background(), env("KEYCLOAK_JWKS_URL", kcIssuer+"/protocol/openid-connect/certs")),
	&oidc.Config{SkipClientIDCheck: true},
)

// RequireRole allows only users with these roles + Bad token: 401. Wrong role: 403.
func RequireRole(next http.HandlerFunc, roles ...string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Remove (Authorization:) from the token
		rawToken, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")

		// Token is Not sent
		if !ok {
			http.Error(w, "missing token", http.StatusUnauthorized)
			return
		}

		// Token is fake or expired
		token, err := kcVerifier.Verify(r.Context(), rawToken)
		if err != nil {
			http.Error(w, "invalid token", http.StatusUnauthorized)
			return
		}

		// Token was not issued for our client (course-api)
		var kcClaims model.Claims
		if err := token.Claims(&kcClaims); err != nil || kcClaims.AuthorizedParty != clientID {
			http.Error(w, "invalid token", http.StatusUnauthorized)
			return
		}

		// User does not have the required role
		if !kcClaims.HasRole(roles...) {
			http.Error(w, "you are not allowed to do this", http.StatusForbidden)
			return
		}

		// Hand the verified claims to the handler (user id + roles)
		next(w, SetClaims(r, &kcClaims))
	}
}

// Allow all users (Admin or User)
func AllUsers(next http.HandlerFunc) http.HandlerFunc {
	return RequireRole(next, model.RoleAdmin, model.RoleUser)
}

// Allow Admin Only
func AdminOnly(next http.HandlerFunc) http.HandlerFunc {
	return RequireRole(next, model.RoleAdmin)
}
