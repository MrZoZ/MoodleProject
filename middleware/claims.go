package middleware

import (
	"context"
	"net/http"

	"github.com/MrZoz/mymodules/model"
)

type contextKey struct{}

var claimsKey = contextKey{}

// Saves the user's claims in the request.
func SetClaims(r *http.Request, claims *model.Claims) *http.Request {
	return r.WithContext(context.WithValue(r.Context(), claimsKey, claims))
}

// Gets the user's claims from the request.
func GetClaims(r *http.Request) (claims *model.Claims, ok bool) {
	claims, ok = r.Context().Value(claimsKey).(*model.Claims)
	return claims, ok
}
