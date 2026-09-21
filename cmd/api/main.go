package main

import (
	"log"

	"github.com/joho/godotenv"
	"github.com/waynesouto/chronos/internal/config"
	"github.com/waynesouto/chronos/internal/httpserver"
	"github.com/waynesouto/chronos/internal/platform/database"
	httptransport "github.com/waynesouto/chronos/internal/transport/http"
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

	r := httptransport.NewRouter(db, cfg)
	server := httpserver.New(r, cfg.HTTPAddr())

	if err := server.Run(); err != nil {
		log.Fatalf("failed to start application: %v", err)
	}
}
