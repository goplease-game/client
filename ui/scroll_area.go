package ui

import (
	"math"
	"runtime"

	"github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
)

const (
	// ScrollSliderWidth is the width of the slider beside the content.
	ScrollSliderWidth = 4
	// ScrollSliderGap is the space between them.
	ScrollSliderGap = 10
	// scrollSteps is the slider's range: its position maps to ScrollTop.
	scrollSteps = 1000
	// scrollWheelPage is how much of a page one wheel notch scrolls.
	scrollWheelPage = 4
)

// wheelPixels is how far, in pixels, a wheel turn of wy scrolls content
// viewH pixels tall. Natively wy counts notches, each a share of the view;
// in the browser it is pixels already, about 100 a notch, which as notches
// would scroll to the end at once.
func wheelPixels(wy float64, viewH int) float64 {
	if runtime.GOOS == "js" {
		return wy
	}

	return wy * float64(viewH) / scrollWheelPage
}

// ScrollArea shows content in a viewport with a vertical slider. The
// viewport is as tall as the content, up to a maximum height; the slider
// shows only when the content does not fit.
type ScrollArea struct {
	Root    *widget.Container
	view    *viewport
	slider  *widget.Slider
	content *widget.Container

	// wheel is wheel turning over the area not applied yet; see
	// wheelSlider. sliderAt is where the area last left the slider, and
	// lastWheel the wheel turning in that update.
	wheel     float64
	sliderAt  int
	lastWheel float64

	maxHeight int
	// hidden is how the slider hides: keeping its room, or giving it up.
	hidden widget.Visibility
}

// viewport is a scroll container that asks its parent for a set height
// instead of its content's: a plain one grows with the content, so it
// would never scroll inside a row layout.
type viewport struct {
	*widget.ScrollContainer

	height int
}

// PreferredSize implements widget.PreferredSizer.
func (v *viewport) PreferredSize() (int, int) {
	w, _ := v.ScrollContainer.PreferredSize()
	return w, v.height
}

// NewScrollArea wraps content, which is laid out width pixels wide.
func NewScrollArea(content *widget.Container, width int) *ScrollArea {
	return buildScrollArea(content, width, ScrollSliderGap, widget.Visibility_Hide_Blocking)
}

// NewEdgeScrollArea is NewScrollArea for rows that run edge to edge: the
// slider sits right against them, and takes no room while it is hidden.
func NewEdgeScrollArea(content *widget.Container, width int) *ScrollArea {
	return buildScrollArea(content, width, 0, widget.Visibility_Hide)
}

// buildScrollArea puts gap pixels between the content and the slider,
// which hides as hidden says.
func buildScrollArea(content *widget.Container, width, gap int, hidden widget.Visibility) *ScrollArea {
	a := &ScrollArea{content: content, hidden: hidden}

	// The content shows only where the mask is opaque; the background stays
	// clear so the panel shows through.
	a.view = &viewport{ScrollContainer: widget.NewScrollContainer(
		widget.ScrollContainerOpts.Content(content),
		widget.ScrollContainerOpts.StretchContentWidth(),
		widget.ScrollContainerOpts.Image(&widget.ScrollContainerImage{
			Idle: image.NewNineSliceColor(RGBFromHex("000000", 0)),
			Mask: image.NewNineSliceColor(RGBFromHex("000000")),
		}),
		widget.ScrollContainerOpts.WidgetOpts(widget.WidgetOpts.MinSize(width, 0)),
	)}

	a.slider = widget.NewSlider(
		widget.SliderOpts.Orientation(widget.DirectionVertical),
		widget.SliderOpts.MinMax(0, scrollSteps),
		widget.SliderOpts.Images(ScrollTrackImage(), ScrollHandleImage()),
		// For a vertical slider the minimum handle size is also its width.
		widget.SliderOpts.MinHandleSize(ScrollSliderWidth),
		widget.SliderOpts.PageSizeFunc(a.pageSize),
		widget.SliderOpts.ChangedHandler(func(args *widget.SliderChangedEventArgs) {
			// Scrolling by the wheel sets ScrollTop finer than a step: keep
			// it while the slider is where that put it.
			if args.Slider.Current != int(math.Round(a.view.ScrollTop*scrollSteps)) {
				a.view.ScrollTop = float64(args.Slider.Current) / scrollSteps
			}
		}),
		widget.SliderOpts.WidgetOpts(
			widget.WidgetOpts.MinSize(ScrollSliderWidth, 0),
			widget.WidgetOpts.LayoutData(widget.RowLayoutData{Stretch: true}),
		),
	)

	// The wheel over the content is only noted here, and applied once the
	// slider has had its update: see wheelSlider.
	a.view.GetWidget().ScrolledEvent.AddHandler(func(args any) {
		if e, ok := args.(*widget.WidgetScrolledEventArgs); ok {
			a.wheel += e.Y
		}
	})

	a.Root = widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout(
		widget.RowLayoutOpts.Direction(widget.DirectionHorizontal),
		widget.RowLayoutOpts.Spacing(gap),
	)))
	a.Root.AddChild(a.view, &wheelSlider{Slider: a.slider, area: a})

	return a
}

// wheelSlider is the area's slider, through which the area scrolls by the
// wheel. ebitenui's slider moves a whole page for each unit the wheel
// reports: in the browser, where a notch is about 100, one notch throws it
// to the end. It does so in a handler that runs after the update, so the
// move is undone here on the next one, and the wheel applied as over the
// content.
type wheelSlider struct {
	*widget.Slider

	area *ScrollArea
}

// Update implements widget.Updater.
func (s *wheelSlider) Update(updObj *widget.UpdateObject) {
	a := s.area
	// The slider moved since the last update with the wheel turning and no
	// button held, so not by dragging or a click: by its own wheel handling.
	if a.lastWheel != 0 && s.Current != a.sliderAt && !ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) {
		s.Current = a.sliderAt
		a.wheel += a.lastWheel
	}

	s.Slider.Update(updObj)
	a.applyWheel()

	a.sliderAt = s.Current
	_, a.lastWheel = ebiten.Wheel()
}

// ToTop scrolls back to the start of the content.
func (a *ScrollArea) ToTop() {
	a.setSlider(0)
	a.view.ScrollTop = 0
}

// SetMaxHeight sets how tall the viewport may get.
func (a *ScrollArea) SetMaxHeight(h int) {
	a.maxHeight = max(h, 0)
}

// MaxHeight returns how tall the viewport may get.
func (a *ScrollArea) MaxHeight() int { return a.maxHeight }

// Fit sizes the viewport to the content, up to the maximum height, and
// shows the slider only when it is needed. Call it from Update: the
// content's size is known only once it has been drawn.
//
// It reports whether the size changed. The caller must then relayout the
// whole UI: a relayout only reaches down, so the panel around the list
// would keep its old size and position otherwise.
func (a *ScrollArea) Fit() bool {
	return a.fitTo(a.content.GetWidget().Rect.Dy())
}

// FitPreferred is Fit for content that has not been laid out yet, such as
// the contents of a window about to open: it asks the content its size.
func (a *ScrollArea) FitPreferred() {
	_, h := a.content.PreferredSize()
	a.fitTo(h)
}

// Fill is Fit for a viewport that is always the maximum height, however
// short the content: a panel that keeps its size while it fills up.
func (a *ScrollArea) Fill() bool {
	return a.setHeight(a.maxHeight, a.content.GetWidget().Rect.Dy() > a.maxHeight)
}

// ScrolledBy returns by how many pixels the content is scrolled down.
func (a *ScrollArea) ScrolledBy() float64 { return a.view.ScrollTop * float64(a.scrollable()) }

// ScrollBy scrolls px pixels down, or up if below zero, as far as there is
// content.
func (a *ScrollArea) ScrollBy(px float64) {
	if a.scrollable() <= 0 {
		return
	}
	top := min(max(a.view.ScrollTop+px/float64(a.scrollable()), 0), 1)
	a.view.ScrollTop = top
	a.setSlider(int(math.Round(top * scrollSteps)))
}

// KeepOffset keeps the content where it was on the screen when it grew
// (or shrank) from oldH to newH pixels tall: ScrollTop is a share of what
// there is to scroll, which would move it otherwise.
func (a *ScrollArea) KeepOffset(oldH, newH int) {
	view := a.view.ViewRect().Dy()
	if oldH <= view || newH <= view {
		return
	}

	top := min(a.view.ScrollTop*float64(oldH-view)/float64(newH-view), 1)
	a.view.ScrollTop = top
	a.setSlider(int(math.Round(top * scrollSteps)))
}

// setHeight makes the viewport h pixels tall, with the slider shown when
// the content overflows it.
func (a *ScrollArea) setHeight(h int, overflow bool) bool {
	// The slider shows only while there is something to scroll to.
	shown := a.slider.GetWidget().GetVisibility() == widget.Visibility_Show
	if overflow == shown && a.view.height == h {
		return false
	}

	a.view.height = h
	a.slider.GetWidget().MinHeight = h

	if overflow {
		a.slider.GetWidget().SetVisibility(widget.Visibility_Show)
	} else {
		a.slider.GetWidget().SetVisibility(a.hidden)
		a.setSlider(0)
		a.view.ScrollTop = 0
		a.wheel = 0 // nothing to scroll; the hidden slider may not apply it
	}

	return true
}

// applyWheel scrolls by the wheel noted since the last update. ScrollTop
// is still where it was: the slider moves it only on its next update.
func (a *ScrollArea) applyWheel() {
	if a.wheel == 0 {
		return
	}
	px := wheelPixels(a.wheel, a.view.ViewRect().Dy())
	a.wheel = 0

	a.ScrollBy(-px)
}

// scrollable is by how many pixels the content outgrows the viewport.
func (a *ScrollArea) scrollable() int {
	return a.content.GetWidget().Rect.Dy() - a.view.ViewRect().Dy()
}

// setSlider moves the slider to v, as the area itself, not the player.
func (a *ScrollArea) setSlider(v int) {
	a.slider.Current = v
	a.sliderAt = v
}

// pageSize is the share of the content the viewport shows, in slider steps.
func (a *ScrollArea) pageSize() int {
	content := a.content.GetWidget().Rect.Dy()
	if content <= 0 {
		return scrollSteps
	}

	return int(math.Round(float64(a.view.ViewRect().Dy()) / float64(content) * scrollSteps))
}

func (a *ScrollArea) fitTo(contentH int) bool {
	if contentH <= 0 {
		return false
	}

	return a.setHeight(min(contentH, a.maxHeight), contentH > a.maxHeight)
}
