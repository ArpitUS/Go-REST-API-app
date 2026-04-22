package config

import "os"

// Config holds application configuration
type Config struct {
	MongoURI string
	DBName   string
	Port     string
}

// Load reads config from environment variables with sensible defaults
func Load() *Config {
	return &Config{
		MongoURI: getEnv("MONGO_URI", "mongodb://localhost:27017"),
		DBName:   getEnv("DB_NAME", "productsdb"),
		Port:     getEnv("PORT", "8080"),
	}
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}
