//go:build !js || !wasm

package updater_test

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/goplease-game/client/updater"
)

// pack builds the release archive the workflow would, holding content at binary.
func pack(t *testing.T, archive, binary string, content []byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	if strings.HasSuffix(archive, ".zip") {
		zw := zip.NewWriter(&buf)
		w, err := zw.Create(binary)
		if err != nil {
			t.Fatal(err)
		}
		_, _ = w.Write(content)
		err = zw.Close()
		if err != nil {
			t.Fatal(err)
		}
		return buf.Bytes()
	}

	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	err := tw.WriteHeader(&tar.Header{Name: binary, Mode: 0o755, Size: int64(len(content)), Typeflag: tar.TypeReg})
	if err != nil {
		t.Fatal(err)
	}
	_, _ = tw.Write(content)
	err = tw.Close()
	if err != nil {
		t.Fatal(err)
	}
	err = gz.Close()
	if err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// fakeGitHub serves a latest release tagged tag with the given archive, and
// a checksums.txt that lists sum for it.
func fakeGitHub(t *testing.T, tag, archive string, data []byte, sum string) {
	t.Helper()
	mux := http.NewServeMux()
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	mux.HandleFunc("/latest", func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"tag_name": tag,
			"assets": []map[string]any{
				{"name": archive, "browser_download_url": srv.URL + "/a", "size": len(data)},
				{"name": "checksums.txt", "browser_download_url": srv.URL + "/sums", "size": 1},
			},
		})
	})
	mux.HandleFunc("/a", func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write(data) })
	mux.HandleFunc("/sums", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(sum + "  " + archive + "\n"))
	})
	t.Cleanup(updater.SetReleaseURL(srv.URL + "/latest"))
}

// exists reports whether path is there.
func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func TestUpdate(t *testing.T) {
	archive, binary, ok := updater.PlatformAsset()
	if !ok {
		t.Skip("no release for this platform")
	}
	newBin := []byte("new version")
	data := pack(t, archive, binary, newBin)
	h := sha256.Sum256(data)
	sum := hex.EncodeToString(h[:])

	exe := filepath.Join(t.TempDir(), "goplease")
	err := os.WriteFile(exe, []byte("old version"), 0o755) //nolint:gosec
	if err != nil {
		t.Fatal(err)
	}

	t.Run("up to date", func(t *testing.T) {
		fakeGitHub(t, "v0.4.0", archive, data, sum)
		err := updater.Check("v0.4.0", exe, archive, binary)
		if err != nil {
			t.Fatal(err)
		}
		st := updater.Current()
		if st.State != updater.UpToDate {
			t.Fatalf("state %v, want UpToDate", st.State)
		}
	})

	t.Run("bad checksum", func(t *testing.T) {
		fakeGitHub(t, "v0.5.0", archive, data, strings.Repeat("0", 64))
		err := updater.Check("v0.4.0", exe, archive, binary)
		if err != nil {
			t.Fatal(err)
		}
		err = updater.FetchPending()
		if err == nil {
			t.Fatal("want a checksum error")
		}
		if exists(exe + ".new") {
			t.Fatal("kept a download that failed its checksum")
		}
		if !updater.CanRetry() {
			t.Fatal("a failed download of a found release should be retryable")
		}
	})

	t.Run("newer", func(t *testing.T) {
		fakeGitHub(t, "v0.5.0", archive, data, sum)
		err := updater.Check("v0.4.0", exe, archive, binary)
		if err != nil {
			t.Fatal(err)
		}
		// Found, but nothing downloaded before the player agrees.
		st := updater.Current()
		if st.State != updater.Available || st.Latest != "v0.5.0" {
			t.Fatalf("status %+v, want Available v0.5.0", st)
		}
		if exists(exe + ".new") {
			t.Fatal("downloaded before Download was asked for")
		}

		err = updater.FetchPending()
		if err != nil {
			t.Fatal(err)
		}
		st = updater.Current()
		if st.State != updater.Ready || st.Latest != "v0.5.0" || st.Percent() != 100 {
			t.Fatalf("status %+v, want Ready v0.5.0 at 100%%", st)
		}

		err = updater.Replace(exe)
		if err != nil {
			t.Fatal(err)
		}
		got, err := os.ReadFile(exe) //nolint:gosec
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(got, newBin) {
			t.Fatalf("binary is %q, want %q", got, newBin)
		}
		if exists(exe + ".new") {
			t.Fatal(".new left behind")
		}
	})
}
