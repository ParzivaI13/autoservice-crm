package handlers

import (
	"log"
	"net/http"
	"strconv"

	"autoservice-crm/internal/models"
	"autoservice-crm/internal/repository"

	"github.com/gin-gonic/gin"
)

// GetOrdersHandler returns orders with pagination, filtering, and sorting.
func GetOrdersHandler(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "20"))
	search := c.Query("search")
	status := c.DefaultQuery("status", "Усі")
	start := c.Query("startDate")
	end := c.Query("endDate")
	sortBy := c.Query("sortBy")
	sortOrder := c.Query("sortOrder")

	if page < 1 {
		page = 1
	}
	if size < 1 {
		size = 20
	}

	resp, err := repository.GetOrdersPaginated(page, size, search, status, start, end, sortBy, sortOrder)
	if err != nil {
		log.Printf("orders error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch orders"})
		return
	}

	c.JSON(http.StatusOK, resp)
}

// CreateOrderHandler creates a new service order.
func CreateOrderHandler(c *gin.Context) {
	var req models.CreateOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request data"})
		return
	}

	if req.ManagerID == 0 {
		req.ManagerID = 1
	}

	id, err := repository.CreateOrder(req)
	if err != nil {
		log.Printf("create order error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create order"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"id": id, "message": "Order created"})
}

// GetOrderByIdHandler returns full details for a single order.
func GetOrderByIdHandler(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid order ID"})
		return
	}

	order, err := repository.GetOrderById(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Order not found"})
		return
	}
	c.JSON(http.StatusOK, order)
}

// UpdateOrderHandler updates an existing order.
func UpdateOrderHandler(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid order ID"})
		return
	}

	var req models.CreateOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request data"})
		return
	}

	err = repository.UpdateOrder(id, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update order"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Order updated"})
}

// GetCarHistoryHandler returns order history for a specific car.
func GetCarHistoryHandler(c *gin.Context) {
	carIdStr := c.Param("id")
	carID, err := strconv.Atoi(carIdStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid car ID"})
		return
	}

	orders, err := repository.GetOrdersByCarId(carID)
	if err != nil {
		log.Printf("car history error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch car history"})
		return
	}

	c.JSON(http.StatusOK, orders)
}