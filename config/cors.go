package config

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
)

type CORSConfig struct {
	AllowedOrigins   []string `env:"CORS_ALLOWED_ORIGINS" envSeparator:","`
	AllowCredentials bool     `env:"CORS_ALLOW_CREDENTIALS" envDefault:"true"`
	AllowedMethods   []string `env:"CORS_ALLOWED_METHODS" envSeparator:"," envDefault:"GET,POST,PUT,PATCH,DELETE,OPTIONS"`
	AllowedHeaders   []string `env:"CORS_ALLOWED_HEADERS" envSeparator:"," envDefault:"Accept,Authorization,Content-Type,X-CSRF-Token"`
	MaxAgeSeconds    int      `env:"CORS_MAX_AGE_SECONDS" envDefault:"600"`
}

func (c CORSConfig) Validate() error {
	var errs []error

	for _, origin := range c.AllowedOrigins {
		origin = strings.TrimSpace(origin)

		if origin == "" {
			errs = append(errs, errors.New(
				"CORS_ALLOWED_ORIGINS must not contain empty entries",
			))
			continue
		}

		if origin == "*" {
			if c.AllowCredentials {
				errs = append(errs, errors.New(
					"CORS_ALLOWED_ORIGINS cannot contain '*' when credentials are enabled",
				))
			}
			continue
		}

		u, err := url.Parse(origin)
		if err != nil || u.Scheme == "" || u.Host == "" ||
			(u.Scheme != "http" && u.Scheme != "https") ||
			u.User != nil || u.Path != "" || u.RawQuery != "" || u.Fragment != "" {
			errs = append(errs, fmt.Errorf(
				"invalid CORS origin %q: provide an exact scheme and host without a path",
				origin,
			))
		}
	}

	if len(c.AllowedMethods) == 0 {
		errs = append(errs, errors.New(
			"CORS_ALLOWED_METHODS must contain at least one method",
		))
	}

	for _, method := range c.AllowedMethods {
		if !isHTTPToken(method) || method != strings.ToUpper(method) {
			errs = append(errs, fmt.Errorf(
				"invalid CORS method %q",
				method,
			))
		}
	}

	if len(c.AllowedHeaders) == 0 {
		errs = append(errs, errors.New(
			"CORS_ALLOWED_HEADERS must contain at least one header",
		))
	}

	for _, header := range c.AllowedHeaders {
		if !isHTTPToken(header) {
			errs = append(errs, fmt.Errorf(
				"invalid CORS header name %q",
				header,
			))
		}
	}

	if c.MaxAgeSeconds < 0 {
		errs = append(errs, errors.New(
			"CORS_MAX_AGE_SECONDS must not be negative",
		))
	}

	return errors.Join(errs...)
}
