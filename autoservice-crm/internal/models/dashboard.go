package models

// MechanicStat holds aggregated stats for a single mechanic.
type MechanicStat struct {
	MechanicName string  `json:"mechanic_name"`
	OrdersCount  int     `json:"orders_count"`
	TotalHours   float64 `json:"total_hours"`
}

// AuditLog represents a single audit trail entry.
type AuditLog struct {
	ID         int    `json:"id"`
	TableName  string `json:"table_name"`
	RecordID   int    `json:"record_id"`
	ActionType string `json:"action_type"`
	OldData    string `json:"old_data"`
	NewData    string `json:"new_data"`
	DBUser     string `json:"db_user"`
	ChangedAt  string `json:"changed_at"`
}

// DashboardMetrics holds aggregated data for the dashboard page.
type DashboardMetrics struct {
	ActiveOrders   int            `json:"active_orders"`
	CarsInRepair   int            `json:"cars_in_repair"`
	DeficitParts   int            `json:"deficit_parts"`
	MonthlyRevenue float64        `json:"monthly_revenue"`
	MechanicStats  []MechanicStat `json:"mechanic_stats"`
	AuditLogs      []AuditLog     `json:"audit_logs"`
}