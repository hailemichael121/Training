package config

import "os"

type Config struct {
	// Server configuration
	Port string // HTTP port the server listens on (e.g., "8080")

	// Database configuration
	DBHost     string
	DBPort     string
	DBName     string
	DBUser     string
	DBPassword string

	// Asterisk ARI (Asterisk REST Interface) configuration
	// ARI is the API that allows external applications to control Asterisk
	AsteriskURL      string
	AsteriskUser     string
	AsteriskPassword string
	AsteriskApp      string
}

// Config instance populated from environment variables.
func LoadConfig() Config {
	return Config{
		Port:             getEnv("PORT", "8080"),
		DBHost:           getEnv("DB_HOST", "localhost"),
		DBPort:           getEnv("DB_PORT", "5432"),
		DBName:           getEnv("DB_NAME", "call_otp_db"),
		DBUser:           getEnv("DB_USER", "postgres"),
		DBPassword:       getEnv("DB_PASSWORD", "1234567890"),
		AsteriskURL:      getEnv("ASTERISK_URL", "http://localhost:8089/ari"),
		AsteriskUser:     getEnv("ASTERISK_USER", "admin"),
		AsteriskPassword: getEnv("ASTERISK_PASSWORD", "asterisk123"),
		AsteriskApp:      getEnv("ASTERISK_APP", "telecom-engine"),
	}
}
func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}
