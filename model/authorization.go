package model

import "slices"

const (
	RoleAdmin = "admin"
	RoleUser  = "user"
)

// HasRole checks the user roles.
func (c *Claims) HasRole(roles ...string) bool {
	for _, role := range roles {
		if slices.Contains(c.RealmAccess.Roles, role) {
			return true
		}
	}
	return false
}

// IsAdmin reports whether the user has the admin role.
func (c *Claims) IsAdmin() bool {
	return c.HasRole(RoleAdmin)
}

// Make sure that user may update or delete the course (admin can user cant)
func (c *Claims) CanModify(course *Course) bool {
	if c.IsAdmin() {
		return true
	}
	return c.Subject != "" && course.OwnerID == c.Subject
}
