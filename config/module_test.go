package config

import (
	"reflect"
	"strings"
	"testing"
)

func TestHasModule(t *testing.T) {
	tests := []struct {
		name   string
		config *Config
		module Module
		want   bool
	}{
		{
			name: "loaded module",
			config: &Config{
				loadedModules: map[Module]struct{}{
					ModuleApp: {},
				},
			},
			module: ModuleApp,
			want:   true,
		},
		{
			name: "module not loaded",
			config: &Config{
				loadedModules: map[Module]struct{}{
					ModuleApp: {},
				},
			},
			module: ModuleRedis,
			want:   false,
		},
		{
			name:   "unknown module",
			config: &Config{},
			module: Module("unknown"),
			want:   false,
		},
		{
			name:   "nil config",
			config: nil,
			module: ModuleApp,
			want:   false,
		},
		{
			name:   "empty config",
			config: &Config{},
			module: ModuleApp,
			want:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.config.HasModule(tt.module)

			if got != tt.want {
				t.Errorf("HasModule(%q) = %v, want %v", tt.module, got, tt.want)
			}
		})
	}
}

func TestLoadedModules(t *testing.T) {
	tests := []struct {
		name   string
		config *Config
		want   []Module
	}{
		{
			name: "multiple loaded modules",
			config: &Config{
				loadedModules: map[Module]struct{}{
					ModuleHTTP: {},
					ModuleApp:  {},
					ModuleJWT:  {},
				},
			},
			want: []Module{
				ModuleApp,
				ModuleJWT,
				ModuleHTTP,
			},
		},
		{
			name: "single loaded module",
			config: &Config{
				loadedModules: map[Module]struct{}{
					ModuleRedis: {},
				},
			},
			want: []Module{
				ModuleRedis,
			},
		},
		{
			name: "no loaded modules",
			config: &Config{
				loadedModules: make(map[Module]struct{}),
			},
			want: []Module{},
		},
		{
			name:   "nil config",
			config: nil,
			want:   nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.config.LoadedModules()

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("LoadedModules() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestLoadedModulesReturnsIndependentSlice(t *testing.T) {
	cfg := &Config{
		loadedModules: map[Module]struct{}{
			ModuleApp:  {},
			ModuleHTTP: {},
		},
	}

	modules := cfg.LoadedModules()

	if len(modules) == 0 {
		t.Fatal("LoadedModules() returned an empty slice")
	}

	modules[0] = ModuleRedis

	if !cfg.HasModule(ModuleApp) {
		t.Fatal("modifying the returned slice affected the internal configuration")
	}

	if cfg.HasModule(ModuleRedis) {
		t.Fatal("modifying the returned slice unexpectedly added a module")
	}

	got := cfg.LoadedModules()
	want := []Module{
		ModuleApp,
		ModuleHTTP,
	}

	if !reflect.DeepEqual(got, want) {
		t.Errorf("LoadedModules() = %v, want %v", got, want)
	}
}

func TestValidateModuleSelection(t *testing.T) {
	tests := []struct {
		name       string
		modules    []Module
		wantErrMsg string
	}{
		{
			name: "single valid module",
			modules: []Module{
				ModuleApp,
			},
		},
		{
			name: "multiple valid modules",
			modules: []Module{
				ModuleApp,
				ModuleHTTP,
				ModuleLogging,
			},
		},
		{
			name:       "empty selection",
			modules:    nil,
			wantErrMsg: "at least one module must be selected",
		},
		{
			name: "duplicate module",
			modules: []Module{
				ModuleApp,
				ModuleApp,
			},
			wantErrMsg: `duplicate module "app"`,
		},
		{
			name: "unsupported module",
			modules: []Module{
				Module("unsupported"),
			},
			wantErrMsg: `unsupported module "unsupported"`,
		},
		{
			name: "valid and unsupported modules",
			modules: []Module{
				ModuleApp,
				Module("unsupported"),
			},
			wantErrMsg: `unsupported module "unsupported"`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateModuleSelection(tt.modules)

			if tt.wantErrMsg == "" {
				if err != nil {
					t.Fatalf("validateModuleSelection() unexpected error = %v", err)
				}

				return
			}

			if err == nil {
				t.Fatal("validateModuleSelection() expected an error")
			}

			if !strings.Contains(err.Error(), tt.wantErrMsg) {
				t.Errorf(
					"validateModuleSelection() error = %q, want error containing %q",
					err,
					tt.wantErrMsg,
				)
			}
		})
	}
}

func TestConfigValidateSelectedModules(t *testing.T) {
	tests := []struct {
		name            string
		modules         map[Module]struct{}
		configure       func(*Config)
		wantErr         bool
		wantErrContains string
	}{
		{
			name: "selected module is valid",
			modules: map[Module]struct{}{
				ModuleApp: {},
			},
			wantErr: false,
		},
		{
			name: "invalid unselected module is ignored",
			modules: map[Module]struct{}{
				ModuleApp: {},
			},
			configure: func(cfg *Config) {
				cfg.Postgres.Port = 0
			},
			wantErr: false,
		},
		{
			name: "invalid selected module returns error",
			modules: map[Module]struct{}{
				ModuleApp: {},
			},
			configure: func(cfg *Config) {
				cfg.App.Port = 0
			},
			wantErr:         true,
			wantErrContains: "app:",
		},
		{
			name:    "empty module selection",
			modules: map[Module]struct{}{},
			configure: func(cfg *Config) {
				cfg.App.Port = 0
				cfg.Postgres.Port = 0
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := validConfigForValidation()
			cfg.loadedModules = tt.modules

			if tt.configure != nil {
				tt.configure(cfg)
			}

			err := cfg.Validate()

			if (err != nil) != tt.wantErr {
				t.Fatalf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}

			if tt.wantErrContains != "" {
				if !strings.Contains(err.Error(), tt.wantErrContains) {
					t.Errorf(
						"Validate() error = %q, want error containing %q",
						err,
						tt.wantErrContains,
					)
				}
			}
		})
	}
}
