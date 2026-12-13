package models

import "strings"

// Version holds the build/runtime semantic version of open-parcels.
// When built via the CLI entrypoint, cmd.init propagates ldflags-injected cmd.Version here.
var Version = "v1.2.0"

// RuntimeVersion returns the normalized semantic version without a leading "v" prefix.
func RuntimeVersion() string {
	v := strings.TrimSpace(Version)
	v = strings.TrimPrefix(v, "v")
	if v == "" {
		return "1.2.0"
	}
	return v
}

// DisplayVersion returns the version formatted with a leading "v" prefix for UI/CLI display.
func DisplayVersion() string {
	return "v" + RuntimeVersion()
}
