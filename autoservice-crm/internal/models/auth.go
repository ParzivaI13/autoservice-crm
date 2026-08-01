package models

// AppUser represents a system user account.
type AppUser struct {
	ID           int    `json:"id"`
	EmployeeID   *int   `json:"employee_id"`
	Login        string `json:"login"`
	PasswordHash string `json:"-"`
	RoleID       int    `json:"role_id"`
	RoleName     string `json:"role_name,omitempty"`
	IsActive     bool   `json:"is_active"`
}

// LoginRequest is the payload for user authentication.
type LoginRequest struct {
	Login    string `json:"login" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// RegisterRequest is the payload for creating a new user account.
type RegisterRequest struct {
	Login        string `json:"login" binding:"required"`
	Password     string `json:"password" binding:"required"`
	RoleID       int    `json:"role_id" binding:"required"`
	EmployeeID   *int   `json:"employee_id"`
	EmployeeName string `json:"employee_name"`
}
