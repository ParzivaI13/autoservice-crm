package handlers

import (
	"log"
	"net/http"
	"strconv"

	"autoservice-crm/internal/models"
	"autoservice-crm/internal/repository"

	"github.com/gin-gonic/gin"
)

// GetServicesHandler returns the service catalog with pagination and search.
func GetServicesHandler(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "10"))
	search := c.Query("search")

	if page < 1 {
		page = 1
	}
	if size < 1 {
		size = 10
	}

	resp, err := repository.GetServiceCatalogPaginated(page, size, search)
	if err != nil {
		log.Printf("service catalog error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch service catalog"})
		return
	}
	c.JSON(http.StatusOK, resp)
}

// CreateServiceHandler adds a new service to the catalog.
func CreateServiceHandler(c *gin.Context) {
	var req models.CreateServiceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request data"})
		return
	}
	id, err := repository.CreateService(req.Name, req.Hours, req.Price)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create service"})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"id": id, "message": "Service created"})
}