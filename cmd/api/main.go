// @title Time Entry API
// @version 1.0
// @description REST API for project-based time tracking with JWT authentication and resource-scoped RBAC.
// @BasePath /v1
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Enter "Bearer" followed by a space and a valid JWT.
package main

import (
	"log"

	"github.com/joho/godotenv"
	"github.com/waynesouto/time-entry-api/internal/bootstrap"
	"github.com/waynesouto/time-entry-api/internal/config"
	"github.com/waynesouto/time-entry-api/internal/httpserver"
	"github.com/waynesouto/time-entry-api/internal/platform/database"
	httptransport "github.com/waynesouto/time-entry-api/internal/transport/http"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("no .env file found, using system env")
	}

	cfg := config.Load()
	if cfg.DatabaseURL == "" {
		log.Fatal("DATABASE_URL is required")
	}

	db, err := database.NewPostgres(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("failed to connect database: %v", err)
	}
	defer func() {
		if sqlDB, err := db.DB(); err == nil {
			_ = sqlDB.Close()
		}
	}()

	app := bootstrap.New(db, cfg)

	r := httptransport.NewRouter(app, cfg)
	server := httpserver.New(r, cfg.Port)

	if err := server.Run(); err != nil {
		log.Fatalf("failed to start application: %v", err)
	}
}
