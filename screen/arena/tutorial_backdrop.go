package arena

import (
	"image"
	"image/color"

	"github.com/goplease-game/client/tutorial"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

var (
	// tutorialBackdropColor dims the arena behind the tutorial window, so the
	// window and the element it points at stand out. The board stays readable.
	tutorialBackdropColor = color.NRGBA{A: 0x80}
	// tutorialShadowColor is one layer of the window's soft shadow.
	tutorialShadowColor = color.NRGBA{A: 0x30}
)

const (
	// tutorialSpotlightPad is how far the undimmed area reaches past the
	// highlighted element, so its gold frame is not dimmed at the edges.
	tutorialSpotlightPad = 4
	// tutorialShadowOffset is how far the window's shadow falls down and right.
	tutorialShadowOffset = 6
	// tutorialShadowLayers is how many growing layers make the shadow's soft edge.
	tutorialShadowLayers = 3
)

// drawTutorialBackdrop dims the arena while the tutorial window is up,
// leaving the highlighted element, if the step has one, undimmed, and draws
// a shadow under the window.
func (s *Screen) drawTutorialBackdrop(screen *ebiten.Image) {
	bounds := screen.Bounds()
	hole, ok := s.tutorialSpotlight()
	if ok {
		hole = hole.Inset(-tutorialSpotlightPad).Intersect(bounds)
	}
	for _, r := range dimRects(bounds, hole) {
		fillRect(screen, r, tutorialBackdropColor)
	}

	if s.tutorialOverlay != nil && s.tutorialOverlay.panelRef != nil {
		panel := s.tutorialOverlay.panelRef.GetWidget().Rect
		shadow := panel.Add(image.Pt(tutorialShadowOffset, tutorialShadowOffset))
		for i := range tutorialShadowLayers {
			fillRect(screen, shadow.Inset(-i), tutorialShadowColor)
		}
	}
}

// tutorialSpotlight returns the screen area of the element the current
// tutorial step highlights, or false if it highlights nothing.
func (s *Screen) tutorialSpotlight() (image.Rectangle, bool) {
	step, ok := s.tutorialOverlay.CurrentStep()
	if !ok {
		return image.Rectangle{}, false
	}

	var r image.Rectangle
	switch step.Highlight {
	case tutorial.HighlightUnitPanel:
		if s.unitPanelRef != nil {
			r = s.unitPanelRef.GetWidget().Rect
		}
	case tutorial.HighlightQueue:
		if s.queuePanelRef != nil {
			r = s.queuePanelRef.GetWidget().Rect
		}
	case tutorial.HighlightAbilityPanel:
		if s.abilityCardsRef != nil {
			r = s.abilityCardsRef.GetWidget().Rect
		}
	case tutorial.HighlightMoveButton:
		if s.moveButtonRef != nil {
			r = s.moveButtonRef.GetWidget().Rect
		}
	case tutorial.HighlightEndTurn:
		if s.nextActionBtn != nil {
			r = s.nextActionBtn.GetWidget().Rect
		}
	}

	return r, !r.Empty()
}

// dimRects returns the rectangles that cover bounds except for hole: all of
// bounds when hole is empty, otherwise up to four strips around it.
func dimRects(bounds, hole image.Rectangle) []image.Rectangle {
	if hole.Empty() {
		return []image.Rectangle{bounds}
	}

	rects := []image.Rectangle{
		image.Rect(bounds.Min.X, bounds.Min.Y, bounds.Max.X, hole.Min.Y), // above
		image.Rect(bounds.Min.X, hole.Max.Y, bounds.Max.X, bounds.Max.Y), // below
		image.Rect(bounds.Min.X, hole.Min.Y, hole.Min.X, hole.Max.Y),     // left
		image.Rect(hole.Max.X, hole.Min.Y, bounds.Max.X, hole.Max.Y),     // right
	}

	out := rects[:0]
	for _, r := range rects {
		if !r.Empty() {
			out = append(out, r)
		}
	}
	return out
}

func fillRect(dst *ebiten.Image, r image.Rectangle, clr color.Color) {
	vector.FillRect(dst,
		float32(r.Min.X), float32(r.Min.Y), float32(r.Dx()), float32(r.Dy()),
		clr, false)
}
