package config

import (
	"errors"
	"fmt"
	"strings"
)

// validateModules validates the selected configuration modules and applies
// cross-module validation rules when all required modules are available.
func (c *Config) validateModules(modules map[Module]struct{}) error {
	if c == nil {
		return errors.New("config must not be nil")
	}

	var errs []error

	validators := []struct {
		module Module
		name   string
		fn     func() error
	}{
		{ModuleApp, "app", c.App.Validate},
		{ModulePostgres, "postgres", c.Postgres.Validate},
		{ModuleRedis, "redis", c.Redis.Validate},
		{ModuleJWT, "jwt", c.JWT.Validate},
		{ModulePath, "admin_api", c.Path.Validate},
		{ModulePasswordHashing, "password_hashing", c.PasswordHashing.Validate},
		{ModuleCORS, "cors", c.CORS.Validate},
		{ModuleTrustedProxies, "trusted_proxies", c.TrustedProxies.Validate},
		{ModuleCookies, "cookies", c.Cookies.Validate},
		{ModuleCSRF, "csrf", c.CSRF.Validate},
		{ModuleRateLimit, "rate_limit", c.RateLimit.Validate},
		{ModuleHTTP, "http", c.HTTP.Validate},
		{ModuleLogging, "logging", c.Logging.Validate},
	}

	for _, validator := range validators {
		if _, ok := modules[validator.module]; !ok {
			continue
		}

		if err := validator.fn(); err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", validator.name, err))
		}
	}

	// Cross-module validation follows.
	if hasModules(modules, ModuleApp) && c.App.IsProduction() {
		if hasModules(modules, ModuleCookies) && !c.Cookies.Secure {
			errs = append(errs, errors.New(
				"COOKIE_SECURE must be true in production",
			))
		}

		if hasModules(modules, ModulePostgres) &&
			c.Postgres.SSLMode != "verify-full" {
			errs = append(errs, errors.New(
				"POSTGRES_SSL_MODE must be verify-full in production",
			))
		}

		if hasModules(modules, ModuleRedis) &&
			!c.Redis.TLSEnabled {
			errs = append(errs, errors.New(
				"REDIS_TLS_ENABLED must be true in production",
			))
		}

		if hasModules(modules, ModuleLogging) &&
			strings.EqualFold(c.Logging.Level, "debug") {
			errs = append(errs, errors.New(
				"LOG_LEVEL must not be debug in production",
			))
		}
	}

	if hasModules(modules, ModuleApp, ModuleHTTP) &&
		c.App.ShutdownTimeoutSeconds > 0 &&
		c.HTTP.ShutdownTimeoutSeconds > c.App.ShutdownTimeoutSeconds {
		errs = append(errs, errors.New(
			"HTTP_SHUTDOWN_TIMEOUT_SECONDS must not exceed APP_SHUTDOWN_TIMEOUT_SECONDS",
		))
	}

	// Ensure user and administrator JWT audiences are different.
	if hasModules(modules, ModuleJWT) &&
		c.JWT.User.Audience != "" &&
		c.JWT.User.Audience == c.JWT.Admin.Audience {
		errs = append(errs, errors.New(
			"user and administrator JWT audiences must be different",
		))
	}

	if hasModules(modules, ModuleJWT, ModulePasswordHashing) {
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
	}

	return errors.Join(errs...)
}

// Validate validates the configuration.
//
// Configurations returned by Load are validated against all supported modules.
// Configurations returned by LoadWithOptions are validated only against
// the modules selected during loading.
func (c *Config) Validate() error {
	if c == nil {
		return errors.New("config must not be nil")
	}

	// A nil module set represents a manually constructed or legacy
	// configuration, so validate all supported modules.
	modules := c.loadedModules
	if modules == nil {
		modules = make(map[Module]struct{}, len(allModules))
		for _, module := range allModules {
			modules[module] = struct{}{}
		}
	}

	return c.validateModules(modules)
}

// hasModules reports whether all specified modules are present in the
// selected module set.
func hasModules(modules map[Module]struct{}, required ...Module) bool {
	for _, module := range required {
		if _, ok := modules[module]; !ok {
			return false
		}
	}

	return true
}
