package models

// Employee represents a staff member.
type Employee struct {
	ID       int    `json:"id"`
	FullName string `json:"full_name"`
	Position string `json:"position"`
}
