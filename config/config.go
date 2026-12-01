package config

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
}
