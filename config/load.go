package config

import (
	"errors"
	"fmt"
	"os"

	"github.com/caarlos0/env/v11"
	"github.com/joho/godotenv"
)

// Load reads optional .env files and parses environment variables
// into a Config.
//
// Environment variables already present in the process take precedence
// over values loaded from .env files.
//
// Configuration is validated before being returned.
//
// Typically called once during application startup:
//
//	cfg, err := config.Load(".env")
func Load(envFiles ...string) (*Config, error) {
	for _, envFile := range envFiles {
		if _, err := os.Stat(envFile); err != nil {
			if errors.Is(err, os.ErrNotExist) {
				continue
			}

			return nil, fmt.Errorf(
				"config: failed to access env file %q: %w",
				envFile,
				err,
			)
		}

		if err := godotenv.Load(envFile); err != nil {
			return nil, fmt.Errorf(
				"config: failed to load env file %q: %w",
				envFile,
				err,
			)
		}
	}

	cfg := &Config{}

	if err := env.Parse(cfg); err != nil {
		return nil, fmt.Errorf(
			"config: failed to parse environment variables: %w",
			err,
		)
	}

	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf(
			"config: invalid configuration: %w",
			err,
		)
	}

	return cfg, nil
}
