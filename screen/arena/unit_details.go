package arena

import (
	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/goplease-game/client/ds"
	"github.com/hajimehoshi/ebiten/v2"
)

// unitDetailsOpen reports whether a unit details window is up.
func (s *Screen) unitDetailsOpen() bool {
	return s.closeUnitDetails != nil
}

// showUnitDetails opens the details window of unit u, like the roster's
// hero details. The arena underneath takes no input until it is closed.
func (s *Screen) showUnitDetails(u *ds.Unit) {
	if u == nil || s.OnShowUnitDetails == nil || s.unitDetailsOpen() {
		return
	}

	s.ensureDetailsUI()
	r := s.ui.Container.GetWidget().Rect
	s.closeUnitDetails = s.OnShowUnitDetails(u, s.detailsUI, r.Dx(), r.Dy(), s.detailsClosed)
}

// showFeedback opens the feedback window the way a details window opens:
// the arena underneath takes no input, keys included, until it is closed.
func (s *Screen) showFeedback() {
	if s.OnFeedback == nil || s.unitDetailsOpen() {
		return
	}

	s.ensureDetailsUI()
	r := s.ui.Container.GetWidget().Rect
	s.feedbackOpen = true
	s.feedbackShotWanted = true
	s.closeUnitDetails = s.OnFeedback(s.detailsUI, r.Dx(), r.Dy(), s.detailsClosed)
}

func (s *Screen) ensureDetailsUI() {
	if s.detailsUI == nil {
		s.detailsUI = &ebitenui.UI{Container: widget.NewContainer(
			widget.ContainerOpts.Layout(widget.NewAnchorLayout()),
		)}
	}
}

// detailsClosed runs once a details or feedback window is gone.
func (s *Screen) detailsClosed() {
	s.closeUnitDetails = nil
	s.feedbackOpen = false
	// Closed by a click outside it: that click ends over the board.
	s.ignoreClickRelease = ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft)
}

// isDetailsTarget reports whether a click on u opens its details: any unit
// but the one taking its turn.
func (s *Screen) isDetailsTarget(u *ds.Unit) bool {
	return u != nil && u.ID != s.activeUnitID
}
