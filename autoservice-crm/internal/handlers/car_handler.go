package handlers

import (
	"net/http"

	"autoservice-crm/internal/models"
	"autoservice-crm/internal/repository"

	"github.com/gin-gonic/gin"
)

// CreateCarHandler creates a new car for a client.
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
