package ui

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

// IconLabel draws icon followed by label in clr, gap pixels apart and
// centred on one line, as one image: ebitenui's text-and-image button
// always puts the image right of the text. Icons come from asset.Icon.
func IconLabel(icon *ebiten.Image, label string, face text.Face, clr color.Color, gap int) *ebiten.Image {
	tw, th := text.Measure(label, face, 0)
	iw, ih := icon.Bounds().Dx(), icon.Bounds().Dy()
	h := max(ih, int(math.Ceil(th)))

	img := ebiten.NewImage(iw+gap+int(math.Ceil(tw)), h)

	iop := &ebiten.DrawImageOptions{}
	iop.GeoM.Translate(0, float64((h-ih)/2)) //nolint:mnd // whole pixels keep it sharp
	img.DrawImage(icon, iop)

	top := &text.DrawOptions{}
	top.GeoM.Translate(float64(iw+gap), math.Round((float64(h)-th)/2)) //nolint:mnd
	top.ColorScale.ScaleWithColor(clr)
	text.Draw(img, label, face, top)

	return img
}
