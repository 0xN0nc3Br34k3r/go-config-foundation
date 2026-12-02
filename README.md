# Go Config Foundation

[![Go CI](https://github.com/0xN0nc3Br34k3r/go-config-foundation/actions/workflows/ci.yml/badge.svg)](https://github.com/0xN0nc3Br34k3r/go-config-foundation/actions/workflows/ci.yml)
[![Go](https://img.shields.io/badge/Go-1.26.3-00ADD8.svg)](https://go.dev/)
[![License](https://img.shields.io/github/license/0xN0nc3Br34k3r/go-config-foundation)](LICENSE)

**A reusable configuration foundation for Go applications.**

Go Config Foundation provides centralized environment-based configuration, sensible defaults, and structured validation for common application, infrastructure, HTTP, and security settings.

It helps Go developers avoid rebuilding the same configuration structures and validation rules across different projects.

## Features

- **Centralized configuration** — organized configuration structures for common application requirements.
- **Environment loading** — support for environment variables and `.env` files.
- **Default values** — sensible defaults for common settings.
- **Configuration validation** — individual and cross-module validation.
- **Selective loading** — load and validate only the configuration modules your application needs.
- **Security-oriented defaults and checks** — validation for secrets, cookies, TLS, CORS, and other security-related settings.
- **Helper methods** — convenient address, DSN, and duration conversion methods.
- **Framework independent** — no dependency on Gin, Echo, Fiber, or any particular application architecture.

## Supported Modules

| Module | Description |
|---|---|
| App | Application environment, address, and timeouts |
| PostgreSQL | Database credentials, TLS, pooling, and DSN |
| Redis | Connection, authentication, TLS, and pooling |
| JWT | Separate user and administrator token settings |
| Path | Administrator API path configuration |
| Password Hashing | Argon2 parameters and password peppers |
| CORS | Cross-origin configuration |
| Trusted Proxies | Trusted IP addresses and CIDR ranges |
| Cookies | Cookie security and behavior |
| CSRF | CSRF-related settings |
| Rate Limiting | Request limits and time windows |
| HTTP | Server timeouts, resource limits, and compression settings |
| Logging | Log configuration and request IDs |

## Installation

```bash
go get github.com/0xN0nc3Br34k3r/go-config-foundation
```

Import the package:

```go
import "github.com/0xN0nc3Br34k3r/go-config-foundation/config"
```

## Quick Start

Create an environment file using the provided template:

```bash
cp .env.example .env
```

Load the configuration:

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

    log.Println("Application:", cfg.App.Name)
    log.Println("Address:", cfg.App.Addr())

    postgresDSN := cfg.Postgres.DSN()
    _ = postgresDSN
}
```

`Load` loads all configuration modules and validates them before returning.

## Selective Configuration Loading

You can load only the modules required by your application:

```go
cfg, err := config.LoadWithOptions(
    []string{".env"},
    config.WithModules(
        config.ModuleApp,
        config.ModuleHTTP,
        config.ModuleLogging,
    ),
)
if err != nil {
    log.Fatal(err)
}
```

Check whether a module was loaded:

```go
if cfg.HasModule(config.ModulePostgres) {
    // PostgreSQL configuration is available.
}
```

Retrieve the loaded modules:

```go
modules := cfg.LoadedModules()
```

Only selected modules are parsed and validated. `Load()` remains available when you want to load everything.

## Documentation

Detailed documentation is available in the [`docs/`](docs/) directory:

- [Configuration](docs/configuration.md) — Configuration modules, fields, environment variables, and defaults.
- [Loading](docs/loading.md) — Loading configuration, selective module loading, and usage examples.
- [Validation](docs/validation.md) — Validation rules, cross-module checks, and error handling.
- [Security](docs/security.md) — Security-related configuration, production requirements, and deployment recommendations.

See [`.env.example`](.env.example) for an example environment configuration.

## Important

This project provides configuration and validation. It does not create database connections, initialize Redis clients, generate or verify JWTs, hash passwords, or implement HTTP middleware.

Those responsibilities belong to the application using this package.

Never commit real credentials or log sensitive configuration values.

## Testing

Run the test suite:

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

## Dependencies

- [caarlos0/env](https://github.com/caarlos0/env) — environment variable parsing.
- [godotenv](https://github.com/joho/godotenv) — `.env` file loading.

## Contributing

Contributions, suggestions, bug reports, and improvements are welcome. Please include tests for behavioral changes.

## License

This project is licensed under the [MIT License](LICENSE).