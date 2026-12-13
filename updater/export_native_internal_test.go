//go:build !js || !wasm

package updater

var (
	Update        = update
	Replace       = replace
	PlatformAsset = platformAsset
)

// SetReleaseURL points the release lookup at url until the returned func
// restores it.
func SetReleaseURL(url string) func() {
	old := latestReleaseURL
	latestReleaseURL = url
	return func() { latestReleaseURL = old }
}
