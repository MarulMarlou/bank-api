package config

import (
	"fmt"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	DBHost     string
	DBPort     int
	DBUser     string
	DBPassword string
	DBName     string

	JWTSecret  string
	HMACSecret string
	SMTPHost   string
	SMTPPort   int
	SMTPUser   string
	SMTPPass   string

	ServerPort string
	LogLevel   string

	PgpPubKeyPath  string
	PgpPrivKeyPath string
	PgpPassphrase  string
}

func Load() (*Config, error) {
	if err := godotenv.Load(); err != nil {
		fmt.Println("Warning: .env file not found, reading from environment")
	}

	port, err := strconv.Atoi(getEnv("DB_PORT", "5432"))
	if err != nil {
		return nil, fmt.Errorf("invalid DB_PORT: %v", err)
	}
	smtpPort, err := strconv.Atoi(getEnv("SMTP_PORT", "587"))
	if err != nil {
		return nil, fmt.Errorf("invalid SMTP_PORT: %v", err)
	}

	cfg := &Config{
		DBHost:     getEnv("DB_HOST", "localhost"),
		DBPort:     port,
		DBUser:     getEnv("DB_USER", ""),
		DBPassword: getEnv("DB_PASSWORD", ""),
		DBName:     getEnv("DB_NAME", ""),

		JWTSecret:  getEnv("JWT_SECRET", ""),
		HMACSecret: getEnv("HMAC_SECRET", ""),

		SMTPHost: getEnv("SMTP_HOST", ""),
		SMTPPort: smtpPort,
		SMTPUser: getEnv("SMTP_USER", ""),
		SMTPPass: getEnv("SMTP_PASS", ""),

		ServerPort: getEnv("PORT", "8080"),
		LogLevel:   getEnv("LOG_LEVEL", "info"),

		PgpPubKeyPath:  getEnv("PGP_PUB_KEY_PATH", ""),
		PgpPrivKeyPath: getEnv("PGP_PRIV_KEY_PATH", ""),
		PgpPassphrase:  getEnv("PGP_PASSPHRASE", ""),
	}

	return cfg, nil
}

func getEnv(key, defaultVal string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return defaultVal
}
