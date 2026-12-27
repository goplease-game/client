package ui

import (
	"image/color"
	"math"

	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

// The colors of a KeyCap: its side, its top and what is written on that.
var (
	keyCapSide = RGBFromHex("050709")
	keyCapEdge = RGBFromHex("4a535e")
	keyCapTop  = RGBFromHex("1d232b")
	keyCapText = RGBFromHex("f2f4f7")
)

// KeyCap is a black key of a keyboard with name on it.
func KeyCap(name string) *widget.Graphic {
	const (
		size   = 13
		h      = 22
		side   = 3 // how much of the key's side is seen under its top
		pad    = 7
		corner = 4
	)
	face := TextFaceBold(size)
	tw, th := text.Measure(name, face, 0)
	w := max(h, int(math.Ceil(tw))+2*pad)

	img := ebiten.NewImage(w, h)
	layer := func(x, y, w, h int, corner float32, clr color.Color) {
		part := ebiten.NewImage(w, h)
		fillRounded(part, corner, corner, clr)
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Translate(float64(x), float64(y))
		img.DrawImage(part, op)
	}
	layer(0, 0, w, h, corner, keyCapSide)
	layer(0, 0, w, h-side, corner, keyCapEdge)
	layer(1, 1, w-2, h-side-2, corner-1, keyCapTop) //nolint:mnd // a thin edge round the top

	op := &text.DrawOptions{}
	op.GeoM.Translate(math.Round((float64(w)-tw)/2), math.Round((h-side-th)/2)) //nolint:mnd
	op.ColorScale.ScaleWithColor(keyCapText)
	text.Draw(img, name, face, op)

	return widget.NewGraphic(widget.GraphicOpts.Image(img))
}
