package handlers

import (
	"log"
	"net/http"
	"strconv"

	"autoservice-crm/internal/models"
	"autoservice-crm/internal/repository"

	"github.com/gin-gonic/gin"
)

// GetOrdersHandler godoc
// @Summary      List orders
// @Description  Returns paginated list of work orders with filtering and sorting.
// @Tags         Orders
// @Security     BearerAuth
// @Produce      json
// @Param        page      query int    false "Page number"             default(1)
// @Param        size      query int    false "Page size"               default(20)
// @Param        search    query string false "Search query"
// @Param        status    query string false "Status filter"           default(Усі)
// @Param        startDate query string false "Start date (YYYY-MM-DD)"
// @Param        endDate   query string false "End date (YYYY-MM-DD)"
// @Param        sortBy    query string false "Sort field (id, total_amount, status, client)"
// @Param        sortOrder query string false "Sort direction (asc, desc)"
// @Success      200 {object} models.PaginatedResponse
// @Failure      500 {object} map[string]string "Internal server error"
// @Router       /orders [get]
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

// CreateOrderHandler godoc
// @Summary      Create order
// @Description  Creates a new work order with services and parts.
// @Tags         Orders
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        request body models.CreateOrderRequest true "Order Details"
// @Success      201 {object} map[string]interface{} "Order created with ID"
// @Failure      400 {object} map[string]string "Invalid request data"
// @Failure      500 {object} map[string]string "Internal server error"
// @Router       /orders [post]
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

// GetOrderByIdHandler godoc
// @Summary      Get order details
// @Description  Returns complete information for a specific work order.
// @Tags         Orders
// @Security     BearerAuth
// @Produce      json
// @Param        id path int true "Order ID"
// @Success      200 {object} models.OrderDetail
// @Failure      400 {object} map[string]string "Invalid ID"
// @Failure      404 {object} map[string]string "Order not found"
// @Router       /orders/{id} [get]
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

// UpdateOrderHandler godoc
// @Summary      Update order
// @Description  Updates an existing order's status, services, and parts.
// @Tags         Orders
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        id      path int                       true "Order ID"
// @Param        request body models.CreateOrderRequest true "Updated Order Details"
// @Success      200 {object} map[string]string "Order updated"
// @Failure      400 {object} map[string]string "Invalid input or ID"
// @Failure      500 {object} map[string]string "Internal server error"
// @Router       /orders/{id} [put]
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

// GetCarHistoryHandler godoc
// @Summary      Get car order history
// @Description  Returns order history for a specific car.
// @Tags         Cars
// @Security     BearerAuth
// @Produce      json
// @Param        id path int true "Car ID"
// @Success      200 {array} models.OrderListItem
// @Failure      400 {object} map[string]string "Invalid car ID"
// @Failure      500 {object} map[string]string "Internal server error"
// @Router       /cars/{id}/history [get]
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