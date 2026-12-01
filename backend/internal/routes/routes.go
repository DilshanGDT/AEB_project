package routes

import (
	"database/sql"

	"github.com/gin-gonic/gin"

	"aeb-project/backend/configs"
	"aeb-project/backend/internal/handlers"
	"aeb-project/backend/internal/middleware"
	"aeb-project/backend/internal/models"
)

func SetupRoutes(router *gin.Engine, db *sql.DB, cfg *configs.Config) {
	router.Use(middleware.SecurityHeadersAndCORS(cfg))
	router.Use(middleware.MaxBodySize(2 << 20)) // 2 MB max payload

	healthHandler := handlers.NewHealthHandler(db)
	authHandler := handlers.NewAuthHandler(db, cfg)
	userHandler := handlers.NewUserHandler(db)
	settingsHandler := handlers.NewSettingsHandler(db)

	api := router.Group("/api")
	{
		// Public endpoints
		api.GET("/health", healthHandler.Check)
		api.POST("/auth/login", authHandler.Login)

		// Protected endpoints (all authenticated staff)
		protected := api.Group("")
		protected.Use(middleware.RequireAuth(db, cfg))
		{
			protected.POST("/auth/logout", authHandler.Logout)
			protected.GET("/auth/me", authHandler.Me)
			protected.PUT("/auth/password", authHandler.ChangePassword)
			protected.GET("/settings/interest-rates", settingsHandler.ListInterestRates)

			// MASTER_ADMIN only: Staff account provisioning
			masterOnly := protected.Group("")
			masterOnly.Use(middleware.RequireRoles(models.RoleMasterAdmin))
			{
				masterOnly.GET("/users", userHandler.ListUsers)
				masterOnly.POST("/users", userHandler.CreateUser)
				masterOnly.PATCH("/users/:id", userHandler.UpdateUser)

				masterOnly.POST("/settings/interest-rates", settingsHandler.CreateInterestRate)
				masterOnly.PUT("/settings/interest-rates/:year", settingsHandler.UpdateInterestRate)
				masterOnly.POST("/interest/recalculate-all", settingsHandler.RecalculateAllInterest)
			}
		}
	}
}
