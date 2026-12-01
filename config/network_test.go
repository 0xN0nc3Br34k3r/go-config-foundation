package config

import (
	"strings"
	"testing"
)

func TestTrustedProxiesConfigValidate(t *testing.T) {
	tests := []struct {
		name    string
		proxies []string
		wantErr bool
	}{
		{
			name:    "empty proxy list",
			proxies: nil,
			wantErr: false,
		},
		{
			name:    "empty initialized proxy list",
			proxies: []string{},
			wantErr: false,
		},
		{
			name:    "valid IPv4 address",
			proxies: []string{"192.168.1.1"},
			wantErr: false,
		},
		{
			name:    "valid IPv6 address",
			proxies: []string{"2001:db8::1"},
			wantErr: false,
		},
		{
			name:    "valid IPv4 CIDR",
			proxies: []string{"192.168.1.0/24"},
			wantErr: false,
		},
		{
			name:    "valid IPv6 CIDR",
			proxies: []string{"2001:db8::/32"},
			wantErr: false,
		},
		{
			name:    "valid loopback IPv4",
			proxies: []string{"127.0.0.1"},
			wantErr: false,
		},
		{
			name:    "valid loopback IPv6",
			proxies: []string{"::1"},
			wantErr: false,
		},
		{
			name:    "valid private network",
			proxies: []string{"10.0.0.0/8"},
			wantErr: false,
		},
		{
			name:    "valid multiple proxies",
			proxies: []string{"127.0.0.1", "192.168.1.0/24", "2001:db8::1"},
			wantErr: false,
		},
		{
			name:    "proxy with surrounding whitespace",
			proxies: []string{" 192.168.1.1 "},
			wantErr: false,
		},
		{
			name:    "empty proxy entry",
			proxies: []string{""},
			wantErr: true,
		},
		{
			name:    "whitespace-only proxy entry",
			proxies: []string{"   "},
			wantErr: true,
		},
		{
			name:    "empty entry among valid proxies",
			proxies: []string{"127.0.0.1", "", "192.168.1.1"},
			wantErr: true,
		},
		{
			name:    "invalid IPv4 address",
			proxies: []string{"192.168.1.999"},
			wantErr: true,
		},
		{
			name:    "incomplete IPv4 address",
			proxies: []string{"192.168.1"},
			wantErr: true,
		},
		{
			name:    "invalid IPv6 address",
			proxies: []string{"2001:db8:::1"},
			wantErr: true,
		},
		{
			name:    "invalid CIDR prefix",
			proxies: []string{"192.168.1.0/33"},
			wantErr: true,
		},
		{
			name:    "negative CIDR prefix",
			proxies: []string{"192.168.1.0/-1"},
			wantErr: true,
		},
		{
			name:    "CIDR without prefix",
			proxies: []string{"192.168.1.0"},
			wantErr: false,
		},
		{
			name:    "hostname is not accepted",
			proxies: []string{"proxy.example.com"},
			wantErr: true,
		},
		{
			name:    "wildcard is not accepted",
			proxies: []string{"*"},
			wantErr: true,
		},
		{
			name:    "URL is not accepted",
			proxies: []string{"http://127.0.0.1"},
			wantErr: true,
		},
		{
			name:    "IPv4 with port is not accepted",
			proxies: []string{"127.0.0.1:8080"},
			wantErr: true,
		},
		{
			name:    "IPv6 with port is not accepted",
			proxies: []string{"[::1]:8080"},
			wantErr: true,
		},
		{
			name:    "CIDR with surrounding whitespace",
			proxies: []string{" 10.0.0.0/8 "},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := TrustedProxiesConfig{
				Proxies: tt.proxies,
			}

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

func TestTrustedProxiesConfigValidateMultipleErrors(t *testing.T) {
	cfg := TrustedProxiesConfig{
		Proxies: []string{
			"127.0.0.1",
			"",
			"invalid-address",
			"192.168.1.0/24",
		},
	}

	err := cfg.Validate()
	if err == nil {
		t.Fatal("Validate() expected multiple errors, got nil")
	}

	expectedMessages := []string{
		"TRUSTED_PROXIES must not contain empty entries",
		`invalid trusted proxy address or CIDR "invalid-address"`,
	}

	for _, message := range expectedMessages {
		if !strings.Contains(err.Error(), message) {
			t.Errorf("Validate() error = %q, want it to contain %q", err, message)
		}
	}
}
