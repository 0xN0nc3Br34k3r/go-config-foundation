package config

import (
	"errors"
	"fmt"
	"net"
	"strings"
)

type TrustedProxiesConfig struct {
	Proxies []string `env:"TRUSTED_PROXIES" envSeparator:","`
}

func (t TrustedProxiesConfig) Validate() error {
	var errs []error

	for _, proxy := range t.Proxies {
		proxy = strings.TrimSpace(proxy)

		if proxy == "" {
			errs = append(errs, errors.New(
				"TRUSTED_PROXIES must not contain empty entries",
			))
			continue
		}

		if net.ParseIP(proxy) != nil {
			continue
		}

		if _, _, err := net.ParseCIDR(proxy); err != nil {
			errs = append(errs, fmt.Errorf(
				"invalid trusted proxy address or CIDR %q",
				proxy,
			))
		}
	}

	return errors.Join(errs...)
}
