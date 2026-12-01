package config

import "testing"

func validAppConfig() AppConfig {
	return AppConfig{
		Name:                          "api",
		Env:                           EnvironmentDevelopment,
		Host:                          "127.0.0.1",
		Port:                          8080,
		Debug:                         false,
		RequestTimeoutSeconds:         30,
		ExternalRequestTimeoutSeconds: 10,
		ShutdownTimeoutSeconds:        30,
	}
}

func TestAppConfigValidate(t *testing.T) {
	tests := []struct {
		name    string
		config  AppConfig
		wantErr bool
	}{
		{
			name:    "valid development configuration",
			config:  validAppConfig(),
			wantErr: false,
		},
		{
			name: "valid testing configuration",
			config: func() AppConfig {
				cfg := validAppConfig()
				cfg.Env = EnvironmentTesting
				return cfg
			}(),
			wantErr: false,
		},
		{
			name: "valid production configuration",
			config: func() AppConfig {
				cfg := validAppConfig()
				cfg.Env = EnvironmentProduction
				return cfg
			}(),
			wantErr: false,
		},
		{
			name: "empty application name",
			config: func() AppConfig {
				cfg := validAppConfig()
				cfg.Name = ""
				return cfg
			}(),
			wantErr: true,
		},
		{
			name: "empty application host",
			config: func() AppConfig {
				cfg := validAppConfig()
				cfg.Host = ""
				return cfg
			}(),
			wantErr: true,
		},
		{
			name: "invalid environment",
			config: func() AppConfig {
				cfg := validAppConfig()
				cfg.Env = "staging"
				return cfg
			}(),
			wantErr: true,
		},
		{
			name: "zero port",
			config: func() AppConfig {
				cfg := validAppConfig()
				cfg.Port = 0
				return cfg
			}(),
			wantErr: true,
		},
		{
			name: "negative port",
			config: func() AppConfig {
				cfg := validAppConfig()
				cfg.Port = -1
				return cfg
			}(),
			wantErr: true,
		},
		{
			name: "port above maximum",
			config: func() AppConfig {
				cfg := validAppConfig()
				cfg.Port = 65536
				return cfg
			}(),
			wantErr: true,
		},
		{
			name: "minimum valid port",
			config: func() AppConfig {
				cfg := validAppConfig()
				cfg.Port = 1
				return cfg
			}(),
			wantErr: false,
		},
		{
			name: "maximum valid port",
			config: func() AppConfig {
				cfg := validAppConfig()
				cfg.Port = 65535
				return cfg
			}(),
			wantErr: false,
		},
		{
			name: "negative request timeout",
			config: func() AppConfig {
				cfg := validAppConfig()
				cfg.RequestTimeoutSeconds = -1
				return cfg
			}(),
			wantErr: true,
		},
		{
			name: "zero request timeout",
			config: func() AppConfig {
				cfg := validAppConfig()
				cfg.RequestTimeoutSeconds = 0
				return cfg
			}(),
			wantErr: true,
		},
		{
			name: "zero external request timeout",
			config: func() AppConfig {
				cfg := validAppConfig()
				cfg.ExternalRequestTimeoutSeconds = 0
				return cfg
			}(),
			wantErr: true,
		},
		{
			name: "negative external request timeout",
			config: func() AppConfig {
				cfg := validAppConfig()
				cfg.ExternalRequestTimeoutSeconds = -1
				return cfg
			}(),
			wantErr: true,
		},
		{
			name: "zero shutdown timeout",
			config: func() AppConfig {
				cfg := validAppConfig()
				cfg.ShutdownTimeoutSeconds = 0
				return cfg
			}(),
			wantErr: true,
		},
		{
			name: "negative shutdown timeout",
			config: func() AppConfig {
				cfg := validAppConfig()
				cfg.ShutdownTimeoutSeconds = -1
				return cfg
			}(),
			wantErr: true,
		},
		{
			name: "debug enabled in production",
			config: func() AppConfig {
				cfg := validAppConfig()
				cfg.Env = EnvironmentProduction
				cfg.Debug = true
				return cfg
			}(),
			wantErr: true,
		},
		{
			name: "debug enabled in development",
			config: func() AppConfig {
				cfg := validAppConfig()
				cfg.Debug = true
				return cfg
			}(),
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.config.Validate()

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

func TestAppConfigEnvironmentHelpers(t *testing.T) {
	tests := []struct {
		name            string
		env             string
		wantDevelopment bool
		wantTesting     bool
		wantProduction  bool
	}{
		{
			name:            "development environment",
			env:             EnvironmentDevelopment,
			wantDevelopment: true,
		},
		{
			name:        "testing environment",
			env:         EnvironmentTesting,
			wantTesting: true,
		},
		{
			name:           "production environment",
			env:            EnvironmentProduction,
			wantProduction: true,
		},
		{
			name: "unknown environment",
			env:  "unknown",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := AppConfig{Env: tt.env}

			if got := cfg.IsDevelopment(); got != tt.wantDevelopment {
				t.Errorf("IsDevelopment() = %v, want %v", got, tt.wantDevelopment)
			}

			if got := cfg.IsTesting(); got != tt.wantTesting {
				t.Errorf("IsTesting() = %v, want %v", got, tt.wantTesting)
			}

			if got := cfg.IsProduction(); got != tt.wantProduction {
				t.Errorf("IsProduction() = %v, want %v", got, tt.wantProduction)
			}
		})
	}
}

func TestAppConfigAddr(t *testing.T) {
	tests := []struct {
		name string
		host string
		port int
		want string
	}{
		{
			name: "localhost",
			host: "127.0.0.1",
			port: 8080,
			want: "127.0.0.1:8080",
		},
		{
			name: "all interfaces",
			host: "0.0.0.0",
			port: 3000,
			want: "0.0.0.0:3000",
		},
		{
			name: "IPv6 loopback",
			host: "::1",
			port: 8080,
			want: "[::1]:8080",
		},
		{
			name: "IPv6 address",
			host: "2001:db8::1",
			port: 9000,
			want: "[2001:db8::1]:9000",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := AppConfig{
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
