package models

// InventoryItem represents a single batch of a part in stock.
type InventoryItem struct {
	Article       string  `json:"article"`
	Name          string  `json:"name"`
	BatchID       int     `json:"batch_id"`
	Quantity      int     `json:"quantity"`
	CostPrice     float64 `json:"cost_price"`
	CriticalLevel int     `json:"critical_level"`
	Status        string  `json:"status"`
}

// ArrivalRequest is the payload for registering a new stock arrival.
type ArrivalRequest struct {
	Article   string  `json:"article"`
	Name      string  `json:"name"`
	Quantity  int     `json:"quantity"`
	CostPrice float64 `json:"cost_price"`
}