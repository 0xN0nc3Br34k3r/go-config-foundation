# Security Configuration

This document describes the security-related configuration modules, their validation rules, and recommended deployment practices.

**Important:** This package loads and validates security configuration. It does not implement or enforce the security mechanisms themselves. Your application must integrate these settings with the appropriate libraries, middleware, and infrastructure.

## 1. Secret Management

### JWT Signing Secrets

The JWT module provides separate signing secrets for user and administrator access and refresh tokens.

| Environment variable | Purpose |
|---|---|
| `USER_JWT_ACCESS_SECRET` | User access token signing secret |
| `USER_JWT_REFRESH_SECRET` | User refresh token signing secret |
| `ADMIN_JWT_ACCESS_SECRET` | Administrator access token signing secret |
| `ADMIN_JWT_REFRESH_SECRET` | Administrator refresh token signing secret |

All configured JWT signing secrets must satisfy the following requirements:

- Must not be empty.
- Must not equal `CHANGE_ME`.
- Must contain at least 32 bytes.
- Must not contain leading or trailing whitespace.

The following additional validation rules are enforced:

- Access and refresh secrets must be different.
- User and administrator secrets must be different.
- No two configured JWT signing secrets may have the same value.

Generate independent, cryptographically secure random secrets for each purpose.

For example, generate a secret using OpenSSL:

```bash
openssl rand -hex 32
```

This generates 32 random bytes represented as 64 hexadecimal characters.

### Password Hashing Peppers

Password hashing supports separate peppers for users and administrators.

| Environment variable | Purpose |
|---|---|
| `USER_PASSWORD_PEPPER` | User password hashing pepper |
| `ADMIN_PASSWORD_PEPPER` | Administrator password hashing pepper |
| `USER_PASSWORD_PEPPER_VERSION` | User pepper version |
| `ADMIN_PASSWORD_PEPPER_VERSION` | Administrator pepper version |

Each configured password pepper must satisfy the following requirements:

- Must not be empty.
- Must not equal `CHANGE_ME`.
- Must contain at least 32 bytes.
- Must not contain leading or trailing whitespace.

Additional validation rules:

- User and administrator peppers must be different.
- Pepper versions must be greater than zero.
- When JWT and Password Hashing modules are loaded together, neither pepper may reuse any configured JWT signing secret.

**Operational recommendations:**

- Generate peppers and signing secrets independently.
- Never commit secrets to source control.
- Do not reuse secrets across environments or applications.
- Store production secrets in a dedicated secret-management system.
- Plan secret rotation carefully, especially for password peppers. Changing a pepper can affect verification of existing password hashes.

## 2. Password Hashing Parameters

The package exposes Argon2 configuration for both user and administrator password hashing.

User parameters use the `USER_PASSWORD_ARGON2_` prefix, while administrator parameters use the `ADMIN_PASSWORD_ARGON2_` prefix.

| Parameter | Default | Validation |
|---|---:|---|
| `MEMORY_KIB` | 65536 | Greater than zero |
| `ITERATIONS` | 3 | Greater than zero |
| `PARALLELISM` | 2 | Greater than zero |
| `SALT_LENGTH` | 16 | At least 16 bytes |
| `KEY_LENGTH` | 32 | At least 16 bytes |

For example:

```dotenv
USER_PASSWORD_ARGON2_MEMORY_KIB=65536
USER_PASSWORD_ARGON2_ITERATIONS=3
USER_PASSWORD_ARGON2_PARALLELISM=2
USER_PASSWORD_ARGON2_SALT_LENGTH=16
USER_PASSWORD_ARGON2_KEY_LENGTH=32
```

The memory requirement must also satisfy:

```text
MEMORY_KIB >= 8 * PARALLELISM
```

These are configuration parameters only. The package does not hash passwords or enforce Argon2 usage. Your application is responsible for selecting the appropriate Argon2 variant, implementing password hashing and verification, and benchmarking parameters for its deployment environment.

## 3. Production Security Requirements

When the App module is set to `production`, additional cross-module validation is applied when the corresponding modules are selected.

| Configuration | Requirement |
|---|---|
| Cookies | `COOKIE_SECURE=true` |
| PostgreSQL | `POSTGRES_SSL_MODE=verify-full` |
| Redis | `REDIS_TLS_ENABLED=true` |
| Logging | `LOG_LEVEL` must not be `debug` |

These rules require the App module and the corresponding module to be loaded together.

For example, loading App and Cookies together in production triggers the secure-cookie requirement.

**Important:** If a required module is omitted during selective loading, its corresponding production cross-module rule is not evaluated.

## 4. Cookie Security

Cookie configuration is provided through the Cookies module.

| Environment variable | Default | Description |
|---|---|---|
| `COOKIE_SECURE` | `false` | Secure cookie attribute |
| `COOKIE_HTTP_ONLY` | `true` | HttpOnly cookie attribute |
| `COOKIE_SAME_SITE` | `lax` | SameSite policy |
| `COOKIE_DOMAIN` | Empty | Cookie domain |
| `COOKIE_PATH` | `/` | Cookie path |

Validation rules:

- `COOKIE_SAME_SITE` must be `Strict`, `Lax`, or `None` (case-insensitive).
- `COOKIE_SECURE` must be enabled when SameSite is `None`.
- `COOKIE_PATH` must not be empty.
- `COOKIE_DOMAIN` must not contain `/`, carriage returns, or newlines.

Recommended production settings:

```dotenv
COOKIE_SECURE=true
COOKIE_HTTP_ONLY=true
COOKIE_SAME_SITE=lax
COOKIE_PATH=/
```

Use `SameSite=None` only when cross-site cookie behavior is required, and always enable Secure with it.

The package validates these values but does not create cookies or set HTTP response headers. Your application must apply the configuration correctly.

## 5. CSRF Protection

The CSRF module provides:

| Environment variable | Default | Description |
|---|---|---|
| `CSRF_ENABLED` | `true` | Enables the configured CSRF feature |
| `CSRF_HEADER_NAME` | `X-CSRF-Token` | Header name used for CSRF tokens |

When CSRF is enabled, the header name must be a valid HTTP token.

When CSRF is disabled, the header name is not validated.

Example:

```dotenv
CSRF_ENABLED=true
CSRF_HEADER_NAME=X-CSRF-Token
```

This package does not generate, issue, or validate CSRF tokens. Your application must implement the actual CSRF protection mechanism.

## 6. CORS Configuration

The CORS module provides configuration for allowed origins, credentials, methods, headers, and preflight cache duration.

| Environment variable | Default |
|---|---|
| `CORS_ALLOWED_ORIGINS` | Empty |
| `CORS_ALLOW_CREDENTIALS` | `true` |
| `CORS_ALLOWED_METHODS` | `GET,POST,PUT,PATCH,DELETE,OPTIONS` |
| `CORS_ALLOWED_HEADERS` | `Accept,Authorization,Content-Type,X-CSRF-Token` |
| `CORS_MAX_AGE_SECONDS` | `600` |

Origins must contain an exact HTTP or HTTPS scheme and host, without a path, query, fragment, or user information.

For example:

```dotenv
CORS_ALLOWED_ORIGINS=https://example.com,https://admin.example.com
```

Validation rules:

- Empty origin entries are rejected.
- Wildcard origin `*` is rejected when credentials are enabled.
- At least one allowed method must be configured.
- Methods must be valid HTTP tokens written in uppercase.
- At least one allowed header must be configured.
- Header names must be valid HTTP tokens.
- Maximum age must not be negative.

**Security recommendation:** Prefer an explicit allowlist of trusted origins. Avoid wildcard origins when credentials are involved.

The package validates CORS settings but does not enforce CORS policies or generate CORS response headers.

## 7. Trusted Proxies

The Trusted Proxies module accepts IP addresses and CIDR ranges.

| Environment variable | Description |
|---|---|
| `TRUSTED_PROXIES` | Comma-separated trusted proxy IP addresses or CIDR ranges |

Example:

```dotenv
TRUSTED_PROXIES=127.0.0.1,10.0.0.0/8,192.168.1.0/24
```

Validation rules:

- Empty entries are rejected.
- Individual IP addresses are accepted.
- Valid IPv4 and IPv6 CIDR ranges are accepted.
- Invalid IP addresses and CIDR ranges are rejected.

**Security recommendation:** Trust only proxies that you control. Do not configure broad address ranges unless every address in those ranges is a trusted proxy.

Your HTTP server or framework must explicitly use this configuration when determining client IP addresses. Incorrect proxy trust configuration can allow clients to spoof forwarded IP headers.

## 8. Rate Limiting

The Rate Limit module exposes the following settings:

| Environment variable | Default | Description |
|---|---:|---|
| `RATE_LIMIT_ENABLED` | `true` | Enables rate limiting configuration |
| `RATE_LIMIT_REQUESTS` | `100` | Request limit |
| `RATE_LIMIT_WINDOW_SECONDS` | `60` | Time window |
| `RATE_LIMIT_BURST` | `20` | Burst allowance |

When rate limiting is enabled:

- Requests must be greater than zero.
- Window duration must be greater than zero.
- Burst must be greater than zero.

When rate limiting is disabled, these values are not validated.

The `Window()` method converts the configured window into a `time.Duration`.

This package does not implement a rate limiter, maintain request counters, or block requests. Your application must integrate these values with a rate-limiting implementation.

## 9. Database and Cache Transport Security

Production validation also enforces transport security when the relevant modules are selected.

### PostgreSQL

```dotenv
POSTGRES_SSL_MODE=verify-full
```

`verify-full` requires TLS and certificate and hostname verification by the PostgreSQL client.

### Redis

```dotenv
REDIS_TLS_ENABLED=true
```

Your Redis client must be configured to establish a TLS connection.

The package validates these configuration values but does not create database or Redis connections.

## 10. Security Configuration Checklist

Before deploying an application to production, review the following:

- [ ] Use independent JWT signing secrets containing at least 32 bytes.
- [ ] Ensure secrets are not empty, equal to `CHANGE_ME`, or surrounded by whitespace.
- [ ] Use independent user and administrator password peppers.
- [ ] Keep password peppers separate from JWT signing secrets.
- [ ] Store secrets outside source control.
- [ ] Use secure cookies over HTTPS.
- [ ] Keep HttpOnly enabled for authentication cookies where appropriate.
- [ ] Configure an appropriate SameSite policy.
- [ ] Enable and implement CSRF protection where required.
- [ ] Restrict CORS origins to trusted domains.
- [ ] Configure only trusted proxy addresses and CIDR ranges.
- [ ] Enable and implement rate limiting.
- [ ] Use PostgreSQL TLS with `verify-full`.
- [ ] Enable Redis TLS.
- [ ] Avoid debug logging in production.
- [ ] Ensure all required modules are selected so cross-module validation runs.

## 11. Responsibility and Scope

This package is a configuration foundation, not a complete security framework.

It provides:

- Environment-based security configuration.
- Configuration validation.
- Cross-module security checks.
- Typed configuration structures.
- Duration helper methods for supported settings.

It does not provide:

- JWT creation, signing, parsing, or verification.
- Password hashing or password verification.
- Secret generation or secret rotation.
- Cookie creation or HTTP cookie enforcement.
- CSRF token generation or verification.
- CORS middleware.
- Trusted proxy enforcement.
- Rate-limiting algorithms or request tracking.
- PostgreSQL or Redis client initialization.
- TLS certificate provisioning or management.

Applications using this package remain responsible for implementing, integrating, and operating these security mechanisms correctly.