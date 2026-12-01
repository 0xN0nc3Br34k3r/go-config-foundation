package config

import (
	"fmt"
	"strings"
)

// validateSecret checks that a secret is configured and has sufficient length.
// Secrets generated with `openssl rand -hex 32` contain 64 characters.
func validateSecret(name, value string) error {
	if value == "" || value == "CHANGE_ME" {
		return fmt.Errorf("%s must be configured", name)
	}

	if len(value) < 32 {
		return fmt.Errorf("%s must contain at least 32 bytes", name)
	}

	if strings.TrimSpace(value) != value {
		return fmt.Errorf("%s must not contain leading or trailing whitespace", name)
	}

	return nil
}

// isHTTPToken reports whether value is a valid HTTP token according to RFC 9110.
// It accepts ASCII letters, digits, and the permitted token punctuation characters.
// Empty strings and values containing any other characters are rejected.
func isHTTPToken(value string) bool {
	if value == "" {
		return false
	}

	for i := 0; i < len(value); i++ {
		c := value[i]

		if (c >= 'a' && c <= 'z') ||
			(c >= 'A' && c <= 'Z') ||
			(c >= '0' && c <= '9') {
			continue
		}

		switch c {
		case '!', '#', '$', '%', '&', '\'', '*', '+', '-', '.',
			'^', '_', '`', '|', '~':
			continue
		default:
			return false
		}
	}

	return true
}
