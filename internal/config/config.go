package config

import (
	"log"
	"os"

	"github.com/go-playground/validator/v10"
)

type Config struct {
	DatabaseURL string `validate:"required"`
	Port        string `validate:"required"`
	JwtSecret   string `validate:"required"`
}

var validate = validator.New()

func Load() Config {
	config := Config{
		DatabaseURL: os.Getenv("DATABASE_URL"),
		Port:        os.Getenv("PORT"),
		JwtSecret:   os.Getenv("JWT_SECRET"),
	}

	if err := validate.Struct(config); err != nil {
		log.Fatalln(err.Error())
	}

	return config
}
