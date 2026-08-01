package models

// PaginatedResponse wraps a page of results with total count metadata.
type PaginatedResponse struct {
	Total int `json:"total"`
	Page  int `json:"page"`
	Size  int `json:"size"`
	Data  any `json:"data"`
}
