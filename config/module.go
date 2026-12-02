package config

import (
	"errors"
	"fmt"
)

// Module identifies a configuration module that can be loaded and validated
// independently.
type Module string

const (
	// ModuleApp identifies the application configuration module.
	ModuleApp Module = "app"

	// ModulePostgres identifies the PostgreSQL configuration module.
	ModulePostgres Module = "postgres"

	// ModuleRedis identifies the Redis configuration module.
	ModuleRedis Module = "redis"

	// ModuleJWT identifies the JSON Web Token configuration module.
	ModuleJWT Module = "jwt"

	// ModulePath identifies the administrative API path configuration module.
	ModulePath Module = "path"

	// ModulePasswordHashing identifies the password hashing configuration module.
	ModulePasswordHashing Module = "password_hashing"

	// ModuleCORS identifies the Cross-Origin Resource Sharing configuration module.
	ModuleCORS Module = "cors"

	// ModuleTrustedProxies identifies the trusted proxy configuration module.
	ModuleTrustedProxies Module = "trusted_proxies"

	// ModuleCookies identifies the HTTP cookie configuration module.
	ModuleCookies Module = "cookies"

	// ModuleCSRF identifies the Cross-Site Request Forgery protection module.
	ModuleCSRF Module = "csrf"

	// ModuleRateLimit identifies the rate limiting configuration module.
	ModuleRateLimit Module = "rate_limit"

	// ModuleHTTP identifies the HTTP server configuration module.
	ModuleHTTP Module = "http"

	// ModuleLogging identifies the application logging configuration module.
	ModuleLogging Module = "logging"
)

var allModules = []Module{
	ModuleApp,
	ModulePostgres,
	ModuleRedis,
	ModuleJWT,
	ModulePath,
	ModulePasswordHashing,
	ModuleCORS,
	ModuleTrustedProxies,
	ModuleCookies,
	ModuleCSRF,
	ModuleRateLimit,
	ModuleHTTP,
	ModuleLogging,
}

// HasModule reports whether the specified module was loaded into the configuration.
func (c *Config) HasModule(module Module) bool {
	if c == nil {
		return false
	}

	_, ok := c.loadedModules[module]
	return ok
}

// LoadedModules returns the modules loaded into the configuration.
//
// The returned slice is independent of the configuration's internal state.
func (c *Config) LoadedModules() []Module {
	if c == nil {
		return nil
	}

	modules := make([]Module, 0, len(c.loadedModules))

	for _, module := range allModules {
		if c.HasModule(module) {
			modules = append(modules, module)
		}
	}

	return modules
}

// validateModuleSelection checks whether the selected modules are supported
// and unique.
func validateModuleSelection(modules []Module) error {
	if len(modules) == 0 {
		return errors.New("config: at least one module must be selected")
	}

	supported := make(map[Module]struct{}, len(allModules))
	for _, module := range allModules {
		supported[module] = struct{}{}
	}

	seen := make(map[Module]struct{}, len(modules))

	for _, module := range modules {
		if _, ok := supported[module]; !ok {
			return fmt.Errorf("config: unsupported module %q", module)
		}

		if _, ok := seen[module]; ok {
			return fmt.Errorf("config: duplicate module %q", module)
		}

		seen[module] = struct{}{}
	}

	return nil
}
