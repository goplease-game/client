// Package ui ...
package ui

import (
	"image/color"
	"slices"

	"github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/goplease-game/client/asset"
	"github.com/hajimehoshi/ebiten/v2"
)

const (
	panelShadowCorner = 20
	panelShadowSpread = 20

	panelTitleBgColor    = "547292"
	panelTitleTextColor  = "244463"
	panelWidth           = 400
	panelContentBgColor  = "5d7b9b"
	panelContentPadding  = 25
	panelControlsBgColor = "547292"

	panelBorderWidth = 5
	panelBorderColor = "FFFFFF"
)

// Panel is a builder for a centered, shadowed panel with a title bar,
// a content area, and a controls area stacked vertically. Use NewPanel
// to create one, AddContent/AddControl to populate it, and Build to
// obtain the finished container.
type Panel struct {
	titleText     *widget.Text
	title         *widget.Container // outer AnchorLayout: bg + inner
	titleInner    *widget.Container
	content       *widget.Container // outer AnchorLayout: bg + inner
	contentInner  *widget.Container
	controls      *widget.Container // outer AnchorLayout: bg + inner
	controlsInner *widget.Container
	// controlsEnd holds the controls at the end of the bar, nil until
	// AddControlEnd adds one.
	controlsEnd *widget.Container

	// dialog leaves the controls bar out when it has no controls; see
	// NewDialog.
	dialog bool
}

// NewPanel creates a Panel with the given title. The content and controls
// areas start empty; populate them with AddContent and AddControl before
// calling Build.
func NewPanel(titleOpt ...string) *Panel {
	p := &Panel{}

	if len(titleOpt) > 0 {
		title := titleOpt[0]

		// Title
		titleOuter, titleInner := NoiseContainer(
			panelTitleBgColor,
			widget.ContainerOpts.Layout(widget.NewAnchorLayout(
				widget.AnchorLayoutOpts.Padding(widget.NewInsetsSimple(15)),
			)),
		)

		titleTF := TextFace(30)
		titleText := widget.NewText(
			widget.TextOpts.Text(title, &titleTF, RGBFromHex(panelTitleTextColor)),
			widget.TextOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.AnchorLayoutData{
				HorizontalPosition: widget.AnchorLayoutPositionStart,
				VerticalPosition:   widget.AnchorLayoutPositionCenter,
			})),
		)
		titleInner.AddChild(titleText)

		p.title = titleOuter
		p.titleInner = titleInner
		p.titleText = titleText
	}

	p.content, p.contentInner = newPanelContent(*widget.NewInsetsSimple(panelContentPadding))
	p.controls, p.controlsInner = newPanelControls(15) //nolint:mnd

	return p
}

// newPanelControls creates the controls area with the given padding.
func newPanelControls(padding int) (outer, inner *widget.Container) {
	return NoiseContainer(
		panelControlsBgColor,
		widget.ContainerOpts.Layout(widget.NewRowLayout(
			widget.RowLayoutOpts.Padding(widget.NewInsetsSimple(padding)),
			widget.RowLayoutOpts.Spacing(10), //nolint:mnd
		)),
	)
}

// ContentPadding changes the padding around the content area (25 by default).
// Call it before AddContent: it replaces the content area.
func (p *Panel) ContentPadding(padding int) {
	p.ContentInsets(*widget.NewInsetsSimple(padding))
}

// ContentInsets is ContentPadding with a padding for each side.
func (p *Panel) ContentInsets(padding widget.Insets) {
	p.content, p.contentInner = newPanelContent(padding)
}

// newPanelContent creates the content area with the given padding.
func newPanelContent(padding widget.Insets) (outer, inner *widget.Container) {
	return NoiseContainer(
		panelContentBgColor,
		widget.ContainerOpts.Layout(widget.NewRowLayout(
			widget.RowLayoutOpts.Direction(widget.DirectionVertical),
			widget.RowLayoutOpts.Spacing(5),
			widget.RowLayoutOpts.Padding(&padding),
		)),
	)
}

// AddContent appends the given widgets to the panel's content area.
func (p *Panel) AddContent(data ...widget.PreferredSizeLocateableWidget) {
	for _, c := range data {
		p.contentInner.AddChild(c)
	}
}

// AddControl appends the given widgets to the panel's controls area.
func (p *Panel) AddControl(data ...widget.PreferredSizeLocateableWidget) {
	for _, c := range data {
		p.controlsInner.AddChild(c)
	}
}

// AddControlEnd appends the given widgets to the end of the controls bar,
// apart from those AddControl puts at its start: for the action that
// leads on, like setting out.
func (p *Panel) AddControlEnd(data ...widget.PreferredSizeLocateableWidget) {
	if p.controlsEnd == nil {
		p.splitControls()
	}
	for _, c := range data {
		p.controlsEnd.AddChild(c)
	}
}

// Title updates the panel's title.
func (p *Panel) Title(t string) {
	if p.titleText != nil {
		p.titleText.Label = t
	}
}

// TitlePicture puts picture, a white one of the game's own, before the panel's title, size
// pixels large and in the color of the title. Panels without a title ignore it.
func (p *Panel) TitlePicture(picture string, size int) {
	if p.titleInner == nil {
		return
	}

	img := ebiten.NewImage(size, size)
	op := &ebiten.DrawImageOptions{}
	op.ColorScale.ScaleWithColor(RGBFromHex(panelTitleTextColor))
	img.DrawImage(asset.Image(picture, size), op)

	line := widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewRowLayout(widget.RowLayoutOpts.Spacing(8))), //nolint:mnd
		widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.AnchorLayoutData{
			HorizontalPosition: widget.AnchorLayoutPositionStart,
			VerticalPosition:   widget.AnchorLayoutPositionCenter,
		})),
	)
	p.titleInner.RemoveChild(p.titleText)
	p.titleText.GetWidget().LayoutData = widget.RowLayoutData{Position: widget.RowLayoutPositionCenter}
	line.AddChild(widget.NewGraphic(
		widget.GraphicOpts.Image(img),
		widget.GraphicOpts.WidgetOpts(widget.WidgetOpts.LayoutData(
			widget.RowLayoutData{Position: widget.RowLayoutPositionCenter})),
	), p.titleText)
	p.titleInner.AddChild(line)
}

// TitleAside puts w at the right end of the title bar. Panels without a
// title ignore it.
func (p *Panel) TitleAside(w widget.PreferredSizeLocateableWidget) {
	if p.titleInner == nil {
		return
	}

	w.GetWidget().LayoutData = widget.AnchorLayoutData{
		HorizontalPosition: widget.AnchorLayoutPositionEnd,
		VerticalPosition:   widget.AnchorLayoutPositionCenter,
	}
	p.titleInner.AddChild(w)
}

// Build assembles the panel into a single container.
func (p *Panel) Build() *widget.Container {
	root := widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewAnchorLayout()),
		widget.ContainerOpts.WidgetOpts(
			widget.WidgetOpts.LayoutData(widget.AnchorLayoutData{
				StretchHorizontal: true,
				StretchVertical:   true,
			}),
		),
	)

	shadowWrap := widget.NewContainer(
		widget.ContainerOpts.BackgroundImage(asset.NineSlice("main_window_shadow.png", panelShadowCorner)),
		widget.ContainerOpts.Layout(widget.NewAnchorLayout(
			widget.AnchorLayoutOpts.Padding(widget.NewInsetsSimple(panelShadowSpread)),
		)),
		widget.ContainerOpts.WidgetOpts(
			widget.WidgetOpts.LayoutData(widget.AnchorLayoutData{
				HorizontalPosition: widget.AnchorLayoutPositionCenter,
				VerticalPosition:   widget.AnchorLayoutPositionCenter,
			}),
			widget.WidgetOpts.MinSize(panelWidth, 0),
		),
	)

	frame := widget.NewContainer(
		widget.ContainerOpts.BackgroundImage(
			image.NewBorderedNineSliceColor(color.NRGBA{0, 0, 0, 0}, RGBFromHex(panelBorderColor, 10), panelBorderWidth),
		),
		widget.ContainerOpts.Layout(widget.NewAnchorLayout(
			widget.AnchorLayoutOpts.Padding(widget.NewInsetsSimple(panelBorderWidth)),
		)),
		widget.ContainerOpts.WidgetOpts(
			widget.WidgetOpts.LayoutData(widget.AnchorLayoutData{
				StretchHorizontal: true,
				StretchVertical:   true,
			}),
		),
	)

	stack := widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewRowLayout(
			widget.RowLayoutOpts.Direction(widget.DirectionVertical),
			widget.RowLayoutOpts.Spacing(0),
		)),
		widget.ContainerOpts.WidgetOpts(
			widget.WidgetOpts.LayoutData(widget.AnchorLayoutData{
				StretchHorizontal: true,
				StretchVertical:   true,
			}),
		),
	)

	StretchContainer(p.title)
	StretchContainer(p.content)
	StretchContainer(p.controls)

	if p.title != nil {
		stack.AddChild(p.title)
	}
	stack.AddChild(p.content)
	if !p.dialog || len(p.controlsInner.Children()) > 0 || p.controlsEnd != nil {
		stack.AddChild(p.controls)
	}

	frame.AddChild(stack)
	shadowWrap.AddChild(frame)
	root.AddChild(shadowWrap)

	return root
}

// NoiseContainer builds an AnchorLayout container ("outer") holding a
// tiled-noise background layer and an "inner" container laid
// out with innerOpts. inner is stretched to fill outer, and the
// background is size-proxied to inner so outer reports inner's
// preferred size. outer is meant to be added to the panel's vertical
// stack; children belong in inner.
func NoiseContainer(bgColor string, innerOpts ...widget.ContainerOpt) (outer, inner *widget.Container) {
	opts := append([]widget.ContainerOpt(nil), innerOpts...)
	opts = append(opts,
		widget.ContainerOpts.WidgetOpts(
			widget.WidgetOpts.LayoutData(widget.AnchorLayoutData{
				StretchHorizontal: true,
				StretchVertical:   true,
			}),
		),
	)
	inner = widget.NewContainer(opts...)

	bg := NewTiledBackground(
		NoiseBg(),
		RGBFromHex(bgColor),
		inner,
		widget.WidgetOpts.LayoutData(widget.AnchorLayoutData{
			StretchHorizontal: true,
			StretchVertical:   true,
		}),
	)

	outer = widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewAnchorLayout()),
	)
	outer.AddChild(bg)
	outer.AddChild(inner)

	return outer, inner
}

// NoiseBg returns the cached noise texture used as a subtle background overlay.
func NoiseBg() *ebiten.Image {
	return asset.Image("noise-bg.png")
}

// StretchWidget sets RowLayoutData.Stretch on c's widget so it fills the
// full width of a vertical RowLayout parent.
func StretchWidget(w *widget.Widget) {
	if w == nil {
		return
	}
	w.LayoutData = widget.RowLayoutData{
		Stretch: true,
	}
}

// StretchContainer sets RowLayoutData.Stretch on c's widget so it fills the
// full width of a vertical RowLayout parent.
func StretchContainer(c *widget.Container) {
	if c == nil {
		return
	}

	StretchWidget(c.GetWidget())
}

// StretchButton sets RowLayoutData.Stretch on c's widget so it fills the
// full width of a vertical RowLayout parent.
func StretchButton(b *widget.Button) {
	if b == nil {
		return
	}

	StretchWidget(b.GetWidget())
}

// CenterControls lines the controls up in the middle of the controls bar
// instead of at its start. Call it before AddControl: it replaces the bar.
func (p *Panel) CenterControls() {
	outer, inner := NoiseContainer(
		panelControlsBgColor,
		widget.ContainerOpts.Layout(widget.NewAnchorLayout(
			widget.AnchorLayoutOpts.Padding(widget.NewInsetsSimple(15)), //nolint:mnd
		)),
	)

	row := widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewRowLayout(widget.RowLayoutOpts.Spacing(10))), //nolint:mnd
		widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.AnchorLayoutData{
			HorizontalPosition: widget.AnchorLayoutPositionCenter,
			VerticalPosition:   widget.AnchorLayoutPositionCenter,
		})),
	)
	inner.AddChild(row)

	p.controls, p.controlsInner = outer, row
}

// splitControls makes the controls bar two rows of controls, one at its
// start and one at its end, keeping the controls added so far at the start.
func (p *Panel) splitControls() {
	outer, inner := NoiseContainer(
		panelControlsBgColor,
		widget.ContainerOpts.Layout(widget.NewAnchorLayout(
			widget.AnchorLayoutOpts.Padding(widget.NewInsetsSimple(15)), //nolint:mnd
		)),
	)

	side := func(pos widget.AnchorLayoutPosition) *widget.Container {
		return widget.NewContainer(
			widget.ContainerOpts.Layout(widget.NewRowLayout(widget.RowLayoutOpts.Spacing(10))), //nolint:mnd
			widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.AnchorLayoutData{
				HorizontalPosition: pos,
				VerticalPosition:   widget.AnchorLayoutPositionCenter,
			})),
		)
	}
	start, end := side(widget.AnchorLayoutPositionStart), side(widget.AnchorLayoutPositionEnd)

	moved := slices.Clone(p.controlsInner.Children())
	p.controlsInner.RemoveChildren()
	for _, c := range moved {
		start.AddChild(c)
	}
	inner.AddChild(start, end)

	p.controls, p.controlsInner, p.controlsEnd = outer, start, end
}
