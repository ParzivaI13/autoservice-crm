package repository

import (
	"context"
	"fmt"

	"autoservice-crm/internal/database"
	"autoservice-crm/internal/models"
)

// GetInventoryPaginated returns inventory items with pagination and search.
func GetInventoryPaginated(page, size int, search string) (models.PaginatedResponse, error) {
	var resp models.PaginatedResponse
	resp.Page = page
	resp.Size = size

	offset := (page - 1) * size

	countQuery := `SELECT COUNT(*) FROM part p WHERE p.is_active = true`

	args := []interface{}{}
	if search != "" {
		likePattern := "%" + search + "%"
		filter := " AND (p.article ILIKE $1 OR p.name ILIKE $1)"
		countQuery += filter
		args = append(args, likePattern)
	}

	err := database.Pool.QueryRow(context.Background(), countQuery, args...).Scan(&resp.Total)
	if err != nil {
		return resp, err
	}

	query := `
		WITH PartTotals AS (
			SELECT p.id as part_id, COALESCE(SUM(b.quantity), 0) as total_qty
			FROM part p
			LEFT JOIN batch b ON p.id = b.part_id AND b.quantity > 0
			WHERE p.is_active = true
	`
	if search != "" {
		query += " AND (p.article ILIKE $1 OR p.name ILIKE $1)"
	}
	query += `
			GROUP BY p.id
		)
		SELECT 
			article, 
			name, 
			batch_id, 
			quantity, 
			cost_price, 
			min_critical_level, 
			status
		FROM (
			SELECT 
				p.article, 
				p.name, 
				COALESCE(b.id, 0) AS batch_id,
				COALESCE(b.quantity, 0) AS quantity,
				COALESCE(b.cost_price, 0.0)::float8 AS cost_price,
				p.min_critical_level,
				CASE 
					WHEN pt.total_qty = 0 THEN 'Відсутній'
					WHEN pt.total_qty <= p.min_critical_level THEN 'Критично'
					WHEN pt.total_qty <= p.min_critical_level + 5 THEN 'Мало'
					ELSE 'Норма'
				END AS status,
				COALESCE(b.receipt_date, '1900-01-01') as receipt_date
			FROM part p
			JOIN PartTotals pt ON p.id = pt.part_id
			LEFT JOIN batch b ON p.id = b.part_id AND b.quantity > 0
			WHERE p.is_active = true
	`
	if search != "" {
		query += " AND (p.article ILIKE $1 OR p.name ILIKE $1)"
	}

	query += `
		) t
		ORDER BY 
			status = 'Відсутній' DESC, 
			status = 'Критично' DESC, 
			name ASC, 
			receipt_date ASC
		LIMIT $` + fmt.Sprint(len(args)+1) + ` OFFSET $` + fmt.Sprint(len(args)+2)

	args = append(args, size, offset)
	rows, err := database.Pool.Query(context.Background(), query, args...)
	if err != nil {
		return resp, err
	}
	defer rows.Close()

	var inventory []models.InventoryItem
	for rows.Next() {
		var item models.InventoryItem
		if err := rows.Scan(&item.Article, &item.Name, &item.BatchID, &item.Quantity, &item.CostPrice, &item.CriticalLevel, &item.Status); err != nil {
			return resp, err
		}
		inventory = append(inventory, item)
	}

	if inventory == nil {
		inventory = []models.InventoryItem{}
	}
	resp.Data = inventory

	return resp, nil
}

// RegisterArrival records a new stock arrival, creating the part if it does not exist.
func RegisterArrival(article, name string, qty int, price float64) error {
	ctx := context.Background()
	tx, err := database.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var partID int
	err = tx.QueryRow(ctx, "SELECT id FROM part WHERE article = $1", article).Scan(&partID)
	if err != nil {
		err = tx.QueryRow(ctx, "INSERT INTO part (article, name) VALUES ($1, $2) RETURNING id", article, name).Scan(&partID)
		if err != nil {
			return err
		}
	}

	_, err = tx.Exec(ctx, "INSERT INTO batch (part_id, quantity, cost_price, receipt_date) VALUES ($1, $2, $3, NOW())", partID, qty, price)
	if err != nil {
		return err
	}

	return tx.Commit(ctx)
}