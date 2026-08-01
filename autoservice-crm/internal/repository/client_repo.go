package repository

import (
	"context"
	"encoding/json"
	"fmt"

	"autoservice-crm/internal/database"
	"autoservice-crm/internal/models"
	"autoservice-crm/internal/nameutil"
)

// CreateClient adds a new client to the database.
func CreateClient(fullName string, phone string) (int, error) {
	parts := nameutil.SplitFullName(fullName)

	var id int
	query := `
		INSERT INTO client (last_name, first_name, middle_name, phone)
		VALUES ($1, $2, $3, $4)
		RETURNING id
	`
	err := database.Pool.QueryRow(context.Background(), query, parts[0], parts[1], parts[2], phone).Scan(&id)
	if err != nil {
		return 0, err
	}
	return id, nil
}

// UpdateClient updates an existing client record.
func UpdateClient(id int, fullName string, phone string) error {
	parts := nameutil.SplitFullName(fullName)
	query := `
		UPDATE client 
		SET last_name = $1, first_name = $2, middle_name = $3, phone = $4
		WHERE id = $5
	`
	_, err := database.Pool.Exec(context.Background(), query, parts[0], parts[1], parts[2], phone, id)
	return err
}

// GetClientsPaginated returns clients with their cars, paginated and searchable.
func GetClientsPaginated(page, size int, searchQuery string) (models.PaginatedResponse, error) {
	var resp models.PaginatedResponse
	resp.Page = page
	resp.Size = size

	offset := (page - 1) * size

	query := `
		SELECT 
			cl.id, TRIM(cl.last_name || ' ' || cl.first_name || ' ' || COALESCE(cl.middle_name, '')) as full_name, cl.phone,
			COALESCE(json_agg(json_build_object(
				'id', c.id, 
				'brand', cm.brand, 
				'model', cm.model, 
				'year', c.production_year, 
				'license_plate', c.vin_code
			)) FILTER (WHERE c.id IS NOT NULL), '[]') as cars
		FROM client cl
		LEFT JOIN car c ON cl.id = c.client_id AND c.is_active = true
		LEFT JOIN car_model cm ON c.car_model_id = cm.id
		WHERE cl.is_active = true
	`

	countQuery := `SELECT COUNT(*) FROM client cl WHERE cl.is_active = true`

	args := []interface{}{}
	if searchQuery != "" {
		likePattern := "%" + searchQuery + "%"
		filter := " AND (cl.last_name ILIKE $1 OR cl.first_name ILIKE $1 OR cl.phone LIKE $1)"
		query += filter
		countQuery += filter
		args = append(args, likePattern)
	}

	query += ` GROUP BY cl.id, cl.last_name, cl.first_name, cl.middle_name, cl.phone`
	query += ` ORDER BY cl.id DESC LIMIT $` + fmt.Sprint(len(args)+1) + ` OFFSET $` + fmt.Sprint(len(args)+2)

	err := database.Pool.QueryRow(context.Background(), countQuery, args...).Scan(&resp.Total)
	if err != nil {
		return resp, err
	}

	args = append(args, size, offset)
	rows, err := database.Pool.Query(context.Background(), query, args...)
	if err != nil {
		return resp, err
	}
	defer rows.Close()

	var clients []models.ClientWithCars
	for rows.Next() {
		var cl models.ClientWithCars
		var carsJSON []byte
		if err := rows.Scan(&cl.ID, &cl.FullName, &cl.Phone, &carsJSON); err != nil {
			return resp, err
		}
		if err := json.Unmarshal(carsJSON, &cl.Cars); err != nil {
			return resp, fmt.Errorf("failed to parse cars JSON: %w", err)
		}
		clients = append(clients, cl)
	}

	if clients == nil {
		clients = []models.ClientWithCars{}
	}
	resp.Data = clients

	return resp, nil
}