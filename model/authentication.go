package model

import "slices"

const (
	RoleAdmin = "admin"
	RoleUser  = "user"
)

// Hold the user roles.
type RealmAccess struct {
	Roles []string `json:"roles"`
}

// Claims holds the token data.
type Claims struct {
	AuthorizedParty string      `json:"azp"`          // Holds Client Name -> "Courseapi"
	RealmAccess     RealmAccess `json:"realm_access"` // Users roles from the token
}

// HasRole checks the user roles.
func (c *Claims) HasRole(roles ...string) bool {
	for _, role := range roles {
		if slices.Contains(c.RealmAccess.Roles, role) {
			return true
		}
	}
	return false
}
