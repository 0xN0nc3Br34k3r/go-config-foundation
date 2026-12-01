package config

import (
	"strings"
	"testing"
)

// -----------------------------------------------------------------------------
// Test Fixtures
// -----------------------------------------------------------------------------

func validCookiesConfig() CookiesConfig {
	return CookiesConfig{
		Secure:   true,
		HTTPOnly: true,
		SameSite: "lax",
		Domain:   "example.com",
		Path:     "/",
	}
}

// -----------------------------------------------------------------------------
// Cookie Configuration Validation
// -----------------------------------------------------------------------------

func TestCookiesConfigValidate(t *testing.T) {
	tests := []struct {
		name    string
		modify  func(*CookiesConfig)
		wantErr bool
	}{
		{
			name:    "valid configuration",
			modify:  func(c *CookiesConfig) {},
			wantErr: false,
		},

		// SameSite

		{
			name: "SameSite strict",
			modify: func(c *CookiesConfig) {
				c.SameSite = "strict"
			},
			wantErr: false,
		},
		{
			name: "SameSite lax",
			modify: func(c *CookiesConfig) {
				c.SameSite = "lax"
			},
			wantErr: false,
		},
		{
			name: "SameSite none with Secure",
			modify: func(c *CookiesConfig) {
				c.SameSite = "none"
				c.Secure = true
			},
			wantErr: false,
		},
		{
			name: "SameSite none without Secure",
			modify: func(c *CookiesConfig) {
				c.SameSite = "none"
				c.Secure = false
			},
			wantErr: true,
		},
		{
			name: "SameSite uppercase",
			modify: func(c *CookiesConfig) {
				c.SameSite = "STRICT"
			},
			wantErr: false,
		},
		{
			name: "SameSite mixed case",
			modify: func(c *CookiesConfig) {
				c.SameSite = "LaX"
			},
			wantErr: false,
		},
		{
			name: "SameSite None mixed case requires Secure",
			modify: func(c *CookiesConfig) {
				c.SameSite = "NoNe"
				c.Secure = false
			},
			wantErr: true,
		},
		{
			name: "empty SameSite",
			modify: func(c *CookiesConfig) {
				c.SameSite = ""
			},
			wantErr: true,
		},
		{
			name: "invalid SameSite",
			modify: func(c *CookiesConfig) {
				c.SameSite = "invalid"
			},
			wantErr: true,
		},
		{
			name: "SameSite with whitespace",
			modify: func(c *CookiesConfig) {
				c.SameSite = " lax "
			},
			wantErr: true,
		},

		// Secure and HTTPOnly

		{
			name: "Secure disabled with Lax",
			modify: func(c *CookiesConfig) {
				c.Secure = false
				c.SameSite = "lax"
			},
			wantErr: false,
		},
		{
			name: "Secure disabled with Strict",
			modify: func(c *CookiesConfig) {
				c.Secure = false
				c.SameSite = "strict"
			},
			wantErr: false,
		},
		{
			name: "HTTPOnly disabled",
			modify: func(c *CookiesConfig) {
				c.HTTPOnly = false
			},
			wantErr: false,
		},

		// Path

		{
			name: "root path",
			modify: func(c *CookiesConfig) {
				c.Path = "/"
			},
			wantErr: false,
		},
		{
			name: "nested path",
			modify: func(c *CookiesConfig) {
				c.Path = "/api/v1"
			},
			wantErr: false,
		},
		{
			name: "empty path",
			modify: func(c *CookiesConfig) {
				c.Path = ""
			},
			wantErr: true,
		},
		{
			name: "whitespace path",
			modify: func(c *CookiesConfig) {
				c.Path = "   "
			},
			wantErr: false,
		},
		{
			name: "path without leading slash",
			modify: func(c *CookiesConfig) {
				c.Path = "api/v1"
			},
			wantErr: false,
		},

		// Domain

		{
			name: "empty domain",
			modify: func(c *CookiesConfig) {
				c.Domain = ""
			},
			wantErr: false,
		},
		{
			name: "valid domain",
			modify: func(c *CookiesConfig) {
				c.Domain = "example.com"
			},
			wantErr: false,
		},
		{
			name: "valid subdomain",
			modify: func(c *CookiesConfig) {
				c.Domain = "api.example.com"
			},
			wantErr: false,
		},
		{
			name: "domain with leading dot",
			modify: func(c *CookiesConfig) {
				c.Domain = ".example.com"
			},
			wantErr: false,
		},
		{
			name: "domain with slash",
			modify: func(c *CookiesConfig) {
				c.Domain = "example.com/path"
			},
			wantErr: true,
		},
		{
			name: "domain with carriage return",
			modify: func(c *CookiesConfig) {
				c.Domain = "example.com\r"
			},
			wantErr: true,
		},
		{
			name: "domain with newline",
			modify: func(c *CookiesConfig) {
				c.Domain = "example.com\n"
			},
			wantErr: true,
		},
		{
			name: "domain containing URL scheme",
			modify: func(c *CookiesConfig) {
				c.Domain = "https://example.com"
			},
			wantErr: true,
		},
		{
			name: "domain containing port",
			modify: func(c *CookiesConfig) {
				c.Domain = "example.com:8080"
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := validCookiesConfig()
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

func TestCookiesConfigValidateMultipleErrors(t *testing.T) {
	cfg := validCookiesConfig()
	cfg.SameSite = "invalid"
	cfg.Secure = false
	cfg.Path = ""
	cfg.Domain = "example.com/path"

	err := cfg.Validate()
	if err == nil {
		t.Fatal("Validate() expected multiple errors, got nil")
	}

	expectedMessages := []string{
		"COOKIE_SAME_SITE must be Strict, Lax, or None",
		"COOKIE_PATH must not be empty",
		"COOKIE_DOMAIN must be a hostname, not a URL or path",
	}

	for _, message := range expectedMessages {
		if !strings.Contains(err.Error(), message) {
			t.Errorf("Validate() error = %q, want it to contain %q", err, message)
		}
	}
}
