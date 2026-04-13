package config

import (
	"errors"
	"os"
	"strings"
)

type Config struct {
	HTTPAddr     string
	DSN          string
	AppEnv       string
	FieldEncKey  string
	IndexPepper  string
	TokenPepper  string
}

func Load() Config {
	return Config{
		HTTPAddr:    getenv("HTTP_ADDR", ":8080"),
		DSN:         getenv("MYSQL_DSN", "root:root@tcp(127.0.0.1:3306)/pharma?parseTime=true"),
		AppEnv:      strings.ToLower(getenv("APP_ENV", "dev")),
		FieldEncKey: getenv("FIELD_ENCRYPTION_KEY", "change-me-32-byte-encryption-key!!"),
		IndexPepper: getenv("SECURE_INDEX_PEPPER", "change-me-index-pepper"),
		TokenPepper: getenv("TOKEN_HASH_PEPPER", "change-me-token-pepper"),
	}
}

func (c Config) Validate() error {
	if c.AppEnv == "" {
		c.AppEnv = "dev"
	}
	if c.AppEnv == "dev" {
		return nil
	}
	if len(c.FieldEncKey) < 32 || strings.Contains(c.FieldEncKey, "change-me") {
		return errors.New("FIELD_ENCRYPTION_KEY is required and must be strong in non-dev mode")
	}
	if len(c.IndexPepper) < 16 || strings.Contains(c.IndexPepper, "change-me") {
		return errors.New("SECURE_INDEX_PEPPER is required and must be strong in non-dev mode")
	}
	if len(c.TokenPepper) < 16 || strings.Contains(c.TokenPepper, "change-me") {
		return errors.New("TOKEN_HASH_PEPPER is required and must be strong in non-dev mode")
	}
	return nil
}

func getenv(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}
