package crawler

import (
	"image"
	"testing"

	dungeon "github.com/goplease-game/client/crawler"
	"github.com/goplease-game/client/ui"
	"github.com/hajimehoshi/ebiten/v2"
)

// However long a thing's name is, what it adds is beside it, not over it.
func TestItemNameIsClearOfItsStats(t *testing.T) {
	for _, name := range []string{"Ring", "Turquoise Feather Necklace", "Turquoise Feather Necklace of Ancient Kings +3"} {
		it := &dungeon.Item{Name: name, Icon: "flask.png", Kind: dungeon.KindNecklace, HP: 12, ATK: 2}
		head := itemHeader(it)
		w, h := head.PreferredSize()
		head.SetLocation(image.Rect(0, 0, w, h))
		head.Render(ebiten.NewImage(w, h)) // lays it out

		title, stats := head.Children()[0].GetWidget().Rect, head.Children()[1].GetWidget().Rect
		if w < tipWidth || title.Max.X+tipStatGap > stats.Min.X || stats.Max.X > w {
			t.Errorf("%q: the name is at %v and the stats at %v, %d wide", name, title, stats, w)
		}
	}
}

// The card of a thing is over its cell with that of the worn one to the left, or as near
// to it as the edge of the screen lets both be seen.
func TestWornCardIsToTheLeft(t *testing.T) {
	gladius, axe := dungeon.ItemByID(dungeon.ItemGladius), dungeon.ItemByID(dungeon.ItemBattleAxe)
	alone, _ := ui.Shadowed(itemCard(axe)).PreferredSize()
	tip, place := compareToolTip(axe, []*dungeon.Item{gladius}, "A hero with a name far too long to be on a card")
	worn, _ := ui.Shadowed(wornCard(gladius)).PreferredSize()
	width := worn + alone + tipBeside

	for _, middle := range []int{800, 512, 100} {
		place(image.Rect(middle-gearCell/2, 0, middle+gearCell/2, gearCell))
		left := middle + tip.Offset.X - width/2
		want := max(0, middle-alone/2-worn-tipBeside)
		if left < 0 || left < want-1 || left > want+1 {
			t.Errorf("over a cell at %d the cards begin at %d, want %d", middle, left, want)
		}
	}
}
