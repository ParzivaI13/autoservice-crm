package repository

import (
	"context"
	"fmt"
	"log"

	"autoservice-crm/internal/database"
)

// CreatePayment records a payment and updates the order status to completed.
func CreatePayment(orderID int, amount float64, method string) error {
	query := `
		INSERT INTO payment (order_id, amount, payment_method)
		VALUES ($1, $2, $3)
	`
	_, err := database.Pool.Exec(context.Background(), query, orderID, amount, method)
	if err != nil {
		return fmt.Errorf("failed to insert payment: %w", err)
	}

	// Update order status to completed
	_, err = database.Pool.Exec(context.Background(), "UPDATE service_order SET status = 'Виконано' WHERE id = $1", orderID)
	if err != nil {
		log.Printf("warning: failed to update order %d status after payment: %v", orderID, err)
	}

	return nil
}

// CheckPaymentExists returns true if a payment already exists for the order.
func CheckPaymentExists(orderID int) (bool, error) {
	var count int
	err := database.Pool.QueryRow(context.Background(), "SELECT COUNT(id) FROM payment WHERE order_id = $1", orderID).Scan(&count)
	return count > 0, err
}
