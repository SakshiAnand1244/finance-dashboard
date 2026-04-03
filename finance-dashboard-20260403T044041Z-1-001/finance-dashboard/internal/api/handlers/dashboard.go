package handlers

import (
	"finance-dashboard/internal/services"
	"finance-dashboard/internal/utils"

	"github.com/gin-gonic/gin"
)

type DashboardHandler struct {
	dashboardService *services.DashboardService
}

func NewDashboardHandler(dashboardService *services.DashboardService) *DashboardHandler {
	return &DashboardHandler{dashboardService: dashboardService}
}

func (h *DashboardHandler) GetSummary(c *gin.Context) {
	summary, appErr := h.dashboardService.GetSummary(c.Request.Context())
	if appErr != nil {
		utils.HandleErrorResponse(c, appErr)
		return
	}

	utils.OK(c, "Dashboard summary retrieved successfully", summary)
}

func (h *DashboardHandler) GetCategorySummary(c *gin.Context) {
	recordType := c.Query("type")

	categories, appErr := h.dashboardService.GetCategorySummary(c.Request.Context(), recordType)
	if appErr != nil {
		utils.HandleErrorResponse(c, appErr)
		return
	}

	utils.OK(c, "Category summary retrieved successfully", categories)
}

func (h *DashboardHandler) GetTrends(c *gin.Context) {
	trends, appErr := h.dashboardService.GetMonthlyTrends(c.Request.Context())
	if appErr != nil {
		utils.HandleErrorResponse(c, appErr)
		return
	}

	utils.OK(c, "Monthly trends retrieved successfully", trends)
}

func (h *DashboardHandler) GetRecentActivity(c *gin.Context) {
	activities, appErr := h.dashboardService.GetRecentActivity(c.Request.Context())
	if appErr != nil {
		utils.HandleErrorResponse(c, appErr)
		return
	}

	utils.OK(c, "Recent activity retrieved successfully", activities)
}
