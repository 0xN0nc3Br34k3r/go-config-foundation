package config

import (
	"strings"
	"testing"
)

func validConfigForValidation() *Config {
	return &Config{
		App: AppConfig{
			Name:                          "api",
			Env:                           EnvironmentDevelopment,
			Host:                          "127.0.0.1",
			Port:                          8080,
			Debug:                         false,
			RequestTimeoutSeconds:         30,
			ExternalRequestTimeoutSeconds: 10,
			ShutdownTimeoutSeconds:        30,
		},
		Postgres: PostgresConfig{
			Host:                   "127.0.0.1",
			Port:                   5432,
			User:                   "postgres",
			Password:               "test-postgres-password",
			DB:                     "app",
			SSLMode:                "disable",
			TimeZone:               "UTC",
			MaxOpenConns:           25,
			MaxIdleConns:           10,
			ConnMaxLifetimeMinutes: 30,
			ConnMaxIdleTimeMinutes: 5,
			ConnectTimeoutSeconds:  5,
		},
		Redis: RedisConfig{
			Host:                   "127.0.0.1",
			Port:                   6379,
			DB:                     0,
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
		},
		JWT: JWTConfig{
			User: UserJWTConfig{
				AccessSecret:             strings.Repeat("u", 32),
				RefreshSecret:            strings.Repeat("v", 32),
				AccessTokenExpireMinutes: 15,
				RefreshTokenExpireHours:  168,
				Issuer:                   "api",
				Audience:                 "api-user",
			},
			Admin: AdminJWTConfig{
				AccessSecret:             strings.Repeat("a", 32),
				RefreshSecret:            strings.Repeat("b", 32),
				AccessTokenExpireMinutes: 15,
				RefreshTokenExpireHours:  24,
				Issuer:                   "api",
				Audience:                 "api-admin",
			},
		},
		Path: PathConfig{
			PathSegment: "",
		},
		PasswordHashing: PasswordHashingConfig{
			User: UserPasswordHashingConfig{
				Pepper:        strings.Repeat("p", 32),
				PepperVersion: 1,
				Argon2: Argon2Config{
					MemoryKiB:   65536,
					Iterations:  3,
					Parallelism: 2,
					SaltLength:  16,
					KeyLength:   32,
				},
			},
			Admin: AdminPasswordHashingConfig{
				Pepper:        strings.Repeat("q", 32),
				PepperVersion: 1,
				Argon2: Argon2Config{
					MemoryKiB:   65536,
					Iterations:  3,
					Parallelism: 2,
					SaltLength:  16,
					KeyLength:   32,
				},
			},
		},
		CORS: CORSConfig{
			AllowedOrigins:   []string{"http://localhost:3000"},
			AllowCredentials: true,
			AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
			AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
			MaxAgeSeconds:    600,
		},
		TrustedProxies: TrustedProxiesConfig{
			Proxies: []string{},
		},
		Cookies: CookiesConfig{
			Secure:   false,
			HTTPOnly: true,
			SameSite: "lax",
			Domain:   "",
			Path:     "/",
		},
		CSRF: CSRFConfig{
			Enabled:    true,
			HeaderName: "X-CSRF-Token",
		},
		RateLimit: RateLimitConfig{
			Enabled:       true,
			Requests:      100,
			WindowSeconds: 60,
			Burst:         20,
		},
		HTTP: HTTPConfig{
			ReadTimeoutSeconds:       30,
			ReadHeaderTimeoutSeconds: 5,
			WriteTimeoutSeconds:      30,
			IdleTimeoutSeconds:       60,
			MaxHeaderBytes:           1048576,
			MaxRequestBodyBytes:      10485760,
			ShutdownTimeoutSeconds:   15,
			CompressionEnabled:       true,
			CompressionLevel:         5,
		},
		Logging: LoggingConfig{
			Level:                      "info",
			Format:                     "json",
			Output:                     "stdout",
			AddSource:                  false,
			RequestIDHeader:            "X-Request-ID",
			GenerateRequestIDIfMissing: true,
			RequestIDMaxLength:         128,
		},
	}
}

func TestConfigValidateNil(t *testing.T) {
	var cfg *Config

	err := cfg.Validate()

	if err == nil {
		t.Fatal("Validate() error = nil, want error")
	}

	if !strings.Contains(err.Error(), "config must not be nil") {
		t.Fatalf("Validate() error = %v, want nil configuration error", err)
	}
}

func TestConfigValidateValidConfiguration(t *testing.T) {
	cfg := validConfigForValidation()

	if err := cfg.Validate(); err != nil {
		t.Fatalf("Validate() unexpected error: %v", err)
	}
}

func TestConfigValidateIndividualSections(t *testing.T) {
	tests := []struct {
		name        string
		modify      func(*Config)
		wantMessage string
	}{
		{
			name: "invalid app configuration",
			modify: func(c *Config) {
				c.App.Port = 0
			},
			wantMessage: "app:",
		},
		{
			name: "invalid postgres configuration",
			modify: func(c *Config) {
				c.Postgres.Port = 0
			},
			wantMessage: "postgres:",
		},
		{
			name: "invalid redis configuration",
			modify: func(c *Config) {
				c.Redis.DB = -1
			},
			wantMessage: "redis:",
		},
		{
			name: "invalid JWT configuration",
			modify: func(c *Config) {
				c.JWT.User.AccessSecret = ""
			},
			wantMessage: "jwt:",
		},
		{
			name: "invalid admin API path configuration",
			modify: func(c *Config) {
				c.Path.PathSegment = "invalid"
			},
			wantMessage: "admin_api:",
		},
		{
			name: "invalid password hashing configuration",
			modify: func(c *Config) {
				c.PasswordHashing.User.Pepper = ""
			},
			wantMessage: "password_hashing:",
		},
		{
			name: "invalid CORS configuration",
			modify: func(c *Config) {
				c.CORS.MaxAgeSeconds = -1
			},
			wantMessage: "cors:",
		},
		{
			name: "invalid trusted proxies configuration",
			modify: func(c *Config) {
				c.TrustedProxies.Proxies = []string{"invalid-address"}
			},
			wantMessage: "trusted_proxies:",
		},
		{
			name: "invalid cookies configuration",
			modify: func(c *Config) {
				c.Cookies.SameSite = "invalid"
			},
			wantMessage: "cookies:",
		},
		{
			name: "invalid CSRF configuration",
			modify: func(c *Config) {
				c.CSRF.HeaderName = ""
			},
			wantMessage: "csrf:",
		},
		{
			name: "invalid rate limit configuration",
			modify: func(c *Config) {
				c.RateLimit.Requests = 0
			},
			wantMessage: "rate_limit:",
		},
		{
			name: "invalid HTTP configuration",
			modify: func(c *Config) {
				c.HTTP.ReadTimeoutSeconds = 0
			},
			wantMessage: "http:",
		},
		{
			name: "invalid logging configuration",
			modify: func(c *Config) {
				c.Logging.Level = "trace"
			},
			wantMessage: "logging:",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := validConfigForValidation()
			tt.modify(cfg)

			err := cfg.Validate()

			if err == nil {
				t.Fatal("Validate() error = nil, want error")
			}

			if !strings.Contains(err.Error(), tt.wantMessage) {
				t.Fatalf(
					"Validate() error = %v, want error containing %q",
					err,
					tt.wantMessage,
				)
			}
		})
	}
}

func TestConfigValidateProductionRequirements(t *testing.T) {
	tests := []struct {
		name        string
		modify      func(*Config)
		wantMessage string
	}{
		{
			name: "cookies secure disabled",
			modify: func(c *Config) {
				c.Cookies.Secure = false
			},
			wantMessage: "COOKIE_SECURE must be true in production",
		},
		{
			name: "postgres SSL mode is not verify-full",
			modify: func(c *Config) {
				c.Postgres.SSLMode = "require"
			},
			wantMessage: "POSTGRES_SSL_MODE must be verify-full in production",
		},
		{
			name: "redis TLS disabled",
			modify: func(c *Config) {
				c.Redis.TLSEnabled = false
			},
			wantMessage: "REDIS_TLS_ENABLED must be true in production",
		},
		{
			name: "debug logging enabled",
			modify: func(c *Config) {
				c.Logging.Level = "DEBUG"
			},
			wantMessage: "LOG_LEVEL must not be debug in production",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := validConfigForValidation()

			cfg.App.Env = EnvironmentProduction
			cfg.Cookies.Secure = true
			cfg.Postgres.SSLMode = "verify-full"
			cfg.Redis.TLSEnabled = true

			tt.modify(cfg)

			err := cfg.Validate()

			if err == nil {
				t.Fatal("Validate() error = nil, want error")
			}

			if !strings.Contains(err.Error(), tt.wantMessage) {
				t.Fatalf(
					"Validate() error = %v, want error containing %q",
					err,
					tt.wantMessage,
				)
			}
		})
	}
}

func TestConfigValidateSelectedProductionRequirements(t *testing.T) {
	tests := []struct {
		name    string
		module  Module
		modify  func(*Config)
		wantErr bool
	}{
		{
			name:   "cookies requirement skipped when cookies not selected",
			module: ModuleCookies,
			modify: func(c *Config) {
				c.Cookies.Secure = false
			},
		},
		{
			name:   "cookies requirement enforced when cookies selected",
			module: ModuleCookies,
			modify: func(c *Config) {
				c.Cookies.Secure = false
			},
			wantErr: true,
		},
		{
			name:   "postgres requirement skipped when postgres not selected",
			module: ModulePostgres,
			modify: func(c *Config) {
				c.Postgres.SSLMode = "require"
			},
		},
		{
			name:   "postgres requirement enforced when postgres selected",
			module: ModulePostgres,
			modify: func(c *Config) {
				c.Postgres.SSLMode = "require"
			},
			wantErr: true,
		},
		{
			name:   "redis requirement skipped when redis not selected",
			module: ModuleRedis,
			modify: func(c *Config) {
				c.Redis.TLSEnabled = false
			},
		},
		{
			name:   "redis requirement enforced when redis selected",
			module: ModuleRedis,
			modify: func(c *Config) {
				c.Redis.TLSEnabled = false
			},
			wantErr: true,
		},
		{
			name:   "logging requirement skipped when logging not selected",
			module: ModuleLogging,
			modify: func(c *Config) {
				c.Logging.Level = "DEBUG"
			},
		},
		{
			name:   "logging requirement enforced when logging selected",
			module: ModuleLogging,
			modify: func(c *Config) {
				c.Logging.Level = "DEBUG"
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := validConfigForValidation()

			cfg.App.Env = EnvironmentProduction
			cfg.Cookies.Secure = true
			cfg.Postgres.SSLMode = "verify-full"
			cfg.Redis.TLSEnabled = true
			cfg.Logging.Level = "info"

			cfg.loadedModules = map[Module]struct{}{
				ModuleApp: {},
			}

			if tt.wantErr {
				cfg.loadedModules[tt.module] = struct{}{}
			}

			tt.modify(cfg)

			err := cfg.Validate()

			if (err != nil) != tt.wantErr {
				t.Fatalf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestConfigValidateProductionConfiguration(t *testing.T) {
	cfg := validConfigForValidation()

	cfg.App.Env = EnvironmentProduction
	cfg.Cookies.Secure = true
	cfg.Postgres.SSLMode = "verify-full"
	cfg.Redis.TLSEnabled = true
	cfg.Logging.Level = "info"

	if err := cfg.Validate(); err != nil {
		t.Fatalf("Validate() unexpected error for production configuration: %v", err)
	}
}

func TestConfigValidateShutdownTimeoutRelationship(t *testing.T) {
	tests := []struct {
		name                string
		appShutdownTimeout  int
		httpShutdownTimeout int
		wantErr             bool
	}{
		{
			name:                "HTTP timeout smaller than application timeout",
			appShutdownTimeout:  30,
			httpShutdownTimeout: 15,
		},
		{
			name:                "HTTP timeout equal to application timeout",
			appShutdownTimeout:  15,
			httpShutdownTimeout: 15,
		},
		{
			name:                "HTTP timeout greater than application timeout",
			appShutdownTimeout:  10,
			httpShutdownTimeout: 15,
			wantErr:             true,
		},
		{
			name:                "zero application timeout skips cross validation",
			appShutdownTimeout:  0,
			httpShutdownTimeout: 15,
			wantErr:             true,
		},
		{
			name:                "negative application timeout skips cross validation",
			appShutdownTimeout:  -1,
			httpShutdownTimeout: 15,
			wantErr:             true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := validConfigForValidation()
			cfg.App.ShutdownTimeoutSeconds = tt.appShutdownTimeout
			cfg.HTTP.ShutdownTimeoutSeconds = tt.httpShutdownTimeout

			err := cfg.Validate()

			if (err != nil) != tt.wantErr {
				t.Fatalf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}

			if tt.wantErr && tt.appShutdownTimeout > 0 {
				if !strings.Contains(err.Error(), "HTTP_SHUTDOWN_TIMEOUT_SECONDS") {
					t.Fatalf("Validate() error = %v, want shutdown timeout relationship error", err)
				}
			}
		})
	}
}

func TestConfigValidateSelectedShutdownTimeoutRelationship(t *testing.T) {
	tests := []struct {
		name    string
		modules map[Module]struct{}
		wantErr bool
	}{
		{
			name: "both modules selected and timeout relationship is valid",
			modules: map[Module]struct{}{
				ModuleApp:  {},
				ModuleHTTP: {},
			},
			wantErr: false,
		},
		{
			name: "both modules selected and HTTP timeout exceeds application timeout",
			modules: map[Module]struct{}{
				ModuleApp:  {},
				ModuleHTTP: {},
			},
			wantErr: true,
		},
		{
			name: "only app selected skips cross-module validation",
			modules: map[Module]struct{}{
				ModuleApp: {},
			},
			wantErr: false,
		},
		{
			name: "only HTTP selected skips cross-module validation",
			modules: map[Module]struct{}{
				ModuleHTTP: {},
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := validConfigForValidation()
			cfg.loadedModules = tt.modules

			cfg.App.ShutdownTimeoutSeconds = 10
			cfg.HTTP.ShutdownTimeoutSeconds = 15

			if !tt.wantErr {
				cfg.HTTP.ShutdownTimeoutSeconds = 5
			}

			err := cfg.Validate()

			if (err != nil) != tt.wantErr {
				t.Fatalf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}

			if tt.wantErr && !strings.Contains(
				err.Error(),
				"HTTP_SHUTDOWN_TIMEOUT_SECONDS",
			) {
				t.Fatalf(
					"Validate() error = %v, want shutdown timeout relationship error",
					err,
				)
			}
		})
	}
}

func TestConfigValidateJWTAudienceSeparation(t *testing.T) {
	tests := []struct {
		name    string
		user    string
		admin   string
		wantErr bool
	}{
		{
			name:    "different audiences",
			user:    "api-user",
			admin:   "api-admin",
			wantErr: false,
		},
		{
			name:    "same audiences",
			user:    "api",
			admin:   "api",
			wantErr: true,
		},
		{
			name:    "empty user audience skips cross validation",
			user:    "",
			admin:   "api-admin",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := validConfigForValidation()
			cfg.JWT.User.Audience = tt.user
			cfg.JWT.Admin.Audience = tt.admin

			err := cfg.Validate()

			if (err != nil) != tt.wantErr {
				t.Fatalf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}

			if tt.name == "same audiences" {
				if !strings.Contains(err.Error(), "user and administrator JWT audiences must be different") {
					t.Fatalf("Validate() error = %v, want audience separation error", err)
				}
			}
		})
	}
}

func TestConfigValidateSelectedJWTAudienceSeparation(t *testing.T) {
	tests := []struct {
		name    string
		modules map[Module]struct{}
		user    string
		admin   string
		wantErr bool
	}{
		{
			name: "JWT selected with different audiences",
			modules: map[Module]struct{}{
				ModuleJWT: {},
			},
			user:  "api-user",
			admin: "api-admin",
		},
		{
			name: "JWT selected with identical audiences",
			modules: map[Module]struct{}{
				ModuleJWT: {},
			},
			user:    "api",
			admin:   "api",
			wantErr: true,
		},
		{
			name: "JWT not selected with identical audiences",
			modules: map[Module]struct{}{
				ModuleApp: {},
			},
			user:  "api",
			admin: "api",
		},
		{
			name:    "no modules selected with identical audiences",
			modules: map[Module]struct{}{},
			user:    "api",
			admin:   "api",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := validConfigForValidation()
			cfg.loadedModules = tt.modules
			cfg.JWT.User.Audience = tt.user
			cfg.JWT.Admin.Audience = tt.admin

			err := cfg.Validate()

			if (err != nil) != tt.wantErr {
				t.Fatalf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}

			if tt.wantErr && !strings.Contains(
				err.Error(),
				"user and administrator JWT audiences must be different",
			) {
				t.Fatalf(
					"Validate() error = %v, want audience separation error",
					err,
				)
			}
		})
	}
}

func TestConfigValidatePasswordPepperJWTSecretSeparation(t *testing.T) {
	tests := []struct {
		name    string
		modify  func(*Config)
		wantErr bool
	}{
		{
			name: "different peppers and JWT secrets",
		},
		{
			name: "user pepper reuses user access secret",
			modify: func(c *Config) {
				c.PasswordHashing.User.Pepper = c.JWT.User.AccessSecret
			},
			wantErr: true,
		},
		{
			name: "user pepper reuses admin refresh secret",
			modify: func(c *Config) {
				c.PasswordHashing.User.Pepper = c.JWT.Admin.RefreshSecret
			},
			wantErr: true,
		},
		{
			name: "admin pepper reuses user refresh secret",
			modify: func(c *Config) {
				c.PasswordHashing.Admin.Pepper = c.JWT.User.RefreshSecret
			},
			wantErr: true,
		},
		{
			name: "admin pepper reuses admin access secret",
			modify: func(c *Config) {
				c.PasswordHashing.Admin.Pepper = c.JWT.Admin.AccessSecret
			},
			wantErr: true,
		},
		{
			name: "empty pepper skips cross validation",
			modify: func(c *Config) {
				c.PasswordHashing.User.Pepper = ""
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := validConfigForValidation()

			if tt.modify != nil {
				tt.modify(cfg)
			}

			err := cfg.Validate()

			if (err != nil) != tt.wantErr {
				t.Fatalf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}

			if tt.wantErr && tt.name != "empty pepper skips cross validation" {
				if !strings.Contains(err.Error(), "password peppers must not reuse JWT signing secrets") {
					t.Fatalf("Validate() error = %v, want pepper/JWT separation error", err)
				}
			}
		})
	}
}

func TestConfigValidateSelectedPasswordPepperJWTSecretSeparation(t *testing.T) {
	tests := []struct {
		name    string
		modules map[Module]struct{}
		wantErr bool
	}{
		{
			name: "both modules selected with different secrets",
			modules: map[Module]struct{}{
				ModuleJWT:             {},
				ModulePasswordHashing: {},
			},
		},
		{
			name: "both modules selected with reused secret",
			modules: map[Module]struct{}{
				ModuleJWT:             {},
				ModulePasswordHashing: {},
			},
			wantErr: true,
		},
		{
			name: "only JWT selected skips secret separation",
			modules: map[Module]struct{}{
				ModuleJWT: {},
			},
		},
		{
			name: "only PasswordHashing selected skips secret separation",
			modules: map[Module]struct{}{
				ModulePasswordHashing: {},
			},
		},
		{
			name:    "no modules selected skips secret separation",
			modules: map[Module]struct{}{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := validConfigForValidation()
			cfg.loadedModules = tt.modules

			if tt.wantErr {
				cfg.PasswordHashing.User.Pepper = cfg.JWT.User.AccessSecret
			}

			err := cfg.Validate()

			if (err != nil) != tt.wantErr {
				t.Fatalf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}

			if tt.wantErr && !strings.Contains(
				err.Error(),
				"password peppers must not reuse JWT signing secrets",
			) {
				t.Fatalf(
					"Validate() error = %v, want password pepper/JWT secret separation error",
					err,
				)
			}
		})
	}
}

func TestConfigValidateMultipleErrors(t *testing.T) {
	cfg := validConfigForValidation()

	cfg.App.Port = 0
	cfg.Postgres.Port = 0
	cfg.Redis.DB = -1
	cfg.Cookies.SameSite = "invalid"
	cfg.Logging.Level = "trace"

	err := cfg.Validate()

	if err == nil {
		t.Fatal("Validate() error = nil, want multiple errors")
	}

	expectedMessages := []string{
		"app:",
		"postgres:",
		"redis:",
		"cookies:",
		"logging:",
	}

	for _, message := range expectedMessages {
		if !strings.Contains(err.Error(), message) {
			t.Errorf("Validate() error = %v, want error containing %q", err, message)
		}
	}
}

func TestValidateModulesNilConfig(t *testing.T) {
	var cfg *Config

	err := cfg.validateModules(map[Module]struct{}{})
	if err == nil {
		t.Fatal("expected an error for nil config")
	}

	if err.Error() != "config must not be nil" {
		t.Fatalf("unexpected error: %v", err)
	}
}
