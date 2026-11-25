package config

import (
	"log"
	"os"

	"github.com/waynesouto/time-entry-api/internal/shared/validation"
)

type Config struct {
	DatabaseURL string `validate:"required"`
	Port        string `validate:"required"`
	JWTSecret   string `validate:"required"`
}

func Load() Config {
	config := Config{
		DatabaseURL: os.Getenv("DATABASE_URL"),
		Port:        os.Getenv("PORT"),
		JWTSecret:   os.Getenv("JWT_SECRET"),
	}

	if err := validation.Validate.Struct(config); err != nil {
		log.Fatalln(err.Error())
	}

	return config
}
