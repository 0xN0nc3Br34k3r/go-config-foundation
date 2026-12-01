package config

import (
	"errors"
	"fmt"
	"net"
	"strings"
)

const (
	EnvironmentDevelopment = "development"
	EnvironmentTesting     = "testing"
	EnvironmentProduction  = "production"
)

type AppConfig struct {
	Name                          string `env:"APP_NAME" envDefault:"api"`
	Env                           string `env:"APP_ENV" envDefault:"development"`
	Host                          string `env:"APP_HOST" envDefault:"127.0.0.1"`
	Port                          int    `env:"APP_PORT" envDefault:"8080"`
	Debug                         bool   `env:"APP_DEBUG" envDefault:"false"`
	RequestTimeoutSeconds         int    `env:"APP_REQUEST_TIMEOUT_SECONDS" envDefault:"30"`
	ExternalRequestTimeoutSeconds int    `env:"APP_EXTERNAL_REQUEST_TIMEOUT_SECONDS" envDefault:"10"`
	ShutdownTimeoutSeconds        int    `env:"APP_SHUTDOWN_TIMEOUT_SECONDS" envDefault:"30"`
}

func (a AppConfig) IsDevelopment() bool {
	return a.Env == EnvironmentDevelopment
}

func (a AppConfig) IsTesting() bool {
	return a.Env == EnvironmentTesting
}

func (a AppConfig) IsProduction() bool {
	return a.Env == EnvironmentProduction
}

// Addr returns the address on which the HTTP server should listen.
func (a AppConfig) Addr() string {
	return net.JoinHostPort(a.Host, fmt.Sprintf("%d", a.Port))
}

// Validate checks application configuration.
func (a AppConfig) Validate() error {
	var errs []error

	switch a.Env {
	case EnvironmentDevelopment, EnvironmentTesting, EnvironmentProduction:
	default:
		errs = append(errs, fmt.Errorf(
			"APP_ENV must be one of: development, testing, production",
		))
	}

	if strings.TrimSpace(a.Name) == "" {
		errs = append(errs, errors.New("APP_NAME must not be empty"))
	}

	if strings.TrimSpace(a.Host) == "" {
		errs = append(errs, errors.New("APP_HOST must not be empty"))
	}

	if a.Port < 1 || a.Port > 65535 {
		errs = append(errs, errors.New("APP_PORT must be between 1 and 65535"))
	}

	if a.IsProduction() && a.Debug {
		errs = append(errs, errors.New(
			"APP_DEBUG must be false in production",
		))
	}

	if a.RequestTimeoutSeconds <= 0 {
		errs = append(errs, errors.New(
			"APP_REQUEST_TIMEOUT_SECONDS must be greater than zero",
		))
	}

	if a.ExternalRequestTimeoutSeconds <= 0 {
		errs = append(errs, errors.New(
			"APP_EXTERNAL_REQUEST_TIMEOUT_SECONDS must be greater than zero",
		))
	}

	if a.ShutdownTimeoutSeconds <= 0 {
		errs = append(errs, errors.New(
			"APP_SHUTDOWN_TIMEOUT_SECONDS must be greater than zero",
		))
	}

	return errors.Join(errs...)
}
