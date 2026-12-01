package config

import (
	"errors"
	"time"
)

type HTTPConfig struct {
	ReadTimeoutSeconds       int  `env:"HTTP_READ_TIMEOUT_SECONDS" envDefault:"30"`
	ReadHeaderTimeoutSeconds int  `env:"HTTP_READ_HEADER_TIMEOUT_SECONDS" envDefault:"5"`
	WriteTimeoutSeconds      int  `env:"HTTP_WRITE_TIMEOUT_SECONDS" envDefault:"30"`
	IdleTimeoutSeconds       int  `env:"HTTP_IDLE_TIMEOUT_SECONDS" envDefault:"60"`
	MaxHeaderBytes           int  `env:"HTTP_MAX_HEADER_BYTES" envDefault:"1048576"`
	MaxRequestBodyBytes      int  `env:"HTTP_MAX_REQUEST_BODY_BYTES" envDefault:"10485760"`
	ShutdownTimeoutSeconds   int  `env:"HTTP_SHUTDOWN_TIMEOUT_SECONDS" envDefault:"15"`
	CompressionEnabled       bool `env:"HTTP_COMPRESSION_ENABLED" envDefault:"true"`
	CompressionLevel         int  `env:"HTTP_COMPRESSION_LEVEL" envDefault:"5"`
}

func (h HTTPConfig) ReadTimeout() time.Duration {
	return time.Duration(h.ReadTimeoutSeconds) * time.Second
}

func (h HTTPConfig) ReadHeaderTimeout() time.Duration {
	return time.Duration(h.ReadHeaderTimeoutSeconds) * time.Second
}

func (h HTTPConfig) WriteTimeout() time.Duration {
	return time.Duration(h.WriteTimeoutSeconds) * time.Second
}

func (h HTTPConfig) IdleTimeout() time.Duration {
	return time.Duration(h.IdleTimeoutSeconds) * time.Second
}

func (h HTTPConfig) ShutdownTimeout() time.Duration {
	return time.Duration(h.ShutdownTimeoutSeconds) * time.Second
}

func (h HTTPConfig) Validate() error {
	var errs []error

	if h.ReadTimeoutSeconds <= 0 {
		errs = append(errs, errors.New(
			"HTTP_READ_TIMEOUT_SECONDS must be greater than zero",
		))
	}

	if h.ReadHeaderTimeoutSeconds <= 0 {
		errs = append(errs, errors.New(
			"HTTP_READ_HEADER_TIMEOUT_SECONDS must be greater than zero",
		))
	}

	if h.WriteTimeoutSeconds <= 0 {
		errs = append(errs, errors.New(
			"HTTP_WRITE_TIMEOUT_SECONDS must be greater than zero",
		))
	}

	if h.IdleTimeoutSeconds <= 0 {
		errs = append(errs, errors.New(
			"HTTP_IDLE_TIMEOUT_SECONDS must be greater than zero",
		))
	}

	if h.MaxHeaderBytes <= 0 {
		errs = append(errs, errors.New(
			"HTTP_MAX_HEADER_BYTES must be greater than zero",
		))
	}

	if h.MaxRequestBodyBytes <= 0 {
		errs = append(errs, errors.New(
			"HTTP_MAX_REQUEST_BODY_BYTES must be greater than zero",
		))
	}

	if h.ShutdownTimeoutSeconds <= 0 {
		errs = append(errs, errors.New(
			"HTTP_SHUTDOWN_TIMEOUT_SECONDS must be greater than zero",
		))
	}

	if h.CompressionEnabled && (h.CompressionLevel < 1 || h.CompressionLevel > 9) {
		errs = append(errs, errors.New(
			"HTTP_COMPRESSION_LEVEL must be between 1 and 9 when compression is enabled",
		))
	}

	return errors.Join(errs...)
}
