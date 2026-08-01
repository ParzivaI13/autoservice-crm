package repository

import (
	"context"
	"fmt"

	"autoservice-crm/internal/database"
	"autoservice-crm/internal/models"
	"autoservice-crm/internal/nameutil"
)

// GetAllEmployees returns all active employees.
func GetAllEmployees() ([]models.Employee, error) {
	query := `
		SELECT id, TRIM(last_name || ' ' || first_name || ' ' || COALESCE(middle_name, '')) AS full_name, position
		FROM employee
		WHERE is_active = true
		ORDER BY last_name ASC, first_name ASC
	`
	rows, err := database.Pool.Query(context.Background(), query)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch employees: %w", err)
	}
	defer rows.Close()

	var employees []models.Employee
	for rows.Next() {
		var e models.Employee
		if err := rows.Scan(&e.ID, &e.FullName, &e.Position); err != nil {
			return nil, err
		}
		employees = append(employees, e)
	}

	if employees == nil {
		employees = []models.Employee{}
	}
	return employees, nil
}

// CreateEmployee inserts a new employee record.
func CreateEmployee(fullName string, position string) (int, error) {
	parts := nameutil.SplitFullName(fullName)
	query := `
		INSERT INTO employee (last_name, first_name, middle_name, position, plan_hours)
		VALUES ($1, $2, $3, $4, 160)
		RETURNING id
	`
	var id int
	err := database.Pool.QueryRow(context.Background(), query, parts[0], parts[1], parts[2], position).Scan(&id)
	return id, err
}
