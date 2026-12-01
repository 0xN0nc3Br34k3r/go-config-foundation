package config

import "testing"

func TestValidateSecret(t *testing.T) {
	tests := []struct {
		name    string
		secret  string
		wantErr bool
	}{
		{
			name:    "valid secret",
			secret:  "0123456789abcdef0123456789abcdef",
			wantErr: false,
		},
		{
			name:    "empty secret",
			secret:  "",
			wantErr: true,
		},
		{
			name:    "secret too short",
			secret:  "short-secret",
			wantErr: true,
		},
		{
			name:    "placeholder secret",
			secret:  "CHANGE_ME",
			wantErr: true,
		},
		{
			name:    "placeholder with surrounding spaces",
			secret:  " CHANGE_ME ",
			wantErr: true,
		},
		{
			name:    "leading whitespace",
			secret:  " 0123456789abcdef0123456789abcdef",
			wantErr: true,
		},
		{
			name:    "trailing whitespace",
			secret:  "0123456789abcdef0123456789abcdef ",
			wantErr: true,
		},
		{
			name:    "exactly 32 bytes",
			secret:  "0123456789abcdef0123456789abcdef",
			wantErr: false,
		},
		{
			name:    "31 bytes",
			secret:  "0123456789abcdef0123456789abcde",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateSecret("TEST_SECRET", tt.secret)

			if (err != nil) != tt.wantErr {
				t.Fatalf("validateSecret() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestIsHTTPToken(t *testing.T) {
	tests := []struct {
		name  string
		value string
		want  bool
	}{
		{
			name:  "valid uppercase token",
			value: "X-CSRF-TOKEN",
			want:  true,
		},
		{
			name:  "valid lowercase token",
			value: "content-type",
			want:  true,
		},
		{
			name:  "valid token with digits",
			value: "X-Request-ID-123",
			want:  true,
		},
		{
			name:  "valid token with allowed special characters",
			value: "!#$%&'*+-.^_`|~",
			want:  true,
		},
		{
			name:  "empty value",
			value: "",
			want:  false,
		},
		{
			name:  "contains whitespace",
			value: "X Request ID",
			want:  false,
		},
		{
			name:  "contains tab",
			value: "X\tRequest-ID",
			want:  false,
		},
		{
			name:  "contains newline",
			value: "X-Request\nID",
			want:  false,
		},
		{
			name:  "contains colon",
			value: "X:Request-ID",
			want:  false,
		},
		{
			name:  "contains slash",
			value: "X/Request-ID",
			want:  false,
		},
		{
			name:  "contains non ASCII character",
			value: "X-请求-ID",
			want:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := isHTTPToken(tt.value)

			if got != tt.want {
				t.Errorf("isHTTPToken() = %v, want %v", got, tt.want)
			}
		})
	}
}
