package repository

import (
	"context"
	"fmt"

	"autoservice-crm/internal/database"
	"autoservice-crm/internal/models"
)

// GetDashboardMetrics збирає аналітику для головної сторінки
func GetDashboardMetrics(startDate, endDate string) (models.DashboardMetrics, error) {
	var metrics models.DashboardMetrics
	ctx := context.Background()

	// 1. Активні наряди (все, що не має статусу 'Виконано')
	queryActive := `SELECT COUNT(id) FROM service_order WHERE status != 'Виконано' AND is_active = true`
	err := database.Pool.QueryRow(ctx, queryActive).Scan(&metrics.ActiveOrders)
	if err != nil {
		return metrics, fmt.Errorf("помилка отримання активних нарядів: %w", err)
	}

	// 2. Машини в ремонті (статус саме 'В роботі')
	queryRepair := `SELECT COUNT(DISTINCT car_id) FROM service_order WHERE status = 'В роботі' AND is_active = true`
	err = database.Pool.QueryRow(ctx, queryRepair).Scan(&metrics.CarsInRepair)
	if err != nil {
		return metrics, fmt.Errorf("помилка отримання машин в ремонті: %w", err)
	}

	// 3. Дефіцит запчастин
	queryDeficit := `
		SELECT COUNT(p.id) 
		FROM part p 
		WHERE p.is_active = true AND (SELECT COALESCE(SUM(quantity), 0) FROM batch WHERE part_id = p.id) <= p.min_critical_level`
	err = database.Pool.QueryRow(ctx, queryDeficit).Scan(&metrics.DeficitParts)
	if err != nil {
		return metrics, fmt.Errorf("помилка отримання дефіциту: %w", err)
	}

	// 4. Виторг за обраний період (або за поточний місяць за замовчуванням)
	queryRevenue := `SELECT COALESCE(SUM(amount), 0) FROM payment WHERE 1=1`
	args := []interface{}{}

	if startDate != "" && endDate != "" {
		queryRevenue += ` AND payment_date >= $1 AND payment_date <= $2`
		args = append(args, startDate, endDate+" 23:59:59")
	} else {
		// За замовчуванням поточний місяць
		queryRevenue += ` AND EXTRACT(MONTH FROM payment_date) = EXTRACT(MONTH FROM CURRENT_DATE) 
		  AND EXTRACT(YEAR FROM payment_date) = EXTRACT(YEAR FROM CURRENT_DATE)`
	}

	err = database.Pool.QueryRow(ctx, queryRevenue, args...).Scan(&metrics.MonthlyRevenue)
	if err != nil {
		return metrics, fmt.Errorf("помилка отримання виторгу: %w", err)
	}

	// 5. Mechanic stats
	queryMechanics := `
		SELECT 
			e.last_name || ' ' || e.first_name AS mechanic_name,
			COUNT(DISTINCT os.order_id) AS orders_count,
			COALESCE(SUM(os.fact_hours), 0) AS total_hours
		FROM employee e
		JOIN order_service os ON e.id = os.mechanic_id
		JOIN service_order so ON os.order_id = so.id
		WHERE e.is_active = true AND so.is_active = true
	`
	argsMech := []interface{}{}
	if startDate != "" && endDate != "" {
		queryMechanics += ` AND so.created_at >= $1 AND so.created_at <= $2`
		argsMech = append(argsMech, startDate, endDate+" 23:59:59")
	}
	queryMechanics += ` GROUP BY e.id, e.last_name, e.first_name ORDER BY total_hours DESC`

	rows, err := database.Pool.Query(ctx, queryMechanics, argsMech...)
	if err == nil {
		for rows.Next() {
			var ms models.MechanicStat
			if err := rows.Scan(&ms.MechanicName, &ms.OrdersCount, &ms.TotalHours); err == nil {
				metrics.MechanicStats = append(metrics.MechanicStats, ms)
			}
		}
		rows.Close()
	}

	return metrics, nil
}

// GetAuditLogsPaginated повертає журнал аудиту з пагінацією
func GetAuditLogsPaginated(page, size int, search string) (models.PaginatedResponse, error) {
	var resp models.PaginatedResponse
	resp.Page = page
	resp.Size = size

	offset := (page - 1) * size

	countQuery := `SELECT COUNT(*) FROM audit_log`
	args := []interface{}{}
	if search != "" {
		countQuery += " WHERE table_name ILIKE $1 OR action_type ILIKE $1 OR db_user ILIKE $1"
		args = append(args, "%"+search+"%")
	}

	err := database.Pool.QueryRow(context.Background(), countQuery, args...).Scan(&resp.Total)
	if err != nil {
		return resp, err
	}

	query := `
		SELECT id, table_name, record_id, action_type, old_data::text, new_data::text, db_user, TO_CHAR(changed_at, 'YYYY-MM-DD HH24:MI:SS')
		FROM audit_log
	`
	if search != "" {
		query += " WHERE table_name ILIKE $1 OR action_type ILIKE $1 OR db_user ILIKE $1"
	}
	query += ` ORDER BY changed_at DESC LIMIT $` + fmt.Sprint(len(args)+1) + ` OFFSET $` + fmt.Sprint(len(args)+2)
	
	args = append(args, size, offset)
	rows, err := database.Pool.Query(context.Background(), query, args...)
	if err != nil {
		return resp, err
	}
	defer rows.Close()

	var logs []models.AuditLog
	for rows.Next() {
		var al models.AuditLog
		var oldData, newData *string
		if err := rows.Scan(&al.ID, &al.TableName, &al.RecordID, &al.ActionType, &oldData, &newData, &al.DBUser, &al.ChangedAt); err == nil {
			if oldData != nil { al.OldData = *oldData }
			if newData != nil { al.NewData = *newData }
			logs = append(logs, al)
		}
	}

	if logs == nil {
		logs = []models.AuditLog{}
	}
	resp.Data = logs

	return resp, nil
}