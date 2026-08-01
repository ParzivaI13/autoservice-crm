package handlers

import (
	"log"
	"net/http"
	"strconv"

	"autoservice-crm/internal/models"
	"autoservice-crm/internal/repository"

	"github.com/gin-gonic/gin"
)

// GetServicesHandler godoc
// @Summary      List services catalog
// @Description  Returns paginated list of catalog services.
// @Tags         Services
// @Security     BearerAuth
// @Produce      json
// @Param        page   query int    false "Page number" default(1)
// @Param        size   query int    false "Page size"   default(10)
// @Param        search query string false "Filter by service name"
// @Success      200 {object} models.PaginatedResponse
// @Failure      500 {object} map[string]string "Internal server error"
// @Router       /services [get]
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

// CreateServiceHandler godoc
// @Summary      Create service
// @Description  Adds a new service to the catalog.
// @Tags         Services
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        request body models.CreateServiceRequest true "Service Details"
// @Success      201 {object} map[string]interface{} "Service created with ID"
// @Failure      400 {object} map[string]string "Invalid request data"
// @Failure      500 {object} map[string]string "Internal server error"
// @Router       /services [post]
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