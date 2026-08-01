package handlers

import (
	"net/http"

	"autoservice-crm/internal/models"
	"autoservice-crm/internal/repository"

	"github.com/gin-gonic/gin"
)

// CreateCarHandler godoc
// @Summary      Create car
// @Description  Creates a new car associated with a client.
// @Tags         Cars
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        request body models.CreateCarRequest true "Car Details"
// @Success      201 {object} map[string]interface{} "Car created with ID"
// @Failure      400 {object} map[string]string "Invalid input or missing fields"
// @Failure      500 {object} map[string]string "Internal server error"
// @Router       /cars [post]
func CreateCarHandler(c *gin.Context) {
	var req models.CreateCarRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request data"})
		return
	}

	if req.ClientID == 0 || req.Brand == "" || req.Model == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Required fields missing"})
		return
	}

	id, err := repository.CreateCar(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create car"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"id": id, "message": "Car created"})
}
