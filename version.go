package main

import "runtime/debug"

// version is set at build time via -ldflags "-X main.version=vX.Y.Z".
var version = ""

// resolveVersion returns the injected version if set, else the module version
// from Go build info (set by `go install ...@vX.Y.Z`), else "dev".
func resolveVersion(injected string, info *debug.BuildInfo, ok bool) string {
	if injected != "" {
		return injected
	}
	if ok && info != nil && info.Main.Version != "" && info.Main.Version != "(devel)" {
		return info.Main.Version
	}
	return "dev"
}

func currentVersion() string {
	info, ok := debug.ReadBuildInfo()
	return resolveVersion(version, info, ok)
}
