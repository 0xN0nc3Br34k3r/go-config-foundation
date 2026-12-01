package config

import (
	"strings"
	"testing"
)

// -----------------------------------------------------------------------------
// Test Fixtures
// -----------------------------------------------------------------------------

func validArgon2Config() Argon2Config {
	return Argon2Config{
		MemoryKiB:   65536,
		Iterations:  3,
		Parallelism: 2,
		SaltLength:  16,
		KeyLength:   32,
	}
}

func validUserPasswordHashingConfig() UserPasswordHashingConfig {
	return UserPasswordHashingConfig{
		Pepper:        strings.Repeat("u", 32),
		PepperVersion: 1,
		Argon2:        validArgon2Config(),
	}
}

func validAdminPasswordHashingConfig() AdminPasswordHashingConfig {
	return AdminPasswordHashingConfig{
		Pepper:        strings.Repeat("a", 32),
		PepperVersion: 1,
		Argon2:        validArgon2Config(),
	}
}

// -----------------------------------------------------------------------------
// Argon2 Configuration
// -----------------------------------------------------------------------------

func TestArgon2ConfigValidate(t *testing.T) {
	tests := []struct {
		name    string
		modify  func(*Argon2Config)
		wantErr bool
	}{
		{
			name:    "valid configuration",
			modify:  func(a *Argon2Config) {},
			wantErr: false,
		},
		{
			name: "zero memory",
			modify: func(a *Argon2Config) {
				a.MemoryKiB = 0
			},
			wantErr: true,
		},
		{
			name: "zero iterations",
			modify: func(a *Argon2Config) {
				a.Iterations = 0
			},
			wantErr: true,
		},
		{
			name: "zero parallelism",
			modify: func(a *Argon2Config) {
				a.Parallelism = 0
			},
			wantErr: true,
		},
		{
			name: "memory below minimum for parallelism",
			modify: func(a *Argon2Config) {
				a.MemoryKiB = 15
				a.Parallelism = 2
			},
			wantErr: true,
		},
		{
			name: "memory exactly at minimum for parallelism",
			modify: func(a *Argon2Config) {
				a.MemoryKiB = 16
				a.Parallelism = 2
			},
			wantErr: false,
		},
		{
			name: "memory above minimum for parallelism",
			modify: func(a *Argon2Config) {
				a.MemoryKiB = 32
				a.Parallelism = 2
			},
			wantErr: false,
		},
		{
			name: "minimum memory for one lane",
			modify: func(a *Argon2Config) {
				a.MemoryKiB = 8
				a.Parallelism = 1
			},
			wantErr: false,
		},
		{
			name: "memory below minimum for four lanes",
			modify: func(a *Argon2Config) {
				a.MemoryKiB = 31
				a.Parallelism = 4
			},
			wantErr: true,
		},
		{
			name: "minimum memory for four lanes",
			modify: func(a *Argon2Config) {
				a.MemoryKiB = 32
				a.Parallelism = 4
			},
			wantErr: false,
		},
		{
			name: "salt length below minimum",
			modify: func(a *Argon2Config) {
				a.SaltLength = 15
			},
			wantErr: true,
		},
		{
			name: "salt length exactly at minimum",
			modify: func(a *Argon2Config) {
				a.SaltLength = 16
			},
			wantErr: false,
		},
		{
			name: "key length below minimum",
			modify: func(a *Argon2Config) {
				a.KeyLength = 15
			},
			wantErr: true,
		},
		{
			name: "key length exactly at minimum",
			modify: func(a *Argon2Config) {
				a.KeyLength = 16
			},
			wantErr: false,
		},
		{
			name: "all parameters invalid",
			modify: func(a *Argon2Config) {
				a.MemoryKiB = 0
				a.Iterations = 0
				a.Parallelism = 0
				a.SaltLength = 0
				a.KeyLength = 0
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := validArgon2Config()
			tt.modify(&cfg)

			err := cfg.Validate()

			if (err != nil) != tt.wantErr {
				t.Fatalf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

// -----------------------------------------------------------------------------
// User Password Hashing Configuration
// -----------------------------------------------------------------------------

func TestUserPasswordHashingConfigValidate(t *testing.T) {
	tests := []struct {
		name    string
		modify  func(*UserPasswordHashingConfig)
		wantErr bool
	}{
		{
			name:    "valid configuration",
			modify:  func(p *UserPasswordHashingConfig) {},
			wantErr: false,
		},
		{
			name: "empty pepper",
			modify: func(p *UserPasswordHashingConfig) {
				p.Pepper = ""
			},
			wantErr: true,
		},
		{
			name: "short pepper",
			modify: func(p *UserPasswordHashingConfig) {
				p.Pepper = strings.Repeat("u", 31)
			},
			wantErr: true,
		},
		{
			name: "placeholder pepper",
			modify: func(p *UserPasswordHashingConfig) {
				p.Pepper = "CHANGE_ME"
			},
			wantErr: true,
		},
		{
			name: "pepper with leading whitespace",
			modify: func(p *UserPasswordHashingConfig) {
				p.Pepper = " " + strings.Repeat("u", 32)
			},
			wantErr: true,
		},
		{
			name: "pepper with trailing whitespace",
			modify: func(p *UserPasswordHashingConfig) {
				p.Pepper = strings.Repeat("u", 32) + " "
			},
			wantErr: true,
		},
		{
			name: "zero pepper version",
			modify: func(p *UserPasswordHashingConfig) {
				p.PepperVersion = 0
			},
			wantErr: true,
		},
		{
			name: "invalid Argon2 configuration",
			modify: func(p *UserPasswordHashingConfig) {
				p.Argon2.Iterations = 0
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := validUserPasswordHashingConfig()
			tt.modify(&cfg)

			err := cfg.Validate()

			if (err != nil) != tt.wantErr {
				t.Fatalf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

// -----------------------------------------------------------------------------
// Admin Password Hashing Configuration
// -----------------------------------------------------------------------------

func TestAdminPasswordHashingConfigValidate(t *testing.T) {
	tests := []struct {
		name    string
		modify  func(*AdminPasswordHashingConfig)
		wantErr bool
	}{
		{
			name:    "valid configuration",
			modify:  func(p *AdminPasswordHashingConfig) {},
			wantErr: false,
		},
		{
			name: "empty pepper",
			modify: func(p *AdminPasswordHashingConfig) {
				p.Pepper = ""
			},
			wantErr: true,
		},
		{
			name: "short pepper",
			modify: func(p *AdminPasswordHashingConfig) {
				p.Pepper = strings.Repeat("a", 31)
			},
			wantErr: true,
		},
		{
			name: "placeholder pepper",
			modify: func(p *AdminPasswordHashingConfig) {
				p.Pepper = "CHANGE_ME"
			},
			wantErr: true,
		},
		{
			name: "pepper with leading whitespace",
			modify: func(p *AdminPasswordHashingConfig) {
				p.Pepper = " " + strings.Repeat("a", 32)
			},
			wantErr: true,
		},
		{
			name: "pepper with trailing whitespace",
			modify: func(p *AdminPasswordHashingConfig) {
				p.Pepper = strings.Repeat("a", 32) + " "
			},
			wantErr: true,
		},
		{
			name: "zero pepper version",
			modify: func(p *AdminPasswordHashingConfig) {
				p.PepperVersion = 0
			},
			wantErr: true,
		},
		{
			name: "invalid Argon2 configuration",
			modify: func(p *AdminPasswordHashingConfig) {
				p.Argon2.MemoryKiB = 0
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := validAdminPasswordHashingConfig()
			tt.modify(&cfg)

			err := cfg.Validate()

			if (err != nil) != tt.wantErr {
				t.Fatalf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

// -----------------------------------------------------------------------------
// Combined Password Hashing Configuration
// -----------------------------------------------------------------------------

func TestPasswordHashingConfigValidate(t *testing.T) {
	tests := []struct {
		name    string
		modify  func(*PasswordHashingConfig)
		wantErr bool
	}{
		{
			name:    "valid user and admin configurations",
			modify:  func(p *PasswordHashingConfig) {},
			wantErr: false,
		},
		{
			name: "same user and admin peppers",
			modify: func(p *PasswordHashingConfig) {
				p.Admin.Pepper = p.User.Pepper
			},
			wantErr: true,
		},
		{
			name: "different user and admin peppers",
			modify: func(p *PasswordHashingConfig) {
				p.User.Pepper = strings.Repeat("x", 32)
				p.Admin.Pepper = strings.Repeat("y", 32)
			},
			wantErr: false,
		},
		{
			name: "invalid user configuration",
			modify: func(p *PasswordHashingConfig) {
				p.User.PepperVersion = 0
			},
			wantErr: true,
		},
		{
			name: "invalid admin configuration",
			modify: func(p *PasswordHashingConfig) {
				p.Admin.Argon2.KeyLength = 8
			},
			wantErr: true,
		},
		{
			name: "both configurations invalid",
			modify: func(p *PasswordHashingConfig) {
				p.User.Pepper = ""
				p.Admin.Pepper = ""
			},
			wantErr: true,
		},
		{
			name: "empty user pepper does not trigger duplicate check",
			modify: func(p *PasswordHashingConfig) {
				p.User.Pepper = ""
				p.Admin.Pepper = ""
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := PasswordHashingConfig{
				User:  validUserPasswordHashingConfig(),
				Admin: validAdminPasswordHashingConfig(),
			}
			tt.modify(&cfg)

			err := cfg.Validate()

			if (err != nil) != tt.wantErr {
				t.Fatalf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
