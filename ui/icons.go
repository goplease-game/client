package ui

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// UserIcon draws a size×size "person" glyph (head and shoulders) in clr.
func UserIcon(size int, clr color.Color) *ebiten.Image {
	img := ebiten.NewImage(size, size)
	s := float32(size)

	// Head.
	vector.FillCircle(img, s/2, s*0.32, s*0.22, clr, true)
	// Shoulders: a circle centred below the image, clipped by its bounds.
	vector.FillCircle(img, s/2, s*1.02, s*0.42, clr, true)

	return img
}
