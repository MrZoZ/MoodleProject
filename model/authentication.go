package model

// Hold the user roles.
type RealmAccess struct {
	Roles []string `json:"roles"`
}

// Claims holds the token data (who the user is).
type Claims struct {
	Subject         string      `json:"sub"`          // Unique user id in Keycloak
	AuthorizedParty string      `json:"azp"`          // Client the token was issued for
	RealmAccess     RealmAccess `json:"realm_access"` // Users roles from the token
}
