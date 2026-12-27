package arena

import (
	"slices"
	"testing"

	"github.com/ebitenui/ebitenui/widget"
	game "github.com/goplease-game/client"
)

// buttonLabels lists the labels of the buttons in c, top to bottom.
func buttonLabels(c *widget.Container) []string {
	var out []string
	for _, w := range c.Children() {
		switch w := w.(type) {
		case *widget.Button:
			if w.Text() != nil {
				out = append(out, w.Text().Label)
			}
		case *widget.Container:
			out = append(out, buttonLabels(w)...)
		}
	}

	return out
}

// A battle of an adventure tells what it is that begins anew; any other game just restarts.
func TestGameMenuRestarts(t *testing.T) {
	to := func() game.Screen { return nil }
	for name, tc := range map[string]struct {
		s         *Screen
		has, none []string
	}{
		"adventure": {
			&Screen{OnRestartScreen: to, OnRestartBattle: to, RestartText: "New adventure"},
			[]string{"Restart battle", "New adventure"},
			[]string{"Restart"},
		},
		"other": {&Screen{OnRestartScreen: to}, []string{"Restart"}, []string{"Restart battle", "New adventure"}},
	} {
		got := buttonLabels(tc.s.createGameMenu())
		for _, l := range tc.has {
			if !slices.Contains(got, l) {
				t.Errorf("%s: no %q in %q", name, l, got)
			}
		}
		for _, l := range tc.none {
			if slices.Contains(got, l) {
				t.Errorf("%s: %q in %q", name, l, got)
			}
		}
	}
}
