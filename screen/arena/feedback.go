package arena

import (
	contentclient "github.com/goplease-game/client/content-client"
	"github.com/hajimehoshi/ebiten/v2"
)

// What the feedback window can send about the match.

// GameLog returns the match's game log, oldest line first, to send with
// feedback: the server's lines with their tags, which name units and
// players by ID and by the names everyone sees. Chat is left out: it is
// only for the players of the match.
func (s *Screen) GameLog() []contentclient.GameLogEntry {
	if s.logWindow == nil {
		return nil
	}

	var entries []contentclient.GameLogEntry
	for _, m := range s.logWindow.messages {
		if m.Kind == "chat" {
			continue
		}
		entries = append(entries, contentclient.GameLogEntry{
			Time: m.Time.UTC(),
			Kind: m.Kind,
			Text: m.Text,
		})
	}

	return entries
}

// Screenshot returns the game as it was drawn when the feedback window
// opened, without the window; nil until then.
func (s *Screen) Screenshot() *ebiten.Image {
	return s.feedbackShot
}

// takeFeedbackShot keeps a copy of screen, drawn with all but the details
// and feedback windows, once the feedback window asked for one.
func (s *Screen) takeFeedbackShot(screen *ebiten.Image) {
	if !s.feedbackShotWanted {
		return
	}
	s.feedbackShotWanted = false

	b := screen.Bounds()
	if s.feedbackShot == nil || s.feedbackShot.Bounds() != b {
		s.feedbackShot = ebiten.NewImage(b.Dx(), b.Dy())
	}
	s.feedbackShot.Clear()
	s.feedbackShot.DrawImage(screen, nil)
}
