package config

import (
	"errors"
	"time"
)

type RateLimitConfig struct {
	Enabled       bool `env:"RATE_LIMIT_ENABLED" envDefault:"true"`
	Requests      int  `env:"RATE_LIMIT_REQUESTS" envDefault:"100"`
	WindowSeconds int  `env:"RATE_LIMIT_WINDOW_SECONDS" envDefault:"60"`
	Burst         int  `env:"RATE_LIMIT_BURST" envDefault:"20"`
}

func (r RateLimitConfig) Window() time.Duration {
	return time.Duration(r.WindowSeconds) * time.Second
}

func (r RateLimitConfig) Validate() error {
	if !r.Enabled {
		return nil
	}

	var errs []error

	if r.Requests <= 0 {
		errs = append(errs, errors.New(
			"RATE_LIMIT_REQUESTS must be greater than zero",
		))
	}

	if r.WindowSeconds <= 0 {
		errs = append(errs, errors.New(
			"RATE_LIMIT_WINDOW_SECONDS must be greater than zero",
		))
	}

	if r.Burst <= 0 {
		errs = append(errs, errors.New(
			"RATE_LIMIT_BURST must be greater than zero",
		))
	}

	return errors.Join(errs...)
}
