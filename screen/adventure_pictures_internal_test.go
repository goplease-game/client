package screen

import (
	"bytes"
	"image/png"
	"testing"

	"github.com/goplease-game/client/asset"
)

// The pictures are colored as they are drawn, so they have to be white, and they are
// drawn square.
func TestAdventurePicturesAreWhite(t *testing.T) {
	for _, name := range adventurePictures {
		img, err := png.Decode(bytes.NewReader(asset.Load(name)))
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		b := img.Bounds()
		if b.Dx() != b.Dy() {
			t.Errorf("%s is %v", name, b.Size())
		}
		inked := 0
		for y := b.Min.Y; y < b.Max.Y; y++ {
			for x := b.Min.X; x < b.Max.X; x++ {
				r, g, bl, a := img.At(x, y).RGBA()
				if a == 0 {
					continue
				}
				inked++
				if min(r, g, bl)*10 < a*9 {
					t.Fatalf("%s is not white at %d:%d", name, x, y)
				}
			}
		}
		if inked == 0 || inked == b.Dx()*b.Dy() {
			t.Errorf("%s has nothing on it, or no clear ground", name)
		}
	}
}
