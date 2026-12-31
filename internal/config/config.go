package config

import "os"

type Config struct {
	DatabaseURL    string
	Port           string
	IsProd         bool
	GoogleClientID string
}

func Load() Config {
	isProd := os.Getenv("ENV") == "production"

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" && !isProd {
		dbURL = "postgres://postgres:postgres@db:5432/apirest?sslmode=disable"
	}

	return Config{
		DatabaseURL:    dbURL,
		Port:           port,
		IsProd:         isProd,
		GoogleClientID: os.Getenv("GOOGLE_CLIENT_ID"),
	}
}
