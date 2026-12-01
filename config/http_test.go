package config

import (
	"testing"
	"time"
)

func validHTTPConfig() HTTPConfig {
	return HTTPConfig{
		ReadTimeoutSeconds:       30,
		ReadHeaderTimeoutSeconds: 5,
		WriteTimeoutSeconds:      30,
		IdleTimeoutSeconds:       60,
		MaxHeaderBytes:           1048576,
		MaxRequestBodyBytes:      10485760,
		ShutdownTimeoutSeconds:   15,
		CompressionEnabled:       true,
		CompressionLevel:         5,
	}
}

func TestHTTPConfigValidate(t *testing.T) {
	tests := []struct {
		name    string
		modify  func(*HTTPConfig)
		wantErr bool
	}{
		{
			name: "valid configuration",
		},
		{
			name: "minimum valid timeout values",
			modify: func(h *HTTPConfig) {
				h.ReadTimeoutSeconds = 1
				h.ReadHeaderTimeoutSeconds = 1
				h.WriteTimeoutSeconds = 1
				h.IdleTimeoutSeconds = 1
				h.ShutdownTimeoutSeconds = 1
			},
		},
		{
			name: "minimum valid size values",
			modify: func(h *HTTPConfig) {
				h.MaxHeaderBytes = 1
				h.MaxRequestBodyBytes = 1
			},
		},
		{
			name: "compression level minimum",
			modify: func(h *HTTPConfig) {
				h.CompressionLevel = 1
			},
		},
		{
			name: "compression level maximum",
			modify: func(h *HTTPConfig) {
				h.CompressionLevel = 9
			},
		},
		{
			name: "compression disabled ignores invalid level",
			modify: func(h *HTTPConfig) {
				h.CompressionEnabled = false
				h.CompressionLevel = 0
			},
		},
		{
			name: "compression disabled with negative level",
			modify: func(h *HTTPConfig) {
				h.CompressionEnabled = false
				h.CompressionLevel = -1
			},
		},
		{
			name: "zero read timeout",
			modify: func(h *HTTPConfig) {
				h.ReadTimeoutSeconds = 0
			},
			wantErr: true,
		},
		{
			name: "negative read timeout",
			modify: func(h *HTTPConfig) {
				h.ReadTimeoutSeconds = -1
			},
			wantErr: true,
		},
		{
			name: "zero read header timeout",
			modify: func(h *HTTPConfig) {
				h.ReadHeaderTimeoutSeconds = 0
			},
			wantErr: true,
		},
		{
			name: "negative read header timeout",
			modify: func(h *HTTPConfig) {
				h.ReadHeaderTimeoutSeconds = -1
			},
			wantErr: true,
		},
		{
			name: "zero write timeout",
			modify: func(h *HTTPConfig) {
				h.WriteTimeoutSeconds = 0
			},
			wantErr: true,
		},
		{
			name: "negative write timeout",
			modify: func(h *HTTPConfig) {
				h.WriteTimeoutSeconds = -1
			},
			wantErr: true,
		},
		{
			name: "zero idle timeout",
			modify: func(h *HTTPConfig) {
				h.IdleTimeoutSeconds = 0
			},
			wantErr: true,
		},
		{
			name: "negative idle timeout",
			modify: func(h *HTTPConfig) {
				h.IdleTimeoutSeconds = -1
			},
			wantErr: true,
		},
		{
			name: "zero maximum header bytes",
			modify: func(h *HTTPConfig) {
				h.MaxHeaderBytes = 0
			},
			wantErr: true,
		},
		{
			name: "negative maximum header bytes",
			modify: func(h *HTTPConfig) {
				h.MaxHeaderBytes = -1
			},
			wantErr: true,
		},
		{
			name: "zero maximum request body bytes",
			modify: func(h *HTTPConfig) {
				h.MaxRequestBodyBytes = 0
			},
			wantErr: true,
		},
		{
			name: "negative maximum request body bytes",
			modify: func(h *HTTPConfig) {
				h.MaxRequestBodyBytes = -1
			},
			wantErr: true,
		},
		{
			name: "zero shutdown timeout",
			modify: func(h *HTTPConfig) {
				h.ShutdownTimeoutSeconds = 0
			},
			wantErr: true,
		},
		{
			name: "negative shutdown timeout",
			modify: func(h *HTTPConfig) {
				h.ShutdownTimeoutSeconds = -1
			},
			wantErr: true,
		},
		{
			name: "compression level below minimum",
			modify: func(h *HTTPConfig) {
				h.CompressionLevel = 0
			},
			wantErr: true,
		},
		{
			name: "compression level above maximum",
			modify: func(h *HTTPConfig) {
				h.CompressionLevel = 10
			},
			wantErr: true,
		},
		{
			name: "multiple invalid values",
			modify: func(h *HTTPConfig) {
				h.ReadTimeoutSeconds = 0
				h.ReadHeaderTimeoutSeconds = -1
				h.MaxHeaderBytes = 0
				h.MaxRequestBodyBytes = -1
				h.CompressionLevel = 10
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := validHTTPConfig()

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

func TestHTTPConfigDurations(t *testing.T) {
	tests := []struct {
		name   string
		config HTTPConfig
		check  func(HTTPConfig) time.Duration
		want   time.Duration
	}{
		{
			name: "read timeout",
			config: HTTPConfig{
				ReadTimeoutSeconds: 30,
			},
			check: func(h HTTPConfig) time.Duration {
				return h.ReadTimeout()
			},
			want: 30 * time.Second,
		},
		{
			name: "read header timeout",
			config: HTTPConfig{
				ReadHeaderTimeoutSeconds: 5,
			},
			check: func(h HTTPConfig) time.Duration {
				return h.ReadHeaderTimeout()
			},
			want: 5 * time.Second,
		},
		{
			name: "write timeout",
			config: HTTPConfig{
				WriteTimeoutSeconds: 45,
			},
			check: func(h HTTPConfig) time.Duration {
				return h.WriteTimeout()
			},
			want: 45 * time.Second,
		},
		{
			name: "idle timeout",
			config: HTTPConfig{
				IdleTimeoutSeconds: 60,
			},
			check: func(h HTTPConfig) time.Duration {
				return h.IdleTimeout()
			},
			want: 60 * time.Second,
		},
		{
			name: "shutdown timeout",
			config: HTTPConfig{
				ShutdownTimeoutSeconds: 15,
			},
			check: func(h HTTPConfig) time.Duration {
				return h.ShutdownTimeout()
			},
			want: 15 * time.Second,
		},
		{
			name: "zero duration",
			config: HTTPConfig{
				ReadTimeoutSeconds: 0,
			},
			check: func(h HTTPConfig) time.Duration {
				return h.ReadTimeout()
			},
			want: 0,
		},
		{
			name: "negative duration",
			config: HTTPConfig{
				ReadTimeoutSeconds: -10,
			},
			check: func(h HTTPConfig) time.Duration {
				return h.ReadTimeout()
			},
			want: -10 * time.Second,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.check(tt.config)

			if got != tt.want {
				t.Errorf("duration = %v, want %v", got, tt.want)
			}
		})
	}
}
