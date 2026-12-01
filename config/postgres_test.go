package config

import (
	"net"
	"net/url"
	"strconv"
	"testing"
	"time"
)

func validPostgresConfig() PostgresConfig {
	return PostgresConfig{
		Host:                   "127.0.0.1",
		Port:                   5432,
		User:                   "postgres",
		Password:               "strong-test-password",
		DB:                     "app",
		SSLMode:                "disable",
		TimeZone:               "UTC",
		MaxOpenConns:           25,
		MaxIdleConns:           10,
		ConnMaxLifetimeMinutes: 30,
		ConnMaxIdleTimeMinutes: 5,
		ConnectTimeoutSeconds:  5,
	}
}

func TestPostgresConfigValidate(t *testing.T) {
	tests := []struct {
		name    string
		modify  func(*PostgresConfig)
		wantErr bool
	}{
		{
			name: "valid configuration",
		},
		{
			name: "empty host",
			modify: func(c *PostgresConfig) {
				c.Host = ""
			},
			wantErr: true,
		},
		{
			name: "empty user",
			modify: func(c *PostgresConfig) {
				c.User = ""
			},
			wantErr: true,
		},
		{
			name: "empty password",
			modify: func(c *PostgresConfig) {
				c.Password = ""
			},
			wantErr: true,
		},
		{
			name: "placeholder password",
			modify: func(c *PostgresConfig) {
				c.Password = "CHANGE_ME"
			},
			wantErr: true,
		},
		{
			name: "empty database",
			modify: func(c *PostgresConfig) {
				c.DB = ""
			},
			wantErr: true,
		},
		{
			name: "invalid SSL mode",
			modify: func(c *PostgresConfig) {
				c.SSLMode = "invalid"
			},
			wantErr: true,
		},
		{
			name: "empty timezone",
			modify: func(c *PostgresConfig) {
				c.TimeZone = ""
			},
			wantErr: true,
		},
		{
			name: "zero port",
			modify: func(c *PostgresConfig) {
				c.Port = 0
			},
			wantErr: true,
		},
		{
			name: "negative port",
			modify: func(c *PostgresConfig) {
				c.Port = -1
			},
			wantErr: true,
		},
		{
			name: "port above maximum",
			modify: func(c *PostgresConfig) {
				c.Port = 65536
			},
			wantErr: true,
		},
		{
			name: "minimum valid port",
			modify: func(c *PostgresConfig) {
				c.Port = 1
			},
		},
		{
			name: "maximum valid port",
			modify: func(c *PostgresConfig) {
				c.Port = 65535
			},
		},
		{
			name: "zero maximum open connections",
			modify: func(c *PostgresConfig) {
				c.MaxOpenConns = 0
			},
			wantErr: true,
		},
		{
			name: "negative maximum open connections",
			modify: func(c *PostgresConfig) {
				c.MaxOpenConns = -1
			},
			wantErr: true,
		},
		{
			name: "negative maximum idle connections",
			modify: func(c *PostgresConfig) {
				c.MaxIdleConns = -1
			},
			wantErr: true,
		},
		{
			name: "idle connections exceed open connections",
			modify: func(c *PostgresConfig) {
				c.MaxOpenConns = 10
				c.MaxIdleConns = 11
			},
			wantErr: true,
		},
		{
			name: "zero idle connections",
			modify: func(c *PostgresConfig) {
				c.MaxIdleConns = 0
			},
		},
		{
			name: "idle connections equal open connections",
			modify: func(c *PostgresConfig) {
				c.MaxOpenConns = 10
				c.MaxIdleConns = 10
			},
		},
		{
			name: "negative connection maximum lifetime",
			modify: func(c *PostgresConfig) {
				c.ConnMaxLifetimeMinutes = -1
			},
			wantErr: true,
		},
		{
			name: "zero connection maximum lifetime",
			modify: func(c *PostgresConfig) {
				c.ConnMaxLifetimeMinutes = 0
			},
		},
		{
			name: "negative connection maximum idle time",
			modify: func(c *PostgresConfig) {
				c.ConnMaxIdleTimeMinutes = -1
			},
			wantErr: true,
		},
		{
			name: "zero connection maximum idle time",
			modify: func(c *PostgresConfig) {
				c.ConnMaxIdleTimeMinutes = 0
			},
		},
		{
			name: "zero connection timeout",
			modify: func(c *PostgresConfig) {
				c.ConnectTimeoutSeconds = 0
			},
			wantErr: true,
		},
		{
			name: "negative connection timeout",
			modify: func(c *PostgresConfig) {
				c.ConnectTimeoutSeconds = -1
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := validPostgresConfig()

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

func TestPostgresConfigDSN(t *testing.T) {
	tests := []struct {
		name     string
		modify   func(*PostgresConfig)
		wantHost string
		wantPath string
	}{
		{
			name:     "standard connection",
			wantHost: "127.0.0.1:5432",
			wantPath: "/app",
		},
		{
			name: "IPv6 connection",
			modify: func(c *PostgresConfig) {
				c.Host = "::1"
			},
			wantHost: "[::1]:5432",
			wantPath: "/app",
		},
		{
			name: "custom database and port",
			modify: func(c *PostgresConfig) {
				c.DB = "my_database"
				c.Port = 6432
			},
			wantHost: "127.0.0.1:6432",
			wantPath: "/my_database",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := validPostgresConfig()

			if tt.modify != nil {
				tt.modify(&cfg)
			}

			dsn := cfg.DSN()

			parsed, err := url.Parse(dsn)
			if err != nil {
				t.Fatalf("url.Parse() error = %v", err)
			}

			if parsed.Scheme != "postgres" {
				t.Errorf("scheme = %q, want %q", parsed.Scheme, "postgres")
			}

			if parsed.Host != tt.wantHost {
				t.Errorf("host = %q, want %q", parsed.Host, tt.wantHost)
			}

			if parsed.Path != tt.wantPath {
				t.Errorf("path = %q, want %q", parsed.Path, tt.wantPath)
			}

			if parsed.User.Username() != cfg.User {
				t.Errorf(
					"username = %q, want %q",
					parsed.User.Username(),
					cfg.User,
				)
			}

			password, ok := parsed.User.Password()
			if !ok {
				t.Fatal("DSN does not contain a password")
			}

			if password != cfg.Password {
				t.Errorf("password = %q, want %q", password, cfg.Password)
			}

			query := parsed.Query()

			if got := query.Get("sslmode"); got != cfg.SSLMode {
				t.Errorf("sslmode = %q, want %q", got, cfg.SSLMode)
			}

			if got := query.Get("timezone"); got != cfg.TimeZone {
				t.Errorf("timezone = %q, want %q", got, cfg.TimeZone)
			}
		})
	}
}

func TestPostgresConfigDSNSpecialCharacters(t *testing.T) {
	cfg := validPostgresConfig()
	cfg.User = "user@domain"
	cfg.Password = "p@ss:/?#&=+%"
	cfg.DB = "my database"
	cfg.TimeZone = "America/New_York"

	dsn := cfg.DSN()

	parsed, err := url.Parse(dsn)
	if err != nil {
		t.Fatalf("url.Parse() error = %v", err)
	}

	username := parsed.User.Username()
	if username != cfg.User {
		t.Errorf("username = %q, want %q", username, cfg.User)
	}

	password, ok := parsed.User.Password()
	if !ok {
		t.Fatal("DSN does not contain a password")
	}

	if password != cfg.Password {
		t.Errorf("password = %q, want %q", password, cfg.Password)
	}

	if parsed.Path != "/my database" {
		t.Errorf("database path = %q, want %q", parsed.Path, "/my database")
	}

	if got := parsed.Query().Get("timezone"); got != cfg.TimeZone {
		t.Errorf("timezone = %q, want %q", got, cfg.TimeZone)
	}
}

func TestPostgresConfigDurationHelpers(t *testing.T) {
	cfg := PostgresConfig{
		ConnMaxLifetimeMinutes: 30,
		ConnMaxIdleTimeMinutes: 5,
		ConnectTimeoutSeconds:  10,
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
			want: 10 * time.Second,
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

func TestPostgresConfigDSNIPv6Host(t *testing.T) {
	cfg := validPostgresConfig()
	cfg.Host = "2001:db8::1"

	parsed, err := url.Parse(cfg.DSN())
	if err != nil {
		t.Fatalf("url.Parse() error = %v", err)
	}

	host, port, err := net.SplitHostPort(parsed.Host)
	if err != nil {
		t.Fatalf("net.SplitHostPort() error = %v", err)
	}

	if host != cfg.Host {
		t.Errorf("host = %q, want %q", host, cfg.Host)
	}

	if port != strconv.Itoa(cfg.Port) {
		t.Errorf("port = %q, want %q", port, strconv.Itoa(cfg.Port))
	}
}
