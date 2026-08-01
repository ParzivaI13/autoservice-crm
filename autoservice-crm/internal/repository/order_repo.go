package repository

import (
	"context"
	"fmt"

	"autoservice-crm/internal/database"
	"autoservice-crm/internal/models"
)

// GetOrdersPaginated returns orders with pagination, filtering, and sorting.
func GetOrdersPaginated(page, size int, search, status, startDate, endDate, sortBy, sortOrder string) (models.PaginatedResponse, error) {
	var resp models.PaginatedResponse
	resp.Page = page
	resp.Size = size

	offset := (page - 1) * size

	baseWhere := " WHERE so.is_active = true"
	args := []interface{}{}
	argIdx := 1

	if search != "" {
		baseWhere += fmt.Sprintf(" AND (cl.last_name ILIKE $%d OR cl.first_name ILIKE $%d OR cm.brand ILIKE $%d OR cm.model ILIKE $%d OR CAST(so.id AS TEXT) LIKE $%d)", argIdx, argIdx, argIdx, argIdx, argIdx)
		args = append(args, "%"+search+"%")
		argIdx++
	}

	if status != "" && status != "Усі" {
		baseWhere += fmt.Sprintf(" AND so.status = $%d", argIdx)
		args = append(args, status)
		argIdx++
	}

	if startDate != "" {
		baseWhere += fmt.Sprintf(" AND so.created_at >= $%d", argIdx)
		args = append(args, startDate)
		argIdx++
	}

	if endDate != "" {
		baseWhere += fmt.Sprintf(" AND so.created_at <= $%d", argIdx)
		args = append(args, endDate+" 23:59:59")
		argIdx++
	}

	// Sorting
	orderClause := " ORDER BY so.created_at DESC"
	if sortBy != "" {
		column := "so.created_at"
		switch sortBy {
		case "id":
			column = "so.id"
		case "total_amount":
			column = "so.total_amount"
		case "status":
			column = "so.status"
		case "client":
			column = "cl.last_name"
		}

		direction := "DESC"
		if sortOrder == "asc" {
			direction = "ASC"
		}
		orderClause = fmt.Sprintf(" ORDER BY %s %s", column, direction)
	}

	countQuery := `
		SELECT COUNT(*) 
		FROM service_order so
		JOIN car c ON so.car_id = c.id
		JOIN car_model cm ON c.car_model_id = cm.id
		JOIN client cl ON c.client_id = cl.id
	` + baseWhere

	err := database.Pool.QueryRow(context.Background(), countQuery, args...).Scan(&resp.Total)
	if err != nil {
		return resp, err
	}

	query := `
		SELECT 
			so.id, 
			cm.brand || ' ' || cm.model AS car_info, 
			TRIM(cl.last_name || ' ' || cl.first_name || ' ' || COALESCE(cl.middle_name, '')) AS client_name, 
			so.status, 
			so.total_amount, 
			COALESCE(so.mileage, 0) AS mileage,
			so.created_at 
		FROM service_order so
		JOIN car c ON so.car_id = c.id
		JOIN car_model cm ON c.car_model_id = cm.id
		JOIN client cl ON c.client_id = cl.id
	` + baseWhere + orderClause + fmt.Sprintf(" LIMIT $%d OFFSET $%d", argIdx, argIdx+1)

	args = append(args, size, offset)
	rows, err := database.Pool.Query(context.Background(), query, args...)
	if err != nil {
		return resp, err
	}
	defer rows.Close()

	var orders []models.OrderListItem
	for rows.Next() {
		var o models.OrderListItem
		if err := rows.Scan(&o.ID, &o.CarInfo, &o.ClientName, &o.Status, &o.TotalAmount, &o.Mileage, &o.CreatedAt); err != nil {
			return resp, err
		}
		orders = append(orders, o)
	}

	if orders == nil {
		orders = []models.OrderListItem{}
	}
	resp.Data = orders

	return resp, nil
}

// GetOrdersByCarId returns the order history for a specific car.
func GetOrdersByCarId(carID int) ([]models.OrderListItem, error) {
	query := `
		SELECT 
			so.id, 
			cm.brand || ' ' || cm.model AS car_info, 
			TRIM(cl.last_name || ' ' || cl.first_name || ' ' || COALESCE(cl.middle_name, '')) AS client_name, 
			so.status, 
			so.total_amount, 
			COALESCE(so.mileage, 0) AS mileage,
			so.created_at 
		FROM service_order so
		JOIN car c ON so.car_id = c.id
		JOIN car_model cm ON c.car_model_id = cm.id
		JOIN client cl ON c.client_id = cl.id
		WHERE so.car_id = $1 AND so.is_active = true
		ORDER BY so.created_at DESC 
	`

	rows, err := database.Pool.Query(context.Background(), query, carID)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch car history: %w", err)
	}
	defer rows.Close()

	var orders []models.OrderListItem
	for rows.Next() {
		var o models.OrderListItem
		if err := rows.Scan(&o.ID, &o.CarInfo, &o.ClientName, &o.Status, &o.TotalAmount, &o.Mileage, &o.CreatedAt); err != nil {
			return nil, fmt.Errorf("failed to scan order row: %w", err)
		}
		orders = append(orders, o)
	}
	if orders == nil {
		orders = []models.OrderListItem{}
	}
	return orders, nil
}

// CreateOrder creates a new order with its services and parts in a single transaction.
func CreateOrder(req models.CreateOrderRequest) (int, error) {
	ctx := context.Background()
	tx, err := database.Pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)

	var orderID int
	query := `
		INSERT INTO service_order (car_id, manager_id, status, total_amount, mileage)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id
	`
	err = tx.QueryRow(ctx, query, req.CarID, req.ManagerID, req.Status, req.TotalAmount, req.Mileage).Scan(&orderID)
	if err != nil {
		return 0, fmt.Errorf("failed to create order: %w", err)
	}

	for _, s := range req.Services {
		_, err = tx.Exec(ctx, `
			INSERT INTO order_service (order_id, service_id, mechanic_id, fact_hours, current_price)
			VALUES ($1, $2, $3, $4, $5)
		`, orderID, s.ServiceID, s.MechanicID, s.FactHours, s.Price)
		if err != nil {
			return 0, fmt.Errorf("failed to add service %d: %w", s.ServiceID, err)
		}
	}

	for _, p := range req.Parts {
		_, err = tx.Exec(ctx, `
			INSERT INTO order_part (order_id, batch_id, quantity, current_price)
			VALUES ($1, $2, $3, $4)
		`, orderID, p.BatchID, p.Qty, p.Price)
		if err != nil {
			return 0, fmt.Errorf("failed to add part (batch %d): %w", p.BatchID, err)
		}

		if req.Status == "В роботі" || req.Status == "Виконано" {
			_, err = tx.Exec(ctx, "UPDATE batch SET quantity = quantity - $1 WHERE id = $2", p.Qty, p.BatchID)
			if err != nil {
				return 0, fmt.Errorf("failed to reserve part: %w", err)
			}
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return 0, err
	}

	return orderID, nil
}

// GetOrderById returns full details for a single order.
func GetOrderById(id int) (models.OrderDetail, error) {
	var order models.OrderDetail
	ctx := context.Background()

	query := `
		SELECT 
			so.id, so.car_id, cm.brand || ' ' || cm.model, c.vin_code,
			c.client_id, TRIM(cl.last_name || ' ' || cl.first_name || ' ' || COALESCE(cl.middle_name, '')),
			so.status, so.total_amount, COALESCE(so.mileage, 0), so.created_at
		FROM service_order so
		JOIN car c ON so.car_id = c.id
		JOIN car_model cm ON c.car_model_id = cm.id
		JOIN client cl ON c.client_id = cl.id
		WHERE so.id = $1
	`
	err := database.Pool.QueryRow(ctx, query, id).Scan(
		&order.ID, &order.CarID, &order.CarInfo, &order.CarPlate,
		&order.ClientID, &order.ClientName,
		&order.Status, &order.TotalAmount, &order.Mileage, &order.CreatedAt,
	)
	if err != nil {
		return order, err
	}

	// Services
	rowsS, err := database.Pool.Query(ctx, `
		SELECT os.service_id, sc.name, os.fact_hours, os.current_price, os.mechanic_id, 
		       COALESCE(TRIM(e.last_name || ' ' || e.first_name), '') as mechanic_name
		FROM order_service os
		JOIN service_catalog sc ON os.service_id = sc.id
		LEFT JOIN employee e ON os.mechanic_id = e.id
		WHERE os.order_id = $1
	`, id)
	if err != nil {
		return order, fmt.Errorf("failed to fetch order services: %w", err)
	}
	for rowsS.Next() {
		var s models.OrderDetailService
		if err := rowsS.Scan(&s.ServiceID, &s.Name, &s.FactHours, &s.Price, &s.MechanicID, &s.MechanicName); err != nil {
			rowsS.Close()
			return order, fmt.Errorf("failed to scan service row: %w", err)
		}
		order.Services = append(order.Services, s)
	}
	rowsS.Close()

	// Parts
	rowsP, err := database.Pool.Query(ctx, `
		SELECT op.batch_id, p.name, p.article, op.quantity, op.current_price
		FROM order_part op
		JOIN batch b ON op.batch_id = b.id
		JOIN part p ON b.part_id = p.id
		WHERE op.order_id = $1
	`, id)
	if err != nil {
		return order, fmt.Errorf("failed to fetch order parts: %w", err)
	}
	for rowsP.Next() {
		var p models.OrderDetailPart
		if err := rowsP.Scan(&p.BatchID, &p.Name, &p.Article, &p.Qty, &p.Price); err != nil {
			rowsP.Close()
			return order, fmt.Errorf("failed to scan part row: %w", err)
		}
		order.Parts = append(order.Parts, p)
	}
	rowsP.Close()

	if order.Services == nil {
		order.Services = []models.OrderDetailService{}
	}
	if order.Parts == nil {
		order.Parts = []models.OrderDetailPart{}
	}

	return order, nil
}

// UpdateOrder updates an existing order, handling inventory reservation.
func UpdateOrder(id int, req models.CreateOrderRequest) error {
	ctx := context.Background()
	tx, err := database.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	// Get current status to handle inventory changes
	var currentStatus string
	err = tx.QueryRow(ctx, "SELECT status FROM service_order WHERE id = $1", id).Scan(&currentStatus)
	if err != nil {
		return fmt.Errorf("failed to get current order status: %w", err)
	}

	// If old status had reservation, return old parts to inventory
	if currentStatus == "В роботі" || currentStatus == "Виконано" {
		rows, err := tx.Query(ctx, "SELECT batch_id, quantity FROM order_part WHERE order_id = $1", id)
		if err != nil {
			return fmt.Errorf("failed to fetch old parts: %w", err)
		}
		var oldParts []struct{ BatchID, Qty int }
		for rows.Next() {
			var op struct{ BatchID, Qty int }
			if err := rows.Scan(&op.BatchID, &op.Qty); err != nil {
				rows.Close()
				return fmt.Errorf("failed to scan old part: %w", err)
			}
			oldParts = append(oldParts, op)
		}
		rows.Close()

		for _, op := range oldParts {
			if _, err = tx.Exec(ctx, "UPDATE batch SET quantity = quantity + $1 WHERE id = $2", op.Qty, op.BatchID); err != nil {
				return fmt.Errorf("failed to return part to inventory: %w", err)
			}
		}
	}

	// Update the main record
	_, err = tx.Exec(ctx, `
		UPDATE service_order 
		SET status = $1, total_amount = $2, mileage = $3
		WHERE id = $4
	`, req.Status, req.TotalAmount, req.Mileage, id)
	if err != nil {
		return err
	}

	// Replace services and parts
	if _, err = tx.Exec(ctx, "DELETE FROM order_service WHERE order_id = $1", id); err != nil {
		return fmt.Errorf("failed to clear old services: %w", err)
	}
	if _, err = tx.Exec(ctx, "DELETE FROM order_part WHERE order_id = $1", id); err != nil {
		return fmt.Errorf("failed to clear old parts: %w", err)
	}

	for _, s := range req.Services {
		if _, err = tx.Exec(ctx, `
			INSERT INTO order_service (order_id, service_id, mechanic_id, fact_hours, current_price)
			VALUES ($1, $2, $3, $4, $5)
		`, id, s.ServiceID, s.MechanicID, s.FactHours, s.Price); err != nil {
			return fmt.Errorf("failed to add service %d: %w", s.ServiceID, err)
		}
	}

	for _, p := range req.Parts {
		if _, err = tx.Exec(ctx, `
			INSERT INTO order_part (order_id, batch_id, quantity, current_price)
			VALUES ($1, $2, $3, $4)
		`, id, p.BatchID, p.Qty, p.Price); err != nil {
			return fmt.Errorf("failed to add part (batch %d): %w", p.BatchID, err)
		}

		if req.Status == "В роботі" || req.Status == "Виконано" {
			if _, err = tx.Exec(ctx, "UPDATE batch SET quantity = quantity - $1 WHERE id = $2", p.Qty, p.BatchID); err != nil {
				return fmt.Errorf("failed to reserve part: %w", err)
			}
		}
	}

	return tx.Commit(ctx)
}