// Package version holds build-time version information injected via ldflags.
package version

var (
	// Version is the semantic version, set at build time.
	Version = "dev"
	// GitCommit is the short commit hash, set at build time.
	GitCommit = "unknown"
	// BuildDate is the UTC build timestamp, set at build time.
	BuildDate = "unknown"
)
