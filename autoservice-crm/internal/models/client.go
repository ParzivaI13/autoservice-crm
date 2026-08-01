package models

// Client represents a customer record.
type Client struct {
	ID        int    `json:"id"`
	FullName  string `json:"full_name"`
	Phone     string `json:"phone"`
	VIPStatus bool   `json:"vip_status"`
}

// CarShort holds minimal car info for dropdown lists.
type CarShort struct {
	ID      int    `json:"id"`
	Brand   string `json:"brand"`
	Model   string `json:"model"`
	Year    int    `json:"year"`
	VinCode string `json:"license_plate"`
}

// ClientWithCars combines a client with their cars.
type ClientWithCars struct {
	ID       int        `json:"id"`
	FullName string     `json:"full_name"`
	Phone    string     `json:"phone"`
	Cars     []CarShort `json:"cars"`
}

// CreateClientRequest is the payload for creating or updating a client.
type CreateClientRequest struct {
	FullName string `json:"full_name"`
	Phone    string `json:"phone"`
}