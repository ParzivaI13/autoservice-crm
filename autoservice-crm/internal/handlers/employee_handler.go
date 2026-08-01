package handlers

import (
	"net/http"

	"autoservice-crm/internal/repository"

	"github.com/gin-gonic/gin"
)

// GetEmployeesHandler godoc
// @Summary      List employees
// @Description  Returns a list of all active employees.
// @Tags         Employees
// @Security     BearerAuth
// @Produce      json
// @Success      200 {array} models.Employee
// @Failure      500 {object} map[string]string "Internal server error"
// @Router       /employees [get]
func GetEmployeesHandler(c *gin.Context) {
	employees, err := repository.GetAllEmployees()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch employees"})
		return
	}
	c.JSON(http.StatusOK, employees)
}
