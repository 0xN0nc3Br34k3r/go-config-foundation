package config

import (
	"errors"
	"net"
	"strconv"
	"strings"
	"time"
)

type RedisConfig struct {
	Host       string `env:"REDIS_HOST" envDefault:"127.0.0.1"`
	Port       int    `env:"REDIS_PORT" envDefault:"6379"`
	Username   string `env:"REDIS_USERNAME"`
	Password   string `env:"REDIS_PASSWORD"`
	DB         int    `env:"REDIS_DB" envDefault:"0"`
	TLSEnabled bool   `env:"REDIS_TLS_ENABLED" envDefault:"false"`

	PoolSize               int `env:"REDIS_POOL_SIZE" envDefault:"10"`
	MinIdleConns           int `env:"REDIS_MIN_IDLE_CONNS" envDefault:"2"`
	ConnMaxLifetimeMinutes int `env:"REDIS_CONN_MAX_LIFETIME_MINUTES" envDefault:"30"`
	ConnMaxIdleTimeMinutes int `env:"REDIS_CONN_MAX_IDLE_TIME_MINUTES" envDefault:"5"`
	ConnectTimeoutSeconds  int `env:"REDIS_CONNECT_TIMEOUT_SECONDS" envDefault:"5"`
	ReadTimeoutSeconds     int `env:"REDIS_READ_TIMEOUT_SECONDS" envDefault:"3"`
	WriteTimeoutSeconds    int `env:"REDIS_WRITE_TIMEOUT_SECONDS" envDefault:"3"`
	PoolTimeoutSeconds     int `env:"REDIS_POOL_TIMEOUT_SECONDS" envDefault:"4"`

	KeyPrefix         string `env:"REDIS_KEY_PREFIX" envDefault:"api:"`
	DefaultTTLSeconds int    `env:"REDIS_DEFAULT_TTL_SECONDS" envDefault:"3600"`
}

// Addr returns the Redis server address.
func (r RedisConfig) Addr() string {
	return net.JoinHostPort(r.Host, strconv.Itoa(r.Port))
}

func (r RedisConfig) ConnMaxLifetime() time.Duration {
	return time.Duration(r.ConnMaxLifetimeMinutes) * time.Minute
}

func (r RedisConfig) ConnMaxIdleTime() time.Duration {
	return time.Duration(r.ConnMaxIdleTimeMinutes) * time.Minute
}

func (r RedisConfig) ConnectTimeout() time.Duration {
	return time.Duration(r.ConnectTimeoutSeconds) * time.Second
}

func (r RedisConfig) ReadTimeout() time.Duration {
	return time.Duration(r.ReadTimeoutSeconds) * time.Second
}

func (r RedisConfig) WriteTimeout() time.Duration {
	return time.Duration(r.WriteTimeoutSeconds) * time.Second
}

func (r RedisConfig) PoolTimeout() time.Duration {
	return time.Duration(r.PoolTimeoutSeconds) * time.Second
}

func (r RedisConfig) DefaultTTL() time.Duration {
	return time.Duration(r.DefaultTTLSeconds) * time.Second
}

func (r RedisConfig) Validate() error {
	var errs []error

	if strings.TrimSpace(r.Host) == "" {
		errs = append(errs, errors.New("REDIS_HOST must not be empty"))
	}

	if r.Port < 1 || r.Port > 65535 {
		errs = append(errs, errors.New("REDIS_PORT must be between 1 and 65535"))
	}

	if r.Password == "CHANGE_ME" {
		errs = append(errs, errors.New(
			"REDIS_PASSWORD must be configured or left empty",
		))
	}

	if r.DB < 0 {
		errs = append(errs, errors.New("REDIS_DB must not be negative"))
	}

	if r.PoolSize <= 0 {
		errs = append(errs, errors.New("REDIS_POOL_SIZE must be greater than zero"))
	}

	if r.MinIdleConns < 0 || r.MinIdleConns > r.PoolSize {
		errs = append(errs, errors.New(
			"REDIS_MIN_IDLE_CONNS must be between zero and REDIS_POOL_SIZE",
		))
	}

	if r.ConnMaxLifetimeMinutes < 0 {
		errs = append(errs, errors.New(
			"REDIS_CONN_MAX_LIFETIME_MINUTES must not be negative",
		))
	}

	if r.ConnMaxIdleTimeMinutes < 0 {
		errs = append(errs, errors.New(
			"REDIS_CONN_MAX_IDLE_TIME_MINUTES must not be negative",
		))
	}

	if r.ConnectTimeoutSeconds <= 0 {
		errs = append(errs, errors.New(
			"REDIS_CONNECT_TIMEOUT_SECONDS must be greater than zero",
		))
	}

	if r.ReadTimeoutSeconds <= 0 {
		errs = append(errs, errors.New(
			"REDIS_READ_TIMEOUT_SECONDS must be greater than zero",
		))
	}

	if r.WriteTimeoutSeconds <= 0 {
		errs = append(errs, errors.New(
			"REDIS_WRITE_TIMEOUT_SECONDS must be greater than zero",
		))
	}

	if r.PoolTimeoutSeconds <= 0 {
		errs = append(errs, errors.New(
			"REDIS_POOL_TIMEOUT_SECONDS must be greater than zero",
		))
	}

	if r.DefaultTTLSeconds < 0 {
		errs = append(errs, errors.New(
			"REDIS_DEFAULT_TTL_SECONDS must not be negative",
		))
	}

	if strings.ContainsAny(r.KeyPrefix, "\r\n") {
		errs = append(errs, errors.New(
			"REDIS_KEY_PREFIX must not contain newline characters",
		))
	}

	return errors.Join(errs...)
}
