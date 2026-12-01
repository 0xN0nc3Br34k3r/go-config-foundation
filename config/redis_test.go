package config

import (
	"testing"
	"time"
)

func validRedisConfig() RedisConfig {
	return RedisConfig{
		Host:                   "127.0.0.1",
		Port:                   6379,
		Username:               "",
		Password:               "",
		DB:                     0,
		TLSEnabled:             false,
		PoolSize:               10,
		MinIdleConns:           2,
		ConnMaxLifetimeMinutes: 30,
		ConnMaxIdleTimeMinutes: 5,
		ConnectTimeoutSeconds:  5,
		ReadTimeoutSeconds:     3,
		WriteTimeoutSeconds:    3,
		PoolTimeoutSeconds:     4,
		KeyPrefix:              "api:",
		DefaultTTLSeconds:      3600,
	}
}

func TestRedisConfigValidate(t *testing.T) {
	tests := []struct {
		name    string
		modify  func(*RedisConfig)
		wantErr bool
	}{
		{
			name: "valid configuration",
		},
		{
			name: "empty password is allowed",
			modify: func(c *RedisConfig) {
				c.Password = ""
			},
		},
		{
			name: "configured password is allowed",
			modify: func(c *RedisConfig) {
				c.Password = "strong-test-password"
			},
		},
		{
			name: "placeholder password is rejected",
			modify: func(c *RedisConfig) {
				c.Password = "CHANGE_ME"
			},
			wantErr: true,
		},
		{
			name: "empty host",
			modify: func(c *RedisConfig) {
				c.Host = ""
			},
			wantErr: true,
		},
		{
			name: "whitespace host",
			modify: func(c *RedisConfig) {
				c.Host = "   "
			},
			wantErr: true,
		},
		{
			name: "zero port",
			modify: func(c *RedisConfig) {
				c.Port = 0
			},
			wantErr: true,
		},
		{
			name: "negative port",
			modify: func(c *RedisConfig) {
				c.Port = -1
			},
			wantErr: true,
		},
		{
			name: "port above maximum",
			modify: func(c *RedisConfig) {
				c.Port = 65536
			},
			wantErr: true,
		},
		{
			name: "minimum valid port",
			modify: func(c *RedisConfig) {
				c.Port = 1
			},
		},
		{
			name: "maximum valid port",
			modify: func(c *RedisConfig) {
				c.Port = 65535
			},
		},
		{
			name: "negative database index",
			modify: func(c *RedisConfig) {
				c.DB = -1
			},
			wantErr: true,
		},
		{
			name: "zero database index",
			modify: func(c *RedisConfig) {
				c.DB = 0
			},
		},
		{
			name: "positive database index",
			modify: func(c *RedisConfig) {
				c.DB = 5
			},
		},
		{
			name: "zero pool size",
			modify: func(c *RedisConfig) {
				c.PoolSize = 0
			},
			wantErr: true,
		},
		{
			name: "negative pool size",
			modify: func(c *RedisConfig) {
				c.PoolSize = -1
			},
			wantErr: true,
		},
		{
			name: "negative minimum idle connections",
			modify: func(c *RedisConfig) {
				c.MinIdleConns = -1
			},
			wantErr: true,
		},
		{
			name: "minimum idle connections exceed pool size",
			modify: func(c *RedisConfig) {
				c.PoolSize = 10
				c.MinIdleConns = 11
			},
			wantErr: true,
		},
		{
			name: "zero minimum idle connections",
			modify: func(c *RedisConfig) {
				c.MinIdleConns = 0
			},
		},
		{
			name: "minimum idle connections equal pool size",
			modify: func(c *RedisConfig) {
				c.MinIdleConns = 10
			},
		},
		{
			name: "negative connection maximum lifetime",
			modify: func(c *RedisConfig) {
				c.ConnMaxLifetimeMinutes = -1
			},
			wantErr: true,
		},
		{
			name: "zero connection maximum lifetime",
			modify: func(c *RedisConfig) {
				c.ConnMaxLifetimeMinutes = 0
			},
		},
		{
			name: "negative connection maximum idle time",
			modify: func(c *RedisConfig) {
				c.ConnMaxIdleTimeMinutes = -1
			},
			wantErr: true,
		},
		{
			name: "zero connection maximum idle time",
			modify: func(c *RedisConfig) {
				c.ConnMaxIdleTimeMinutes = 0
			},
		},
		{
			name: "zero connection timeout",
			modify: func(c *RedisConfig) {
				c.ConnectTimeoutSeconds = 0
			},
			wantErr: true,
		},
		{
			name: "negative connection timeout",
			modify: func(c *RedisConfig) {
				c.ConnectTimeoutSeconds = -1
			},
			wantErr: true,
		},
		{
			name: "zero read timeout",
			modify: func(c *RedisConfig) {
				c.ReadTimeoutSeconds = 0
			},
			wantErr: true,
		},
		{
			name: "negative read timeout",
			modify: func(c *RedisConfig) {
				c.ReadTimeoutSeconds = -1
			},
			wantErr: true,
		},
		{
			name: "zero write timeout",
			modify: func(c *RedisConfig) {
				c.WriteTimeoutSeconds = 0
			},
			wantErr: true,
		},
		{
			name: "negative write timeout",
			modify: func(c *RedisConfig) {
				c.WriteTimeoutSeconds = -1
			},
			wantErr: true,
		},
		{
			name: "zero pool timeout",
			modify: func(c *RedisConfig) {
				c.PoolTimeoutSeconds = 0
			},
			wantErr: true,
		},
		{
			name: "negative pool timeout",
			modify: func(c *RedisConfig) {
				c.PoolTimeoutSeconds = -1
			},
			wantErr: true,
		},
		{
			name: "negative default TTL",
			modify: func(c *RedisConfig) {
				c.DefaultTTLSeconds = -1
			},
			wantErr: true,
		},
		{
			name: "zero default TTL",
			modify: func(c *RedisConfig) {
				c.DefaultTTLSeconds = 0
			},
		},
		{
			name: "positive default TTL",
			modify: func(c *RedisConfig) {
				c.DefaultTTLSeconds = 3600
			},
		},
		{
			name: "key prefix containing newline",
			modify: func(c *RedisConfig) {
				c.KeyPrefix = "api:\n"
			},
			wantErr: true,
		},
		{
			name: "key prefix containing carriage return",
			modify: func(c *RedisConfig) {
				c.KeyPrefix = "api:\r"
			},
			wantErr: true,
		},
		{
			name: "empty key prefix is allowed",
			modify: func(c *RedisConfig) {
				c.KeyPrefix = ""
			},
		},
		{
			name: "key prefix with normal characters",
			modify: func(c *RedisConfig) {
				c.KeyPrefix = "my-app:cache:"
			},
		},
		{
			name: "TLS enabled",
			modify: func(c *RedisConfig) {
				c.TLSEnabled = true
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := validRedisConfig()

			if tt.modify != nil {
				tt.modify(&cfg)
			}

			err := cfg.Validate()

			if (err != nil) != tt.wantErr {
				t.Fatalf(
					"Validate() error = %v, wantErr = %v",
					err,
					tt.wantErr,
				)
			}
		})
	}
}

func TestRedisConfigAddr(t *testing.T) {
	tests := []struct {
		name string
		host string
		port int
		want string
	}{
		{
			name: "localhost",
			host: "127.0.0.1",
			port: 6379,
			want: "127.0.0.1:6379",
		},
		{
			name: "all interfaces",
			host: "0.0.0.0",
			port: 6379,
			want: "0.0.0.0:6379",
		},
		{
			name: "IPv6 loopback",
			host: "::1",
			port: 6379,
			want: "[::1]:6379",
		},
		{
			name: "IPv6 address",
			host: "2001:db8::1",
			port: 6380,
			want: "[2001:db8::1]:6380",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := RedisConfig{
				Host: tt.host,
				Port: tt.port,
			}

			got := cfg.Addr()

			if got != tt.want {
				t.Errorf("Addr() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestRedisConfigDurationHelpers(t *testing.T) {
	cfg := RedisConfig{
		ConnMaxLifetimeMinutes: 30,
		ConnMaxIdleTimeMinutes: 5,
		ConnectTimeoutSeconds:  5,
		ReadTimeoutSeconds:     3,
		WriteTimeoutSeconds:    4,
		PoolTimeoutSeconds:     6,
		DefaultTTLSeconds:      3600,
	}

	tests := []struct {
		name string
		got  time.Duration
		want time.Duration
	}{
		{
			name: "connection maximum lifetime",
			got:  cfg.ConnMaxLifetime(),
			want: 30 * time.Minute,
		},
		{
			name: "connection maximum idle time",
			got:  cfg.ConnMaxIdleTime(),
			want: 5 * time.Minute,
		},
		{
			name: "connection timeout",
			got:  cfg.ConnectTimeout(),
			want: 5 * time.Second,
		},
		{
			name: "read timeout",
			got:  cfg.ReadTimeout(),
			want: 3 * time.Second,
		},
		{
			name: "write timeout",
			got:  cfg.WriteTimeout(),
			want: 4 * time.Second,
		},
		{
			name: "pool timeout",
			got:  cfg.PoolTimeout(),
			want: 6 * time.Second,
		},
		{
			name: "default TTL",
			got:  cfg.DefaultTTL(),
			want: time.Hour,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.got != tt.want {
				t.Errorf("duration = %v, want %v", tt.got, tt.want)
			}
		})
	}
}
