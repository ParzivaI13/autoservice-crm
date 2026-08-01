package models

// Role represents a user role in the system.
type Role struct {
	ID       int    `json:"id"`
	RoleName string `json:"role_name"`
}
