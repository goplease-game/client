//go:build js && wasm

package updater

// Start does nothing: the web server always serves the latest WASM build.
func Start(string) {}

// Apply does nothing: WASM builds are never updated in place.
func Apply() error { return ErrUnsupported }

// InstallOnExit does nothing in WASM.
func InstallOnExit() {}

// Cleanup does nothing in WASM.
func Cleanup() {}

// Download does nothing in WASM.
func Download() {}

// CanRetry is always false in WASM.
func CanRetry() bool { return false }
