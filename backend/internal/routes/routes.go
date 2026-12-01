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
	violatorHandler := handlers.NewViolatorHandler(db)
	paymentHandler := handlers.NewPaymentHandler(db)
	upfHandler := handlers.NewUPFHandler(db)
	auditHandler := handlers.NewAuditHandler(db)
	reportHandler := handlers.NewReportHandler(db, violatorHandler)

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

			// Bond Violators, Payments, UPF & Interest Ledgers (Read-Only)
			protected.GET("/violators", violatorHandler.ListViolators)
			protected.GET("/violators/filter-options", violatorHandler.GetFilterOptions)
			protected.GET("/violators/:upfNumber", violatorHandler.GetViolator)
			protected.GET("/violators/:upfNumber/payment-sheet/pdf", reportHandler.ExportIndividualPaymentSheetPDF)
			protected.GET("/violators/:upfNumber/interest-ledger", violatorHandler.GetInterestLedger)
			protected.GET("/violators/:upfNumber/payments", paymentHandler.GetPayments)
			protected.GET("/violators/:upfNumber/upf-applications", upfHandler.ListUPFApplications)

			// Dashboard Analytics, Statutory Reports 1-7 & Exports (Read-Only)
			protected.GET("/dashboard/overview", reportHandler.GetDashboardOverview)
			protected.GET("/reports/:reportId", reportHandler.GetReportTable)
			protected.GET("/reports/:reportId/export/pdf", reportHandler.ExportReportPDF)
			protected.GET("/reports/:reportId/export/xlsx", reportHandler.ExportReportXLSX)

			// Audit Logs (Read-Only)
			protected.GET("/audit-logs", auditHandler.ListAuditLogs)

			// Operational CRUD Administrators (excludes BURSAR)
			crudAdmin := protected.Group("")
			crudAdmin.Use(middleware.RequireRoles(
				models.RoleMasterAdmin,
				models.RoleAEDHandler,
				models.RoleDeputyRegistrar,
				models.RoleAssistantRegistrar,
			))
			{
				crudAdmin.POST("/violators", violatorHandler.CreateViolator)
				crudAdmin.PUT("/violators/:upfNumber", violatorHandler.UpdateViolator)
				crudAdmin.DELETE("/violators/:upfNumber", violatorHandler.DeleteViolator)
				crudAdmin.POST("/violators/:upfNumber/transfer-to-old", violatorHandler.TransferToOld)
				crudAdmin.POST("/violators/:upfNumber/recalculate-interest", violatorHandler.RecalculateSingleInterest)

				crudAdmin.POST("/violators/:upfNumber/payments", paymentHandler.CreatePayment)
				crudAdmin.PUT("/violators/:upfNumber/payments/:paymentId", paymentHandler.UpdatePayment)
				crudAdmin.DELETE("/violators/:upfNumber/payments/:paymentId", paymentHandler.DeletePayment)

				crudAdmin.POST("/violators/:upfNumber/upf-applications", upfHandler.CreateUPFApplication)
				crudAdmin.PATCH("/upf-applications/:id/settle", upfHandler.SettleUPFApplication)
			}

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
