package ui_test

import (
	"testing"

	"github.com/goplease-game/client/ui"
)

// A menu button is as big idle as with its larger hover text, so a menu
// laid out again while the cursor is over a button does not shift.
func TestMenuButtonKeepsSizeOnHover(t *testing.T) {
	for _, size := range []float64{14, 16, 30} {
		b := ui.MenuButton("Play with friend", size, nil, nil, nil)
		idleW, idleH := b.PreferredSize()

		hover := ui.TextFace(size + 2)
		b.Text().SetFace(&hover)
		hoverW, hoverH := b.PreferredSize()

		if idleW != hoverW || idleH != hoverH {
			t.Errorf("size %v: idle %dx%d, hovered %dx%d, want the same", size, idleW, idleH, hoverW, hoverH)
		}
	}
}
