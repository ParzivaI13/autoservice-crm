package repository

import (
	"context"
	"fmt"

	"autoservice-crm/internal/database"
	"autoservice-crm/internal/models"
)

// CreateCar creates a new car for a client, following 3NF for car_model.
func CreateCar(req models.CreateCarRequest) (int, error) {
	ctx := context.Background()
	tx, err := database.Pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)

	// Get or create the car model (3NF)
	var modelID int
	err = tx.QueryRow(ctx, `
		INSERT INTO car_model (brand, model)
		VALUES ($1, $2)
		ON CONFLICT DO NOTHING
		RETURNING id
	`, req.Brand, req.Model).Scan(&modelID)

	if err != nil {
		// Record already exists, ON CONFLICT DO NOTHING does not return RETURNING id
		err = tx.QueryRow(ctx, `
			SELECT id FROM car_model WHERE brand = $1 AND model = $2
		`, req.Brand, req.Model).Scan(&modelID)
		if err != nil {
			return 0, fmt.Errorf("failed to find/create car model: %w", err)
		}
	}

	// Create the car
	var carID int
	err = tx.QueryRow(ctx, `
		INSERT INTO car (client_id, car_model_id, production_year, vin_code)
		VALUES ($1, $2, $3, $4)
		RETURNING id
	`, req.ClientID, modelID, req.ProductionYear, req.VinCode).Scan(&carID)

	if err != nil {
		return 0, fmt.Errorf("failed to create car: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return 0, err
	}

	return carID, nil
}
