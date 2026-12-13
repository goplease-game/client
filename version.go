package game

var (
	// Version is the release tag (vX.Y.Z) the binary was built from; "dev"
	// builds are never auto-updated.
	Version = "dev"
	// Commit (git rev-parse --short HEAD).
	Commit = "dev"
	// BuildDate (RFC3339; BUILD_DATE=$(date -u +%Y-%m-%dT%H:%M:%SZ)).
	BuildDate = "2026-07-02T15:47:00Z"
)
