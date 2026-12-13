package updater_test

import (
	"strings"
	"testing"

	"github.com/goplease-game/client/updater"
)

func TestNewer(t *testing.T) {
	cases := []struct {
		latest, current string
		want            bool
	}{
		{"v0.5.0", "v0.4.0", true},
		{"v0.4.1", "v0.4.0", true},
		{"v1.0.0", "v0.99.99", true},
		{"v0.10.0", "v0.9.0", true},
		{"v0.4.0", "v0.4.0", false},
		{"v0.3.9", "v0.4.0", false},
		{"v0.5.0", "dev", false},
		{"v0.5.0-rc1", "v0.4.0", false},
		{"garbage", "v0.4.0", false},
	}
	for _, c := range cases {
		if got := updater.Newer(c.latest, c.current); got != c.want {
			t.Errorf("newer(%q, %q) = %v, want %v", c.latest, c.current, got, c.want)
		}
	}
}

func TestChecksumFor(t *testing.T) {
	sums := "AbC123  goplease_windows_amd64.zip\n" +
		"def456 *goplease_linux_amd64.tar.gz\n"

	got, err := updater.ChecksumFor(strings.NewReader(sums), "goplease_windows_amd64.zip")
	if err != nil || got != "abc123" {
		t.Errorf("windows: got %q, %v", got, err)
	}
	got, err = updater.ChecksumFor(strings.NewReader(sums), "goplease_linux_amd64.tar.gz")
	if err != nil || got != "def456" {
		t.Errorf("linux: got %q, %v", got, err)
	}
	_, err = updater.ChecksumFor(strings.NewReader(sums), "goplease_macos_amd64.zip")
	if err == nil {
		t.Error("macos: want an error")
	}
}
