package config

// LoadOption configures the behavior of a configuration loading operation.
type LoadOption func(*loadOptions)

// loadOptions contains the options used internally during configuration loading.
type loadOptions struct {
	modules []Module
}

// WithModules selects the configuration modules to load.
//
// Multiple calls to WithModules append their modules to the selection.
// Duplicate modules are rejected during loading.
func WithModules(modules ...Module) LoadOption {
	return func(opts *loadOptions) {
		opts.modules = append(opts.modules, modules...)
	}
}
