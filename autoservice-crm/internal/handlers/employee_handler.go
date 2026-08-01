package handlers

import (
	"net/http"

	"autoservice-crm/internal/repository"

	"github.com/gin-gonic/gin"
)

// GetEmployeesHandler returns all active employees.
func GetEmployeesHandler(c *gin.Context) {
	employees, err := repository.GetAllEmployees()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch employees"})
		return
	}
	c.JSON(http.StatusOK, employees)
}
