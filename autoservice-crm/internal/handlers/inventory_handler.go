package handlers

import (
	"log"
	"net/http"
	"strconv"

	"autoservice-crm/internal/models"
	"autoservice-crm/internal/repository"

	"github.com/gin-gonic/gin"
)

// GetInventoryHandler godoc
// @Summary      List inventory
// @Description  Returns paginated list of stock inventory items.
// @Tags         Inventory
// @Security     BearerAuth
// @Produce      json
// @Param        page   query int    false "Page number" default(1)
// @Param        size   query int    false "Page size"   default(20)
// @Param        search query string false "Filter by article or name"
// @Success      200 {object} models.PaginatedResponse
// @Failure      500 {object} map[string]string "Internal server error"
// @Router       /inventory [get]
func GetInventoryHandler(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "20"))
	search := c.Query("search")

	if page < 1 {
		page = 1
	}
	if size < 1 {
		size = 20
	}

	resp, err := repository.GetInventoryPaginated(page, size, search)
	if err != nil {
		log.Printf("inventory error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch inventory"})
		return
	}

	c.JSON(http.StatusOK, resp)
}

// RegisterArrivalHandler godoc
// @Summary      Register stock arrival
// @Description  Registers a new batch of parts received in inventory.
// @Tags         Inventory
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        request body models.ArrivalRequest true "Stock Arrival Details"
// @Success      200 {object} map[string]string "Arrival registered"
// @Failure      400 {object} map[string]string "Invalid input"
// @Failure      500 {object} map[string]string "Internal server error"
// @Router       /inventory/arrival [post]
func RegisterArrivalHandler(c *gin.Context) {
	var req models.ArrivalRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request data"})
		return
	}
	err := repository.RegisterArrival(req.Article, req.Name, req.Quantity, req.CostPrice)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to register arrival"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Arrival registered"})
}