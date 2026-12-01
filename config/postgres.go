package config

import (
	"errors"
	"net"
	"net/url"
	"strconv"
	"time"
)

type PostgresConfig struct {
	Host     string `env:"POSTGRES_HOST" envDefault:"127.0.0.1"`
	Port     int    `env:"POSTGRES_PORT" envDefault:"5432"`
	User     string `env:"POSTGRES_USER" envDefault:"postgres"`
	Password string `env:"POSTGRES_PASSWORD"`
	DB       string `env:"POSTGRES_DB" envDefault:"app"`
	SSLMode  string `env:"POSTGRES_SSL_MODE" envDefault:"disable"`
	TimeZone string `env:"POSTGRES_TIMEZONE" envDefault:"UTC"`

	MaxOpenConns           int `env:"POSTGRES_MAX_OPEN_CONNS" envDefault:"25"`
	MaxIdleConns           int `env:"POSTGRES_MAX_IDLE_CONNS" envDefault:"10"`
	ConnMaxLifetimeMinutes int `env:"POSTGRES_CONN_MAX_LIFETIME_MINUTES" envDefault:"30"`
	ConnMaxIdleTimeMinutes int `env:"POSTGRES_CONN_MAX_IDLE_TIME_MINUTES" envDefault:"5"`
	ConnectTimeoutSeconds  int `env:"POSTGRES_CONNECT_TIMEOUT_SECONDS" envDefault:"5"`
}

// DSN returns the PostgreSQL connection string.
func (p PostgresConfig) DSN() string {
	u := &url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(p.User, p.Password),
		Host:   net.JoinHostPort(p.Host, strconv.Itoa(p.Port)),
		Path:   "/" + p.DB,
	}

	query := url.Values{}
	query.Set("sslmode", p.SSLMode)
	query.Set("timezone", p.TimeZone)

	u.RawQuery = query.Encode()

	return u.String()
}

// ConnMaxLifetime returns the maximum lifetime of a database connection.
func (p PostgresConfig) ConnMaxLifetime() time.Duration {
	return time.Duration(p.ConnMaxLifetimeMinutes) * time.Minute
}

// ConnMaxIdleTime returns the maximum idle time of a database connection.
func (p PostgresConfig) ConnMaxIdleTime() time.Duration {
	return time.Duration(p.ConnMaxIdleTimeMinutes) * time.Minute
}

// ConnectTimeout returns the database connection timeout.
func (p PostgresConfig) ConnectTimeout() time.Duration {
	return time.Duration(p.ConnectTimeoutSeconds) * time.Second
}

// Validate checks PostgreSQL configuration.
func (p PostgresConfig) Validate() error {
	var errs []error

	if p.Host == "" {
		errs = append(errs, errors.New("POSTGRES_HOST must not be empty"))
	}

	if p.Port < 1 || p.Port > 65535 {
		errs = append(errs, errors.New(
			"POSTGRES_PORT must be between 1 and 65535",
		))
	}

	if p.User == "" {
		errs = append(errs, errors.New("POSTGRES_USER must not be empty"))
	}

	if p.Password == "" || p.Password == "CHANGE_ME" {
		errs = append(errs, errors.New(
			"POSTGRES_PASSWORD must be configured",
		))
	}

	if p.DB == "" {
		errs = append(errs, errors.New("POSTGRES_DB must not be empty"))
	}

	switch p.SSLMode {
	case "disable", "allow", "prefer", "require", "verify-ca", "verify-full":
	default:
		errs = append(errs, errors.New("POSTGRES_SSL_MODE is invalid"))
	}

	if p.TimeZone == "" {
		errs = append(errs, errors.New(
			"POSTGRES_TIMEZONE must not be empty",
		))
	}

	if p.MaxOpenConns <= 0 {
		errs = append(errs, errors.New(
			"POSTGRES_MAX_OPEN_CONNS must be greater than zero",
		))
	}

	if p.MaxIdleConns < 0 || p.MaxIdleConns > p.MaxOpenConns {
		errs = append(errs, errors.New(
			"POSTGRES_MAX_IDLE_CONNS must be between zero and POSTGRES_MAX_OPEN_CONNS",
		))
	}

	if p.ConnMaxLifetimeMinutes < 0 {
		errs = append(errs, errors.New(
			"POSTGRES_CONN_MAX_LIFETIME_MINUTES must not be negative",
		))
	}

	if p.ConnMaxIdleTimeMinutes < 0 {
		errs = append(errs, errors.New(
			"POSTGRES_CONN_MAX_IDLE_TIME_MINUTES must not be negative",
		))
	}

	if p.ConnectTimeoutSeconds <= 0 {
		errs = append(errs, errors.New(
			"POSTGRES_CONNECT_TIMEOUT_SECONDS must be greater than zero",
		))
	}

	return errors.Join(errs...)
}
