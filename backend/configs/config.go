package configs

import (
	"log"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	AppEnv               string
	ServerPort           string
	FrontendOrigin       string
	DBHost               string
	DBPort               string
	DBUser               string
	DBPassword           string
	DBName               string
	JWTSecret            string
	InitialAdminName     string
	InitialAdminEmail    string
	InitialAdminPassword string
}

func LoadConfig() *Config {
	err := godotenv.Load()
	if err != nil {
		log.Println("Warning: .env file not found. Using system environment variables.")
	}

	cfg := &Config{
		AppEnv:               getEnv("APP_ENV", "development"),
		ServerPort:           getEnv("SERVER_PORT", "8080"),
		FrontendOrigin:       getEnv("FRONTEND_ORIGIN", "http://localhost:5173"),
		DBHost:               getEnv("DB_HOST", "localhost"),
		DBPort:               getEnv("DB_PORT", "3306"),
		DBUser:               getEnv("DB_USER", "root"),
		DBPassword:           getEnv("DB_PASSWORD", ""),
		DBName:               getEnv("DB_NAME", "aeb_bond_management"),
		JWTSecret:            strings.TrimSpace(os.Getenv("JWT_SECRET")),
		InitialAdminName:     getEnv("INITIAL_ADMIN_NAME", "System Master Admin"),
		InitialAdminEmail:    strings.TrimSpace(os.Getenv("INITIAL_ADMIN_EMAIL")),
		InitialAdminPassword: os.Getenv("INITIAL_ADMIN_PASSWORD"),
	}

	if len(cfg.JWTSecret) < 32 {
		log.Fatal("FATAL: JWT_SECRET must be set in .env and be at least 32 characters long")
	}
	if cfg.InitialAdminEmail == "" {
		log.Fatal("FATAL: INITIAL_ADMIN_EMAIL must be set in .env")
	}
	if len(cfg.InitialAdminPassword) < 10 {
		log.Fatal("FATAL: INITIAL_ADMIN_PASSWORD must be set in .env and be at least 10 characters long")
	}

	return cfg
}

func getEnv(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}
