package config

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

type JWTConfig struct {
	User  UserJWTConfig
	Admin AdminJWTConfig
}

func (j JWTConfig) Validate() error {
	var errs []error

	if err := j.User.Validate(); err != nil {
		errs = append(errs, err)
	}

	if err := j.Admin.Validate(); err != nil {
		errs = append(errs, err)
	}

	secrets := []struct {
		name  string
		value string
	}{
		{"user access", j.User.AccessSecret},
		{"user refresh", j.User.RefreshSecret},
		{"admin access", j.Admin.AccessSecret},
		{"admin refresh", j.Admin.RefreshSecret},
	}

	for i := 0; i < len(secrets); i++ {
		for k := i + 1; k < len(secrets); k++ {
			if secrets[i].value != "" && secrets[i].value == secrets[k].value {
				errs = append(errs, fmt.Errorf(
					"%s and %s JWT secrets must be different",
					secrets[i].name,
					secrets[k].name,
				))
			}
		}
	}

	return errors.Join(errs...)
}

func validateJWTSecrets(access, refresh string) error {
	var errs []error

	if err := validateSecret("access signing secret", access); err != nil {
		errs = append(errs, err)
	}

	if err := validateSecret("refresh signing secret", refresh); err != nil {
		errs = append(errs, err)
	}

	if access != "" && access == refresh {
		errs = append(errs, errors.New(
			"access and refresh signing secrets must be different",
		))
	}

	return errors.Join(errs...)
}

type UserJWTConfig struct {
	AccessSecret             string `env:"USER_JWT_ACCESS_SECRET"`
	RefreshSecret            string `env:"USER_JWT_REFRESH_SECRET"`
	AccessTokenExpireMinutes int    `env:"USER_JWT_ACCESS_TOKEN_EXPIRE_MINUTES" envDefault:"15"`
	RefreshTokenExpireHours  int    `env:"USER_JWT_REFRESH_TOKEN_EXPIRE_HOURS" envDefault:"168"`
	Issuer                   string `env:"USER_JWT_ISSUER" envDefault:"api"`
	Audience                 string `env:"USER_JWT_AUDIENCE" envDefault:"api-user"`
}

func (j UserJWTConfig) AccessTokenTTL() time.Duration {
	return time.Duration(j.AccessTokenExpireMinutes) * time.Minute
}

func (j UserJWTConfig) RefreshTokenTTL() time.Duration {
	return time.Duration(j.RefreshTokenExpireHours) * time.Hour
}

func (j UserJWTConfig) Validate() error {
	var errs []error

	if err := validateJWTSecrets(j.AccessSecret, j.RefreshSecret); err != nil {
		errs = append(errs, fmt.Errorf("user JWT: %w", err))
	}

	if j.AccessTokenExpireMinutes <= 0 {
		errs = append(errs, errors.New(
			"USER_JWT_ACCESS_TOKEN_EXPIRE_MINUTES must be greater than zero",
		))
	}

	if j.RefreshTokenExpireHours <= 0 {
		errs = append(errs, errors.New(
			"USER_JWT_REFRESH_TOKEN_EXPIRE_HOURS must be greater than zero",
		))
	}

	if strings.TrimSpace(j.Issuer) == "" {
		errs = append(errs, errors.New("USER_JWT_ISSUER must not be empty"))
	}

	if strings.TrimSpace(j.Audience) == "" {
		errs = append(errs, errors.New("USER_JWT_AUDIENCE must not be empty"))
	}

	return errors.Join(errs...)
}

type AdminJWTConfig struct {
	AccessSecret             string `env:"ADMIN_JWT_ACCESS_SECRET"`
	RefreshSecret            string `env:"ADMIN_JWT_REFRESH_SECRET"`
	AccessTokenExpireMinutes int    `env:"ADMIN_JWT_ACCESS_TOKEN_EXPIRE_MINUTES" envDefault:"15"`
	RefreshTokenExpireHours  int    `env:"ADMIN_JWT_REFRESH_TOKEN_EXPIRE_HOURS" envDefault:"24"`
	Issuer                   string `env:"ADMIN_JWT_ISSUER" envDefault:"api"`
	Audience                 string `env:"ADMIN_JWT_AUDIENCE" envDefault:"api-admin"`
}

func (j AdminJWTConfig) AccessTokenTTL() time.Duration {
	return time.Duration(j.AccessTokenExpireMinutes) * time.Minute
}

func (j AdminJWTConfig) RefreshTokenTTL() time.Duration {
	return time.Duration(j.RefreshTokenExpireHours) * time.Hour
}

func (j AdminJWTConfig) Validate() error {
	var errs []error

	if err := validateJWTSecrets(j.AccessSecret, j.RefreshSecret); err != nil {
		errs = append(errs, fmt.Errorf("admin JWT: %w", err))
	}

	if j.AccessTokenExpireMinutes <= 0 {
		errs = append(errs, errors.New(
			"ADMIN_JWT_ACCESS_TOKEN_EXPIRE_MINUTES must be greater than zero",
		))
	}

	if j.RefreshTokenExpireHours <= 0 {
		errs = append(errs, errors.New(
			"ADMIN_JWT_REFRESH_TOKEN_EXPIRE_HOURS must be greater than zero",
		))
	}

	if strings.TrimSpace(j.Issuer) == "" {
		errs = append(errs, errors.New("ADMIN_JWT_ISSUER must not be empty"))
	}

	if strings.TrimSpace(j.Audience) == "" {
		errs = append(errs, errors.New("ADMIN_JWT_AUDIENCE must not be empty"))
	}

	return errors.Join(errs...)
}
