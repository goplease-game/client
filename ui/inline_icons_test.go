package ui_test

import (
	"testing"

	"github.com/goplease-game/client/asset"
	"github.com/goplease-game/client/ui"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

// Icons in the text must not change how tall its lines are.
func TestInlineIconsKeepLineMetrics(t *testing.T) {
	face := ui.TextFace(14)
	withIcons := ui.WithInlineIcons(face)

	if got, want := withIcons.Metrics(), face.Metrics(); got != want {
		t.Errorf("metrics = %+v, want the text face's %+v", got, want)
	}
}

func TestInlineIconTakesRoom(t *testing.T) {
	face := ui.WithInlineIcons(ui.TextFace(14))
	icon := ui.InlineIcon(asset.IconSpider)

	if icon == "" {
		t.Fatal("no rune for the spider icon")
	}
	w := text.AdvanceAt(icon, len(icon), face)
	if w < 10 || w > 20 {
		t.Errorf("spider icon is %v wide, want about the size of 14px text", w)
	}
	// Text around the icon is measured as before.
	if got, want := text.AdvanceAt(icon+"Bob", len(icon+"Bob"), face), w+text.AdvanceAt("Bob", len("Bob"), face); got != want {
		t.Errorf("icon+text is %v wide, want %v", got, want)
	}
}

func TestEveryIconHasItsOwnRune(t *testing.T) {
	seen := map[string]asset.IconName{}
	for _, name := range asset.Icons {
		r := ui.InlineIcon(name)
		if other, ok := seen[r]; ok {
			t.Errorf("%s and %s share a rune", name, other)
		}
		seen[r] = name
	}
}

func TestUnknownInlineIcon(t *testing.T) {
	if got := ui.InlineIcon("no-such-icon"); got != "" {
		t.Errorf("unknown icon gave %q, want nothing", got)
	}
}
