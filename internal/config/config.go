package config

import "os"

type Config struct {
	JWTSecret  string
	DBPath     string
	ServerAddr string
	AdminUser  string
	AdminPass  string
}

func Load() *Config {
	cfg := &Config{
		JWTSecret:  getEnv("JWT_SECRET", "change-me-in-production-secret-key-32chars"),
		DBPath:     getEnv("DB_PATH", "./authserver.db"),
		ServerAddr: getEnv("SERVER_ADDR", ":8080"),
		AdminUser:  getEnv("ADMIN_USER", "admin"),
		AdminPass:  getEnv("ADMIN_PASS", "admin123"),
	}
	return cfg
}

func getEnv(key, defaultVal string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return defaultVal
}
