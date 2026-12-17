package screen

import (
	"math"

	"github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/goplease-game/client/ui"
)

const (
	scrollSliderWidth = 4
	scrollSliderGap   = 10
	// scrollSteps is the slider's range: its position maps to ScrollTop.
	scrollSteps = 1000
	// scrollWheelPage is how much of a page one wheel notch scrolls.
	scrollWheelPage = 4
)

// scrollArea shows content in a viewport with a vertical slider. The
// viewport is as tall as the content, up to a maximum height; the slider
// shows only when the content does not fit.
type scrollArea struct {
	root    *widget.Container
	view    *viewport
	slider  *widget.Slider
	content *widget.Container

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

// newScrollArea wraps content, which is laid out width pixels wide.
func newScrollArea(content *widget.Container, width int) *scrollArea {
	return buildScrollArea(content, width, scrollSliderGap, widget.Visibility_Hide_Blocking)
}

// newEdgeScrollArea is newScrollArea for rows that run edge to edge: the
// slider sits right against them, and takes no room while it is hidden.
func newEdgeScrollArea(content *widget.Container, width int) *scrollArea {
	return buildScrollArea(content, width, 0, widget.Visibility_Hide)
}

// buildScrollArea puts gap pixels between the content and the slider,
// which hides as hidden says.
func buildScrollArea(content *widget.Container, width, gap int, hidden widget.Visibility) *scrollArea {
	a := &scrollArea{content: content, hidden: hidden}

	// The content shows only where the mask is opaque; the background stays
	// clear so the panel shows through.
	a.view = &viewport{ScrollContainer: widget.NewScrollContainer(
		widget.ScrollContainerOpts.Content(content),
		widget.ScrollContainerOpts.StretchContentWidth(),
		widget.ScrollContainerOpts.Image(&widget.ScrollContainerImage{
			Idle: image.NewNineSliceColor(ui.RGBFromHex("000000", 0)),
			Mask: image.NewNineSliceColor(ui.RGBFromHex("000000")),
		}),
		widget.ScrollContainerOpts.WidgetOpts(widget.WidgetOpts.MinSize(width, 0)),
	)}

	a.slider = widget.NewSlider(
		widget.SliderOpts.Orientation(widget.DirectionVertical),
		widget.SliderOpts.MinMax(0, scrollSteps),
		widget.SliderOpts.Images(sliderTrackImage(), sliderHandleImage()),
		// For a vertical slider the minimum handle size is also its width.
		widget.SliderOpts.MinHandleSize(scrollSliderWidth),
		widget.SliderOpts.PageSizeFunc(a.pageSize),
		widget.SliderOpts.ChangedHandler(func(args *widget.SliderChangedEventArgs) {
			a.view.ScrollTop = float64(args.Slider.Current) / scrollSteps
		}),
		widget.SliderOpts.WidgetOpts(
			widget.WidgetOpts.MinSize(scrollSliderWidth, 0),
			widget.WidgetOpts.LayoutData(widget.RowLayoutData{Stretch: true}),
		),
	)

	a.view.GetWidget().ScrolledEvent.AddHandler(func(args any) {
		e, ok := args.(*widget.WidgetScrolledEventArgs)
		if !ok {
			return
		}
		step := max(a.pageSize()/scrollWheelPage, 1)
		a.slider.Current = min(max(a.slider.Current-int(math.Round(e.Y*float64(step))), 0), scrollSteps)
	})

	a.root = row(gap, a.view, a.slider)

	return a
}

// pageSize is the share of the content the viewport shows, in slider steps.
func (a *scrollArea) pageSize() int {
	content := a.content.GetWidget().Rect.Dy()
	if content <= 0 {
		return scrollSteps
	}

	return int(math.Round(float64(a.view.ViewRect().Dy()) / float64(content) * scrollSteps))
}

// toTop scrolls back to the start of the content.
func (a *scrollArea) toTop() {
	a.slider.Current = 0
	a.view.ScrollTop = 0
}

// setMaxHeight sets how tall the viewport may get.
func (a *scrollArea) setMaxHeight(h int) {
	a.maxHeight = max(h, 0)
}

// fit sizes the viewport to the content, up to the maximum height, and
// shows the slider only when it is needed. Call it from Update: the
// content's size is known only once it has been drawn.
//
// It reports whether the size changed. The caller must then relayout the
// whole UI: a relayout only reaches down, so the panel around the list
// would keep its old size and position otherwise.
func (a *scrollArea) fit() bool {
	return a.fitTo(a.content.GetWidget().Rect.Dy())
}

// fitPreferred is fit for content that has not been laid out yet, such as
// the contents of a window about to open: it asks the content its size.
func (a *scrollArea) fitPreferred() {
	_, h := a.content.PreferredSize()
	a.fitTo(h)
}

func (a *scrollArea) fitTo(contentH int) bool {
	if contentH <= 0 {
		return false
	}

	return a.setHeight(min(contentH, a.maxHeight), contentH > a.maxHeight)
}

// fill is fit for a viewport that is always the maximum height, however
// short the content: a panel that keeps its size while it fills up.
func (a *scrollArea) fill() bool {
	return a.setHeight(a.maxHeight, a.content.GetWidget().Rect.Dy() > a.maxHeight)
}

// keepOffset keeps the content where it was on the screen when it grew
// (or shrank) from oldH to newH pixels tall: ScrollTop is a share of what
// there is to scroll, which would move it otherwise.
func (a *scrollArea) keepOffset(oldH, newH int) {
	view := a.view.ViewRect().Dy()
	if oldH <= view || newH <= view {
		return
	}

	top := a.view.ScrollTop * float64(oldH-view) / float64(newH-view)
	a.view.ScrollTop = top
	a.slider.Current = int(math.Round(top * scrollSteps))
}

// setHeight makes the viewport h pixels tall, with the slider shown when
// the content overflows it.
func (a *scrollArea) setHeight(h int, overflow bool) bool {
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
		a.slider.Current = 0
		a.view.ScrollTop = 0
	}

	return true
}
