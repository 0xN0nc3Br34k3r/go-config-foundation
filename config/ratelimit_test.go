package config

import (
	"testing"
	"time"
)

func validRateLimitConfig() RateLimitConfig {
	return RateLimitConfig{
		Enabled:       true,
		Requests:      100,
		WindowSeconds: 60,
		Burst:         20,
	}
}

func TestRateLimitConfigValidate(t *testing.T) {
	tests := []struct {
		name    string
		modify  func(*RateLimitConfig)
		wantErr bool
	}{
		{
			name: "valid configuration",
		},
		{
			name: "valid configuration with minimum values",
			modify: func(r *RateLimitConfig) {
				r.Requests = 1
				r.WindowSeconds = 1
				r.Burst = 1
			},
		},
		{
			name: "disabled rate limiting",
			modify: func(r *RateLimitConfig) {
				r.Enabled = false
				r.Requests = 0
				r.WindowSeconds = 0
				r.Burst = 0
			},
		},
		{
			name: "disabled rate limiting ignores negative values",
			modify: func(r *RateLimitConfig) {
				r.Enabled = false
				r.Requests = -1
				r.WindowSeconds = -1
				r.Burst = -1
			},
		},
		{
			name: "zero requests",
			modify: func(r *RateLimitConfig) {
				r.Requests = 0
			},
			wantErr: true,
		},
		{
			name: "negative requests",
			modify: func(r *RateLimitConfig) {
				r.Requests = -1
			},
			wantErr: true,
		},
		{
			name: "zero window",
			modify: func(r *RateLimitConfig) {
				r.WindowSeconds = 0
			},
			wantErr: true,
		},
		{
			name: "negative window",
			modify: func(r *RateLimitConfig) {
				r.WindowSeconds = -1
			},
			wantErr: true,
		},
		{
			name: "zero burst",
			modify: func(r *RateLimitConfig) {
				r.Burst = 0
			},
			wantErr: true,
		},
		{
			name: "negative burst",
			modify: func(r *RateLimitConfig) {
				r.Burst = -1
			},
			wantErr: true,
		},
		{
			name: "multiple invalid values",
			modify: func(r *RateLimitConfig) {
				r.Requests = 0
				r.WindowSeconds = -1
				r.Burst = 0
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := validRateLimitConfig()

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

func TestRateLimitConfigWindow(t *testing.T) {
	tests := []struct {
		name          string
		windowSeconds int
		want          time.Duration
	}{
		{
			name:          "one second",
			windowSeconds: 1,
			want:          time.Second,
		},
		{
			name:          "one minute",
			windowSeconds: 60,
			want:          time.Minute,
		},
		{
			name:          "one hour",
			windowSeconds: 3600,
			want:          time.Hour,
		},
		{
			name:          "zero seconds",
			windowSeconds: 0,
			want:          0,
		},
		{
			name:          "negative seconds",
			windowSeconds: -10,
			want:          -10 * time.Second,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := RateLimitConfig{
				WindowSeconds: tt.windowSeconds,
			}

			got := cfg.Window()

			if got != tt.want {
				t.Errorf("Window() = %v, want %v", got, tt.want)
			}
		})
	}
}
