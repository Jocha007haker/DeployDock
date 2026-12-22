package config

import "os"

type Config struct {
	Port          string
	DatabaseURL   string
	AllowedOrigin string
	JWTSecret     string
	Environment   string
	BackupDir     string
}

func Load() Config {
	return Config{
		Port:          getEnv("PORT", "8080"),
		DatabaseURL:   getEnv("DATABASE_URL", ""),
		AllowedOrigin: getEnv("CORS_ALLOWED_ORIGIN", "http://localhost:4200"),
		JWTSecret:     getEnv("JWT_SECRET", "deploydock-dev-secret-change-in-production"),
		Environment:   getEnv("APP_ENV", "development"),
		BackupDir:     getEnv("BACKUP_DIR", "./backups"),
	}
}

func getEnv(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}
