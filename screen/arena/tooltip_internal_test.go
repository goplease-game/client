package arena

import (
	"testing"

	"github.com/ebitenui/ebitenui/widget"
	"github.com/goplease-game/game-server/ability"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

// The level of an ability is at the right end of its tooltip's title line.
func TestAbilityLevelIsInTheTitle(t *testing.T) {
	c := abilityToolTipContent(ability.ByID(ability.AtLevel(ability.AdventureHeal, 3)), -1, 0)
	c.Validate()
	w, h := c.PreferredSize()
	c.GetWidget().Rect.Max.X, c.GetWidget().Rect.Max.Y = w, h
	c.Render(ebiten.NewImage(w, h))

	header, ok := c.Children()[0].(*widget.Container)
	if !ok || len(header.Children()) != 3 {
		t.Fatal("no level in the title line")
	}
	level, ok := header.Children()[2].(*widget.Text)
	if !ok || level.Label != "Lv.3" {
		t.Fatalf("the level is %+v", level)
	}
	if r := level.GetWidget().Rect; r.Max.X < w-12 || r.Max.X > w {
		t.Errorf("the level is at %v of a tooltip %d wide", r, w)
	}
	// Its text is as wide as its room: it ends where that does.
	if tw, _ := text.Measure(level.Label, toolTipTextTF, 0); level.GetWidget().Rect.Dx() > int(tw)+1 {
		t.Errorf("the level has room %v for %v pixels of text", level.GetWidget().Rect, tw)
	}

	plain, ok := abilityToolTipContent(ability.ByID(ability.BasicMeleeAttack), -1, 0).Children()[0].(*widget.Container)
	if !ok || len(plain.Children()) != 2 {
		t.Error("an ability without levels has one in its title line")
	}
}
