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
	return r.WithContext(context.WithValue(r.Context(), claimsKey, claims)) // set claim in context
}

// Gets the user's claims from the request.
func GetClaims(r *http.Request) (claims *model.Claims, ok bool) {
	claims, ok = r.Context().Value(claimsKey).(*model.Claims) // get claim in context
	return claims, ok
}
