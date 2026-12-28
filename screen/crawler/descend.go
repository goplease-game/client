package crawler

import (
	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/goplease-game/client/ds"
	"github.com/goplease-game/client/ui"
)

// send sends the party to c, clicked or with the cursor, held down, drawn
// over it. To stairs down it goes off at once only from a cleared level:
// clicked, it is asked first, and drawn over them, it does not go there. A chest it opens
// only if that is clicked.
func (s *Screen) send(c ds.HexCoord, clicked bool) {
	if c == s.run.Level.Exit && s.run.Seen(c) && s.run.Sealed() {
		if clicked {
			s.shutOut()
		}

		return
	}
	if clicked && s.run.ShutChestAt(c) {
		s.run.OpenChest(c)
		return
	}
	deep, ok := s.run.Level.Hideout.Stairs()
	if !s.run.Level.IsStairs(c) || s.run.Cleared() && (!ok || c != deep) || len(s.run.PlanPath(c)) == 0 {
		s.run.WalkTo(c)
		return
	}
	if clicked {
		s.askToDescend(c)
	}
}

// askToDescend asks whether the party is to take the stairs on c, with
// something still left to do on the level.
func (s *Screen) askToDescend(c ds.HexCoord) {
	s.paused = true
	s.run.Stop()

	question := "Are you sure you want to descend deeper?"
	if s.run.Level.IsLast() {
		question = "Are you sure you want to leave the dungeon?"
	}
	if deep, ok := s.run.Level.Hideout.Stairs(); ok && c == deep {
		question = "These stairs lead two levels down. Are you sure you want to descend?"
	}
	panel := ui.NewDialog("Into the unknown", s.resume)
	panel.AddContent(panelText(question), panelText("You won't be able to return."))
	panel.AddControl(
		ui.SecondaryButton("Sure", 16, func(_ *widget.ButtonClickedEventArgs) { //nolint:mnd
			s.resume()
			s.run.WalkTo(c)
		}),
		ui.PrimaryButton("Wait a minute", 16, func(_ *widget.ButtonClickedEventArgs) { //nolint:mnd
			s.resume()
		}),
	)
	s.menu = &ebitenui.UI{Container: panel.Build()}
}
