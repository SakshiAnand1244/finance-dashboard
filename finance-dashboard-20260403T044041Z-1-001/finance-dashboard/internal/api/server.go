package api

import (
	"finance-dashboard/internal/api/handlers"
	"finance-dashboard/internal/api/middleware"
	"finance-dashboard/internal/config"
	"finance-dashboard/internal/repositories"
	"finance-dashboard/internal/services"
	"finance-dashboard/internal/utils/constants"
	"finance-dashboard/internal/utils/validator"
	"finance-dashboard/pkg/database"
	pkgRedis "finance-dashboard/pkg/redis"

	"github.com/gin-gonic/gin"
)

type Server struct {
	config      *config.Config
	db          *database.DB
	redisClient *pkgRedis.Client
	router      *gin.Engine
}

func NewServer(cfg *config.Config, db *database.DB, redisClient *pkgRedis.Client) *Server {
	server := &Server{
		config:      cfg,
		db:          db,
		redisClient: redisClient,
	}
	server.setupRouter()
	return server
}

func (s *Server) Router() *gin.Engine {
	return s.router
}

func (s *Server) setupRouter() {
	if s.config.Environment == "production" {
		gin.SetMode(gin.ReleaseMode)
	} else {
		gin.SetMode(gin.DebugMode)
	}

	s.router = gin.New()

	validator.InitValidator()

	// Global middleware
	s.router.Use(gin.Recovery())
	s.router.Use(middleware.RequestIDMiddleware())
	s.router.Use(middleware.RequestLoggerMiddleware())
	s.router.Use(middleware.SecurityHeaders())
	s.router.Use(middleware.CORSMiddleware())
	s.router.Use(middleware.TimeoutMiddleware())

	// Rate limiter (uses cache provider initialized in main.go)
	rateLimiter := middleware.NewRateLimiter(s.config.RateLimitRequests, s.config.RateLimitWindow)

	// Repositories
	userRepo := repositories.NewUserRepositoryImpl(s.db)
	recordRepo := repositories.NewRecordRepositoryImpl(s.db)
	tokenRepo := repositories.NewTokenRepositoryImpl(s.db)

	// Services
	authService := services.NewAuthService(userRepo, tokenRepo, s.config)
	userService := services.NewUserService(userRepo, authService)
	dashboardService := services.NewDashboardService(recordRepo, s.config)
	recordService := services.NewRecordService(recordRepo, dashboardService)

	// Handlers
	authHandler := handlers.NewAuthHandler(authService)
	userHandler := handlers.NewUserHandler(userService)
	recordHandler := handlers.NewRecordHandler(recordService)
	dashboardHandler := handlers.NewDashboardHandler(dashboardService)
	healthHandler := handlers.NewHealthHandler(s.db, s.redisClient)

	// Health check (public)
	s.router.GET("/public/health", healthHandler.HealthCheck)
	s.router.GET("/public/health/ready", healthHandler.ReadinessCheck)

	// Auth routes (public)
	auth := s.router.Group("/api/v1/auth")
	auth.Use(rateLimiter.Middleware())
	{
		auth.POST("/register", authHandler.Register)
		auth.POST("/login", authHandler.Login)
		auth.POST("/refresh", authHandler.RefreshToken)
		auth.POST("/logout", authHandler.Logout)
	}

	// Protected routes
	v1 := s.router.Group("/api/v1")
	v1.Use(middleware.AuthMiddleware(authService))
	v1.Use(rateLimiter.Middleware())
	{
		// Password change (any authenticated user)
		v1.POST("/auth/change-password", authHandler.ChangePassword)

		// User management (admin only, except get self)
		users := v1.Group("/users")
		{
			users.GET("", middleware.RequireRole(constants.RoleAdmin), userHandler.ListUsers)
			users.POST("", middleware.RequireRole(constants.RoleAdmin), userHandler.CreateUser)
			users.GET("/:id", middleware.RequireAdminOrSelf(), userHandler.GetUser)
			users.PUT("/:id", middleware.RequireAdminOrSelf(), userHandler.UpdateUser)
			users.PATCH("/:id/status", middleware.RequireRole(constants.RoleAdmin), userHandler.UpdateUserStatus)
			users.PATCH("/:id/role", middleware.RequireRole(constants.RoleAdmin), userHandler.UpdateUserRole)
		}

		// Financial records
		records := v1.Group("/records")
		{
			records.POST("", middleware.RequireRole(constants.RoleAdmin), recordHandler.CreateRecord)
			records.GET("", middleware.RequireRole(constants.RoleAnalyst, constants.RoleAdmin), recordHandler.ListRecords)
			records.GET("/:id", middleware.RequireRole(constants.RoleAnalyst, constants.RoleAdmin), recordHandler.GetRecord)
			records.PUT("/:id", middleware.RequireRole(constants.RoleAdmin), recordHandler.UpdateRecord)
			records.DELETE("/:id", middleware.RequireRole(constants.RoleAdmin), recordHandler.DeleteRecord)
		}

		// Dashboard
		dashboard := v1.Group("/dashboard")
		{
			dashboard.GET("/summary", dashboardHandler.GetSummary)
			dashboard.GET("/trends", middleware.RequireRole(constants.RoleAnalyst, constants.RoleAdmin), dashboardHandler.GetTrends)
			dashboard.GET("/category", middleware.RequireRole(constants.RoleAnalyst, constants.RoleAdmin), dashboardHandler.GetCategorySummary)
			dashboard.GET("/recent", dashboardHandler.GetRecentActivity)
		}
	}
}
