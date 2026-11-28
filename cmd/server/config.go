package main

import (
	"fmt"
	"os"
	"time"

	"github.com/nurcahyaari/github-cms/internal/bootstrap"
)

// loadConfig reads the app config from environment variables.
func loadConfig() (bootstrap.Config, error) {
	c := bootstrap.Config{
		Port:               getString("PORT", "8080"),
		AllowedUser:        os.Getenv("ALLOWED_USER"),
		SessionKey:         os.Getenv("SESSION_KEY"),
		SecretKey:          os.Getenv("SECRET_KEY"),
		DataDir:            getString("DATA_DIR", "./data"),
		SecureCookie:       os.Getenv("SECURE_COOKIE") == "true",
		ShutdownTimeout:    getDuration("SHUTDOWN_TIMEOUT", 15*time.Second),
		ShutdownWarnPeriod: getDuration("SHUTDOWN_WARN_PERIOD", 0),
	}

	required := map[string]string{
		"ALLOWED_USER": c.AllowedUser,
		"SESSION_KEY":  c.SessionKey,
		"SECRET_KEY":   c.SecretKey,
	}
	for k, v := range required {
		if v == "" {
			return c, fmt.Errorf("%s is required", k)
		}
	}
	return c, nil
}

func getString(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

// getDuration reads a duration like "15s" or "1m". A bad value uses the fallback.
func getDuration(key string, fallback time.Duration) time.Duration {
	d, err := time.ParseDuration(os.Getenv(key))
	if err != nil {
		return fallback
	}
	return d
}
