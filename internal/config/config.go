package config

import (
	"log"
	"os"
	"strconv"
)

type Config struct {
	Email    string
	Password string
	Headless bool
}

func Load() Config {
	headless, _ := strconv.ParseBool(getEnv("HEADLESS_MODE", "false"))

	cfg := Config{
		Email:    os.Getenv("LINKEDIN_EMAIL"),
		Password: os.Getenv("LINKEDIN_PASSWORD"),
		Headless: headless,
	}

	if cfg.Email == "" || cfg.Password == "" {
		log.Fatal("LINKEDIN_EMAIL or LINKEDIN_PASSWORD missing")
	}

	return cfg
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
