package handlers

import (
	"net/http"
	"strconv"

	"autoservice-crm/internal/repository"

	"github.com/gin-gonic/gin"
)

// GetDashboardHandler returns aggregated dashboard metrics.
func GetDashboardHandler(c *gin.Context) {
	startDate := c.Query("startDate")
	endDate := c.Query("endDate")

	metrics, err := repository.GetDashboardMetrics(startDate, endDate)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate dashboard stats"})
		return
	}

	c.JSON(http.StatusOK, metrics)
}

// GetAuditLogsHandler returns paginated audit log entries.
func GetAuditLogsHandler(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "20"))
	search := c.Query("search")

	if page < 1 {
		page = 1
	}
	if size < 1 {
		size = 20
	}

	resp, err := repository.GetAuditLogsPaginated(page, size, search)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch audit logs"})
		return
	}

	c.JSON(http.StatusOK, resp)
}