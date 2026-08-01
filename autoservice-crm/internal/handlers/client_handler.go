package handlers

import (
	"net/http"
	"strconv"

	"autoservice-crm/internal/models"
	"autoservice-crm/internal/repository"

	"github.com/gin-gonic/gin"
)

// GetClientsHandler godoc
// @Summary      List clients
// @Description  Returns paginated list of clients with their cars.
// @Tags         Clients
// @Security     BearerAuth
// @Produce      json
// @Param        page   query int    false "Page number" default(1)
// @Param        size   query int    false "Page size"   default(20)
// @Param        search query string false "Search query by name or phone"
// @Success      200 {object} models.PaginatedResponse
// @Failure      500 {object} map[string]string "Internal server error"
// @Router       /clients [get]
func GetClientsHandler(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "20"))
	search := c.Query("search")

	if page < 1 {
		page = 1
	}
	if size < 1 {
		size = 20
	}

	resp, err := repository.GetClientsPaginated(page, size, search)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch clients"})
		return
	}
	c.JSON(http.StatusOK, resp)
}

// CreateClientHandler godoc
// @Summary      Create client
// @Description  Creates a new client record.
// @Tags         Clients
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        request body models.CreateClientRequest true "Client Details"
// @Success      201 {object} map[string]interface{} "Client created with ID"
// @Failure      400 {object} map[string]string "Invalid input"
// @Failure      500 {object} map[string]string "Internal server error"
// @Router       /clients [post]
func CreateClientHandler(c *gin.Context) {
	var req models.CreateClientRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request data"})
		return
	}

	id, err := repository.CreateClient(req.FullName, req.Phone)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create client"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"id": id, "message": "Client created"})
}

// UpdateClientHandler godoc
// @Summary      Update client
// @Description  Updates an existing client's details.
// @Tags         Clients
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        id      path int                       true "Client ID"
// @Param        request body models.CreateClientRequest true "Updated Client Details"
// @Success      200 {object} map[string]string "Client updated"
// @Failure      400 {object} map[string]string "Invalid input or ID"
// @Failure      500 {object} map[string]string "Internal server error"
// @Router       /clients/{id} [put]
func UpdateClientHandler(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid client ID"})
		return
	}

	var req models.CreateClientRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request data"})
		return
	}

	if err = repository.UpdateClient(id, req.FullName, req.Phone); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update client"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Client updated"})
}