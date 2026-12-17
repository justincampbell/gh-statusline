package main

import (
	"runtime/debug"
	"testing"
)

func TestResolveVersion(t *testing.T) {
	mod := func(v string) *debug.BuildInfo { return &debug.BuildInfo{Main: debug.Module{Version: v}} }
	tests := []struct {
		name     string
		injected string
		info     *debug.BuildInfo
		ok       bool
		want     string
	}{
		{"injected wins", "v0.4.0", mod("v0.3.0"), true, "v0.4.0"},
		{"build info", "", mod("v0.3.0"), true, "v0.3.0"},
		{"devel", "", mod("(devel)"), true, "dev"},
		{"empty", "", mod(""), true, "dev"},
		{"no build info", "", nil, false, "dev"},
	}
	for _, tt := range tests {
		if got := resolveVersion(tt.injected, tt.info, tt.ok); got != tt.want {
			t.Errorf("%s: got %q, want %q", tt.name, got, tt.want)
		}
	}
}
