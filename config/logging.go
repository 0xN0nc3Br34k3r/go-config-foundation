package config

import (
	"errors"
	"strings"
)

type LoggingConfig struct {
	Level                      string `env:"LOG_LEVEL" envDefault:"info"`
	Format                     string `env:"LOG_FORMAT" envDefault:"json"`
	Output                     string `env:"LOG_OUTPUT" envDefault:"stdout"`
	AddSource                  bool   `env:"LOG_ADD_SOURCE" envDefault:"false"`
	RequestIDHeader            string `env:"REQUEST_ID_HEADER" envDefault:"X-Request-ID"`
	GenerateRequestIDIfMissing bool   `env:"REQUEST_ID_GENERATE_IF_MISSING" envDefault:"true"`
	RequestIDMaxLength         int    `env:"REQUEST_ID_MAX_LENGTH" envDefault:"128"`
}

func (l LoggingConfig) Validate() error {
	var errs []error

	switch strings.ToLower(l.Level) {
	case "debug", "info", "warn", "error":
	default:
		errs = append(errs, errors.New(
			"LOG_LEVEL must be debug, info, warn, or error",
		))
	}

	switch strings.ToLower(l.Format) {
	case "json", "console":
	default:
		errs = append(errs, errors.New(
			"LOG_FORMAT must be json or console",
		))
	}

	switch strings.ToLower(l.Output) {
	case "stdout", "stderr":
	default:
		errs = append(errs, errors.New(
			"LOG_OUTPUT must be stdout or stderr",
		))
	}

	if !isHTTPToken(l.RequestIDHeader) {
		errs = append(errs, errors.New(
			"REQUEST_ID_HEADER is not a valid HTTP header name",
		))
	}

	if l.RequestIDMaxLength <= 0 {
		errs = append(errs, errors.New(
			"REQUEST_ID_MAX_LENGTH must be greater than zero",
		))
	}

	return errors.Join(errs...)
}
