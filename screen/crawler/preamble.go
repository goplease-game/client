package crawler

import (
	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/goplease-game/client/ui"
)

// preamble is what the player is told as an adventure begins. It gives away nothing of what
// the dungeon is for: that is for the boss to tell, see audiences.
var preamble = []string{
	"Many have gone down into this dungeon.",
	"The way out is said to be at the very bottom.",
	"Nobody has come back to say whether it is true.",
}

// showPreamble opens the window an adventure begins with.
func (s *Screen) showPreamble() {
	s.paused = true
	dialog := ui.NewDialog("The gate shuts behind you", s.resume)
	for _, line := range preamble {
		dialog.AddContent(panelText(line))
	}
	dialog.AddControl(ui.PrimaryButton("Only one way to find out", 16, func(_ *widget.ButtonClickedEventArgs) { //nolint:mnd
		s.resume()
	}))
	s.menu = &ebitenui.UI{Container: dialog.Build()}
}
