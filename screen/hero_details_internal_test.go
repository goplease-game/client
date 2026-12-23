package screen

import (
	"testing"

	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
)

// The level of a skill is at the right end of its line, and an ability
// without levels has its name alone.
func TestAbilityTitleHasTheLevelAtTheRight(t *testing.T) {
	const w = 300
	line, ok := abilityTitle("Strike", 3, w).(*widget.Container)
	if !ok {
		t.Fatal("no level by the name")
	}
	line.Validate()
	_, h := line.PreferredSize()
	line.GetWidget().Rect.Max.X, line.GetWidget().Rect.Max.Y = w, h
	line.Render(ebiten.NewImage(w, h))
	level, ok := line.Children()[1].(*widget.Text)
	if !ok || level.Label != "Lv.3" || level.GetWidget().Rect.Max.X != w {
		t.Fatalf("the level is %q, at %v", level.Label, level.GetWidget().Rect)
	}

	if _, ok := abilityTitle("Strike", 0, w).(*widget.Text); !ok {
		t.Error("an ability without levels has one")
	}
}
