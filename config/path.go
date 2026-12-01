package config

import (
	"encoding/hex"
	"errors"
)

type PathConfig struct {
	PathSegment string `env:"ADMIN_PATH_SEGMENT"`
}

func (a PathConfig) Validate() error {
	if a.PathSegment == "" {
		return nil
	}

	if len(a.PathSegment) != 32 {
		return errors.New(
			"ADMIN_PATH_SEGMENT must contain exactly 32 hexadecimal characters",
		)
	}

	if _, err := hex.DecodeString(a.PathSegment); err != nil {
		return errors.New(
			"ADMIN_PATH_SEGMENT must contain only hexadecimal characters",
		)
	}

	return nil
}
