package models

import "time"

// OrderListItem holds summary data for the orders table view.
type OrderListItem struct {
	ID          int       `json:"id"`
	CarInfo     string    `json:"car_info"`
	ClientName  string    `json:"client_name"`
	Status      string    `json:"status"`
	TotalAmount float64   `json:"total_amount"`
	Mileage     int       `json:"mileage"`
	CreatedAt   time.Time `json:"created_at"`
}

// CreateOrderRequest is the payload for creating or updating an order.
type CreateOrderRequest struct {
	CarID       int             `json:"car_id"`
	ManagerID   int             `json:"manager_id"`
	Status      string          `json:"status"`
	TotalAmount float64         `json:"total_amount"`
	Mileage     int             `json:"mileage"`
	Services    []OrderService  `json:"services"`
	Parts       []OrderPartItem `json:"parts"`
}

// OrderService represents a service line item within an order request.
type OrderService struct {
	ServiceID  int     `json:"service_id"`
	MechanicID *int    `json:"mechanic_id"`
	FactHours  float64 `json:"fact_hours"`
	Price      float64 `json:"price"`
}

// OrderPartItem represents a part line item within an order request.
type OrderPartItem struct {
	BatchID int     `json:"batch_id"`
	Qty     int     `json:"qty"`
	Price   float64 `json:"price"`
}

// OrderDetail holds full data for a single order view.
type OrderDetail struct {
	ID          int                  `json:"id"`
	CarID       int                  `json:"car_id"`
	CarInfo     string               `json:"car_info"`
	CarPlate    string               `json:"car_plate"`
	ClientID    int                  `json:"client_id"`
	ClientName  string               `json:"client_name"`
	Status      string               `json:"status"`
	TotalAmount float64              `json:"total_amount"`
	Mileage     int                  `json:"mileage"`
	CreatedAt   time.Time            `json:"created_at"`
	Services    []OrderDetailService `json:"services"`
	Parts       []OrderDetailPart    `json:"parts"`
}

// OrderDetailService represents a service line in order details.
type OrderDetailService struct {
	ServiceID    int     `json:"service_id"`
	Name         string  `json:"name"`
	FactHours    float64 `json:"fact_hours"`
	Price        float64 `json:"price"`
	MechanicID   *int    `json:"mechanic_id"`
	MechanicName string  `json:"mechanic_name"`
}

// OrderDetailPart represents a part line in order details.
type OrderDetailPart struct {
	BatchID int     `json:"batch_id"`
	Name    string  `json:"name"`
	Article string  `json:"article"`
	Qty     int     `json:"qty"`
	Price   float64 `json:"price"`
}