package config

import (
	"errors"
	"strings"
)

type CookiesConfig struct {
	Secure   bool   `env:"COOKIE_SECURE" envDefault:"false"`
	HTTPOnly bool   `env:"COOKIE_HTTP_ONLY" envDefault:"true"`
	SameSite string `env:"COOKIE_SAME_SITE" envDefault:"lax"`
	Domain   string `env:"COOKIE_DOMAIN"`
	Path     string `env:"COOKIE_PATH" envDefault:"/"`
}

func (c CookiesConfig) Validate() error {
	var errs []error

	switch strings.ToLower(c.SameSite) {
	case "strict", "lax", "none":
	default:
		errs = append(errs, errors.New(
			"COOKIE_SAME_SITE must be Strict, Lax, or None",
		))
	}

	if strings.EqualFold(c.SameSite, "none") && !c.Secure {
		errs = append(errs, errors.New(
			"COOKIE_SECURE must be true when COOKIE_SAME_SITE is None",
		))
	}

	if c.Path == "" {
		errs = append(errs, errors.New("COOKIE_PATH must not be empty"))
	}

	if strings.ContainsAny(c.Domain, "/\r\n") {
		errs = append(errs, errors.New(
			"COOKIE_DOMAIN must be a hostname, not a URL or path",
		))
	}

	return errors.Join(errs...)
}
