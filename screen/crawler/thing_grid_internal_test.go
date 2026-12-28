package crawler

import (
	"testing"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
)

// The grid is as tall and wide with few things as with many, which it
// scrolls, and stays where it was scrolled to when a thing is gone.
func TestThingGridScrolls(t *testing.T) {
	const rows = 3
	g := newThingGrid(rows)
	fill := func(n int) (w, h int) {
		g.show(n, func(int) widget.PreferredSizeLocateableWidget { return cellButton(emptyCell(), nil, nil) })
		return g.Root.PreferredSize()
	}
	w, h := fill(0)
	if len(g.cells.Children()) != rows*gearBagColumns || h != rows*gearCell+(rows-1)*gearGap {
		t.Fatalf("empty, it has %d cells and is %d tall", len(g.cells.Children()), h)
	}
	if mw, mh := fill(40); mw != w || mh != h || len(g.cells.Children()) != 40 {
		t.Fatalf("with 40 things it is %d by %d, not %d by %d", mw, mh, w, h)
	}

	// Laid out, it is scrolled a row down.
	ui := &ebitenui.UI{Container: column(0, g.Root)}
	canvas := ebiten.NewImage(500, 500)
	ui.Draw(canvas)
	top := g.ScrolledBy
	g.ScrollBy(gearCell + gearGap)
	was := top()
	if was < gearCell || was > gearCell+2*gearGap {
		t.Fatalf("scrolled by %.1f", was)
	}
	fill(35)
	ui.Draw(canvas)
	if d := top() - was; d < -1 || d > 1 {
		t.Errorf("a row less moves the grid by %.1f", d)
	}
	fill(10)
	if top() != 0 {
		t.Error("the grid is scrolled with nothing to scroll to")
	}
}
