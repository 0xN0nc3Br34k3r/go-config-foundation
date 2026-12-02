# Configuration Loading

This document explains how to install the package, load configuration values, select configuration modules, and handle loading errors.

## Installation

Install the package using Go modules:

```bash
go get github.com/0xN0nc3Br34k3r/go-config-foundation
```

Import it in your application:

```go
import "github.com/0xN0nc3Br34k3r/go-config-foundation/config"
```

## Loading All Modules

Use `config.Load()` to load and validate all supported configuration modules.

```go
cfg, err := config.Load()
if err != nil {
    return err
}
```

You can also provide one or more environment files:

```go
cfg, err := config.Load(".env")
if err != nil {
    return err
}
```

Multiple environment files are supported:

```go
cfg, err := config.Load(
    ".env",
    ".env.local",
)
if err != nil {
    return err
}
```

`Load()` processes all supported modules:

- App
- PostgreSQL
- Redis
- JWT
- Path
- Password Hashing
- CORS
- Trusted Proxies
- Cookies
- CSRF
- Rate Limit
- HTTP
- Logging

All selected modules are parsed and validated before `Load()` returns.

**Important:** Since `Load()` loads every module, all required configuration values must be provided. For example, JWT signing secrets and password hashing peppers do not have default values and must be configured.

## Loading Selected Modules

Use `config.LoadWithOptions()` when your application only needs specific configuration modules.

Select modules using `config.WithModules()`:

```go
cfg, err := config.LoadWithOptions(
    []string{".env"},
    config.WithModules(
        config.ModuleApp,
        config.ModulePostgres,
        config.ModuleRedis,
    ),
)
if err != nil {
    return err
}
```

The returned configuration contains only the selected modules. Unselected module fields remain at their Go zero values and are not parsed or validated.

At least one module must be selected.

### Selecting Modules Across Multiple Options

Multiple `WithModules()` options are supported. Their module selections are appended together.

```go
cfg, err := config.LoadWithOptions(
    nil,
    config.WithModules(
        config.ModuleApp,
        config.ModulePostgres,
    ),
    config.WithModules(
        config.ModuleRedis,
        config.ModuleLogging,
    ),
)
if err != nil {
    return err
}
```

Passing a `nil` environment file slice means no environment files are explicitly loaded. Configuration can still be read from the process environment.

### Module Selection Errors

`LoadWithOptions()` returns an error when:

- No modules are selected.
- An unsupported module is selected.
- A module is selected more than once.

For example, this selection is invalid because `ModuleApp` appears twice:

```go
cfg, err := config.LoadWithOptions(
    nil,
    config.WithModules(
        config.ModuleApp,
        config.ModuleApp,
    ),
)
```

## Environment Files

Both `Load()` and `LoadWithOptions()` accept environment file paths.

Environment files are loaded before configuration values are parsed.

The loading behavior is as follows:

- Existing process environment variables take precedence over values in environment files.
- Missing environment files are ignored.
- Files are processed in the order provided.
- Filesystem errors other than missing-file errors are returned.
- Environment file parsing errors are returned.

For example:

```go
cfg, err := config.Load(
    ".env",
    ".env.production",
)
if err != nil {
    return err
}
```

The package does not require an environment file. If no file is provided, values are read from the process environment.

## Checking Loaded Modules

When using selective loading, check whether a module was actually loaded before accessing its configuration.

### HasModule

`HasModule()` reports whether a specific module was loaded.

```go
if cfg.HasModule(config.ModulePostgres) {
    // PostgreSQL configuration was loaded.
}
```

It returns `false` when called on a nil `Config`.

### LoadedModules

`LoadedModules()` returns the modules loaded into the configuration.

```go
for _, module := range cfg.LoadedModules() {
    fmt.Println(module)
}
```

The returned slice:

- Contains only loaded modules.
- Uses the package's canonical module order.
- Is independent of the configuration's internal state.
- Is `nil` when called on a nil `Config`.

## Error Handling

Configuration loading can fail because of:

- Environment file access errors.
- Environment file parsing errors.
- Invalid environment variable values.
- Unsupported or duplicate module selections.
- Configuration validation failures.

Always check the returned error before using the configuration:

```go
cfg, err := config.Load()
if err != nil {
    log.Fatalf("failed to load configuration: %v", err)
}

// Use cfg only after successful loading.
```

The package wraps underlying errors with contextual information using Go's `%w` error wrapping. This allows callers to inspect wrapped errors with standard Go error-handling functions when applicable.

## Choosing a Loading Method

| Method | Behavior |
|---|---|
| `Load()` | Loads and validates all supported modules. |
| `LoadWithOptions()` | Loads and validates only explicitly selected modules. |
| `WithModules()` | Selects modules for `LoadWithOptions()`. |
| `HasModule()` | Checks whether a module was loaded. |
| `LoadedModules()` | Returns the list of loaded modules. |

Use `Load()` when your application requires the complete configuration.

Use `LoadWithOptions()` when building smaller services, independent components, or applications that only need a subset of the available configuration modules.