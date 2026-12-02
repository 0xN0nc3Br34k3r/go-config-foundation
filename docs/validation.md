# Configuration Validation

This document describes how configuration validation works, which rules are enforced, and how validation behaves when loading all or only selected configuration modules.

## Overview

The package validates configuration values to detect invalid settings and incompatible combinations before they are used by an application.

Validation is performed automatically by both `Load()` and `LoadWithOptions()`.

You can also call `Validate()` directly on a `Config` instance.

```go
cfg, err := config.Load()
if err != nil {
    return err
}

// Configuration has already been validated.
```

## Module Validation

Each configuration module provides its own `Validate()` method.

The following modules are validated independently:

| Module | Validation method |
|---|---|
| App | `App.Validate()` |
| PostgreSQL | `Postgres.Validate()` |
| Redis | `Redis.Validate()` |
| JWT | `JWT.Validate()` |
| Path | `Path.Validate()` |
| Password Hashing | `PasswordHashing.Validate()` |
| CORS | `CORS.Validate()` |
| Trusted Proxies | `TrustedProxies.Validate()` |
| Cookies | `Cookies.Validate()` |
| CSRF | `CSRF.Validate()` |
| Rate Limit | `RateLimit.Validate()` |
| HTTP | `HTTP.Validate()` |
| Logging | `Logging.Validate()` |

Only selected modules are validated during a loading operation.

If a module is not selected through `WithModules()`, its validation method is not called.

## Cross-Module Validation

Some configuration rules depend on multiple modules being available together.

These rules are checked only when all required modules have been selected.

### Production Security Rules

When the App module is configured for the `production` environment, the following rules apply when their corresponding modules are also selected:

| Required modules | Rule |
|---|---|
| App + Cookies | `COOKIE_SECURE` must be `true`. |
| App + PostgreSQL | `POSTGRES_SSL_MODE` must be `verify-full`. |
| App + Redis | `REDIS_TLS_ENABLED` must be `true`. |
| App + Logging | `LOG_LEVEL` must not be `debug`. |

For example, loading App and Cookies together in production requires secure cookies:

```go
cfg, err := config.LoadWithOptions(
    nil,
    config.WithModules(
        config.ModuleApp,
        config.ModuleCookies,
    ),
)
if err != nil {
    return err
}
```

If the App environment is `production` and `COOKIE_SECURE` is not enabled, validation fails.

These production checks are conditional. If the required module is not selected, its corresponding cross-module rule is not evaluated.

### HTTP Shutdown Timeout

When both App and HTTP modules are selected, the HTTP shutdown timeout must not exceed the application shutdown timeout.

The rule is:

```text
HTTP_SHUTDOWN_TIMEOUT_SECONDS <= APP_SHUTDOWN_TIMEOUT_SECONDS
```

This comparison is performed only when `APP_SHUTDOWN_TIMEOUT_SECONDS` is greater than zero.

### JWT Audience Separation

When the JWT module is selected and the user audience is not empty, the user and administrator audiences must be different.

This prevents both token types from sharing the same configured audience.

### Password Pepper and JWT Secret Separation

When both JWT and Password Hashing modules are selected, password hashing peppers must not reuse JWT signing secrets.

The comparison covers:

- User password pepper
- Administrator password pepper
- User access signing secret
- User refresh signing secret
- Administrator access signing secret
- Administrator refresh signing secret

Empty peppers and empty JWT secrets are skipped by this cross-module check. Their individual module validators are responsible for enforcing their respective requirements.

## Selective Validation

`LoadWithOptions()` validates only the modules explicitly selected through `WithModules()`.

For example:

```go
cfg, err := config.LoadWithOptions(
    nil,
    config.WithModules(
        config.ModuleApp,
        config.ModuleHTTP,
    ),
)
if err != nil {
    return err
}
```

In this example:

- App configuration is parsed and validated.
- HTTP configuration is parsed and validated.
- Other modules are not parsed or individually validated.
- Cross-module rules are evaluated only when all their required modules are selected.

**Important:** Selective loading also means that cross-module validation rules requiring unselected modules are skipped. If your application relies on those security checks, make sure to select all required modules together.

## Manual Validation

You can call `Validate()` directly on a configuration instance.

```go
cfg := &config.Config{
    // Configure the required fields.
}

if err := cfg.Validate(); err != nil {
    return err
}
```

The behavior depends on how the `Config` instance was created.

### Configurations Returned by Load

A configuration returned by `Load()` tracks all loaded modules.

Calling `Validate()` validates all supported modules.

### Configurations Returned by LoadWithOptions

A configuration returned by `LoadWithOptions()` tracks only the selected modules.

Calling `Validate()` validates only those modules and the applicable cross-module rules.

### Manually Constructed Configurations

If `loadedModules` is `nil`, `Validate()` treats the configuration as manually constructed or legacy.

In this case, all supported modules are validated.

This behavior ensures that manually constructed configurations do not silently skip validation.

## Validation Errors

The package does not stop at the first validation failure.

It collects errors from individual module validators and cross-module validation rules, then combines them using Go's `errors.Join()`.

This allows multiple validation problems to be reported in a single call.

Errors from individual modules include their module context.

For example:

```text
app: ...
postgres: ...
redis: ...
```

Loading operations wrap validation errors with the `config: invalid configuration` context.

### Handling Validation Errors

Always check the returned error:

```go
cfg, err := config.Load()
if err != nil {
    log.Fatalf("configuration validation failed: %v", err)
}
```

You can also use standard Go error inspection functions such as `errors.Is()` and `errors.As()` when working with wrapped errors.

## Nil Configuration

Calling `Validate()` on a nil `*Config` returns an error:

```go
var cfg *config.Config

err := cfg.Validate()
if err != nil {
    // Configuration must not be nil.
}
```

The package does not attempt to validate a nil configuration.