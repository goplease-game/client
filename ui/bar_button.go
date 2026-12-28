package ui

import (
	"image/color"
	"math"

	"github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/goplease-game/client/asset"
	"github.com/goplease-game/client/sfx"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"golang.org/x/image/colornames"
)

// The size of a BarButton and of the picture on it.
const (
	BarButtonW = 56
	BarButtonH = 42
	// BarLine is how thick the frame of a bar is, and the lines between its buttons.
	BarLine = 1

	barPicture = 28
	barCorner  = 16 // the radius of the corners of a bar
)

// BarButton is a button of a bar, see NewBar: a white picture on the color of the menu
// buttons, or a dark one on a much brighter color while it is switched on.
type BarButton struct {
	*widget.Button

	picture *ebiten.Image
	// left and right are the radii of its corners on either side.
	left, right float32
}

// NewBarButton makes a button for a bar. tip says what it is for.
func NewBarButton(picture *ebiten.Image, tip *widget.ToolTip, clickHandler widget.ButtonClickedHandlerFunc) *BarButton {
	b := &BarButton{picture: picture}
	b.Button = widget.NewButton(
		widget.ButtonOpts.WidgetOpts(widget.WidgetOpts.MinSize(BarButtonW, BarButtonH), widget.WidgetOpts.ToolTip(tip)),
		widget.ButtonOpts.Image(b.look(false)),
		// With nothing on it a button is 50 pixels high at least.
		widget.ButtonOpts.Graphic(&widget.GraphicImage{Idle: ebiten.NewImage(1, 1)}),
		widget.ButtonOpts.ClickedHandler(clickHandler),
		widget.ButtonOpts.CursorEnteredHandler(func(_ *widget.ButtonHoverEventArgs) {
			sfx.Play("button_hover.ogg")
		}),
	)

	return b
}

// NewBar returns buttons as one: side by side in a common frame with round corners, a line
// between them.
func NewBar(buttons ...*BarButton) *widget.Container {
	n := len(buttons)
	frame := ebiten.NewImage(n*BarButtonW+(n+1)*BarLine, BarButtonH+2*BarLine)
	fillRounded(frame, barCorner, barCorner, DarkenRGB(MenuButtonBgColor, 45)) //nolint:mnd

	bar := widget.NewContainer(
		widget.ContainerOpts.BackgroundImage(image.NewFixedNineSlice(frame)),
		widget.ContainerOpts.Layout(widget.NewRowLayout(
			widget.RowLayoutOpts.Padding(widget.NewInsetsSimple(BarLine)),
			widget.RowLayoutOpts.Spacing(BarLine),
		)),
	)
	for i, b := range buttons {
		if i == 0 {
			b.left = barCorner - BarLine
		}
		if i == n-1 {
			b.right = barCorner - BarLine
		}
		b.Switch(false)
		bar.AddChild(b)
	}

	return bar
}

// NewBarShadow returns the shadow of a bar w by h pixels, spread pixels larger than it on every
// side: the darkest, alpha, along the bar, and fading out from there.
func NewBarShadow(w, h, spread int, alpha float64) *ebiten.Image {
	sw, sh := w+2*spread, h+2*spread
	pix := make([]byte, 0, 4*sw*sh)
	for y := range sh {
		for x := range sw {
			// How far the pixel is out of the bar, whose ends are round.
			dx := math.Max(math.Abs(float64(x)+0.5-float64(sw)/2)-float64(w)/2+barCorner, 0)
			dy := math.Max(math.Abs(float64(y)+0.5-float64(sh)/2)-float64(h)/2+barCorner, 0)
			out := math.Max(0, math.Hypot(dx, dy)-barCorner)
			f := math.Max(0, 1-out/float64(spread))
			pix = append(pix, 0, 0, 0, byte(alpha*f*f)) // premultiplied black
		}
	}
	img := ebiten.NewImage(sw, sh)
	img.WritePixels(pix)

	return img
}

// Switch has the button look switched on, or as any other.
func (b *BarButton) Switch(on bool) { b.SetImage(b.look(on)) }

// look is the button in each of its states. The picture is part of it: a button with no text
// does not change its own.
func (b *BarButton) look(on bool) *widget.ButtonImage {
	const shade, onShade = 14, 60
	bg, clr := MenuButtonBgColor, MenuButtonTextColor
	if on {
		bg, clr = LightenRGB(bg, onShade), MenuButtonHoverTextColor // a white picture is lost on it
	}

	return &widget.ButtonImage{
		Idle:     b.face(bg, clr),
		Hover:    b.face(LightenRGB(bg, shade), clr),
		Pressed:  b.face(colornames.Gold, MenuButtonHoverTextColor),
		Disabled: b.face(DisabledButtonBgColor, DisabledButtonTextColor),
	}
}

// face draws the button from edge to edge: its picture in clr on bg.
func (b *BarButton) face(bg, clr color.Color) *image.NineSlice {
	img := ebiten.NewImage(BarButtonW, BarButtonH)
	fillRounded(img, b.left, b.right, bg)
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate((BarButtonW-barPicture)/2, (BarButtonH-barPicture)/2)
	op.ColorScale.ScaleWithColor(clr)
	img.DrawImage(b.picture, op)

	return image.NewFixedNineSlice(img)
}

// BarPicture is a white picture of the game's own for a BarButton.
func BarPicture(name string) *ebiten.Image { return asset.Image(name, barPicture) }

// fillRounded fills img with clr, its corners round: of the radius left on the left side, and
// right on the right.
func fillRounded(img *ebiten.Image, left, right float32, clr color.Color) {
	const quarter = 3.14159265 / 2
	w, h := float32(img.Bounds().Dx()), float32(img.Bounds().Dy())
	var p vector.Path
	p.MoveTo(left, 0)
	p.LineTo(w-right, 0)
	p.Arc(w-right, right, right, -quarter, 0, vector.Clockwise)
	p.LineTo(w, h-right)
	p.Arc(w-right, h-right, right, 0, quarter, vector.Clockwise)
	p.LineTo(left, h)
	p.Arc(left, h-left, left, quarter, 2*quarter, vector.Clockwise)
	p.LineTo(0, left)
	p.Arc(left, left, left, 2*quarter, 3*quarter, vector.Clockwise)
	p.Close()

	var opts vector.DrawPathOptions
	opts.AntiAlias = true
	opts.ColorScale.ScaleWithColor(clr)
	vector.FillPath(img, &p, &vector.FillOptions{}, &opts)
}
