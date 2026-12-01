package config

import "testing"

func validCSRFConfig() CSRFConfig {
	return CSRFConfig{
		Enabled:    true,
		HeaderName: "X-CSRF-Token",
	}
}

func TestCSRFConfigValidate(t *testing.T) {
	tests := []struct {
		name    string
		modify  func(*CSRFConfig)
		wantErr bool
	}{
		{
			name: "valid configuration",
		},
		{
			name: "disabled CSRF ignores invalid header name",
			modify: func(c *CSRFConfig) {
				c.Enabled = false
				c.HeaderName = ""
			},
		},
		{
			name: "disabled CSRF with invalid header name",
			modify: func(c *CSRFConfig) {
				c.Enabled = false
				c.HeaderName = "invalid header"
			},
		},
		{
			name: "empty header name",
			modify: func(c *CSRFConfig) {
				c.HeaderName = ""
			},
			wantErr: true,
		},
		{
			name: "whitespace header name",
			modify: func(c *CSRFConfig) {
				c.HeaderName = " "
			},
			wantErr: true,
		},
		{
			name: "header name with spaces",
			modify: func(c *CSRFConfig) {
				c.HeaderName = "X CSRF Token"
			},
			wantErr: true,
		},
		{
			name: "header name with lowercase characters",
			modify: func(c *CSRFConfig) {
				c.HeaderName = "x-csrf-token"
			},
		},
		{
			name: "header name with uppercase characters",
			modify: func(c *CSRFConfig) {
				c.HeaderName = "X-CSRF-TOKEN"
			},
		},
		{
			name: "header name with digits",
			modify: func(c *CSRFConfig) {
				c.HeaderName = "X-CSRF-Token-123"
			},
		},
		{
			name: "header name with valid special characters",
			modify: func(c *CSRFConfig) {
				c.HeaderName = "X!#$%&'*+-.^_`|~Token"
			},
		},
		{
			name: "header name with colon",
			modify: func(c *CSRFConfig) {
				c.HeaderName = "X:CSRF:Token"
			},
			wantErr: true,
		},
		{
			name: "header name with slash",
			modify: func(c *CSRFConfig) {
				c.HeaderName = "X/CSRF/Token"
			},
			wantErr: true,
		},
		{
			name: "header name with tab",
			modify: func(c *CSRFConfig) {
				c.HeaderName = "X-CSRF\tToken"
			},
			wantErr: true,
		},
		{
			name: "header name with newline",
			modify: func(c *CSRFConfig) {
				c.HeaderName = "X-CSRF\nToken"
			},
			wantErr: true,
		},
		{
			name: "header name with non-ASCII characters",
			modify: func(c *CSRFConfig) {
				c.HeaderName = "X-CSRF-توکن"
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := validCSRFConfig()

			if tt.modify != nil {
				tt.modify(&cfg)
			}

			err := cfg.Validate()

			if (err != nil) != tt.wantErr {
				t.Fatalf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
