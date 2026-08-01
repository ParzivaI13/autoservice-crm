package handlers

import (
	"net/http"
	"strconv"

	"autoservice-crm/internal/repository"

	"github.com/gin-gonic/gin"
)

// GetDashboardHandler godoc
// @Summary      Get dashboard metrics
// @Description  Returns aggregated business metrics, revenue, active orders, and mechanic stats.
// @Tags         Dashboard
// @Security     BearerAuth
// @Produce      json
// @Param        startDate query string false "Filter start date (YYYY-MM-DD)"
// @Param        endDate   query string false "Filter end date (YYYY-MM-DD)"
// @Success      200 {object} models.DashboardMetrics
// @Failure      500 {object} map[string]string "Internal server error"
// @Router       /dashboard [get]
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

// GetAuditLogsHandler godoc
// @Summary      List audit logs
// @Description  Returns paginated table audit log entries.
// @Tags         Dashboard
// @Security     BearerAuth
// @Produce      json
// @Param        page   query int    false "Page number" default(1)
// @Param        size   query int    false "Page size"   default(20)
// @Param        search query string false "Filter by table, action, or user"
// @Success      200 {object} models.PaginatedResponse
// @Failure      500 {object} map[string]string "Internal server error"
// @Router       /audit-logs [get]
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