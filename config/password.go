package config

import (
	"errors"
	"fmt"
)

type PasswordHashingConfig struct {
	User  UserPasswordHashingConfig
	Admin AdminPasswordHashingConfig
}

func (p PasswordHashingConfig) Validate() error {
	var errs []error

	if err := p.User.Validate(); err != nil {
		errs = append(errs, err)
	}

	if err := p.Admin.Validate(); err != nil {
		errs = append(errs, err)
	}

	if p.User.Pepper != "" && p.User.Pepper == p.Admin.Pepper {
		errs = append(errs, errors.New(
			"user and administrator password peppers must be different",
		))
	}

	return errors.Join(errs...)
}

type UserPasswordHashingConfig struct {
	Pepper        string       `env:"USER_PASSWORD_PEPPER"`
	PepperVersion uint32       `env:"USER_PASSWORD_PEPPER_VERSION" envDefault:"1"`
	Argon2        Argon2Config `envPrefix:"USER_PASSWORD_ARGON2_"`
}

func (p UserPasswordHashingConfig) Validate() error {
	var errs []error

	if err := validateSecret("user password pepper", p.Pepper); err != nil {
		errs = append(errs, err)
	}

	if p.PepperVersion == 0 {
		errs = append(errs, errors.New(
			"USER_PASSWORD_PEPPER_VERSION must be greater than zero",
		))
	}

	if err := p.Argon2.Validate(); err != nil {
		errs = append(errs, fmt.Errorf("user Argon2: %w", err))
	}

	return errors.Join(errs...)
}

type AdminPasswordHashingConfig struct {
	Pepper        string       `env:"ADMIN_PASSWORD_PEPPER"`
	PepperVersion uint32       `env:"ADMIN_PASSWORD_PEPPER_VERSION" envDefault:"1"`
	Argon2        Argon2Config `envPrefix:"ADMIN_PASSWORD_ARGON2_"`
}

func (p AdminPasswordHashingConfig) Validate() error {
	var errs []error

	if err := validateSecret("admin password pepper", p.Pepper); err != nil {
		errs = append(errs, err)
	}

	if p.PepperVersion == 0 {
		errs = append(errs, errors.New(
			"ADMIN_PASSWORD_PEPPER_VERSION must be greater than zero",
		))
	}

	if err := p.Argon2.Validate(); err != nil {
		errs = append(errs, fmt.Errorf("admin Argon2: %w", err))
	}

	return errors.Join(errs...)
}

type Argon2Config struct {
	MemoryKiB   uint32 `env:"MEMORY_KIB" envDefault:"65536"`
	Iterations  uint32 `env:"ITERATIONS" envDefault:"3"`
	Parallelism uint8  `env:"PARALLELISM" envDefault:"2"`
	SaltLength  uint32 `env:"SALT_LENGTH" envDefault:"16"`
	KeyLength   uint32 `env:"KEY_LENGTH" envDefault:"32"`
}

func (a Argon2Config) Validate() error {
	var errs []error

	if a.MemoryKiB == 0 {
		errs = append(errs, errors.New("Argon2 memory must be greater than zero"))
	}

	if a.Iterations == 0 {
		errs = append(errs, errors.New("Argon2 iterations must be greater than zero"))
	}

	if a.Parallelism == 0 {
		errs = append(errs, errors.New("Argon2 parallelism must be greater than zero"))
	} else if a.MemoryKiB < 8*uint32(a.Parallelism) {
		errs = append(errs, errors.New(
			"Argon2 memory must be at least 8 KiB per parallelism lane",
		))
	}

	if a.SaltLength < 16 {
		errs = append(errs, errors.New(
			"Argon2 salt length must be at least 16 bytes",
		))
	}

	if a.KeyLength < 16 {
		errs = append(errs, errors.New(
			"Argon2 key length must be at least 16 bytes",
		))
	}

	return errors.Join(errs...)
}
