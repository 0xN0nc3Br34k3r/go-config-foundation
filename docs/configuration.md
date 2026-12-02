# Configuration Reference

This document describes all configuration modules, their environment variables, default values, and helper methods provided by `go-config-foundation`.

The package reads configuration from environment variables and optionally from `.env` files. It parses and validates configuration values but does not initialize external services or apply runtime behavior.

## Table of Contents

- [Overview](#overview)
- [Configuration Modules](#configuration-modules)
  - [Application](#application)
  - [PostgreSQL](#postgresql)
  - [Redis](#redis)
  - [JWT](#jwt)
  - [Password Hashing](#password-hashing)
  - [HTTP Server](#http-server)
  - [CORS](#cors)
  - [Trusted Proxies](#trusted-proxies)
  - [Cookies](#cookies)
  - [CSRF](#csrf)
  - [Rate Limiting](#rate-limiting)
  - [Logging](#logging)
  - [Admin API Path](#admin-api-path)
- [Helper Methods](#helper-methods)
- [Environment Variable Reference](#environment-variable-reference)

## Overview

The package provides 13 independent configuration modules:

| Module | Description |
|---|---|
| `app` | Application identity, environment, and lifecycle timeouts |
| `postgres` | PostgreSQL connection and connection pool settings |
| `redis` | Redis connection, pool, and key settings |
| `jwt` | User and administrator JWT settings |
| `password_hashing` | Password peppers and Argon2 parameters |
| `http` | HTTP server timeouts, limits, and compression |
| `cors` | Cross-Origin Resource Sharing settings |
| `trusted_proxies` | Trusted proxy IP addresses and CIDRs |
| `cookies` | HTTP cookie attributes |
| `csrf` | CSRF protection configuration |
| `rate_limit` | Rate limiting parameters |
| `logging` | Logging and request ID settings |
| `path` | Administrative API path segment |

Each module can be loaded independently using `LoadWithOptions`. See [Loading Configuration](loading.md) for details.

## Configuration Modules

### Application

Module: `app`

Application identity, environment, network binding, and lifecycle timeout settings.

| Environment Variable | Type | Default | Description |
|---|---|---|---|
| `APP_NAME` | string | `api` | Application name |
| `APP_ENV` | string | `development` | Application environment |
| `APP_HOST` | string | `127.0.0.1` | Host address |
| `APP_PORT` | int | `8080` | Application port |
| `APP_DEBUG` | bool | `false` | Debug mode |
| `APP_REQUEST_TIMEOUT_SECONDS` | int | `30` | General request timeout |
| `APP_EXTERNAL_REQUEST_TIMEOUT_SECONDS` | int | `10` | External request timeout |
| `APP_SHUTDOWN_TIMEOUT_SECONDS` | int | `30` | Application shutdown timeout |

Supported environments:

- `development`
- `testing`
- `production`

Helper methods:

- `IsDevelopment() bool`
- `IsTesting() bool`
- `IsProduction() bool`
- `Addr() string`

`Addr()` returns the host and port using `net.JoinHostPort`.

### PostgreSQL

Module: `postgres`

PostgreSQL connection settings and connection pool parameters.

| Environment Variable | Type | Default | Description |
|---|---|---|---|
| `POSTGRES_HOST` | string | `127.0.0.1` | Database host |
| `POSTGRES_PORT` | int | `5432` | Database port |
| `POSTGRES_USER` | string | `postgres` | Database username |
| `POSTGRES_PASSWORD` | string | — | Database password |
| `POSTGRES_DB` | string | `app` | Database name |
| `POSTGRES_SSL_MODE` | string | `disable` | PostgreSQL SSL mode |
| `POSTGRES_TIMEZONE` | string | `UTC` | Database timezone |
| `POSTGRES_MAX_OPEN_CONNS` | int | `25` | Maximum open connections |
| `POSTGRES_MAX_IDLE_CONNS` | int | `10` | Maximum idle connections |
| `POSTGRES_CONN_MAX_LIFETIME_MINUTES` | int | `30` | Maximum connection lifetime |
| `POSTGRES_CONN_MAX_IDLE_TIME_MINUTES` | int | `5` | Maximum connection idle time |
| `POSTGRES_CONNECT_TIMEOUT_SECONDS` | int | `5` | Connection timeout |

Supported SSL modes:

- `disable`
- `allow`
- `prefer`
- `require`
- `verify-ca`
- `verify-full`

Helper methods:

- `DSN() string`
- `ConnMaxLifetime() time.Duration`
- `ConnMaxIdleTime() time.Duration`
- `ConnectTimeout() time.Duration`

`DSN()` builds a PostgreSQL connection URL containing the configured credentials, host, port, database name, SSL mode, and timezone.

### Redis

Module: `redis`

Redis connection settings, connection pool parameters, key prefix, and default TTL.

| Environment Variable | Type | Default | Description |
|---|---|---|---|
| `REDIS_HOST` | string | `127.0.0.1` | Redis host |
| `REDIS_PORT` | int | `6379` | Redis port |
| `REDIS_USERNAME` | string | — | Redis username |
| `REDIS_PASSWORD` | string | — | Redis password |
| `REDIS_DB` | int | `0` | Redis database index |
| `REDIS_TLS_ENABLED` | bool | `false` | Enable Redis TLS |
| `REDIS_POOL_SIZE` | int | `10` | Connection pool size |
| `REDIS_MIN_IDLE_CONNS` | int | `2` | Minimum idle connections |
| `REDIS_CONN_MAX_LIFETIME_MINUTES` | int | `30` | Maximum connection lifetime |
| `REDIS_CONN_MAX_IDLE_TIME_MINUTES` | int | `5` | Maximum connection idle time |
| `REDIS_CONNECT_TIMEOUT_SECONDS` | int | `5` | Connection timeout |
| `REDIS_READ_TIMEOUT_SECONDS` | int | `3` | Read timeout |
| `REDIS_WRITE_TIMEOUT_SECONDS` | int | `3` | Write timeout |
| `REDIS_POOL_TIMEOUT_SECONDS` | int | `4` | Connection pool acquisition timeout |
| `REDIS_KEY_PREFIX` | string | `api:` | Prefix for Redis keys |
| `REDIS_DEFAULT_TTL_SECONDS` | int | `3600` | Default TTL |

Helper methods:

- `Addr() string`
- `ConnMaxLifetime() time.Duration`
- `ConnMaxIdleTime() time.Duration`
- `ConnectTimeout() time.Duration`
- `ReadTimeout() time.Duration`
- `WriteTimeout() time.Duration`
- `PoolTimeout() time.Duration`
- `DefaultTTL() time.Duration`

### JWT

Module: `jwt`

JWT configuration is separated into user and administrator settings.

Each configuration has independent access and refresh signing secrets, expiration settings, issuer, and audience.

#### User JWT

| Environment Variable | Type | Default | Description |
|---|---|---|---|
| `USER_JWT_ACCESS_SECRET` | string | — | User access token signing secret |
| `USER_JWT_REFRESH_SECRET` | string | — | User refresh token signing secret |
| `USER_JWT_ACCESS_TOKEN_EXPIRE_MINUTES` | int | `15` | Access token expiration |
| `USER_JWT_REFRESH_TOKEN_EXPIRE_HOURS` | int | `168` | Refresh token expiration |
| `USER_JWT_ISSUER` | string | `api` | Token issuer |
| `USER_JWT_AUDIENCE` | string | `api-user` | Token audience |

Helper methods:

- `AccessTokenTTL() time.Duration`
- `RefreshTokenTTL() time.Duration`

#### Administrator JWT

| Environment Variable | Type | Default | Description |
|---|---|---|---|
| `ADMIN_JWT_ACCESS_SECRET` | string | — | Administrator access token signing secret |
| `ADMIN_JWT_REFRESH_SECRET` | string | — | Administrator refresh token signing secret |
| `ADMIN_JWT_ACCESS_TOKEN_EXPIRE_MINUTES` | int | `15` | Access token expiration |
| `ADMIN_JWT_REFRESH_TOKEN_EXPIRE_HOURS` | int | `24` | Refresh token expiration |
| `ADMIN_JWT_ISSUER` | string | `api` | Token issuer |
| `ADMIN_JWT_AUDIENCE` | string | `api-admin` | Token audience |

Helper methods:

- `AccessTokenTTL() time.Duration`
- `RefreshTokenTTL() time.Duration`

JWT secrets must be configured separately. Access and refresh secrets must not be identical, and user and administrator secrets must be distinct.

The package provides configuration values only. It does not generate, sign, parse, or verify JWTs.

### Password Hashing

Module: `password_hashing`

Password hashing configuration is separated into user and administrator settings. Each has an independent pepper, pepper version, and Argon2 configuration.

#### User Password Hashing

| Environment Variable | Type | Default | Description |
|---|---|---|---|
| `USER_PASSWORD_PEPPER` | string | — | User password pepper |
| `USER_PASSWORD_PEPPER_VERSION` | uint32 | `1` | User pepper version |
| `USER_PASSWORD_ARGON2_MEMORY_KIB` | uint32 | `65536` | Argon2 memory cost in KiB |
| `USER_PASSWORD_ARGON2_ITERATIONS` | uint32 | `3` | Argon2 iteration count |
| `USER_PASSWORD_ARGON2_PARALLELISM` | uint8 | `2` | Argon2 parallelism |
| `USER_PASSWORD_ARGON2_SALT_LENGTH` | uint32 | `16` | Salt length in bytes |
| `USER_PASSWORD_ARGON2_KEY_LENGTH` | uint32 | `32` | Derived key length in bytes |

#### Administrator Password Hashing

| Environment Variable | Type | Default | Description |
|---|---|---|---|
| `ADMIN_PASSWORD_PEPPER` | string | — | Administrator password pepper |
| `ADMIN_PASSWORD_PEPPER_VERSION` | uint32 | `1` | Administrator pepper version |
| `ADMIN_PASSWORD_ARGON2_MEMORY_KIB` | uint32 | `65536` | Argon2 memory cost in KiB |
| `ADMIN_PASSWORD_ARGON2_ITERATIONS` | uint32 | `3` | Argon2 iteration count |
| `ADMIN_PASSWORD_ARGON2_PARALLELISM` | uint8 | `2` | Argon2 parallelism |
| `ADMIN_PASSWORD_ARGON2_SALT_LENGTH` | uint32 | `16` | Salt length in bytes |
| `ADMIN_PASSWORD_ARGON2_KEY_LENGTH` | uint32 | `32` | Derived key length in bytes |

Both user and administrator configurations use the same `Argon2Config` structure.

The package validates the configured Argon2 parameters but does not hash passwords or manage pepper rotation.

### HTTP Server

Module: `http`

HTTP server timeouts, request limits, and compression settings.

| Environment Variable | Type | Default | Description |
|---|---|---|---|
| `HTTP_READ_TIMEOUT_SECONDS` | int | `30` | Maximum request read duration |
| `HTTP_READ_HEADER_TIMEOUT_SECONDS` | int | `5` | Maximum request header read duration |
| `HTTP_WRITE_TIMEOUT_SECONDS` | int | `30` | Maximum response write duration |
| `HTTP_IDLE_TIMEOUT_SECONDS` | int | `60` | Maximum keep-alive idle duration |
| `HTTP_MAX_HEADER_BYTES` | int | `1048576` | Maximum request header size in bytes |
| `HTTP_MAX_REQUEST_BODY_BYTES` | int | `10485760` | Maximum request body size in bytes |
| `HTTP_SHUTDOWN_TIMEOUT_SECONDS` | int | `15` | HTTP server shutdown timeout |
| `HTTP_COMPRESSION_ENABLED` | bool | `true` | Enable compression |
| `HTTP_COMPRESSION_LEVEL` | int | `5` | Compression level |

Helper methods:

- `ReadTimeout() time.Duration`
- `ReadHeaderTimeout() time.Duration`
- `WriteTimeout() time.Duration`
- `IdleTimeout() time.Duration`
- `ShutdownTimeout() time.Duration`

The package exposes these values; the application must apply them to its HTTP server and request handling.

### CORS

Module: `cors`

Cross-Origin Resource Sharing configuration.

| Environment Variable | Type | Default | Description |
|---|---|---|---|
| `CORS_ALLOWED_ORIGINS` | []string | — | Allowed origins |
| `CORS_ALLOW_CREDENTIALS` | bool | `true` | Allow credentials |
| `CORS_ALLOWED_METHODS` | []string | `GET,POST,PUT,PATCH,DELETE,OPTIONS` | Allowed HTTP methods |
| `CORS_ALLOWED_HEADERS` | []string | `Accept,Authorization,Content-Type,X-CSRF-Token` | Allowed request headers |
| `CORS_MAX_AGE_SECONDS` | int | `600` | Preflight cache duration |

List values are comma-separated.

Example:

```env
CORS_ALLOWED_ORIGINS=https://example.com,https://admin.example.com
```

### Trusted Proxies

Module: `trusted_proxies`

Defines trusted proxy IP addresses and CIDR ranges.

| Environment Variable | Type | Default | Description |
|---|---|---|---|
| `TRUSTED_PROXIES` | []string | — | Trusted proxy IP addresses or CIDR ranges |

List values are comma-separated.

Example:

```env
TRUSTED_PROXIES=127.0.0.1,10.0.0.0/8,192.168.1.0/24
```

The package validates the configured addresses. The application must configure its HTTP framework or proxy handling to actually trust them.

### Cookies

Module: `cookies`

HTTP cookie attributes.

| Environment Variable | Type | Default | Description |
|---|---|---|---|
| `COOKIE_SECURE` | bool | `false` | Enable the Secure attribute |
| `COOKIE_HTTP_ONLY` | bool | `true` | Enable the HttpOnly attribute |
| `COOKIE_SAME_SITE` | string | `lax` | SameSite policy |
| `COOKIE_DOMAIN` | string | — | Cookie domain |
| `COOKIE_PATH` | string | `/` | Cookie path |

Supported SameSite values:

- `strict`
- `lax`
- `none`

The comparison is case-insensitive.

### CSRF

Module: `csrf`

CSRF protection configuration.

| Environment Variable | Type | Default | Description |
|---|---|---|---|
| `CSRF_ENABLED` | bool | `true` | Enable CSRF protection |
| `CSRF_HEADER_NAME` | string | `X-CSRF-Token` | HTTP header used for the CSRF token |

When CSRF protection is disabled, the header name is not validated.

This module only provides configuration. It does not implement CSRF token generation or request verification.

### Rate Limiting

Module: `rate_limit`

Rate limiting parameters.

| Environment Variable | Type | Default | Description |
|---|---|---|---|
| `RATE_LIMIT_ENABLED` | bool | `true` | Enable rate limiting |
| `RATE_LIMIT_REQUESTS` | int | `100` | Allowed requests |
| `RATE_LIMIT_WINDOW_SECONDS` | int | `60` | Rate limit window |
| `RATE_LIMIT_BURST` | int | `20` | Burst allowance |

Helper method:

- `Window() time.Duration`

When rate limiting is disabled, the numeric rate limit settings are not validated.

The package does not implement a rate limiter or enforce request limits.

### Logging

Module: `logging`

Logging level, output format, destination, and request ID settings.

| Environment Variable | Type | Default | Description |
|---|---|---|---|
| `LOG_LEVEL` | string | `info` | Logging level |
| `LOG_FORMAT` | string | `json` | Logging format |
| `LOG_OUTPUT` | string | `stdout` | Output destination |
| `LOG_ADD_SOURCE` | bool | `false` | Include source information |
| `REQUEST_ID_HEADER` | string | `X-Request-ID` | Request ID header name |
| `REQUEST_ID_GENERATE_IF_MISSING` | bool | `true` | Generate an ID when missing |
| `REQUEST_ID_MAX_LENGTH` | int | `128` | Maximum request ID length |

Supported log levels:

- `debug`
- `info`
- `warn`
- `error`

Supported formats:

- `json`
- `console`

Supported output destinations:

- `stdout`
- `stderr`

Level, format, and output comparisons are case-insensitive.

### Admin API Path

Module: `path`

Configuration for the administrative API path segment.

| Environment Variable | Type | Default | Description |
|---|---|---|---|
| `ADMIN_PATH_SEGMENT` | string | — | Administrative API path segment |

When configured, the value must contain exactly 32 hexadecimal characters.

An empty value is accepted.

## Helper Methods

Several configuration structures expose helper methods to convert primitive values into types commonly used by Go applications.

| Configuration | Method | Return Type |
|---|---|---|
| App | `Addr()` | `string` |
| PostgreSQL | `DSN()` | `string` |
| PostgreSQL | `ConnMaxLifetime()` | `time.Duration` |
| PostgreSQL | `ConnMaxIdleTime()` | `time.Duration` |
| PostgreSQL | `ConnectTimeout()` | `time.Duration` |
| Redis | `Addr()` | `string` |
| Redis | `ConnMaxLifetime()` | `time.Duration` |
| Redis | `ConnMaxIdleTime()` | `time.Duration` |
| Redis | `ConnectTimeout()` | `time.Duration` |
| Redis | `ReadTimeout()` | `time.Duration` |
| Redis | `WriteTimeout()` | `time.Duration` |
| Redis | `PoolTimeout()` | `time.Duration` |
| Redis | `DefaultTTL()` | `time.Duration` |
| User JWT | `AccessTokenTTL()` | `time.Duration` |
| User JWT | `RefreshTokenTTL()` | `time.Duration` |
| Admin JWT | `AccessTokenTTL()` | `time.Duration` |
| Admin JWT | `RefreshTokenTTL()` | `time.Duration` |
| HTTP | `ReadTimeout()` | `time.Duration` |
| HTTP | `ReadHeaderTimeout()` | `time.Duration` |
| HTTP | `WriteTimeout()` | `time.Duration` |
| HTTP | `IdleTimeout()` | `time.Duration` |
| HTTP | `ShutdownTimeout()` | `time.Duration` |
| Rate Limit | `Window()` | `time.Duration` |

These methods convert configured values into Go-native types. They do not establish connections, start servers, or enforce timeouts by themselves.

## Environment Variable Reference

All environment variables documented above are read by their corresponding configuration module.

Important notes:

- Values shown as `—` have no explicit default in the struct tags.
- Boolean and numeric defaults are applied during environment parsing.
- List values use comma-separated entries where configured with `envSeparator:","`.
- Environment variables already present in the process take precedence over values loaded from `.env` files.
- Configuration defaults do not necessarily represent production-ready settings.
- Validation rules are documented separately in [Validation](validation.md).
- Security recommendations and production considerations are documented in [Security](security.md).

For loading all modules or selecting individual modules, see [Loading Configuration](loading.md).