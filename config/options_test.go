package config

import (
	"reflect"
	"testing"
)

func TestWithModules(t *testing.T) {
	tests := []struct {
		name    string
		modules []Module
		want    []Module
	}{
		{
			name: "single module",
			modules: []Module{
				ModuleApp,
			},
			want: []Module{
				ModuleApp,
			},
		},
		{
			name: "multiple modules",
			modules: []Module{
				ModuleApp,
				ModuleHTTP,
				ModuleLogging,
			},
			want: []Module{
				ModuleApp,
				ModuleHTTP,
				ModuleLogging,
			},
		},
		{
			name:    "empty modules",
			modules: nil,
			want:    nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			opts := &loadOptions{}

			option := WithModules(tt.modules...)
			option(opts)

			if !reflect.DeepEqual(opts.modules, tt.want) {
				t.Errorf("WithModules() modules = %v, want %v", opts.modules, tt.want)
			}
		})
	}
}

func TestWithModulesAppendsModules(t *testing.T) {
	opts := &loadOptions{}

	WithModules(ModuleApp)(opts)
	WithModules(ModuleHTTP, ModuleLogging)(opts)

	want := []Module{
		ModuleApp,
		ModuleHTTP,
		ModuleLogging,
	}

	if !reflect.DeepEqual(opts.modules, want) {
		t.Errorf("modules = %v, want %v", opts.modules, want)
	}
}
