package config

import "os"

type Config struct {
	Port             string
	AsteriskURL      string
	AsteriskUser     string
	AsteriskPassword string
	AsteriskApp      string
	DBHost           string
	DBPort           string
	DBUser           string
	DBPassword       string
	DBName           string
}

func Load() Config {
	return Config{
		Port:             getEnv("PORT", "8080"),
		AsteriskURL:      getEnv("ASTERISK_URL", "http://localhost:8088/ari"),
		AsteriskUser:     getEnv("ASTERISK_USER", "admin"),
		AsteriskPassword: getEnv("ASTERISK_PASSWORD", "asterisk123"),
		AsteriskApp:      getEnv("ASTERISK_APP", "telecom-engine"),
		DBHost:           getEnv("DB_HOST", "postgres"),
		DBPort:           getEnv("DB_PORT", "5432"),
		DBUser:           getEnv("DB_USER", "postgres"),
		DBPassword:       getEnv("DB_PASSWORD", "postgres123"),
		DBName:           getEnv("DB_NAME", "telecom_db"),
	}
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}
