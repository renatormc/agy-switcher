package main

import "runtime/debug"

// version is set at build time with -ldflags "-X main.version=...". When it
// isn't (go install / go build), it is taken from the build info instead.
var version = ""

func init() {
	if version == "" {
		version = buildInfoVersion()
	}
}

// buildInfoVersion returns the module version recorded by the Go toolchain:
// the tag for "go install ...@vX.Y.Z", or a pseudo-version / VCS revision for
// builds from a checkout. It falls back to "dev".
func buildInfoVersion() string {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return "dev"
	}
	if v := info.Main.Version; v != "" && v != "(devel)" {
		return v
	}
	var rev, dirty string
	for _, s := range info.Settings {
		switch s.Key {
		case "vcs.revision":
			rev = s.Value
		case "vcs.modified":
			if s.Value == "true" {
				dirty = "-dirty"
			}
		}
	}
	if rev == "" {
		return "dev"
	}
	if len(rev) > 12 {
		rev = rev[:12]
	}
	return rev + dirty
}
