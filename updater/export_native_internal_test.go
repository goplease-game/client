//go:build !js || !wasm

package updater

var (
	Check         = check
	Replace       = replace
	PlatformAsset = platformAsset
)

// FetchPending downloads the release Check found, as Download does, but
// waits for it.
func FetchPending() error {
	mu.Lock()
	f := pending
	status.State = Downloading
	status.Done = 0
	mu.Unlock()

	err := fetch(f)
	if err != nil {
		fail(err)
	}
	return err
}

// SetReleaseURL points the release lookup at url until the returned func
// restores it.
func SetReleaseURL(url string) func() {
	old := latestReleaseURL
	latestReleaseURL = url
	return func() { latestReleaseURL = old }
}
