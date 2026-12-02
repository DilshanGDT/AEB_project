package main

import (
	"log"

	"github.com/gin-gonic/gin"

	"aeb-project/backend/configs"
	"aeb-project/backend/internal/database"
	"aeb-project/backend/internal/routes"
)

func main() {

	// Load configuration
	cfg := configs.LoadConfig()

	if cfg.AppEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	// Connect to MySQL
	db := database.ConnectDB(cfg)
	defer db.Close()

	// Run schema migrations and seed initial records
	database.RunMigrationsAndSeed(db, cfg)

	// Initialize Gin
	router := gin.Default()
	_ = router.SetTrustedProxies(nil)

	// Configure routes
	routes.SetupRoutes(router, db, cfg)

	// Start HTTP server
	log.Println("AEB Bond Management Backend Started")
	log.Printf("Server running at http://localhost:%s\n", cfg.ServerPort)

	if err := router.Run(":" + cfg.ServerPort); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
