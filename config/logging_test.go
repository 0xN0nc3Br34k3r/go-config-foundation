package config

import "testing"

func validLoggingConfig() LoggingConfig {
	return LoggingConfig{
		Level:                      "info",
		Format:                     "json",
		Output:                     "stdout",
		AddSource:                  false,
		RequestIDHeader:            "X-Request-ID",
		GenerateRequestIDIfMissing: true,
		RequestIDMaxLength:         128,
	}
}

func TestLoggingConfigValidate(t *testing.T) {
	tests := []struct {
		name    string
		modify  func(*LoggingConfig)
		wantErr bool
	}{
		{
			name: "valid configuration",
		},

		// Log level validation.
		{
			name: "debug log level",
			modify: func(l *LoggingConfig) {
				l.Level = "debug"
			},
		},
		{
			name: "info log level",
			modify: func(l *LoggingConfig) {
				l.Level = "info"
			},
		},
		{
			name: "warn log level",
			modify: func(l *LoggingConfig) {
				l.Level = "warn"
			},
		},
		{
			name: "error log level",
			modify: func(l *LoggingConfig) {
				l.Level = "error"
			},
		},
		{
			name: "uppercase log level",
			modify: func(l *LoggingConfig) {
				l.Level = "DEBUG"
			},
		},
		{
			name: "mixed case log level",
			modify: func(l *LoggingConfig) {
				l.Level = "WaRn"
			},
		},
		{
			name: "invalid log level",
			modify: func(l *LoggingConfig) {
				l.Level = "trace"
			},
			wantErr: true,
		},
		{
			name: "empty log level",
			modify: func(l *LoggingConfig) {
				l.Level = ""
			},
			wantErr: true,
		},

		// Log format validation.
		{
			name: "JSON log format",
			modify: func(l *LoggingConfig) {
				l.Format = "json"
			},
		},
		{
			name: "console log format",
			modify: func(l *LoggingConfig) {
				l.Format = "console"
			},
		},
		{
			name: "uppercase log format",
			modify: func(l *LoggingConfig) {
				l.Format = "JSON"
			},
		},
		{
			name: "mixed case log format",
			modify: func(l *LoggingConfig) {
				l.Format = "Console"
			},
		},
		{
			name: "invalid log format",
			modify: func(l *LoggingConfig) {
				l.Format = "text"
			},
			wantErr: true,
		},
		{
			name: "empty log format",
			modify: func(l *LoggingConfig) {
				l.Format = ""
			},
			wantErr: true,
		},

		// Log output validation.
		{
			name: "stdout output",
			modify: func(l *LoggingConfig) {
				l.Output = "stdout"
			},
		},
		{
			name: "stderr output",
			modify: func(l *LoggingConfig) {
				l.Output = "stderr"
			},
		},
		{
			name: "uppercase output",
			modify: func(l *LoggingConfig) {
				l.Output = "STDERR"
			},
		},
		{
			name: "mixed case output",
			modify: func(l *LoggingConfig) {
				l.Output = "StdOut"
			},
		},
		{
			name: "invalid output",
			modify: func(l *LoggingConfig) {
				l.Output = "file"
			},
			wantErr: true,
		},
		{
			name: "empty output",
			modify: func(l *LoggingConfig) {
				l.Output = ""
			},
			wantErr: true,
		},

		// Request ID header validation.
		{
			name: "valid request ID header",
		},
		{
			name: "lowercase request ID header",
			modify: func(l *LoggingConfig) {
				l.RequestIDHeader = "x-request-id"
			},
		},
		{
			name: "request ID header with digits",
			modify: func(l *LoggingConfig) {
				l.RequestIDHeader = "X-Request-ID-123"
			},
		},
		{
			name: "request ID header with valid special characters",
			modify: func(l *LoggingConfig) {
				l.RequestIDHeader = "X!#$%&'*+-.^_`|~Request"
			},
		},
		{
			name: "empty request ID header",
			modify: func(l *LoggingConfig) {
				l.RequestIDHeader = ""
			},
			wantErr: true,
		},
		{
			name: "request ID header with spaces",
			modify: func(l *LoggingConfig) {
				l.RequestIDHeader = "X Request ID"
			},
			wantErr: true,
		},
		{
			name: "request ID header with colon",
			modify: func(l *LoggingConfig) {
				l.RequestIDHeader = "X:Request:ID"
			},
			wantErr: true,
		},
		{
			name: "request ID header with newline",
			modify: func(l *LoggingConfig) {
				l.RequestIDHeader = "X-Request\nID"
			},
			wantErr: true,
		},
		{
			name: "request ID header with non-ASCII characters",
			modify: func(l *LoggingConfig) {
				l.RequestIDHeader = "X-Request-ID-شناسه"
			},
			wantErr: true,
		},

		// Request ID maximum length validation.
		{
			name: "minimum request ID maximum length",
			modify: func(l *LoggingConfig) {
				l.RequestIDMaxLength = 1
			},
		},
		{
			name: "large request ID maximum length",
			modify: func(l *LoggingConfig) {
				l.RequestIDMaxLength = 4096
			},
		},
		{
			name: "zero request ID maximum length",
			modify: func(l *LoggingConfig) {
				l.RequestIDMaxLength = 0
			},
			wantErr: true,
		},
		{
			name: "negative request ID maximum length",
			modify: func(l *LoggingConfig) {
				l.RequestIDMaxLength = -1
			},
			wantErr: true,
		},

		// Boolean options.
		{
			name: "source information enabled",
			modify: func(l *LoggingConfig) {
				l.AddSource = true
			},
		},
		{
			name: "request ID generation disabled",
			modify: func(l *LoggingConfig) {
				l.GenerateRequestIDIfMissing = false
			},
		},

		// Multiple validation errors.
		{
			name: "multiple invalid values",
			modify: func(l *LoggingConfig) {
				l.Level = "trace"
				l.Format = "text"
				l.Output = "file"
				l.RequestIDHeader = ""
				l.RequestIDMaxLength = 0
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := validLoggingConfig()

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
