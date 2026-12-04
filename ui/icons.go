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

// CrossIcon draws a size×size cross (×) in clr.
func CrossIcon(size int, clr color.Color) *ebiten.Image {
	img := ebiten.NewImage(size, size)
	s := float32(size)
	w := s * 0.16
	lo, hi := s*0.18, s*0.82

	vector.StrokeLine(img, lo, lo, hi, hi, w, clr, true)
	vector.StrokeLine(img, lo, hi, hi, lo, w, clr, true)

	return img
}

// CheckIcon draws a size×size check mark in clr.
func CheckIcon(size int, clr color.Color) *ebiten.Image {
	img := ebiten.NewImage(size, size)
	s := float32(size)
	w := s * 0.14

	vector.StrokeLine(img, s*0.14, s*0.52, s*0.40, s*0.78, w, clr, true)
	vector.StrokeLine(img, s*0.40, s*0.78, s*0.88, s*0.24, w, clr, true)
	// Round the joint so the two strokes meet without a notch.
	vector.FillCircle(img, s*0.40, s*0.78, w/2, clr, true)

	return img
}
