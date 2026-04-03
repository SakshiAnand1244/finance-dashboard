package handlers

import (
	"finance-dashboard/internal/utils"
	"finance-dashboard/pkg/database"
	pkgRedis "finance-dashboard/pkg/redis"

	"github.com/gin-gonic/gin"
)

type HealthHandler struct {
	db          *database.DB
	redisClient *pkgRedis.Client
}

func NewHealthHandler(db *database.DB, redisClient *pkgRedis.Client) *HealthHandler {
	return &HealthHandler{db: db, redisClient: redisClient}
}

func (h *HealthHandler) HealthCheck(c *gin.Context) {
	utils.OK(c, "Service is healthy", gin.H{"status": "ok"})
}

func (h *HealthHandler) ReadinessCheck(c *gin.Context) {
	checks := map[string]bool{
		"mongodb": h.db.IsHealthy(c.Request.Context()),
		"redis":   h.redisClient.IsHealthy(c.Request.Context()),
	}

	healthy := true
	for _, ok := range checks {
		if !ok {
			healthy = false
			break
		}
	}

	if !healthy {
		utils.ErrorResponse(c, 503, "SERVICE_UNAVAILABLE", "One or more dependencies are unhealthy")
		return
	}

	utils.OK(c, "All dependencies are healthy", gin.H{"checks": checks})
}
