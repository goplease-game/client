package crawler

import (
	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
)

// feedback is the window the player writes to us in, opened from the pause menu.
type feedback struct {
	close func() // closes the window; nil while there is none
	// shot is the adventure as it looked when the window opened, to send with what they
	// write; it is taken by the next Draw while wanted.
	shot   *ebiten.Image
	wanted bool
}

// openFeedback opens the feedback window in place of the pause menu; the adventure goes on
// once it is closed.
func (s *Screen) openFeedback() {
	s.menu = &ebitenui.UI{Container: widget.NewContainer(widget.ContainerOpts.Layout(widget.NewAnchorLayout()))}
	s.feedback.wanted = true
	s.feedback.close = s.OnFeedback(s.menu, s.w, s.h, func() {
		s.feedback.close = nil
		// Closed by a click outside it: the button still down is not to lead the party.
		s.lead.off = true
		s.resume()
	})
}

// Screenshot returns the adventure as it was drawn when the feedback window opened, without
// the window; nil until then.
func (s *Screen) Screenshot() *ebiten.Image {
	return s.feedback.shot
}

// takeFeedbackShot keeps a copy of screen, drawn with all but the windows, if the feedback
// window waits for one.
func (s *Screen) takeFeedbackShot(screen *ebiten.Image) {
	f := &s.feedback
	if !f.wanted {
		return
	}
	f.wanted = false

	b := screen.Bounds()
	if f.shot == nil || f.shot.Bounds() != b {
		f.shot = ebiten.NewImage(b.Dx(), b.Dy())
	}
	f.shot.Clear()
	f.shot.DrawImage(screen, nil)
}
