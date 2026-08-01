package handlers

import (
	"fmt"
	"math"
	"net/http"
	"strconv"

	"autoservice-crm/internal/config"
	"autoservice-crm/internal/repository"

	"github.com/gin-gonic/gin"
	"github.com/stripe/stripe-go/v81"
	"github.com/stripe/stripe-go/v81/checkout/session"
)

// PayWithCash godoc
// @Summary      Process cash payment
// @Description  Records a cash payment for an order and marks the order status as completed.
// @Tags         Payments
// @Security     BearerAuth
// @Produce      json
// @Param        id path int true "Order ID"
// @Success      200 {object} map[string]string "Payment successful"
// @Failure      400 {object} map[string]string "Invalid ID or already paid"
// @Failure      404 {object} map[string]string "Order not found"
// @Failure      500 {object} map[string]string "Internal server error"
// @Router       /orders/{id}/pay/cash [post]
func PayWithCash(c *gin.Context) {
	orderIDStr := c.Param("id")
	orderID, err := strconv.Atoi(orderIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid order ID"})
		return
	}

	exists, err := repository.CheckPaymentExists(orderID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to check payment status"})
		return
	}
	if exists {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Order already paid"})
		return
	}

	order, err := repository.GetOrderById(orderID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Order not found"})
		return
	}

	if err = repository.CreatePayment(orderID, order.TotalAmount, "Cash"); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to process payment"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Payment successful"})
}

// CreateStripeCheckout godoc
// @Summary      Create Stripe Checkout session
// @Description  Generates a Stripe Checkout session URL for card payment.
// @Tags         Payments
// @Security     BearerAuth
// @Produce      json
// @Param        id path int true "Order ID"
// @Success      200 {object} map[string]string "Returns Checkout session URL"
// @Failure      400 {object} map[string]string "Invalid ID or already paid"
// @Failure      404 {object} map[string]string "Order not found"
// @Failure      500 {object} map[string]string "Failed to create Stripe session"
// @Router       /orders/{id}/pay/stripe [post]
func CreateStripeCheckout(c *gin.Context) {
	orderIDStr := c.Param("id")
	orderID, err := strconv.Atoi(orderIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid order ID"})
		return
	}

	exists, err := repository.CheckPaymentExists(orderID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to check payment status"})
		return
	}
	if exists {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Order already paid"})
		return
	}

	order, err := repository.GetOrderById(orderID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Order not found"})
		return
	}

	amountCents := int64(math.Round(order.TotalAmount * 100))

	stripe.Key = config.StripeSecretKey()

	domain := config.GetEnv("FRONTEND_URL", "http://localhost:5173")
	params := &stripe.CheckoutSessionParams{
		PaymentMethodTypes: stripe.StringSlice([]string{"card"}),
		LineItems: []*stripe.CheckoutSessionLineItemParams{
			{
				PriceData: &stripe.CheckoutSessionLineItemPriceDataParams{
					Currency: stripe.String("uah"),
					ProductData: &stripe.CheckoutSessionLineItemPriceDataProductDataParams{
						Name: stripe.String(fmt.Sprintf("Order SO-%04d", orderID)),
					},
					UnitAmount: stripe.Int64(amountCents),
				},
				Quantity: stripe.Int64(1),
			},
		},
		Mode:              stripe.String(string(stripe.CheckoutSessionModePayment)),
		SuccessURL:        stripe.String(domain + "/orders/view/" + orderIDStr + "?session_id={CHECKOUT_SESSION_ID}"),
		CancelURL:         stripe.String(domain + "/orders/view/" + orderIDStr),
		ClientReferenceID: stripe.String(orderIDStr),
	}

	s, err := session.New(params)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create Stripe session: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"url": s.URL})
}

// VerifyStripePayment godoc
// @Summary      Verify Stripe payment
// @Description  Verifies Stripe checkout session status and marks order as paid if successful.
// @Tags         Payments
// @Security     BearerAuth
// @Produce      json
// @Param        id         path  int    true "Order ID"
// @Param        session_id query string true "Stripe Checkout Session ID"
// @Success      200 {object} map[string]string "Payment confirmed"
// @Failure      400 {object} map[string]string "Invalid params or payment not completed"
// @Failure      500 {object} map[string]string "Failed to verify session"
// @Router       /orders/{id}/pay/verify-stripe [post]
func VerifyStripePayment(c *gin.Context) {
	orderIDStr := c.Param("id")
	orderID, err := strconv.Atoi(orderIDStr)
	sessionID := c.Query("session_id")

	if err != nil || sessionID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid parameters"})
		return
	}

	stripe.Key = config.StripeSecretKey()
	s, err := session.Get(sessionID, nil)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to verify Stripe session"})
		return
	}

	if s.PaymentStatus == stripe.CheckoutSessionPaymentStatusPaid {
		exists, _ := repository.CheckPaymentExists(orderID)
		if !exists {
			order, _ := repository.GetOrderById(orderID)
			_ = repository.CreatePayment(orderID, order.TotalAmount, "Stripe")
		}
		c.JSON(http.StatusOK, gin.H{"message": "Payment confirmed"})
	} else {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Payment not completed"})
	}
}
