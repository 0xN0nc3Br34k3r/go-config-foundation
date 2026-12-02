package config

import (
	"errors"
	"fmt"
	"os"

	"github.com/caarlos0/env/v11"
	"github.com/joho/godotenv"
)

// Load loads and validates all supported configuration modules.
//
// Environment variables from the specified files are loaded before parsing.
// Existing process environment variables take precedence over file values.
//
// Missing environment files are ignored.
func Load(envFiles ...string) (*Config, error) {
	return load(allModules, envFiles...)
}

// LoadWithOptions loads and validates the configuration modules selected
// through the provided options.
//
// At least one module must be selected using WithModules.
// Missing environment files are ignored.
func LoadWithOptions(envFiles []string, options ...LoadOption) (*Config, error) {
	opts := &loadOptions{}

	for _, option := range options {
		if option != nil {
			option(opts)
		}
	}

	if err := validateModuleSelection(opts.modules); err != nil {
		return nil, err
	}

	return load(opts.modules, envFiles...)
}

// load loads the selected configuration modules and validates the resulting
// configuration.
func load(modules []Module, envFiles ...string) (*Config, error) {
	if err := loadEnvFiles(envFiles...); err != nil {
		return nil, err
	}

	cfg := &Config{
		loadedModules: make(map[Module]struct{}, len(modules)),
	}

	for _, module := range modules {
		if err := parseModule(cfg, module); err != nil {
			return nil, err
		}

		cfg.loadedModules[module] = struct{}{}
	}

	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf(
			"config: invalid configuration: %w",
			err,
		)
	}

	return cfg, nil
}

// loadEnvFiles loads environment variables from the specified files.
//
// Missing files are ignored. Other filesystem or parsing errors are returned.
func loadEnvFiles(envFiles ...string) error {
	for _, envFile := range envFiles {
		if _, err := os.Stat(envFile); err != nil {
			if errors.Is(err, os.ErrNotExist) {
				continue
			}

			return fmt.Errorf(
				"config: failed to access env file %q: %w",
				envFile,
				err,
			)
		}

		if err := godotenv.Load(envFile); err != nil {
			return fmt.Errorf(
				"config: failed to load env file %q: %w",
				envFile,
				err,
			)
		}
	}

	return nil
}

// parseModule parses environment variables into the configuration struct
// associated with the specified module.
func parseModule(cfg *Config, module Module) error {
	var target any

	switch module {
	case ModuleApp:
		target = &cfg.App
	case ModulePostgres:
		target = &cfg.Postgres
	case ModuleRedis:
		target = &cfg.Redis
	case ModuleJWT:
		target = &cfg.JWT
	case ModulePath:
		target = &cfg.Path
	case ModulePasswordHashing:
		target = &cfg.PasswordHashing
	case ModuleCORS:
		target = &cfg.CORS
	case ModuleTrustedProxies:
		target = &cfg.TrustedProxies
	case ModuleCookies:
		target = &cfg.Cookies
	case ModuleCSRF:
		target = &cfg.CSRF
	case ModuleRateLimit:
		target = &cfg.RateLimit
	case ModuleHTTP:
		target = &cfg.HTTP
	case ModuleLogging:
		target = &cfg.Logging
	default:
		return fmt.Errorf("config: unsupported module %q", module)
	}

	if err := env.Parse(target); err != nil {
		return fmt.Errorf(
			"config: failed to parse environment variables for module %q: %w",
			module,
			err,
		)
	}

	return nil
}
