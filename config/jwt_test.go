package config

import (
	"strings"
	"testing"
	"time"
)

func validUserJWTConfig() UserJWTConfig {
	return UserJWTConfig{
		AccessSecret:             strings.Repeat("a", 32),
		RefreshSecret:            strings.Repeat("b", 32),
		AccessTokenExpireMinutes: 15,
		RefreshTokenExpireHours:  168,
		Issuer:                   "api",
		Audience:                 "api-user",
	}
}

func validAdminJWTConfig() AdminJWTConfig {
	return AdminJWTConfig{
		AccessSecret:             strings.Repeat("c", 32),
		RefreshSecret:            strings.Repeat("d", 32),
		AccessTokenExpireMinutes: 15,
		RefreshTokenExpireHours:  24,
		Issuer:                   "api",
		Audience:                 "api-admin",
	}
}

// -----------------------------------------------------------------------------
// User JWT Configuration
// -----------------------------------------------------------------------------

func TestUserJWTConfigValidate(t *testing.T) {
	tests := []struct {
		name    string
		modify  func(*UserJWTConfig)
		wantErr bool
	}{
		{
			name:    "valid configuration",
			modify:  func(j *UserJWTConfig) {},
			wantErr: false,
		},
		{
			name: "empty access secret",
			modify: func(j *UserJWTConfig) {
				j.AccessSecret = ""
			},
			wantErr: true,
		},
		{
			name: "empty refresh secret",
			modify: func(j *UserJWTConfig) {
				j.RefreshSecret = ""
			},
			wantErr: true,
		},
		{
			name: "access secret too short",
			modify: func(j *UserJWTConfig) {
				j.AccessSecret = strings.Repeat("a", 31)
			},
			wantErr: true,
		},
		{
			name: "refresh secret too short",
			modify: func(j *UserJWTConfig) {
				j.RefreshSecret = strings.Repeat("b", 31)
			},
			wantErr: true,
		},
		{
			name: "placeholder access secret",
			modify: func(j *UserJWTConfig) {
				j.AccessSecret = "CHANGE_ME"
			},
			wantErr: true,
		},
		{
			name: "placeholder refresh secret",
			modify: func(j *UserJWTConfig) {
				j.RefreshSecret = "CHANGE_ME"
			},
			wantErr: true,
		},
		{
			name: "same access and refresh secrets",
			modify: func(j *UserJWTConfig) {
				j.RefreshSecret = j.AccessSecret
			},
			wantErr: true,
		},
		{
			name: "zero access token expiration",
			modify: func(j *UserJWTConfig) {
				j.AccessTokenExpireMinutes = 0
			},
			wantErr: true,
		},
		{
			name: "negative access token expiration",
			modify: func(j *UserJWTConfig) {
				j.AccessTokenExpireMinutes = -1
			},
			wantErr: true,
		},
		{
			name: "zero refresh token expiration",
			modify: func(j *UserJWTConfig) {
				j.RefreshTokenExpireHours = 0
			},
			wantErr: true,
		},
		{
			name: "negative refresh token expiration",
			modify: func(j *UserJWTConfig) {
				j.RefreshTokenExpireHours = -1
			},
			wantErr: true,
		},
		{
			name: "empty issuer",
			modify: func(j *UserJWTConfig) {
				j.Issuer = ""
			},
			wantErr: true,
		},
		{
			name: "whitespace issuer",
			modify: func(j *UserJWTConfig) {
				j.Issuer = "   "
			},
			wantErr: true,
		},
		{
			name: "empty audience",
			modify: func(j *UserJWTConfig) {
				j.Audience = ""
			},
			wantErr: true,
		},
		{
			name: "whitespace audience",
			modify: func(j *UserJWTConfig) {
				j.Audience = "   "
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := validUserJWTConfig()
			tt.modify(&cfg)

			err := cfg.Validate()

			if (err != nil) != tt.wantErr {
				t.Fatalf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

// -----------------------------------------------------------------------------
// Admin JWT Configuration
// -----------------------------------------------------------------------------

func TestAdminJWTConfigValidate(t *testing.T) {
	tests := []struct {
		name    string
		modify  func(*AdminJWTConfig)
		wantErr bool
	}{
		{
			name:    "valid configuration",
			modify:  func(j *AdminJWTConfig) {},
			wantErr: false,
		},
		{
			name: "empty access secret",
			modify: func(j *AdminJWTConfig) {
				j.AccessSecret = ""
			},
			wantErr: true,
		},
		{
			name: "empty refresh secret",
			modify: func(j *AdminJWTConfig) {
				j.RefreshSecret = ""
			},
			wantErr: true,
		},
		{
			name: "access secret too short",
			modify: func(j *AdminJWTConfig) {
				j.AccessSecret = strings.Repeat("a", 31)
			},
			wantErr: true,
		},
		{
			name: "refresh secret too short",
			modify: func(j *AdminJWTConfig) {
				j.RefreshSecret = strings.Repeat("b", 31)
			},
			wantErr: true,
		},
		{
			name: "placeholder access secret",
			modify: func(j *AdminJWTConfig) {
				j.AccessSecret = "CHANGE_ME"
			},
			wantErr: true,
		},
		{
			name: "placeholder refresh secret",
			modify: func(j *AdminJWTConfig) {
				j.RefreshSecret = "CHANGE_ME"
			},
			wantErr: true,
		},
		{
			name: "same access and refresh secrets",
			modify: func(j *AdminJWTConfig) {
				j.RefreshSecret = j.AccessSecret
			},
			wantErr: true,
		},
		{
			name: "zero access token expiration",
			modify: func(j *AdminJWTConfig) {
				j.AccessTokenExpireMinutes = 0
			},
			wantErr: true,
		},
		{
			name: "negative access token expiration",
			modify: func(j *AdminJWTConfig) {
				j.AccessTokenExpireMinutes = -1
			},
			wantErr: true,
		},
		{
			name: "zero refresh token expiration",
			modify: func(j *AdminJWTConfig) {
				j.RefreshTokenExpireHours = 0
			},
			wantErr: true,
		},
		{
			name: "negative refresh token expiration",
			modify: func(j *AdminJWTConfig) {
				j.RefreshTokenExpireHours = -1
			},
			wantErr: true,
		},
		{
			name: "empty issuer",
			modify: func(j *AdminJWTConfig) {
				j.Issuer = ""
			},
			wantErr: true,
		},
		{
			name: "whitespace issuer",
			modify: func(j *AdminJWTConfig) {
				j.Issuer = "   "
			},
			wantErr: true,
		},
		{
			name: "empty audience",
			modify: func(j *AdminJWTConfig) {
				j.Audience = ""
			},
			wantErr: true,
		},
		{
			name: "whitespace audience",
			modify: func(j *AdminJWTConfig) {
				j.Audience = "   "
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := validAdminJWTConfig()
			tt.modify(&cfg)

			err := cfg.Validate()

			if (err != nil) != tt.wantErr {
				t.Fatalf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

// -----------------------------------------------------------------------------
// JWT Secret Validation
// -----------------------------------------------------------------------------

func TestValidateJWTSecrets(t *testing.T) {
	tests := []struct {
		name    string
		access  string
		refresh string
		wantErr bool
	}{
		{
			name:    "valid distinct secrets",
			access:  strings.Repeat("a", 32),
			refresh: strings.Repeat("b", 32),
			wantErr: false,
		},
		{
			name:    "empty access secret",
			access:  "",
			refresh: strings.Repeat("b", 32),
			wantErr: true,
		},
		{
			name:    "empty refresh secret",
			access:  strings.Repeat("a", 32),
			refresh: "",
			wantErr: true,
		},
		{
			name:    "both secrets empty",
			access:  "",
			refresh: "",
			wantErr: true,
		},
		{
			name:    "identical secrets",
			access:  strings.Repeat("a", 32),
			refresh: strings.Repeat("a", 32),
			wantErr: true,
		},
		{
			name:    "access secret too short",
			access:  strings.Repeat("a", 31),
			refresh: strings.Repeat("b", 32),
			wantErr: true,
		},
		{
			name:    "refresh secret too short",
			access:  strings.Repeat("a", 32),
			refresh: strings.Repeat("b", 31),
			wantErr: true,
		},
		{
			name:    "placeholder access secret",
			access:  "CHANGE_ME",
			refresh: strings.Repeat("b", 32),
			wantErr: true,
		},
		{
			name:    "placeholder refresh secret",
			access:  strings.Repeat("a", 32),
			refresh: "CHANGE_ME",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateJWTSecrets(tt.access, tt.refresh)

			if (err != nil) != tt.wantErr {
				t.Fatalf("validateJWTSecrets() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

// -----------------------------------------------------------------------------
// JWT Configuration Cross-Validation
// -----------------------------------------------------------------------------

func TestJWTConfigValidate(t *testing.T) {
	tests := []struct {
		name    string
		modify  func(*JWTConfig)
		wantErr bool
	}{
		{
			name:    "valid user and admin configurations",
			modify:  func(j *JWTConfig) {},
			wantErr: false,
		},
		{
			name: "user access equals admin access",
			modify: func(j *JWTConfig) {
				j.Admin.AccessSecret = j.User.AccessSecret
			},
			wantErr: true,
		},
		{
			name: "user access equals admin refresh",
			modify: func(j *JWTConfig) {
				j.Admin.RefreshSecret = j.User.AccessSecret
			},
			wantErr: true,
		},
		{
			name: "user refresh equals admin access",
			modify: func(j *JWTConfig) {
				j.Admin.AccessSecret = j.User.RefreshSecret
			},
			wantErr: true,
		},
		{
			name: "user refresh equals admin refresh",
			modify: func(j *JWTConfig) {
				j.Admin.RefreshSecret = j.User.RefreshSecret
			},
			wantErr: true,
		},
		{
			name: "user access equals user refresh",
			modify: func(j *JWTConfig) {
				j.User.RefreshSecret = j.User.AccessSecret
			},
			wantErr: true,
		},
		{
			name: "admin access equals admin refresh",
			modify: func(j *JWTConfig) {
				j.Admin.RefreshSecret = j.Admin.AccessSecret
			},
			wantErr: true,
		},
		{
			name: "invalid user configuration",
			modify: func(j *JWTConfig) {
				j.User.AccessTokenExpireMinutes = 0
			},
			wantErr: true,
		},
		{
			name: "invalid admin configuration",
			modify: func(j *JWTConfig) {
				j.Admin.RefreshTokenExpireHours = 0
			},
			wantErr: true,
		},
		{
			name: "empty user secret does not trigger duplicate check",
			modify: func(j *JWTConfig) {
				j.User.AccessSecret = ""
				j.Admin.AccessSecret = ""
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := JWTConfig{
				User:  validUserJWTConfig(),
				Admin: validAdminJWTConfig(),
			}
			tt.modify(&cfg)

			err := cfg.Validate()

			if (err != nil) != tt.wantErr {
				t.Fatalf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

// -----------------------------------------------------------------------------
// Token Duration Helpers
// -----------------------------------------------------------------------------

func TestUserJWTConfigTokenTTL(t *testing.T) {
	cfg := validUserJWTConfig()

	if got, want := cfg.AccessTokenTTL(), 15*time.Minute; got != want {
		t.Errorf("AccessTokenTTL() = %v, want %v", got, want)
	}

	if got, want := cfg.RefreshTokenTTL(), 168*time.Hour; got != want {
		t.Errorf("RefreshTokenTTL() = %v, want %v", got, want)
	}
}

func TestAdminJWTConfigTokenTTL(t *testing.T) {
	cfg := validAdminJWTConfig()

	if got, want := cfg.AccessTokenTTL(), 15*time.Minute; got != want {
		t.Errorf("AccessTokenTTL() = %v, want %v", got, want)
	}

	if got, want := cfg.RefreshTokenTTL(), 24*time.Hour; got != want {
		t.Errorf("RefreshTokenTTL() = %v, want %v", got, want)
	}
}
