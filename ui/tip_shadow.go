package ui

import (
	"math"
	"sync"

	"github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
)

const (
	// TipShadow is how far a tooltip's shadow spreads round it.
	TipShadow = 4
	// TipShadowDrop is how much lower it falls than it rises, as from a light above.
	TipShadowDrop = 1
	// TipShadowAlpha is the shadow's darkness where it meets the tooltip.
	TipShadowAlpha = 140
)

// Shadowed sets c, a tooltip, on a soft dark shadow, so it stands out over what it
// covers.
func Shadowed(c *widget.Container) *widget.Container {
	wrap := widget.NewContainer(
		widget.ContainerOpts.BackgroundImage(tipShadowImage()),
		widget.ContainerOpts.Layout(widget.NewAnchorLayout(
			widget.AnchorLayoutOpts.Padding(&widget.Insets{
				Top: TipShadow - TipShadowDrop, Left: TipShadow, Right: TipShadow, Bottom: TipShadow + TipShadowDrop,
			}),
		)),
		widget.ContainerOpts.AutoDisableChildren(),
	)
	wrap.AddChild(c)

	return wrap
}

// tipShadowImage is a dark square that fades out over TipShadow pixels
// on every side, cut to stretch round a tooltip of any size.
var tipShadowImage = sync.OnceValue(func() *image.NineSlice {
	const s = TipShadow
	pix := make([]byte, 0, 4*(3*s)*(3*s))
	for y := range 3 * s {
		for x := range 3 * s {
			// How far the pixel is out from the middle square, 0 inside it.
			dx := max(s-x, x-(2*s-1), 0)
			dy := max(s-y, y-(2*s-1), 0)
			d := math.Hypot(float64(dx), float64(dy)) / float64(s)
			f := math.Max(0, 1-d)
			a := byte(TipShadowAlpha * f * f)
			pix = append(pix, 0, 0, 0, a) // premultiplied black
		}
	}
	img := ebiten.NewImage(3*s, 3*s)
	img.WritePixels(pix)

	return image.NewNineSliceSimple(img, s, s)
})
