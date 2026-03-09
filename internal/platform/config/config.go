package config

import (
	"fmt"
	"os"
)

type Config struct {
	TelegramToken string

	DBHost     string
	DBPort     string
	DBName     string
	DBUser     string
	DBPassword string
	DBSSLMode  string
}

func Load() (Config, error) {
	c := Config{
		TelegramToken: os.Getenv("TELEGRAM_BOT_TOKEN"),

		DBHost:     getenv("DB_HOST", "postgres"),
		DBPort:     getenv("DB_PORT", "5432"),
		DBName:     getenv("DB_NAME", "bot"),
		DBUser:     getenv("DB_USER", "bot"),
		DBPassword: getenv("DB_PASSWORD", "bot"),
		DBSSLMode:  getenv("DB_SSLMODE", "disable"),
	}

	if c.TelegramToken == "" {
		return Config{}, fmt.Errorf("TELEGRAM_BOT_TOKEN is empty")
	}
	return c, nil
}

func (c Config) PostgresDSN() string {
	// DSN для pgx/migrate
	return fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=%s",
		c.DBUser, c.DBPassword, c.DBHost, c.DBPort, c.DBName, c.DBSSLMode)
}

func getenv(key, def string) string {
	v := os.Getenv(key)
	if v == "" {
		return def
	}
	return v
}
