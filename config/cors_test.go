package config

import (
	"strings"
	"testing"
)

// -----------------------------------------------------------------------------
// Test Fixtures
// -----------------------------------------------------------------------------

func validCORSConfig() CORSConfig {
	return CORSConfig{
		AllowedOrigins: []string{
			"https://example.com",
			"http://localhost:3000",
		},
		AllowCredentials: true,
		AllowedMethods: []string{
			"GET",
			"POST",
			"PUT",
			"PATCH",
			"DELETE",
			"OPTIONS",
		},
		AllowedHeaders: []string{
			"Accept",
			"Authorization",
			"Content-Type",
			"X-CSRF-Token",
		},
		MaxAgeSeconds: 600,
	}
}

// -----------------------------------------------------------------------------
// CORS Configuration Validation
// -----------------------------------------------------------------------------

func TestCORSConfigValidate(t *testing.T) {
	tests := []struct {
		name    string
		modify  func(*CORSConfig)
		wantErr bool
	}{
		{
			name:    "valid configuration",
			modify:  func(c *CORSConfig) {},
			wantErr: false,
		},

		// Origins

		{
			name: "empty origins list",
			modify: func(c *CORSConfig) {
				c.AllowedOrigins = nil
			},
			wantErr: false,
		},
		{
			name: "valid HTTPS origin",
			modify: func(c *CORSConfig) {
				c.AllowedOrigins = []string{"https://example.com"}
			},
			wantErr: false,
		},
		{
			name: "valid HTTP localhost origin",
			modify: func(c *CORSConfig) {
				c.AllowedOrigins = []string{"http://localhost:3000"}
			},
			wantErr: false,
		},
		{
			name: "valid origin with port",
			modify: func(c *CORSConfig) {
				c.AllowedOrigins = []string{"https://example.com:8443"}
			},
			wantErr: false,
		},
		{
			name: "valid origin with IPv4 address",
			modify: func(c *CORSConfig) {
				c.AllowedOrigins = []string{"http://127.0.0.1:8080"}
			},
			wantErr: false,
		},
		{
			name: "valid origin with IPv6 address",
			modify: func(c *CORSConfig) {
				c.AllowedOrigins = []string{"http://[::1]:8080"}
			},
			wantErr: false,
		},
		{
			name: "origin with surrounding whitespace",
			modify: func(c *CORSConfig) {
				c.AllowedOrigins = []string{" https://example.com "}
			},
			wantErr: false,
		},
		{
			name: "empty origin entry",
			modify: func(c *CORSConfig) {
				c.AllowedOrigins = []string{"https://example.com", ""}
			},
			wantErr: true,
		},
		{
			name: "whitespace origin entry",
			modify: func(c *CORSConfig) {
				c.AllowedOrigins = []string{"   "}
			},
			wantErr: true,
		},
		{
			name: "wildcard origin with credentials",
			modify: func(c *CORSConfig) {
				c.AllowedOrigins = []string{"*"}
				c.AllowCredentials = true
			},
			wantErr: true,
		},
		{
			name: "wildcard origin without credentials",
			modify: func(c *CORSConfig) {
				c.AllowedOrigins = []string{"*"}
				c.AllowCredentials = false
			},
			wantErr: false,
		},
		{
			name: "wildcard among origins with credentials",
			modify: func(c *CORSConfig) {
				c.AllowedOrigins = []string{
					"https://example.com",
					"*",
				}
				c.AllowCredentials = true
			},
			wantErr: true,
		},
		{
			name: "wildcard among origins without credentials",
			modify: func(c *CORSConfig) {
				c.AllowedOrigins = []string{
					"https://example.com",
					"*",
				}
				c.AllowCredentials = false
			},
			wantErr: false,
		},
		{
			name: "missing origin scheme",
			modify: func(c *CORSConfig) {
				c.AllowedOrigins = []string{"example.com"}
			},
			wantErr: true,
		},
		{
			name: "missing origin host",
			modify: func(c *CORSConfig) {
				c.AllowedOrigins = []string{"https://"}
			},
			wantErr: true,
		},
		{
			name: "unsupported origin scheme",
			modify: func(c *CORSConfig) {
				c.AllowedOrigins = []string{"ftp://example.com"}
			},
			wantErr: true,
		},
		{
			name: "origin with path",
			modify: func(c *CORSConfig) {
				c.AllowedOrigins = []string{"https://example.com/api"}
			},
			wantErr: true,
		},
		{
			name: "origin with trailing slash",
			modify: func(c *CORSConfig) {
				c.AllowedOrigins = []string{"https://example.com/"}
			},
			wantErr: true,
		},
		{
			name: "origin with query",
			modify: func(c *CORSConfig) {
				c.AllowedOrigins = []string{"https://example.com?foo=bar"}
			},
			wantErr: true,
		},
		{
			name: "origin with fragment",
			modify: func(c *CORSConfig) {
				c.AllowedOrigins = []string{"https://example.com#section"}
			},
			wantErr: true,
		},
		{
			name: "origin with username",
			modify: func(c *CORSConfig) {
				c.AllowedOrigins = []string{"https://user@example.com"}
			},
			wantErr: true,
		},
		{
			name: "origin with username and password",
			modify: func(c *CORSConfig) {
				c.AllowedOrigins = []string{"https://user:password@example.com"}
			},
			wantErr: true,
		},
		{
			name: "malformed origin",
			modify: func(c *CORSConfig) {
				c.AllowedOrigins = []string{"https://%zz"}
			},
			wantErr: true,
		},

		// Methods

		{
			name: "empty methods list",
			modify: func(c *CORSConfig) {
				c.AllowedMethods = nil
			},
			wantErr: true,
		},
		{
			name: "valid custom method",
			modify: func(c *CORSConfig) {
				c.AllowedMethods = []string{"GET", "POST"}
			},
			wantErr: false,
		},
		{
			name: "lowercase method",
			modify: func(c *CORSConfig) {
				c.AllowedMethods = []string{"get"}
			},
			wantErr: true,
		},
		{
			name: "mixed case method",
			modify: func(c *CORSConfig) {
				c.AllowedMethods = []string{"Get"}
			},
			wantErr: true,
		},
		{
			name: "method containing whitespace",
			modify: func(c *CORSConfig) {
				c.AllowedMethods = []string{"GET POST"}
			},
			wantErr: true,
		},
		{
			name: "method containing invalid character",
			modify: func(c *CORSConfig) {
				c.AllowedMethods = []string{"GET@"}
			},
			wantErr: true,
		},
		{
			name: "empty method entry",
			modify: func(c *CORSConfig) {
				c.AllowedMethods = []string{"GET", ""}
			},
			wantErr: true,
		},
		{
			name: "valid custom uppercase method token",
			modify: func(c *CORSConfig) {
				c.AllowedMethods = []string{"CUSTOM-METHOD"}
			},
			wantErr: false,
		},

		// Headers

		{
			name: "empty headers list",
			modify: func(c *CORSConfig) {
				c.AllowedHeaders = nil
			},
			wantErr: true,
		},
		{
			name: "valid custom headers",
			modify: func(c *CORSConfig) {
				c.AllowedHeaders = []string{
					"X-Request-ID",
					"X-Custom-Header",
				}
			},
			wantErr: false,
		},
		{
			name: "header with lowercase characters",
			modify: func(c *CORSConfig) {
				c.AllowedHeaders = []string{"content-type"}
			},
			wantErr: false,
		},
		{
			name: "header containing whitespace",
			modify: func(c *CORSConfig) {
				c.AllowedHeaders = []string{"Content Type"}
			},
			wantErr: true,
		},
		{
			name: "header containing colon",
			modify: func(c *CORSConfig) {
				c.AllowedHeaders = []string{"Content-Type:"}
			},
			wantErr: true,
		},
		{
			name: "header containing invalid character",
			modify: func(c *CORSConfig) {
				c.AllowedHeaders = []string{"X-Header@"}
			},
			wantErr: true,
		},
		{
			name: "empty header entry",
			modify: func(c *CORSConfig) {
				c.AllowedHeaders = []string{"Content-Type", ""}
			},
			wantErr: true,
		},
		{
			name: "valid header with special token characters",
			modify: func(c *CORSConfig) {
				c.AllowedHeaders = []string{"X!#$%&'*+-.^_`|~Header"}
			},
			wantErr: false,
		},

		// Max age

		{
			name: "zero max age",
			modify: func(c *CORSConfig) {
				c.MaxAgeSeconds = 0
			},
			wantErr: false,
		},
		{
			name: "positive max age",
			modify: func(c *CORSConfig) {
				c.MaxAgeSeconds = 3600
			},
			wantErr: false,
		},
		{
			name: "negative max age",
			modify: func(c *CORSConfig) {
				c.MaxAgeSeconds = -1
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := validCORSConfig()
			tt.modify(&cfg)

			err := cfg.Validate()

			if (err != nil) != tt.wantErr {
				t.Fatalf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

// -----------------------------------------------------------------------------
// Multiple Validation Errors
// -----------------------------------------------------------------------------

func TestCORSConfigValidateMultipleErrors(t *testing.T) {
	cfg := validCORSConfig()
	cfg.AllowedOrigins = []string{"*"}
	cfg.AllowedMethods = []string{"get"}
	cfg.AllowedHeaders = []string{"Invalid Header"}
	cfg.MaxAgeSeconds = -1

	err := cfg.Validate()
	if err == nil {
		t.Fatal("Validate() expected multiple validation errors, got nil")
	}

	expectedMessages := []string{
		"CORS_ALLOWED_ORIGINS cannot contain '*' when credentials are enabled",
		`invalid CORS method "get"`,
		`invalid CORS header name "Invalid Header"`,
		"CORS_MAX_AGE_SECONDS must not be negative",
	}

	for _, message := range expectedMessages {
		if !strings.Contains(err.Error(), message) {
			t.Errorf("Validate() error = %q, want it to contain %q", err, message)
		}
	}
}
