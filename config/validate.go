package config

import (
	"errors"
	"fmt"
	"strings"
)

func (c *Config) Validate() error {
	if c == nil {
		return errors.New("config must not be nil")
	}
	var errs []error

	// Individual configuration validation.
	validators := []struct {
		name string
		fn   func() error
	}{
		{"app", c.App.Validate},
		{"postgres", c.Postgres.Validate},
		{"redis", c.Redis.Validate},
		{"jwt", c.JWT.Validate},
		{"admin_api", c.Path.Validate},
		{"password_hashing", c.PasswordHashing.Validate},
		{"cors", c.CORS.Validate},
		{"trusted_proxies", c.TrustedProxies.Validate},
		{"cookies", c.Cookies.Validate},
		{"csrf", c.CSRF.Validate},
		{"rate_limit", c.RateLimit.Validate},
		{"http", c.HTTP.Validate},
		{"logging", c.Logging.Validate},
	}

	for _, validator := range validators {
		if err := validator.fn(); err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", validator.name, err))
		}
	}

	// Cross-configuration validation.
	if c.App.IsProduction() {
		if !c.Cookies.Secure {
			errs = append(errs, errors.New(
				"COOKIE_SECURE must be true in production",
			))
		}

		if c.Postgres.SSLMode != "verify-full" {
			errs = append(errs, errors.New(
				"POSTGRES_SSL_MODE must be verify-full in production",
			))
		}

		if !c.Redis.TLSEnabled {
			errs = append(errs, errors.New(
				"REDIS_TLS_ENABLED must be true in production",
			))
		}

		if strings.EqualFold(c.Logging.Level, "debug") {
			errs = append(errs, errors.New(
				"LOG_LEVEL must not be debug in production",
			))
		}
	}

	// Ensure the outer application shutdown budget can accommodate
	// the HTTP server's graceful shutdown period.
	if c.App.ShutdownTimeoutSeconds > 0 &&
		c.HTTP.ShutdownTimeoutSeconds > c.App.ShutdownTimeoutSeconds {
		errs = append(errs, errors.New(
			"HTTP_SHUTDOWN_TIMEOUT_SECONDS must not exceed APP_SHUTDOWN_TIMEOUT_SECONDS",
		))
	}

	// User and administrator authentication must have separate audiences.
	if c.JWT.User.Audience != "" &&
		c.JWT.User.Audience == c.JWT.Admin.Audience {
		errs = append(errs, errors.New(
			"user and administrator JWT audiences must be different",
		))
	}

	// Password peppers must not reuse JWT signing secrets.
	peppers := []string{
		c.PasswordHashing.User.Pepper,
		c.PasswordHashing.Admin.Pepper,
	}

	jwtSecrets := []string{
		c.JWT.User.AccessSecret,
		c.JWT.User.RefreshSecret,
		c.JWT.Admin.AccessSecret,
		c.JWT.Admin.RefreshSecret,
	}

	for _, pepper := range peppers {
		if pepper == "" {
			continue
		}

		for _, secret := range jwtSecrets {
			if secret != "" && pepper == secret {
				errs = append(errs, errors.New(
					"password peppers must not reuse JWT signing secrets",
				))
				break
			}
		}
	}

	return errors.Join(errs...)
}
