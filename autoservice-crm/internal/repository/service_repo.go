package repository

import (
	"context"
	"fmt"

	"autoservice-crm/internal/database"
	"autoservice-crm/internal/models"
)

// GetServiceCatalogPaginated returns services with pagination and search.
func GetServiceCatalogPaginated(page, size int, search string) (models.PaginatedResponse, error) {
	var resp models.PaginatedResponse
	resp.Page = page
	resp.Size = size

	offset := (page - 1) * size

	countQuery := `SELECT COUNT(*) FROM service_catalog WHERE is_active = true`
	args := []interface{}{}
	if search != "" {
		filter := " AND name ILIKE $1"
		countQuery += filter
		args = append(args, "%"+search+"%")
	}

	err := database.Pool.QueryRow(context.Background(), countQuery, args...).Scan(&resp.Total)
	if err != nil {
		return resp, err
	}

	query := `SELECT id, name, standard_hours, price FROM service_catalog WHERE is_active = true`
	if search != "" {
		query += " AND name ILIKE $1"
	}
	query += ` ORDER BY name ASC LIMIT $` + fmt.Sprint(len(args)+1) + ` OFFSET $` + fmt.Sprint(len(args)+2)

	args = append(args, size, offset)
	rows, err := database.Pool.Query(context.Background(), query, args...)
	if err != nil {
		return resp, err
	}
	defer rows.Close()

	var services []models.ServiceCatalogItem
	for rows.Next() {
		var s models.ServiceCatalogItem
		if err := rows.Scan(&s.ID, &s.Name, &s.StandardHours, &s.Price); err != nil {
			return resp, err
		}
		services = append(services, s)
	}

	if services == nil {
		services = []models.ServiceCatalogItem{}
	}
	resp.Data = services

	return resp, nil
}

// CreateService adds a new service to the catalog.
func CreateService(name string, hours float64, price float64) (int, error) {
	var id int
	query := `INSERT INTO service_catalog (name, standard_hours, price) VALUES ($1, $2, $3) RETURNING id`
	err := database.Pool.QueryRow(context.Background(), query, name, hours, price).Scan(&id)
	if err != nil {
		return 0, err
	}
	return id, nil
}