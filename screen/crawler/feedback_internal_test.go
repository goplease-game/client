package crawler

import (
	"testing"

	"github.com/ebitenui/ebitenui"
	"github.com/goplease-game/game-server/party"
	"github.com/hajimehoshi/ebiten/v2"
)

// The adventure waits while the player writes to us, and goes on after.
func TestFeedbackFromThePause(t *testing.T) {
	s := NewScreen([]Hero{{Unit: party.Unit{Name: "Bas", HP: 20, ATK: 2, MP: 3}}}, nil, func() int64 { return 1 })
	s.Resize(1000, 750)
	var closed func()
	s.OnFeedback = func(ui *ebitenui.UI, w, h int, onClose func()) func() {
		if ui != s.menu || w != 1000 || h != 750 {
			t.Errorf("it is opened over a screen of %d by %d", w, h)
		}
		closed = onClose

		return onClose
	}
	s.pause()
	s.openFeedback()
	if s.menu == nil || !s.paused || s.feedback.close == nil || s.Screenshot() != nil {
		t.Fatal("it is not open, or has a picture too soon")
	}
	s.Draw(ebiten.NewImage(1000, 750))
	if shot := s.Screenshot(); shot == nil || shot.Bounds().Dx() != 1000 {
		t.Error("there is no picture to send")
	}
	closed()
	if s.menu != nil || s.paused || s.feedback.close != nil {
		t.Error("the adventure does not go on")
	}
}
