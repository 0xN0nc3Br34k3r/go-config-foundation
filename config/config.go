package config

// Config contains the configuration values for all supported application modules.
//
// A Config returned by Load contains all supported modules.
// A Config returned by LoadWithOptions contains only the selected modules.
type Config struct {
	App             AppConfig
	Postgres        PostgresConfig
	Redis           RedisConfig
	JWT             JWTConfig
	Path            PathConfig
	PasswordHashing PasswordHashingConfig
	CORS            CORSConfig
	TrustedProxies  TrustedProxiesConfig
	Cookies         CookiesConfig
	CSRF            CSRFConfig
	RateLimit       RateLimitConfig
	HTTP            HTTPConfig
	Logging         LoggingConfig

	loadedModules map[Module]struct{}
}
