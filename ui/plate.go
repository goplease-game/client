package ui

import (
	"github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

var (
	plateColor = RGBFromHex("f5df4d")
	// PlateTextColor is the color of the letters on a Plate.
	PlateTextColor = DarkenRGB(RGBFromHex("42668d"), 60)
)

// Plate is str in dark letters on a small rounded plate of the color of a tooltip's title.
// icon, unless it is nil, is before it: a white picture, drawn as dark as the letters.
func Plate(icon *ebiten.Image, str string) *widget.Container {
	const size, side, gap = 13, 6, 3
	face := TextFaceBold(size)
	p := widget.NewContainer(
		widget.ContainerOpts.BackgroundImage(plateImage()),
		widget.ContainerOpts.Layout(widget.NewRowLayout(
			widget.RowLayoutOpts.Direction(widget.DirectionHorizontal),
			widget.RowLayoutOpts.Padding(&widget.Insets{Left: side, Right: side, Top: 1, Bottom: 1}),
			widget.RowLayoutOpts.Spacing(gap),
		)),
	)
	middle := widget.WidgetOpts.LayoutData(widget.RowLayoutData{Position: widget.RowLayoutPositionCenter})
	if icon != nil {
		dark := ebiten.NewImage(icon.Bounds().Dx(), icon.Bounds().Dy())
		op := &ebiten.DrawImageOptions{}
		op.ColorScale.ScaleWithColor(PlateTextColor)
		dark.DrawImage(icon, op)
		p.AddChild(widget.NewGraphic(widget.GraphicOpts.Image(dark), widget.GraphicOpts.WidgetOpts(middle)))
	}
	p.AddChild(widget.NewText(widget.TextOpts.Text(str, &face, PlateTextColor), widget.TextOpts.WidgetOpts(middle)))

	return p
}

// plateImage is a rounded square cut to stretch to a plate of any size.
func plateImage() *image.NineSlice {
	const r = 4
	img := ebiten.NewImage(3*r, 3*r)
	for _, at := range [][2]float32{{r, r}, {2 * r, r}, {r, 2 * r}, {2 * r, 2 * r}} {
		vector.FillCircle(img, at[0], at[1], r, plateColor, true)
	}
	vector.FillRect(img, r, 0, r, 3*r, plateColor, false)
	vector.FillRect(img, 0, r, 3*r, r, plateColor, false)

	return image.NewNineSliceSimple(img, r, r)
}
