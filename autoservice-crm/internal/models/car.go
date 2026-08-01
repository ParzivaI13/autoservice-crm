package models

// CreateCarRequest is the payload for creating a new car.
type CreateCarRequest struct {
	ClientID       int    `json:"client_id"`
	Brand          string `json:"brand"`
	Model          string `json:"model"`
	ProductionYear int    `json:"production_year"`
	VinCode        string `json:"vin_code"`
}
