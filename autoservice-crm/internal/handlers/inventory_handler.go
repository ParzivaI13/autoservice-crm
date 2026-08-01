package handlers

import (
	"log"
	"net/http"
	"strconv"

	"autoservice-crm/internal/models"
	"autoservice-crm/internal/repository"

	"github.com/gin-gonic/gin"
)

// GetInventoryHandler returns inventory items with pagination and search.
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

// RegisterArrivalHandler records a new stock arrival.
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