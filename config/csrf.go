package config

import (
	"errors"
)

type CSRFConfig struct {
	Enabled    bool   `env:"CSRF_ENABLED" envDefault:"true"`
	HeaderName string `env:"CSRF_HEADER_NAME" envDefault:"X-CSRF-Token"`
}

func (c CSRFConfig) Validate() error {
	if !c.Enabled {
		return nil
	}

	if !isHTTPToken(c.HeaderName) {
		return errors.New("CSRF_HEADER_NAME is not a valid HTTP header name")
	}

	return nil
}
