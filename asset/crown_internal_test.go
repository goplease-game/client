package asset

import (
	_ "image/png"
	"path"
	"testing"
)

func TestCrown(t *testing.T) {
	file := path.Join(dataDir, PortraitPath("adventure/1/rat"+Crowned))
	img, err := decodeAsset(file)
	if err != nil {
		t.Fatal(err)
	}
	gold, white := 0, 0
	b := img.Bounds()
	for y := range b.Dy() {
		for x := range b.Dx() {
			r, _, bl, a := img.At(x, y).RGBA()
			switch {
			case a < 0xf000:
			case bl > 0xf000:
				white++
			case r > 0xe000 && bl < 0x6000:
				gold++
			}
		}
	}
	if gold == 0 || white < gold {
		t.Errorf("%d pixels of the crown, %d of the rat", gold, white)
	}
	if _, err := decodeAsset(path.Join(dataDir, PortraitPath("nobody"+Crowned))); err == nil {
		t.Error("nobody wears a crown")
	}
}

// The crown stands out over the portrait, which stays as large and in the middle.
func TestCrownStandsOut(t *testing.T) {
	const size = 48
	b := Image(PortraitPath("adventure/1/rat"+Crowned), size).Bounds()
	if b.Dx() != size || b.Dy() != size+2*crownRise(size) || crownRise(size) == 0 {
		t.Errorf("the picture is %v", b)
	}
}
