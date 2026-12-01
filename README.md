
[![Go CI](https://github.com/0xN0nc3Br34k3r/go-config-foundation/actions/workflows/ci.yml/badge.svg)](https://github.com/0xN0nc3Br34k3r/go-config-foundation/actions/workflows/ci.yml)
[![Go](https://img.shields.io/badge/language-Go-00ADD8.svg)](https://go.dev/)
[![License](https://img.shields.io/github/license/0xN0nc3Br34k3r/go-config-foundation)](LICENSE)


# Go Config Foundation

**A reusable configuration foundation for Go applications.**

Go Config Foundation provides a centralized, environment-based configuration package with structured settings, sensible defaults, and validation for common application, infrastructure, HTTP, and security requirements.

It helps Go developers establish a consistent configuration layer without repeatedly building the same configuration structures and validation rules for every project.

<p align="center">
  <img src="https://img.shields.io/badge/Go-1.26.3-00ADD8?logo=go&logoColor=white" alt="Go version">
  <img src="https://img.shields.io/badge/License-MIT-green.svg" alt="MIT License">
  <img src="https://img.shields.io/badge/Status-Open%20Source-brightgreen" alt="Open source">
</p>

---

## Table of Contents

- [Overview](#overview)
- [Design Goals](#design-goals)
- [What Is Included](#what-is-included)
- [What Is Not Included](#what-is-not-included)
- [Architecture](#architecture)
- [Installation](#installation)
- [Quick Start](#quick-start)
- [Loading Environment Files](#loading-environment-files)
- [Configuration Reference](#configuration-reference)
  - [Application](#1-application)
  - [PostgreSQL](#2-postgresql)
  - [Redis](#3-redis)
  - [JWT](#4-jwt)
  - [Admin API Path](#5-admin-api-path)
  - [Password Hashing](#6-password-hashing)
  - [CORS](#7-cors)
  - [Trusted Proxies](#8-trusted-proxies)
  - [Cookies](#9-cookies)
  - [CSRF](#10-csrf)
  - [Rate Limiting](#11-rate-limiting)
  - [HTTP Server](#12-http-server)
  - [Logging and Request IDs](#13-logging-and-request-ids)
- [Configuration Validation](#configuration-validation)
- [Production Requirements](#production-requirements)
- [Environment Setup](#environment-setup)
- [Security Recommendations](#security-recommendations)
- [Testing](#testing)
- [Dependencies](#dependencies)
- [Project Structure](#project-structure)
- [Contributing](#contributing)
- [License](#license)

---

## Overview

Application configuration is one of the first things developers need when starting a backend project.

However, configuration often becomes inconsistent as a project grows:

- Environment variables are scattered throughout the codebase.
- Default values are duplicated.
- Invalid configuration is discovered only after the application starts.
- Development and production settings are mixed together.
- Security-sensitive values are not validated consistently.
- Different services use different naming conventions.

Go Config Foundation provides a reusable starting point for this problem.

It organizes common application settings into dedicated Go structures, loads values from environment variables, supports optional `.env` files, and validates configuration before returning it to the application.

### Core capabilities

- Centralized configuration management.
- Environment variable parsing.
- Optional `.env` file loading.
- Default configuration values.
- Structured configuration types.
- Individual and cross-configuration validation.
- Security-oriented configuration checks.
- Duration conversion helpers.
- PostgreSQL DSN generation.
- Production-specific configuration requirements.

The package is intended to be imported into existing Go applications. It does not require developers to adopt a particular HTTP framework, database ORM, or application architecture.

## Design Goals

| Goal | Description |
|---|---|
| Reusability | Use the same configuration foundation across different Go projects. |
| Clarity | Keep configuration organized into dedicated structures. |
| Validation | Detect invalid and unsafe configuration during startup. |
| Security | Enforce important relationships between security settings. |
| Flexibility | Allow applications to override defaults using environment variables. |
| Simplicity | Provide one primary loading function. |
| Framework independence | Avoid coupling the package to Gin, Echo, Fiber, or another HTTP framework. |

## What Is Included

The package currently covers 13 configuration domains.

| Domain | Coverage |
|---|---|
| Application | Environment, address, debug mode, request and shutdown timeouts |
| PostgreSQL | Connection credentials, TLS mode, pool settings, timeouts and DSN |
| Redis | Connection settings, authentication, TLS, pools and key prefixes |
| JWT | Separate user and administrator signing secrets, audiences and expiration |
| Admin API Path | Optional administrator API path segment |
| Password Hashing | Separate user and administrator peppers and Argon2 parameters |
| CORS | Allowed origins, methods, headers and credentials |
| Trusted Proxies | IP addresses and CIDR ranges |
| Cookies | Secure, HttpOnly, SameSite, domain and path |
| CSRF | Enablement and request header configuration |
| Rate Limiting | Request limits, time windows and burst settings |
| HTTP Server | Timeouts, request size limits and compression settings |
| Logging | Log level, format, output and request ID settings |

## What Is Not Included

This project deliberately focuses on configuration and validation.

It does not implement:

- Database connections or ORM integration.
- Redis clients or cache operations.
- JWT generation, signing, parsing or verification.
- Password hashing or password verification.
- CORS middleware.
- CSRF middleware or token generation.
- Rate-limiting algorithms or middleware.
- HTTP response compression middleware.
- Logging implementations.
- Authentication or authorization systems.
- Automatic secret generation or secret storage.

These responsibilities remain with the application using the package.

For example, the package provides the configuration needed to initialize a PostgreSQL connection pool. Your application is responsible for creating and managing that pool.

---

## Architecture

The package uses a centralized configuration structure composed of smaller configuration types.

```mermaid
flowchart TD
    A["Environment Variables"] --> D["Configuration Loader"]
    B[".env Files"] --> D
    D --> E["Environment Parser"]
    E --> F["Config Structure"]
    F --> G["Individual Validation"]
    G --> H["Cross-Configuration Validation"]
    H --> I["Validated Config"]
    I --> J["Application"]
```

### Main configuration structure

All configuration domains are accessible through the `Config` structure.

```go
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
```

This gives applications a consistent way to access their settings:

```go
cfg.App
cfg.Postgres
cfg.Redis
cfg.JWT.User
cfg.JWT.Admin
cfg.PasswordHashing.User
cfg.PasswordHashing.Admin
cfg.HTTP
cfg.Logging
```

### Configuration loading flow

1. Optional environment files are loaded.
2. Existing process environment variables retain precedence.
3. Environment variables are parsed into the configuration structure.
4. Individual configuration sections are validated.
5. Cross-configuration rules are validated.
6. A validated configuration is returned.

If parsing or validation fails, `Load` returns an error instead of returning an invalid configuration.

---

## Installation

The project requires Go 1.26.3 or later as declared in `go.mod`.

Install the package:

```bash
go get github.com/0xN0nc3Br34k3r/go-config-foundation
```

Import it:

```go
import "github.com/0xN0nc3Br34k3r/go-config-foundation/config"
```

---

## Quick Start

### 1. Create your environment file

Copy the provided template into your application:

```bash
cp .env.example .env
```

Configure the required credentials and settings.

At minimum, configure:

- PostgreSQL password.
- User access and refresh JWT secrets.
- Administrator access and refresh JWT secrets.
- User password pepper.
- Administrator password pepper.

Redis password can be left empty if your Redis deployment does not require authentication.

### 2. Load configuration

```go
package main

import (
    "log"

    "github.com/0xN0nc3Br34k3r/go-config-foundation/config"
)

func main() {
    cfg, err := config.Load(".env")
    if err != nil {
        log.Fatalf("failed to load configuration: %v", err)
    }

    log.Printf("Application: %s", cfg.App.Name)
    log.Printf("Environment: %s", cfg.App.Env)
    log.Printf("HTTP address: %s", cfg.App.Addr())
}
```

### 3. Use configuration values

```go
// Application
appAddress := cfg.App.Addr()

// PostgreSQL
postgresDSN := cfg.Postgres.DSN()
postgresTimeout := cfg.Postgres.ConnectTimeout()

// Redis
redisAddress := cfg.Redis.Addr()
redisTimeout := cfg.Redis.ConnectTimeout()

// HTTP server
readTimeout := cfg.HTTP.ReadTimeout()
writeTimeout := cfg.HTTP.WriteTimeout()

// JWT
userAccessTTL := cfg.JWT.User.AccessTokenTTL()
adminAccessTTL := cfg.JWT.Admin.AccessTokenTTL()

// Rate limiting
rateLimitWindow := cfg.RateLimit.Window()
```

The returned configuration has already passed validation.

**Important:** Do not log sensitive values such as database DSNs, passwords, JWT secrets, or password peppers.

---

## Loading Environment Files

The primary entry point is:

```go
func Load(envFiles ...string) (*Config, error)
```

It accepts zero or more environment file paths.

### Load one file

```go
cfg, err := config.Load(".env")
```

### Load multiple files

```go
cfg, err := config.Load(
    ".env",
    ".env.local",
)
```

Environment variables already present in the process take precedence over values loaded from files.

The loader uses `godotenv.Load`, which does not overwrite existing process environment variables. Consequently, values loaded from an earlier file also take precedence over conflicting values in later files.

### Load only process environment variables

```go
cfg, err := config.Load()
```

This is useful in production environments where configuration is injected through Docker, Kubernetes, a hosting platform, or a secret manager.

### Missing files

A file that does not exist is ignored.

Other file access errors and environment file parsing errors are returned.

### Error handling

```go
cfg, err := config.Load(".env")
if err != nil {
    // Do not continue with an invalid configuration.
    log.Fatal(err)
}
```

The package wraps errors with context so that failures can be traced to loading, parsing, or validation.

---

# Configuration Reference

This section documents the supported environment variables, their defaults, and their purpose.

The `.env.example` file is the complete starting template for configuring an application.

## 1. Application

Controls general application information, runtime environment, network binding, and application-level timeouts.

| Variable | Default | Description |
|---|---|---|
| `APP_NAME` | `api` | Application name |
| `APP_ENV` | `development` | Runtime environment |
| `APP_HOST` | `127.0.0.1` | HTTP server bind host |
| `APP_PORT` | `8080` | HTTP server port |
| `APP_DEBUG` | `false` | Debug mode |
| `APP_REQUEST_TIMEOUT_SECONDS` | `30` | General application request timeout |
| `APP_EXTERNAL_REQUEST_TIMEOUT_SECONDS` | `10` | Timeout for external requests |
| `APP_SHUTDOWN_TIMEOUT_SECONDS` | `30` | Overall application shutdown budget |

### Supported environments

```env
APP_ENV=development
APP_ENV=testing
APP_ENV=production
```

The package exposes helper methods:

```go
cfg.App.IsDevelopment()
cfg.App.IsTesting()
cfg.App.IsProduction()
```

### Address helper

```go
address := cfg.App.Addr()
```

Uses `net.JoinHostPort` to construct the server address.

### Validation

- Environment must be `development`, `testing`, or `production`.
- Application name and host must not be empty.
- Port must be between 1 and 65535.
- Request and shutdown timeouts must be positive.
- Debug mode must be disabled in production.

---

## 2. PostgreSQL

Provides PostgreSQL connection configuration, connection pool settings, timeout values, and DSN generation.

| Variable | Default | Description |
|---|---|---|
| `POSTGRES_HOST` | `127.0.0.1` | Database hostname |
| `POSTGRES_PORT` | `5432` | Database port |
| `POSTGRES_USER` | `postgres` | Database username |
| `POSTGRES_PASSWORD` | Required | Database password |
| `POSTGRES_DB` | `app` | Database name |
| `POSTGRES_SSL_MODE` | `disable` | PostgreSQL SSL mode |
| `POSTGRES_TIMEZONE` | `UTC` | Database timezone parameter |
| `POSTGRES_MAX_OPEN_CONNS` | `25` | Maximum open connections |
| `POSTGRES_MAX_IDLE_CONNS` | `10` | Maximum idle connections |
| `POSTGRES_CONN_MAX_LIFETIME_MINUTES` | `30` | Maximum connection lifetime |
| `POSTGRES_CONN_MAX_IDLE_TIME_MINUTES` | `5` | Maximum idle connection time |
| `POSTGRES_CONNECT_TIMEOUT_SECONDS` | `5` | Connection timeout |

### Connection pooling

Connection pool settings help control how many database connections an application can use.

**Max open connections**

Limits the total number of open database connections.

**Max idle connections**

Controls how many connections can remain idle for reuse.

**Connection maximum lifetime**

Limits how long a connection can remain in the pool.

**Connection maximum idle time**

Controls how long an unused connection can remain idle.

These values should be selected according to database capacity, application concurrency, and the total connection budget across all application instances.

### SSL modes

Supported values:

```text
disable
allow
prefer
require
verify-ca
verify-full
```

For production, this package requires:

```env
POSTGRES_SSL_MODE=verify-full
```

Use this only when the database endpoint and certificate configuration support it.

### DSN generation

```go
dsn := cfg.Postgres.DSN()
```

The generated connection string includes:

- Username and password.
- Host and port.
- Database name.
- SSL mode.
- Timezone.

The credentials are URL-encoded when constructing the DSN.

Do not print or log the returned DSN because it contains database credentials.

### Duration helpers

```go
cfg.Postgres.ConnectTimeout()
cfg.Postgres.ConnMaxLifetime()
cfg.Postgres.ConnMaxIdleTime()
```

These methods return `time.Duration` values.

### Validation

The package checks:

- Required database credentials and names.
- Valid port range.
- Supported SSL mode.
- Positive maximum open connections.
- Idle connections not exceeding open connections.
- Non-negative connection lifetime and idle time.
- Positive connection timeout.

---

## 3. Redis

Provides Redis connection, authentication, TLS, connection pool, timeout, and key management settings.

| Variable | Default | Description |
|---|---|---|
| `REDIS_HOST` | `127.0.0.1` | Redis hostname |
| `REDIS_PORT` | `6379` | Redis port |
| `REDIS_USERNAME` | Empty | Redis ACL username |
| `REDIS_PASSWORD` | Empty | Redis password |
| `REDIS_DB` | `0` | Redis logical database |
| `REDIS_TLS_ENABLED` | `false` | Enable Redis TLS |
| `REDIS_POOL_SIZE` | `10` | Maximum connection pool size |
| `REDIS_MIN_IDLE_CONNS` | `2` | Minimum idle connections |
| `REDIS_CONN_MAX_LIFETIME_MINUTES` | `30` | Maximum connection lifetime |
| `REDIS_CONN_MAX_IDLE_TIME_MINUTES` | `5` | Maximum idle connection time |
| `REDIS_CONNECT_TIMEOUT_SECONDS` | `5` | Connection timeout |
| `REDIS_READ_TIMEOUT_SECONDS` | `3` | Read timeout |
| `REDIS_WRITE_TIMEOUT_SECONDS` | `3` | Write timeout |
| `REDIS_POOL_TIMEOUT_SECONDS` | `4` | Pool acquisition timeout |
| `REDIS_KEY_PREFIX` | `api:` | Key namespace prefix |
| `REDIS_DEFAULT_TTL_SECONDS` | `3600` | Application default TTL setting |

### Redis authentication

Redis username and password support deployments using Redis ACL authentication.

A password is optional in this configuration.

### TLS

For production, Redis TLS must be enabled:

```env
REDIS_TLS_ENABLED=true
```

The actual Redis client must also be configured to use TLS.

### Key prefix

A key prefix helps separate application keys when multiple applications share Redis.

Example:

```env
REDIS_KEY_PREFIX=my-app:
```

### Duration helpers

```go
cfg.Redis.ConnectTimeout()
cfg.Redis.ReadTimeout()
cfg.Redis.WriteTimeout()
cfg.Redis.PoolTimeout()
cfg.Redis.ConnMaxLifetime()
cfg.Redis.ConnMaxIdleTime()
cfg.Redis.DefaultTTL()
```

### Address helper

```go
address := cfg.Redis.Addr()
```

### Validation

The package validates:

- Host and port.
- Non-negative database index.
- Password placeholder usage.
- Pool size and minimum idle connection relationship.
- Timeout and connection lifetime values.
- Default TTL.
- Newline characters in the key prefix.

---

## 4. JWT

Provides separate configuration for user and administrator JWT systems.

The separation allows applications to use different signing secrets, audiences, and token lifetimes for different authentication domains.

### User JWT

| Variable | Default | Description |
|---|---|---|
| `USER_JWT_ACCESS_SECRET` | Required | User access signing secret |
| `USER_JWT_REFRESH_SECRET` | Required | User refresh signing secret |
| `USER_JWT_ACCESS_TOKEN_EXPIRE_MINUTES` | `15` | Access token lifetime |
| `USER_JWT_REFRESH_TOKEN_EXPIRE_HOURS` | `168` | Refresh token lifetime |
| `USER_JWT_ISSUER` | `api` | Token issuer |
| `USER_JWT_AUDIENCE` | `api-user` | Token audience |

### Administrator JWT

| Variable | Default | Description |
|---|---|---|
| `ADMIN_JWT_ACCESS_SECRET` | Required | Administrator access signing secret |
| `ADMIN_JWT_REFRESH_SECRET` | Required | Administrator refresh signing secret |
| `ADMIN_JWT_ACCESS_TOKEN_EXPIRE_MINUTES` | `15` | Access token lifetime |
| `ADMIN_JWT_REFRESH_TOKEN_EXPIRE_HOURS` | `24` | Refresh token lifetime |
| `ADMIN_JWT_ISSUER` | `api` | Token issuer |
| `ADMIN_JWT_AUDIENCE` | `api-admin` | Token audience |

### Why separate access and refresh secrets?

Separate secrets reduce the impact of accidentally using one token type's signing key in another context.

User and administrator signing secrets are also required to be different.

### Why separate audiences?

The user and administrator audiences must not be identical.

This helps applications distinguish tokens intended for different authentication domains.

### Duration helpers

User tokens:

```go
cfg.JWT.User.AccessTokenTTL()
cfg.JWT.User.RefreshTokenTTL()
```

Administrator tokens:

```go
cfg.JWT.Admin.AccessTokenTTL()
cfg.JWT.Admin.RefreshTokenTTL()
```

These methods return `time.Duration`.

### Secret requirements

Each JWT secret must:

- Be configured.
- Not equal `CHANGE_ME`.
- Contain at least 32 bytes.
- Have no leading or trailing whitespace.
- Be different from the other JWT signing secrets.

**Important:** This package does not generate, sign, parse, or verify JWTs. It only provides and validates their configuration.

---

## 5. Admin API Path

Provides an optional path segment for administrator API routing.

| Variable | Default | Description |
|---|---|---|
| `ADMIN_PATH_SEGMENT` | Empty | Optional administrator API path segment |

Example:

```env
ADMIN_PATH_SEGMENT=
```

If configured, the value must contain exactly 32 hexadecimal characters.

Generate one with:

```bash
openssl rand -hex 16
```

Example:

```env
ADMIN_PATH_SEGMENT=0123456789abcdef0123456789abcdef
```

The value can be used by an application when registering administrator routes.

**Security note:** An obscure administrator route is not an authentication or authorization mechanism. Always protect administrative endpoints with proper authentication, authorization, and access controls.

---

## 6. Password Hashing

Provides separate password hashing configuration for users and administrators.

The package uses Argon2-related parameters and independent peppers for the two authentication domains.

### User password hashing

| Variable | Default | Description |
|---|---|---|
| `USER_PASSWORD_PEPPER` | Required | User password pepper |
| `USER_PASSWORD_PEPPER_VERSION` | `1` | Pepper version |
| `USER_PASSWORD_ARGON2_MEMORY_KIB` | `65536` | Memory cost in KiB |
| `USER_PASSWORD_ARGON2_ITERATIONS` | `3` | Iteration count |
| `USER_PASSWORD_ARGON2_PARALLELISM` | `2` | Parallelism lanes |
| `USER_PASSWORD_ARGON2_SALT_LENGTH` | `16` | Salt length in bytes |
| `USER_PASSWORD_ARGON2_KEY_LENGTH` | `32` | Derived key length in bytes |

### Administrator password hashing

| Variable | Default | Description |
|---|---|---|
| `ADMIN_PASSWORD_PEPPER` | Required | Administrator password pepper |
| `ADMIN_PASSWORD_PEPPER_VERSION` | `1` | Pepper version |
| `ADMIN_PASSWORD_ARGON2_MEMORY_KIB` | `65536` | Memory cost in KiB |
| `ADMIN_PASSWORD_ARGON2_ITERATIONS` | `3` | Iteration count |
| `ADMIN_PASSWORD_ARGON2_PARALLELISM` | `2` | Parallelism lanes |
| `ADMIN_PASSWORD_ARGON2_SALT_LENGTH` | `16` | Salt length in bytes |
| `ADMIN_PASSWORD_ARGON2_KEY_LENGTH` | `32` | Derived key length in bytes |

The values in `.env.example` can override these defaults.

### What is a password pepper?

A pepper is an application-level secret used in addition to the password and salt by a password hashing implementation.

Unlike a per-password salt, a pepper should be stored separately from password hashes.

The package provides separate pepper values for users and administrators.

### Pepper versioning

The version fields allow an application to identify which pepper version was used when a password was hashed.

Applications must implement the actual versioning and migration strategy.

### Validation

The package checks:

- Both peppers are configured.
- Peppers contain at least 32 bytes.
- Peppers do not contain leading or trailing whitespace.
- User and administrator peppers are different.
- Pepper versions are greater than zero.
- Argon2 memory, iterations, and parallelism are positive.
- Memory is at least 8 KiB per parallelism lane.
- Salt length is at least 16 bytes.
- Derived key length is at least 16 bytes.

### Security recommendations

- Generate peppers using a cryptographically secure random generator.
- Store peppers outside the database.
- Never commit actual peppers to Git.
- Benchmark memory and iteration settings on production-like hardware.
- Consider the memory cost of concurrent password hashing operations.
- Plan pepper rotation before deploying password hashing.

**Important:** The package does not perform Argon2 hashing. Your application must implement the actual hashing and verification process.

---

## 7. CORS

Provides configuration for Cross-Origin Resource Sharing.

| Variable | Default | Description |
|---|---|---|
| `CORS_ALLOWED_ORIGINS` | Empty | Allowed origins |
| `CORS_ALLOW_CREDENTIALS` | `true` | Allow credentials |
| `CORS_ALLOWED_METHODS` | `GET,POST,PUT,PATCH,DELETE,OPTIONS` | Allowed methods |
| `CORS_ALLOWED_HEADERS` | `Accept,Authorization,Content-Type,X-CSRF-Token` | Allowed request headers |
| `CORS_MAX_AGE_SECONDS` | `600` | Preflight cache duration |

### Allowed origins

Origins are supplied as a comma-separated list.

Example:

```env
CORS_ALLOWED_ORIGINS=http://localhost:3000,http://localhost:3001
```

An origin must include its scheme and host, without a path, query, or fragment.

### Wildcard origins

The wildcard origin `*` cannot be used when credentials are enabled.

For example, this combination is invalid:

```env
CORS_ALLOWED_ORIGINS=*
CORS_ALLOW_CREDENTIALS=true
```

### Validation

The package checks:

- Origin format.
- Wildcard and credential compatibility.
- Non-empty allowed methods and headers.
- Valid HTTP method tokens.
- Valid HTTP header names.
- Non-negative preflight cache duration.

**Security note:** CORS is a browser cross-origin policy. It is not authentication, authorization, or a replacement for server-side access control.

---

## 8. Trusted Proxies

Provides a list of trusted proxy IP addresses and CIDR ranges.

| Variable | Default | Description |
|---|---|---|
| `TRUSTED_PROXIES` | Empty | Trusted proxy addresses and networks |

Example:

```env
TRUSTED_PROXIES=127.0.0.1,10.0.0.0/8,192.168.1.0/24
```

Supported entries:

- Individual IPv4 addresses.
- Individual IPv6 addresses.
- IPv4 CIDR ranges.
- IPv6 CIDR ranges.

### Why does this matter?

Applications behind reverse proxies often receive forwarded headers describing the original client address and request scheme.

Only trust forwarded information from proxies you control.

Do not configure broad or public network ranges unless you have a specific, justified trust boundary.

The package validates IP addresses and CIDR notation. Your HTTP framework or proxy middleware must actually apply the trusted-proxy policy.

---

## 9. Cookies

Provides common cookie security and behavior settings.

| Variable | Default | Description |
|---|---|---|
| `COOKIE_SECURE` | `false` | Require HTTPS for cookie transmission |
| `COOKIE_HTTP_ONLY` | `true` | Prevent JavaScript access to cookies |
| `COOKIE_SAME_SITE` | `Lax` | SameSite policy |
| `COOKIE_DOMAIN` | Empty | Cookie domain |
| `COOKIE_PATH` | `/` | Cookie path |

### SameSite values

Supported values:

```text
Strict
Lax
None
```

The comparison is case-insensitive.

When using:

```env
COOKIE_SAME_SITE=None
```

the following must also be enabled:

```env
COOKIE_SECURE=true
```

### Production recommendation

```env
COOKIE_SECURE=true
COOKIE_HTTP_ONLY=true
COOKIE_SAME_SITE=Lax
COOKIE_PATH=/
```

Choose the SameSite policy according to your application's authentication and cross-site request requirements.

The package validates cookie settings but does not create or set cookies.

---

## 10. CSRF

Provides configuration for Cross-Site Request Forgery protection.

| Variable | Default | Description |
|---|---|---|
| `CSRF_ENABLED` | `true` | Enable CSRF configuration |
| `CSRF_HEADER_NAME` | `X-CSRF-Token` | Expected CSRF header name |

Example:

```env
CSRF_ENABLED=true
CSRF_HEADER_NAME=X-CSRF-Token
```

When CSRF is enabled, the configured header name must be a valid HTTP token.

When disabled, header validation is skipped.

**Important:** This configuration does not implement CSRF protection. The application must implement token generation, validation, and request enforcement.

---

## 11. Rate Limiting

Provides general rate-limiting configuration values.

| Variable | Default | Description |
|---|---|---|
| `RATE_LIMIT_ENABLED` | `true` | Enable rate-limit configuration |
| `RATE_LIMIT_REQUESTS` | `100` | Request limit |
| `RATE_LIMIT_WINDOW_SECONDS` | `60` | Time window |
| `RATE_LIMIT_BURST` | `20` | Burst allowance |

### Example

```env
RATE_LIMIT_ENABLED=true
RATE_LIMIT_REQUESTS=100
RATE_LIMIT_WINDOW_SECONDS=60
RATE_LIMIT_BURST=20
```

The configuration represents a general limit of 100 requests per 60-second window, with a burst setting of 20.

When rate limiting is disabled, numeric limit validation is skipped.

### Duration helper

```go
window := cfg.RateLimit.Window()
```

Returns the configured window as `time.Duration`.

**Important:** The package does not implement a rate-limiting algorithm. Your application must decide how requests are counted, how clients are identified, and whether limits are enforced locally or across multiple instances.

---

## 12. HTTP Server

Provides settings for HTTP server timeouts, resource limits, graceful shutdown, and compression.

| Variable | Default | Description |
|---|---|---|
| `HTTP_READ_TIMEOUT_SECONDS` | `30` | Maximum time to read a complete request |
| `HTTP_READ_HEADER_TIMEOUT_SECONDS` | `5` | Maximum time to read request headers |
| `HTTP_WRITE_TIMEOUT_SECONDS` | `30` | Maximum response write duration |
| `HTTP_IDLE_TIMEOUT_SECONDS` | `60` | Keep-alive idle timeout |
| `HTTP_MAX_HEADER_BYTES` | `1048576` | Maximum request header size |
| `HTTP_MAX_REQUEST_BODY_BYTES` | `10485760` | Maximum request body size |
| `HTTP_SHUTDOWN_TIMEOUT_SECONDS` | `15` | HTTP server shutdown timeout |
| `HTTP_COMPRESSION_ENABLED` | `true` | Enable compression configuration |
| `HTTP_COMPRESSION_LEVEL` | `5` | Compression level |

### Timeouts

HTTP timeouts help prevent connections from remaining open indefinitely.

The package provides conversion methods:

```go
cfg.HTTP.ReadTimeout()
cfg.HTTP.ReadHeaderTimeout()
cfg.HTTP.WriteTimeout()
cfg.HTTP.IdleTimeout()
cfg.HTTP.ShutdownTimeout()
```

All return `time.Duration`.

### Request size limits

The default maximum header size is 1 MiB.

The default maximum request body size is 10 MiB.

These values are configuration inputs. The application must enforce the body limit and apply the header limit to its HTTP server.

### Compression

Compression is enabled by default in the configuration.

Supported levels:

```text
1 through 9
```

A compression level outside this range is rejected when compression is enabled.

Your HTTP server or middleware must implement actual response compression.

### Graceful shutdown

Two shutdown budgets are configured:

- `APP_SHUTDOWN_TIMEOUT_SECONDS`
- `HTTP_SHUTDOWN_TIMEOUT_SECONDS`

The HTTP shutdown timeout must not exceed the application shutdown timeout.

This allows the application to reserve enough time for the HTTP server to shut down gracefully.

---

## 13. Logging and Request IDs

Provides settings for application logging and request ID handling.

| Variable | Default | Description |
|---|---|---|
| `LOG_LEVEL` | `info` | Logging severity |
| `LOG_FORMAT` | `json` | Log output format |
| `LOG_OUTPUT` | `stdout` | Output destination |
| `LOG_ADD_SOURCE` | `false` | Include source information |
| `REQUEST_ID_HEADER` | `X-Request-ID` | Request ID header |
| `REQUEST_ID_GENERATE_IF_MISSING` | `true` | Generate missing request IDs |
| `REQUEST_ID_MAX_LENGTH` | `128` | Maximum request ID length |

### Supported log levels

```text
debug
info
warn
error
```

### Supported formats

```text
json
console
```

### Supported output destinations

```text
stdout
stderr
```

### Request IDs

Request IDs help correlate logs belonging to the same request.

The configuration provides:

- A configurable HTTP header name.
- A setting controlling whether missing IDs should be generated.
- A maximum accepted request ID length.

The package validates the header name and ensures the maximum length is positive.

Your logging and HTTP middleware must implement request ID extraction, generation, propagation, and logging.

---

# Configuration Validation

One of the main goals of this project is to catch configuration problems before the application starts.

Validation happens automatically when calling:

```go
cfg, err := config.Load(".env")
```

It can also be called directly:

```go
err := cfg.Validate()
```

A nil configuration pointer is rejected.

### Individual validation

Each configuration domain has its own validation rules.

Examples include:

- Valid application environment.
- Valid network ports.
- Required PostgreSQL credentials.
- Valid Redis pool configuration.
- JWT secret length and separation.
- Valid CORS origins.
- Valid trusted proxy addresses.
- Valid cookie settings.
- Valid HTTP header names.
- Positive HTTP timeouts.
- Valid Argon2 parameters.

### Cross-configuration validation

Some settings must be validated together rather than individually.

The package currently enforces the following relationships:

| Rule | Requirement |
|---|---|
| Production cookies | `COOKIE_SECURE=true` |
| Production PostgreSQL | `POSTGRES_SSL_MODE=verify-full` |
| Production Redis | `REDIS_TLS_ENABLED=true` |
| Production logging | `LOG_LEVEL` cannot be `debug` |
| Shutdown budgets | HTTP shutdown timeout cannot exceed application shutdown timeout |
| JWT audiences | User and administrator audiences must differ |
| JWT signing secrets | All four signing secrets must differ |
| Password peppers | User and administrator peppers must differ |
| Pepper and JWT separation | Password peppers cannot reuse JWT signing secrets |

### Multiple validation errors

The package uses `errors.Join` to collect multiple validation failures.

This helps developers identify several configuration problems in one startup attempt instead of fixing them one at a time.

---

# Production Requirements

When:

```env
APP_ENV=production
```

additional cross-configuration rules are enforced.

At minimum, configure:

```env
APP_ENV=production
APP_DEBUG=false

POSTGRES_SSL_MODE=verify-full
REDIS_TLS_ENABLED=true

COOKIE_SECURE=true

LOG_LEVEL=info
LOG_FORMAT=json
LOG_OUTPUT=stdout
```

You must also configure all required PostgreSQL, JWT, and password pepper secrets.

These checks are a baseline, not a complete production security audit.

Your application must still configure TLS certificates, secure network access, secret management, database permissions, monitoring, and other deployment-specific controls.

---

# Environment Setup

The repository includes `.env.example` as a reference template.

Copy it into your application and customize the values.

```bash
cp .env.example .env
```

## Local development

For services installed directly on your machine, typical addresses are:

```env
APP_HOST=127.0.0.1

POSTGRES_HOST=127.0.0.1
POSTGRES_PORT=5432

REDIS_HOST=127.0.0.1
REDIS_PORT=6379
```

These values assume PostgreSQL and Redis are listening on their default local ports.

## Docker Compose

When the application and infrastructure services are on the same Docker Compose network, use their service names as hostnames.

Example:

```env
POSTGRES_HOST=postgres
POSTGRES_PORT=5432

REDIS_HOST=redis
REDIS_PORT=6379
```

`localhost` or `127.0.0.1` inside a container refers to that container itself, not another service.

Use the actual service names defined in your Compose file.

## Production

In production:

- Inject secrets through your deployment platform or secret manager.
- Avoid committing `.env` files.
- Enable PostgreSQL certificate verification.
- Enable Redis TLS.
- Enable secure cookies.
- Disable debug mode.
- Use appropriate trusted proxy addresses.
- Review connection pool limits.
- Set realistic timeouts and resource limits.

You can load process environment variables without reading a file:

```go
cfg, err := config.Load()
```

---

# Security Recommendations

Configuration is part of application security, but configuration alone does not make an application secure.

Follow these recommendations when using this package.

### Secret generation

Use a cryptographically secure random generator.

For example, OpenSSL can generate 32 random bytes represented as 64 hexadecimal characters:

```bash
openssl rand -hex 32
```

Generate separate values for:

1. User access JWT secret.
2. User refresh JWT secret.
3. Administrator access JWT secret.
4. Administrator refresh JWT secret.
5. User password pepper.
6. Administrator password pepper.

Database and Redis credentials should also be independently generated and managed.

Never reuse the same secret across different purposes.

### Environment file permissions

For local development:

```bash
chmod 600 .env
```

### Git protection

Never commit actual secrets.

The repository's `.gitignore` excludes environment files while allowing `.env.example`.

### Production secret management

For production, prefer environment injection or a dedicated secret management system over storing long-lived credentials in source control.

### Avoid logging secrets

Do not log:

- JWT signing secrets.
- Password peppers.
- Database passwords.
- Redis passwords.
- Full database DSNs.
- Authentication tokens.

---

# Testing

The project includes tests for configuration loading and validation.

Run the complete test suite:

```bash
go test ./...
```

Run tests with the race detector:

```bash
go test -race ./...
```

Run static analysis:

```bash
go vet ./...
```

Check formatting:

```bash
gofmt -l ./config
```

A successful formatting check produces no output.

---

# Dependencies

The project intentionally uses a small number of dependencies.

| Dependency | Purpose |
|---|---|
| [caarlos0/env](https://github.com/caarlos0/env) | Environment variable parsing and defaults |
| [godotenv](https://github.com/joho/godotenv) | Loading `.env` files |

The configuration package uses the Go standard library for validation helpers, networking, URL construction, durations, and error handling.

---

# Project Structure

```text
go-config-foundation/
│
├── config/
│   ├── app.go
│   ├── config.go
│   ├── cookies.go
│   ├── cors.go
│   ├── csrf.go
│   ├── helpers.go
│   ├── http.go
│   ├── jwt.go
│   ├── load.go
│   ├── logging.go
│   ├── network.go
│   ├── password.go
│   ├── path.go
│   ├── postgres.go
│   ├── ratelimit.go
│   ├── redis.go
│   └── validate.go
│
├── .env.example
├── .gitignore
├── LICENSE
├── README.md
├── go.mod
└── go.sum
```

Each configuration domain is maintained in its own Go file.

This keeps related settings and validation rules together and makes the package easier to understand and extend.

---

# Contributing

Contributions, suggestions, bug reports, and improvements are welcome.

If you want to contribute:

1. Fork the repository.
2. Create a feature branch.
3. Make your changes.
4. Add or update tests.
5. Run the test suite.
6. Run the race detector and `go vet`.
7. Submit a pull request.

Please keep changes focused, documented, and covered by tests.

## License

This project is licensed under the [MIT License](LICENSE).

You are free to use, modify, distribute, and include this project in personal, commercial, and proprietary applications, subject to the MIT License terms.

---

<p align="center">
  **Go Config Foundation**

  A reusable starting point for configuration in Go applications.
</p>