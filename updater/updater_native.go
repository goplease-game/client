//go:build !js || !wasm

package updater

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

const (
	checksumsAsset = "checksums.txt"

	checkTimeout    = 15 * time.Second
	downloadTimeout = 10 * time.Minute
	// maxDownload caps an archive's size, whatever the release says.
	maxDownload = 512 << 20

	// newSuffix marks the downloaded binary waiting next to the running one;
	// oldSuffix the replaced one, which Windows will not let us delete while
	// it runs, so it is cleaned up at the next start.
	newSuffix = ".new"
	oldSuffix = ".old"
)

// latestReleaseURL is where the newest release is looked up; tests point it
// at their own server.
var latestReleaseURL = "https://api.github.com/repos/goplease-game/client/releases/latest"

// platformAsset is this platform's release archive and the path of the
// binary inside it, as the release workflow packs them.
func platformAsset() (archive, binary string, ok bool) {
	if runtime.GOARCH != "amd64" {
		return "", "", false
	}
	switch runtime.GOOS {
	case "windows":
		return "goplease_windows_amd64.zip", "goplease.exe", true
	case "darwin":
		return "goplease_macos_amd64.zip", "goplease.app/Contents/MacOS/goplease", true
	case "linux":
		return "goplease_linux_amd64.tar.gz", "goplease_linux/goplease", true
	}
	return "", "", false
}

// found is the newer release Start found, for Download to fetch.
type found struct {
	exe, archive, binary string
	archiveURL, sumsURL  string
}

// pending is set once Start finds a newer release; guarded by mu.
var pending *found

// Start looks up the latest release in the background. If it is newer than
// version, Current reports Available; nothing is downloaded until Download
// is called. A version that is not vX.Y.Z (a dev build) is never updated.
func Start(version string) {
	exe, err := executable()
	if err != nil {
		log.Println("updater:", err)
		return
	}
	if _, ok := parseVersion(version); !ok {
		return
	}
	archive, binary, ok := platformAsset()
	if !ok {
		return
	}

	setStatus(func(s *Status) { s.State = Checking })
	go func() {
		err := check(version, exe, archive, binary)
		if err != nil {
			log.Println("updater:", err)
			fail(err)
		}
	}()
}

// Download fetches the release Start found in the background; Current
// reports Ready once Apply can switch to it. It does nothing unless an
// update is Available, or Failed after it was found (to try again).
func Download() {
	mu.Lock()
	f := pending
	ok := f != nil && (status.State == Available || status.State == Failed)
	if ok {
		status.State = Downloading
		status.Done = 0
		status.Err = nil
	}
	mu.Unlock()
	if !ok {
		return
	}

	go func() {
		err := fetch(f)
		if err != nil {
			log.Println("updater:", err)
			fail(err)
		}
	}()
}

// Apply puts the downloaded binary in place of the running one and starts
// it with the same arguments. The caller then exits the game. On failure the
// running binary is left as it was.
func Apply() error {
	exe, err := install()
	if err != nil {
		return err
	}

	// Not CommandContext: the new process must outlive this one.
	// No Stdout/Stderr: started from Explorer, the game has its console
	// freed (hideconsole), its standard handles are invalid and Windows
	// refuses to hand them to a child ("The handle is invalid").
	cmd := exec.Command(exe, os.Args[1:]...) //nolint:noctx // our own binary, just verified
	err = cmd.Start()
	if err != nil {
		// The new binary is in place, it starts next time: not a failure
		// to report as one, the player only has to restart the game.
		log.Println("updater: start new version:", err)
		setStatus(func(s *Status) { s.State = Installed })
		return fmt.Errorf("start new version: %w", err)
	}
	_ = cmd.Process.Release()

	setStatus(func(s *Status) { s.State = Restarting })
	return nil
}

// InstallOnExit puts a downloaded update the player has not restarted into
// in place of the running binary, so that the next start runs it. It does
// nothing when no update is ready.
func InstallOnExit() {
	if Current().State != Ready {
		return
	}
	_, err := install()
	if err != nil {
		log.Println("updater: install on exit:", err)
	}
}

// install moves the ready update over the running binary and returns its path.
func install() (string, error) {
	exe, err := executable()
	if err != nil {
		return "", err
	}
	if Current().State != Ready {
		return "", ErrNotReady
	}

	err = replace(exe)
	if err != nil {
		fail(err)
		return "", err
	}
	return exe, nil
}

// Cleanup removes what an earlier update left next to the binary: the
// replaced version and an update downloaded but never installed. Call it at
// every start, whether auto-update is on or not.
func Cleanup() {
	exe, err := executable()
	if err != nil {
		return
	}
	_ = os.Remove(exe + newSuffix)
	go removeOld(exe)
}

// executable is the running binary's real path.
func executable() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", fmt.Errorf("find executable: %w", err)
	}
	exe, err = filepath.EvalSymlinks(exe)
	if err != nil {
		return "", fmt.Errorf("find executable: %w", err)
	}
	return exe, nil
}

// removeOld deletes the binary an update replaced. Right after a restart the
// old process may still hold it, so it tries a few times.
func removeOld(exe string) {
	old := exe + oldSuffix
	for range 5 {
		err := os.Remove(old)
		if err == nil || errors.Is(err, os.ErrNotExist) {
			return
		}
		time.Sleep(2 * time.Second)
	}
}

// replace moves the downloaded binary over the running one.
func replace(exe string) error {
	newExe := exe + newSuffix
	if runtime.GOOS == "windows" {
		// A running .exe cannot be overwritten or deleted, but it can be renamed.
		old := exe + oldSuffix
		_ = os.Remove(old)
		err := os.Rename(exe, old)
		if err != nil {
			return fmt.Errorf("move old version aside: %w", err)
		}
		err = os.Rename(newExe, exe)
		if err != nil {
			_ = os.Rename(old, exe)
			return fmt.Errorf("put new version in place: %w", err)
		}
		return nil
	}

	// On Unix rename replaces the file atomically; the running process keeps
	// its open copy.
	err := os.Rename(newExe, exe)
	if err != nil {
		return fmt.Errorf("put new version in place: %w", err)
	}
	return nil
}

type release struct {
	TagName string `json:"tag_name"`
	Assets  []struct {
		Name string `json:"name"`
		URL  string `json:"browser_download_url"`
		Size int64  `json:"size"`
	} `json:"assets"`
}

func (r *release) assetURL(name string) (string, int64, bool) {
	for _, a := range r.Assets {
		if a.Name == name {
			return a.URL, a.Size, true
		}
	}
	return "", 0, false
}

// CanRetry reports whether Download can try again after a failure: a newer
// release was found and has an archive for this platform.
func CanRetry() bool {
	mu.Lock()
	defer mu.Unlock()
	return pending != nil
}

// check looks up the latest release and, if it is newer than version and
// has this platform's archive, makes it pending and reports Available.
func check(version, exe, archive, binary string) error {
	rel, err := latestRelease()
	if err != nil {
		return err
	}
	if !newer(rel.TagName, version) {
		setStatus(func(s *Status) {
			s.State = UpToDate
			s.Latest = rel.TagName
		})
		return nil
	}

	setStatus(func(s *Status) { s.Latest = rel.TagName })

	archiveURL, size, ok := rel.assetURL(archive)
	if !ok {
		return fmt.Errorf("release %s: %s: %w", rel.TagName, archive, errMissing)
	}
	sumsURL, _, ok := rel.assetURL(checksumsAsset)
	if !ok {
		return fmt.Errorf("release %s: %s: %w", rel.TagName, checksumsAsset, errMissing)
	}

	mu.Lock()
	defer mu.Unlock()
	pending = &found{
		exe: exe, archive: archive, binary: binary,
		archiveURL: archiveURL, sumsURL: sumsURL,
	}
	status.State = Available
	status.Total = size
	return nil
}

// fetch downloads f's archive, checks it against the release's checksums
// and puts the binary from it next to the running one, then reports Ready.
func fetch(f *found) error {
	ctx, cancel := context.WithTimeout(context.Background(), downloadTimeout)
	defer cancel()

	exe, archive, binary := f.exe, f.archive, f.binary
	want, err := fetchChecksum(ctx, f.sumsURL, archive)
	if err != nil {
		return err
	}

	tmp, err := os.CreateTemp("", "goplease-update-*")
	if err != nil {
		return fmt.Errorf("download: %w", err)
	}
	defer func() {
		_ = tmp.Close()
		_ = os.Remove(tmp.Name())
	}()

	got, err := download(ctx, f.archiveURL, tmp)
	if err != nil {
		return err
	}
	if got != want {
		return fmt.Errorf("%s: %w", archive, errChecksum)
	}

	// The new binary goes next to the running one, so that putting it in
	// place is a rename within one directory.
	newExe := exe + newSuffix
	err = extract(tmp, archive, binary, newExe)
	if err != nil {
		_ = os.Remove(newExe)
		return err
	}

	setStatus(func(s *Status) { s.State = Ready })
	return nil
}

func get(ctx context.Context, url string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "goplease-client")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		_ = resp.Body.Close()
		return nil, fmt.Errorf("GET %s: %w: %s", url, errStatus, resp.Status)
	}
	return resp, nil
}

func latestRelease() (*release, error) {
	ctx, cancel := context.WithTimeout(context.Background(), checkTimeout)
	defer cancel()

	resp, err := get(ctx, latestReleaseURL)
	if err != nil {
		return nil, fmt.Errorf("check latest release: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	var rel release
	err = json.NewDecoder(resp.Body).Decode(&rel)
	if err != nil {
		return nil, fmt.Errorf("check latest release: %w", err)
	}
	return &rel, nil
}

func fetchChecksum(ctx context.Context, url, file string) (string, error) {
	resp, err := get(ctx, url)
	if err != nil {
		return "", fmt.Errorf("download checksums: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	return checksumFor(io.LimitReader(resp.Body, 1<<20), file)
}

// progressWriter counts the bytes written into the updater's status.
type progressWriter struct{}

func (progressWriter) Write(p []byte) (int, error) {
	setStatus(func(s *Status) { s.Done += int64(len(p)) })
	return len(p), nil
}

// download writes url's body to w and returns its SHA-256 in hex.
func download(ctx context.Context, url string, w io.Writer) (string, error) {
	resp, err := get(ctx, url)
	if err != nil {
		return "", fmt.Errorf("download: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	h := sha256.New()
	n, err := io.Copy(io.MultiWriter(w, h, progressWriter{}), io.LimitReader(resp.Body, maxDownload+1))
	if err != nil {
		return "", fmt.Errorf("download: %w", err)
	}
	if n > maxDownload {
		return "", errTooLarge
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// extract copies the file at path binary in the archive f (named archive)
// to dst, executable.
func extract(f *os.File, archive, binary, dst string) error {
	_, err := f.Seek(0, io.SeekStart)
	if err != nil {
		return err
	}

	var src io.Reader
	switch {
	case strings.HasSuffix(archive, ".zip"):
		src, err = findInZip(f, binary)
	case strings.HasSuffix(archive, ".tar.gz"):
		src, err = findInTarGz(f, binary)
	default:
		err = fmt.Errorf("archive type of %s: %w", archive, ErrUnsupported)
	}
	if err != nil {
		return err
	}
	if rc, ok := src.(io.Closer); ok {
		defer func() { _ = rc.Close() }()
	}

	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o755) //nolint:gosec // an executable
	if err != nil {
		return fmt.Errorf("write new version: %w", err)
	}
	_, err = io.Copy(out, io.LimitReader(src, maxDownload))
	if cerr := out.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return fmt.Errorf("write new version: %w", err)
	}
	return nil
}

func findInZip(f *os.File, name string) (io.Reader, error) {
	fi, err := f.Stat()
	if err != nil {
		return nil, err
	}
	zr, err := zip.NewReader(f, fi.Size())
	if err != nil {
		return nil, fmt.Errorf("open archive: %w", err)
	}
	for _, zf := range zr.File {
		if path.Clean(zf.Name) == name {
			return zf.Open()
		}
	}
	return nil, fmt.Errorf("%s in archive: %w", name, errMissing)
}

func findInTarGz(f *os.File, name string) (io.Reader, error) {
	gz, err := gzip.NewReader(f)
	if err != nil {
		return nil, fmt.Errorf("open archive: %w", err)
	}
	tr := tar.NewReader(gz)
	for {
		h, err := tr.Next()
		if errors.Is(err, io.EOF) {
			return nil, fmt.Errorf("%s in archive: %w", name, errMissing)
		}
		if err != nil {
			return nil, fmt.Errorf("read archive: %w", err)
		}
		if h.Typeflag == tar.TypeReg && path.Clean(h.Name) == name {
			return tr, nil
		}
	}
}
