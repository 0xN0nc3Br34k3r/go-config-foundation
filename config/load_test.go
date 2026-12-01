package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func validLoadEnv() string {
	return strings.Join([]string{
		"APP_NAME=test-api",
		"APP_ENV=testing",
		"APP_HOST=127.0.0.1",
		"APP_PORT=8080",
		"APP_DEBUG=false",
		"APP_REQUEST_TIMEOUT_SECONDS=30",
		"APP_EXTERNAL_REQUEST_TIMEOUT_SECONDS=10",
		"APP_SHUTDOWN_TIMEOUT_SECONDS=30",

		"POSTGRES_HOST=127.0.0.1",
		"POSTGRES_PORT=5432",
		"POSTGRES_USER=test_user",
		"POSTGRES_PASSWORD=test-postgres-password",
		"POSTGRES_DB=test_db",
		"POSTGRES_SSL_MODE=disable",
		"POSTGRES_TIMEZONE=UTC",

		"REDIS_HOST=127.0.0.1",
		"REDIS_PORT=6379",
		"REDIS_PASSWORD=test-redis-password",

		"USER_JWT_ACCESS_SECRET=" + strings.Repeat("a", 64),
		"USER_JWT_REFRESH_SECRET=" + strings.Repeat("b", 64),
		"ADMIN_JWT_ACCESS_SECRET=" + strings.Repeat("c", 64),
		"ADMIN_JWT_REFRESH_SECRET=" + strings.Repeat("d", 64),

		"USER_PASSWORD_PEPPER=" + strings.Repeat("e", 64),
		"ADMIN_PASSWORD_PEPPER=" + strings.Repeat("f", 64),

		"ADMIN_PATH_SEGMENT=0123456789abcdef0123456789abcdef",

		"CORS_ALLOWED_ORIGINS=http://localhost:3000",
		"CORS_ALLOW_CREDENTIALS=true",
		"CORS_ALLOWED_METHODS=GET,POST,OPTIONS",
		"CORS_ALLOWED_HEADERS=Accept,Authorization,Content-Type,X-CSRF-Token",

		"COOKIE_SECURE=false",
		"COOKIE_HTTP_ONLY=true",
		"COOKIE_SAME_SITE=lax",
		"COOKIE_PATH=/",

		"CSRF_ENABLED=true",
		"CSRF_HEADER_NAME=X-CSRF-Token",

		"RATE_LIMIT_ENABLED=true",
		"RATE_LIMIT_REQUESTS=100",
		"RATE_LIMIT_WINDOW_SECONDS=60",
		"RATE_LIMIT_BURST=20",

		"HTTP_READ_TIMEOUT_SECONDS=30",
		"HTTP_READ_HEADER_TIMEOUT_SECONDS=5",
		"HTTP_WRITE_TIMEOUT_SECONDS=30",
		"HTTP_IDLE_TIMEOUT_SECONDS=60",
		"HTTP_MAX_HEADER_BYTES=1048576",
		"HTTP_MAX_REQUEST_BODY_BYTES=10485760",
		"HTTP_SHUTDOWN_TIMEOUT_SECONDS=15",

		"LOG_LEVEL=info",
		"LOG_FORMAT=json",
		"LOG_OUTPUT=stdout",
		"REQUEST_ID_HEADER=X-Request-ID",
	}, "\n")
}

func writeEnvFile(t *testing.T, dir, name, content string) string {
	t.Helper()

	path := filepath.Join(dir, name)

	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatalf("failed to write env file: %v", err)
	}

	return path
}

func clearLoadEnvironment(t *testing.T) {
	t.Helper()

	keys := []string{
		"APP_NAME",
		"APP_ENV",
		"APP_HOST",
		"APP_PORT",
		"APP_DEBUG",
		"APP_REQUEST_TIMEOUT_SECONDS",
		"APP_EXTERNAL_REQUEST_TIMEOUT_SECONDS",
		"APP_SHUTDOWN_TIMEOUT_SECONDS",
		"POSTGRES_HOST",
		"POSTGRES_PORT",
		"POSTGRES_USER",
		"POSTGRES_PASSWORD",
		"POSTGRES_DB",
		"POSTGRES_SSL_MODE",
		"POSTGRES_TIMEZONE",
		"REDIS_HOST",
		"REDIS_PORT",
		"REDIS_USERNAME",
		"REDIS_PASSWORD",
		"REDIS_DB",
		"REDIS_TLS_ENABLED",
		"USER_JWT_ACCESS_SECRET",
		"USER_JWT_REFRESH_SECRET",
		"ADMIN_JWT_ACCESS_SECRET",
		"ADMIN_JWT_REFRESH_SECRET",
		"USER_PASSWORD_PEPPER",
		"ADMIN_PASSWORD_PEPPER",
		"ADMIN_PATH_SEGMENT",
		"CORS_ALLOWED_ORIGINS",
		"CORS_ALLOW_CREDENTIALS",
		"CORS_ALLOWED_METHODS",
		"CORS_ALLOWED_HEADERS",
		"CORS_MAX_AGE_SECONDS",
		"TRUSTED_PROXIES",
		"COOKIE_SECURE",
		"COOKIE_HTTP_ONLY",
		"COOKIE_SAME_SITE",
		"COOKIE_DOMAIN",
		"COOKIE_PATH",
		"CSRF_ENABLED",
		"CSRF_HEADER_NAME",
		"RATE_LIMIT_ENABLED",
		"RATE_LIMIT_REQUESTS",
		"RATE_LIMIT_WINDOW_SECONDS",
		"RATE_LIMIT_BURST",
		"HTTP_READ_TIMEOUT_SECONDS",
		"HTTP_READ_HEADER_TIMEOUT_SECONDS",
		"HTTP_WRITE_TIMEOUT_SECONDS",
		"HTTP_IDLE_TIMEOUT_SECONDS",
		"HTTP_MAX_HEADER_BYTES",
		"HTTP_MAX_REQUEST_BODY_BYTES",
		"HTTP_SHUTDOWN_TIMEOUT_SECONDS",
		"LOG_LEVEL",
		"LOG_FORMAT",
		"LOG_OUTPUT",
		"LOG_ADD_SOURCE",
		"REQUEST_ID_HEADER",
		"REQUEST_ID_GENERATE_IF_MISSING",
		"REQUEST_ID_MAX_LENGTH",
	}

	for _, key := range keys {
		value, exists := os.LookupEnv(key)

		if err := os.Unsetenv(key); err != nil {
			t.Fatalf("failed to unset environment variable %s: %v", key, err)
		}

		if exists {
			keyCopy := key
			valueCopy := value

			t.Cleanup(func() {
				if err := os.Setenv(keyCopy, valueCopy); err != nil {
					t.Errorf("failed to restore environment variable %s: %v", keyCopy, err)
				}
			})
		}
	}
}

func TestLoad(t *testing.T) {
	t.Run("successfully loads and validates configuration", func(t *testing.T) {
		clearLoadEnvironment(t)

		dir := t.TempDir()
		envFile := writeEnvFile(t, dir, ".env", validLoadEnv())

		cfg, err := Load(envFile)
		if err != nil {
			t.Fatalf("Load() error = %v", err)
		}

		if cfg == nil {
			t.Fatal("Load() returned nil config")
		}

		if cfg.App.Name != "test-api" {
			t.Errorf("App.Name = %q, want %q", cfg.App.Name, "test-api")
		}

		if cfg.App.Env != EnvironmentTesting {
			t.Errorf("App.Env = %q, want %q", cfg.App.Env, EnvironmentTesting)
		}

		if cfg.Postgres.DB != "test_db" {
			t.Errorf("Postgres.DB = %q, want %q", cfg.Postgres.DB, "test_db")
		}

		if cfg.Redis.Port != 6379 {
			t.Errorf("Redis.Port = %d, want 6379", cfg.Redis.Port)
		}

		if cfg.Cookies.SameSite != "lax" {
			t.Errorf("Cookies.SameSite = %q, want %q", cfg.Cookies.SameSite, "lax")
		}

		if cfg.Logging.Format != "json" {
			t.Errorf("Logging.Format = %q, want %q", cfg.Logging.Format, "json")
		}
	})

	t.Run("missing env file is ignored", func(t *testing.T) {
		clearLoadEnvironment(t)

		dir := t.TempDir()

		validFile := writeEnvFile(t, dir, "valid.env", validLoadEnv())
		missingFile := filepath.Join(dir, "missing.env")

		cfg, err := Load(validFile, missingFile)
		if err != nil {
			t.Fatalf("Load() error = %v", err)
		}

		if cfg == nil {
			t.Fatal("Load() returned nil config")
		}

		if cfg.App.Name != "test-api" {
			t.Errorf("App.Name = %q, want %q", cfg.App.Name, "test-api")
		}
	})

	t.Run("multiple env files are loaded", func(t *testing.T) {
		clearLoadEnvironment(t)

		dir := t.TempDir()

		first := writeEnvFile(t, dir, "first.env", validLoadEnv())
		second := writeEnvFile(t, dir, "second.env", "APP_NAME=second-api\n")

		cfg, err := Load(first, second)
		if err != nil {
			t.Fatalf("Load() error = %v", err)
		}

		if cfg.App.Name != "test-api" {
			t.Errorf("App.Name = %q, want %q", cfg.App.Name, "test-api")
		}
	})

	t.Run("existing process environment takes precedence", func(t *testing.T) {
		clearLoadEnvironment(t)

		dir := t.TempDir()
		envFile := writeEnvFile(t, dir, ".env", validLoadEnv())

		t.Setenv("APP_NAME", "process-api")

		cfg, err := Load(envFile)
		if err != nil {
			t.Fatalf("Load() error = %v", err)
		}

		if cfg.App.Name != "process-api" {
			t.Errorf("App.Name = %q, want %q", cfg.App.Name, "process-api")
		}
	})

	t.Run("invalid env file returns error", func(t *testing.T) {
		clearLoadEnvironment(t)

		dir := t.TempDir()
		envFile := writeEnvFile(t, dir, "invalid.env", "INVALID_ENV_LINE\n")

		cfg, err := Load(envFile)
		if err == nil {
			t.Fatal("Load() error = nil, want error")
		}

		if cfg != nil {
			t.Errorf("Load() config = %#v, want nil", cfg)
		}

		if !strings.Contains(err.Error(), "failed to load env file") {
			t.Errorf("error = %q, want env file loading context", err)
		}
	})

	t.Run("environment parsing error returns error", func(t *testing.T) {
		clearLoadEnvironment(t)

		t.Setenv("APP_PORT", "not-a-number")

		cfg, err := Load()
		if err == nil {
			t.Fatal("Load() error = nil, want error")
		}

		if cfg != nil {
			t.Errorf("Load() config = %#v, want nil", cfg)
		}

		if !strings.Contains(err.Error(), "failed to parse environment variables") {
			t.Errorf("error = %q, want parsing context", err)
		}
	})

	t.Run("validation error returns error", func(t *testing.T) {
		clearLoadEnvironment(t)

		t.Setenv("APP_ENV", "invalid-environment")

		cfg, err := Load()
		if err == nil {
			t.Fatal("Load() error = nil, want error")
		}

		if cfg != nil {
			t.Errorf("Load() config = %#v, want nil", cfg)
		}

		if !strings.Contains(err.Error(), "invalid configuration") {
			t.Errorf("error = %q, want validation context", err)
		}
	})
}

func TestLoadEnvFileAccessError(t *testing.T) {
	clearLoadEnvironment(t)

	dir := t.TempDir()
	envFile := filepath.Join(dir, "directory.env")

	if err := os.Mkdir(envFile, 0700); err != nil {
		t.Fatalf("failed to create directory: %v", err)
	}

	cfg, err := Load(envFile)
	if err == nil {
		t.Fatal("Load() error = nil, want error")
	}

	if cfg != nil {
		t.Errorf("Load() config = %#v, want nil", cfg)
	}

	if !strings.Contains(err.Error(), "failed to load env file") {
		t.Errorf("error = %q, want file access context", err)
	}
}
