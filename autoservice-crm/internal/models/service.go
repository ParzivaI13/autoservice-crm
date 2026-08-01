package models

// ServiceCatalogItem represents a service offered by the shop.
type ServiceCatalogItem struct {
	ID            int     `json:"id"`
	Name          string  `json:"name"`
	StandardHours float64 `json:"standard_hours"`
	Price         float64 `json:"price"`
}

// CreateServiceRequest is the payload for adding a new service to the catalog.
type CreateServiceRequest struct {
	Name  string  `json:"name"`
	Hours float64 `json:"standard_hours"`
	Price float64 `json:"price"`
}