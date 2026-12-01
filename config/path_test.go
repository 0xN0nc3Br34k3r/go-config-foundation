package config

import (
	"strings"
	"testing"
)

func TestPathConfigValidate(t *testing.T) {
	tests := []struct {
		name        string
		pathSegment string
		wantErr     bool
	}{
		{
			name:        "empty path segment is allowed",
			pathSegment: "",
			wantErr:     false,
		},
		{
			name:        "valid lowercase hexadecimal",
			pathSegment: "0123456789abcdef0123456789abcdef",
			wantErr:     false,
		},
		{
			name:        "valid uppercase hexadecimal",
			pathSegment: "0123456789ABCDEF0123456789ABCDEF",
			wantErr:     false,
		},
		{
			name:        "valid mixed case hexadecimal",
			pathSegment: "0123456789aBcDeF0123456789AbCdEf",
			wantErr:     false,
		},
		{
			name:        "too short",
			pathSegment: strings.Repeat("a", 31),
			wantErr:     true,
		},
		{
			name:        "too long",
			pathSegment: strings.Repeat("a", 33),
			wantErr:     true,
		},
		{
			name:        "invalid character",
			pathSegment: "0123456789abcdef0123456789abcdeg",
			wantErr:     true,
		},
		{
			name:        "contains whitespace",
			pathSegment: "0123456789abcdef0123456789abcde ",
			wantErr:     true,
		},
		{
			name:        "contains special characters",
			pathSegment: "0123456789abcdef0123456789abcde!",
			wantErr:     true,
		},
		{
			name:        "contains non-ASCII characters",
			pathSegment: "0123456789abcdef0123456789abcdeé",
			wantErr:     true,
		},
		{
			name:        "all zeros",
			pathSegment: strings.Repeat("0", 32),
			wantErr:     false,
		},
		{
			name:        "all Fs",
			pathSegment: strings.Repeat("F", 32),
			wantErr:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := PathConfig{
				PathSegment: tt.pathSegment,
			}

			err := cfg.Validate()

			if (err != nil) != tt.wantErr {
				t.Fatalf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
