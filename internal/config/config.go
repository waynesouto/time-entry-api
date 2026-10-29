package config

import (
	"log"
	"os"

	"github.com/waynesouto/chronos/internal/shared/validation"
)

type Config struct {
	DatabaseURL string `validate:"required"`
	Port        string `validate:"required"`
	JwtSecret   string `validate:"required"`
}

func Load() Config {
	config := Config{
		DatabaseURL: os.Getenv("DATABASE_URL"),
		Port:        os.Getenv("PORT"),
		JwtSecret:   os.Getenv("JWT_SECRET"),
	}

	if err := validation.Validate.Struct(config); err != nil {
		log.Fatalln(err.Error())
	}

	return config
}
