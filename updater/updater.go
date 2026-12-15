// Package updater keeps the native client up to date: it looks up the latest
// GitHub release, downloads the archive for this platform in the background,
// checks it against the release's checksums, puts the new binary next to the
// running one and restarts into it. WASM builds are served fresh by the web
// server, so there it does nothing.
package updater

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"sync"
)

// Errors the updater reports.
var (
	ErrNotReady    = errors.New("no update ready")
	ErrUnsupported = errors.New("updates are not supported here")

	errMissing  = errors.New("missing")
	errChecksum = errors.New("checksum mismatch")
	errStatus   = errors.New("unexpected HTTP status")
	errTooLarge = errors.New("download too large")
)

// State is where the updater is.
type State int

// The updater's states, in the order they normally come.
const (
	// Disabled: a dev build, WASM, or a platform without a release asset.
	Disabled State = iota
	Checking
	UpToDate
	// Available: a newer release exists; nothing is downloaded until the
	// player agrees and Download is called.
	Available
	Downloading
	// Ready: the new binary is in place next to the running one; Apply
	// switches to it and restarts.
	Ready
	Restarting
	// Installed: the new binary is in place but could not be started; the
	// next start of the game runs it.
	Installed
	Failed
)

// Status is a snapshot of the updater's progress.
type Status struct {
	State State
	// Latest is the newest release's version, once known.
	Latest string
	// Done and Total are the bytes downloaded so far and the download size.
	Done, Total int64
	// Err says why the update failed, in the Failed state.
	Err error
}

// Percent is the share of the download done, 0 to 100.
func (s Status) Percent() int {
	if s.Total <= 0 {
		return 0
	}
	return int(s.Done * 100 / s.Total) //nolint:mnd
}

var (
	mu     sync.Mutex
	status Status
)

// Current returns the updater's status.
func Current() Status {
	mu.Lock()
	defer mu.Unlock()
	return status
}

func setStatus(f func(*Status)) {
	mu.Lock()
	defer mu.Unlock()
	f(&status)
}

func fail(err error) {
	setStatus(func(s *Status) {
		s.State = Failed
		s.Err = err
	})
}

// semver is a release version, vMAJOR.MINOR.PATCH.
type semver [3]int

// parseVersion reads "v1.2.3" (the "v" may be left out). Anything else, such
// as "dev" or a pre-release "v1.2.3-rc1", is not a release version.
func parseVersion(s string) (semver, bool) {
	var v semver
	parts := strings.Split(strings.TrimPrefix(s, "v"), ".")
	if len(parts) != len(v) {
		return v, false
	}
	for i, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 {
			return v, false
		}
		v[i] = n
	}
	return v, true
}

// newer reports whether version latest is newer than current.
func newer(latest, current string) bool {
	l, ok := parseVersion(latest)
	if !ok {
		return false
	}
	c, ok := parseVersion(current)
	if !ok {
		return false
	}
	for i := range l {
		if l[i] != c[i] {
			return l[i] > c[i]
		}
	}
	return false
}

// checksumFor finds file's SHA-256 in a sha256sum listing ("<hex>  <name>"
// per line; a "*" before the name marks binary mode).
func checksumFor(r io.Reader, file string) (string, error) {
	sc := bufio.NewScanner(r)
	for sc.Scan() {
		fields := strings.Fields(sc.Text())
		if len(fields) == 2 && strings.TrimPrefix(fields[1], "*") == file { //nolint:mnd
			return strings.ToLower(fields[0]), nil
		}
	}
	err := sc.Err()
	if err != nil {
		return "", err
	}
	return "", fmt.Errorf("checksum for %s: %w", file, errMissing)
}
