package config

import (
	"os"
)

type Config struct {
	DatabaseURL string
	Port        string
	JwtSecret   string
}

func Load() Config {
	return Config{
		DatabaseURL: os.Getenv("DATABASE_URL"),
		Port:        os.Getenv("PORT"),
		JwtSecret:   os.Getenv("JWT_SECRET"),
	}
}

func (c Config) HTTPAddr() string {
	if c.Port == "" {
		return ":8080"
	}
	return c.Port
}
