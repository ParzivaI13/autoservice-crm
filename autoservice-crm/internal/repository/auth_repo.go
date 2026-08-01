package repository

import (
	"context"
	"fmt"

	"autoservice-crm/internal/database"
	"autoservice-crm/internal/models"
)

// GetUserByLogin fetches a user by login along with their role name.
func GetUserByLogin(login string) (*models.AppUser, error) {
	var user models.AppUser
	query := `
		SELECT u.id, u.employee_id, u.login, u.password_hash, u.role_id, r.role_name, u.is_active
		FROM app_user u
		JOIN role r ON u.role_id = r.id
		WHERE u.login = $1
	`
	err := database.Pool.QueryRow(context.Background(), query, login).Scan(
		&user.ID, &user.EmployeeID, &user.Login, &user.PasswordHash, &user.RoleID, &user.RoleName, &user.IsActive,
	)
	if err != nil {
		return nil, fmt.Errorf("user not found: %w", err)
	}
	return &user, nil
}

// CreateUser inserts a new user account.
func CreateUser(user *models.RegisterRequest, passwordHash string) error {
	query := `
		INSERT INTO app_user (employee_id, login, password_hash, role_id)
		VALUES ($1, $2, $3, $4)
	`
	_, err := database.Pool.Exec(context.Background(), query, user.EmployeeID, user.Login, passwordHash, user.RoleID)
	return err
}

// GetRoleByID returns the role name for a given role ID.
func GetRoleByID(roleID int) (string, error) {
	var roleName string
	query := `SELECT role_name FROM role WHERE id = $1`
	err := database.Pool.QueryRow(context.Background(), query, roleID).Scan(&roleName)
	return roleName, err
}

// GetUsersPaginated returns users with pagination and search.
func GetUsersPaginated(page, size int, search string) (models.PaginatedResponse, error) {
	var resp models.PaginatedResponse
	resp.Page = page
	resp.Size = size

	offset := (page - 1) * size

	countQuery := `SELECT COUNT(*) FROM app_user u`
	args := []interface{}{}
	if search != "" {
		countQuery += " WHERE u.login ILIKE $1"
		args = append(args, "%"+search+"%")
	}

	err := database.Pool.QueryRow(context.Background(), countQuery, args...).Scan(&resp.Total)
	if err != nil {
		return resp, err
	}

	query := `
		SELECT u.id, u.employee_id, u.login, u.role_id, r.role_name, u.is_active
		FROM app_user u
		JOIN role r ON u.role_id = r.id
	`
	if search != "" {
		query += " WHERE u.login ILIKE $1"
	}
	query += ` ORDER BY u.id ASC LIMIT $` + fmt.Sprint(len(args)+1) + ` OFFSET $` + fmt.Sprint(len(args)+2)

	args = append(args, size, offset)
	rows, err := database.Pool.Query(context.Background(), query, args...)
	if err != nil {
		return resp, err
	}
	defer rows.Close()

	var users []models.AppUser
	for rows.Next() {
		var u models.AppUser
		if err := rows.Scan(&u.ID, &u.EmployeeID, &u.Login, &u.RoleID, &u.RoleName, &u.IsActive); err != nil {
			return resp, err
		}
		users = append(users, u)
	}

	if users == nil {
		users = []models.AppUser{}
	}
	resp.Data = users

	return resp, nil
}

// GetAllRoles returns all available roles.
func GetAllRoles() ([]models.Role, error) {
	query := `SELECT id, role_name FROM role`
	rows, err := database.Pool.Query(context.Background(), query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var roles []models.Role
	for rows.Next() {
		var r models.Role
		if err := rows.Scan(&r.ID, &r.RoleName); err != nil {
			return nil, err
		}
		roles = append(roles, r)
	}
	if roles == nil {
		roles = []models.Role{}
	}
	return roles, nil
}

// DeleteUser soft-deletes a user account and optionally deactivates the employee.
func DeleteUser(userId int) error {
	ctx := context.Background()

	var empID *int
	err := database.Pool.QueryRow(ctx, "SELECT employee_id FROM app_user WHERE id = $1", userId).Scan(&empID)
	if err != nil {
		return fmt.Errorf("user not found: %w", err)
	}

	_, err = database.Pool.Exec(ctx, "UPDATE app_user SET is_active = false WHERE id = $1", userId)
	if err != nil {
		return fmt.Errorf("failed to deactivate account: %w", err)
	}

	if empID != nil {
		var activeAccounts int
		_ = database.Pool.QueryRow(ctx, "SELECT COUNT(*) FROM app_user WHERE employee_id = $1 AND is_active = true", *empID).Scan(&activeAccounts)

		if activeAccounts == 0 {
			_, _ = database.Pool.Exec(ctx, "UPDATE employee SET is_active = false WHERE id = $1", *empID)
		}
	}

	return nil
}
