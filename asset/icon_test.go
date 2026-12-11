package asset_test

import (
	"image/color"
	"io/fs"
	"strings"
	"testing"

	"github.com/goplease-game/client/asset"
)

var allIcons = asset.Icons

func TestIconsDraw(t *testing.T) {
	for _, name := range allIcons {
		img, err := asset.RasterizeIcon(name, 24, color.White)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}

		drawn := 0
		for i := 3; i < len(img.Pix); i += 4 {
			if img.Pix[i] > 0 {
				drawn++
			}
		}
		if drawn < 20 { //nolint:mnd
			t.Errorf("%s: only %d pixels drawn", name, drawn)
		}
	}
}

// Every SVG in asset/icons is embedded in the game, so each must be in
// use: an icon nobody uses is dead weight.
func TestEveryIconFileHasAName(t *testing.T) {
	files, err := fs.Glob(asset.IconFS, "icons/*.svg")
	if err != nil {
		t.Fatal(err)
	}

	known := map[asset.IconName]bool{}
	for _, name := range allIcons {
		known[name] = true
	}
	for _, f := range files {
		name := asset.IconName(strings.TrimSuffix(strings.TrimPrefix(f, "icons/"), ".svg"))
		if !known[name] {
			t.Errorf("icons/%s.svg has no IconName constant", name)
		}
	}
	if len(files) != len(allIcons) {
		t.Errorf("%d icon files, %d names", len(files), len(allIcons))
	}
}

func TestIconTakesColor(t *testing.T) {
	img, err := asset.RasterizeIcon(asset.IconX, 24, color.NRGBA{R: 255, A: 255})
	if err != nil {
		t.Fatal(err)
	}

	// The centre of the × is fully covered.
	p := img.RGBAAt(12, 12)
	if p.R != 255 || p.G != 0 || p.B != 0 || p.A != 255 {
		t.Errorf("centre pixel = %v, want opaque red", p)
	}
}

func TestMissingIcon(t *testing.T) {
	_, err := asset.RasterizeIcon("no-such-icon", 24, color.White)
	if err == nil {
		t.Error("want an error for a missing icon")
	}
}
