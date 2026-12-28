package crawler

import (
	"github.com/ebitenui/ebitenui/widget"
	"github.com/goplease-game/client/ui"
)

// thingGrid is a grid of things, gearBagColumns wide, that shows rows of its
// rows at a time and scrolls to the others.
type thingGrid struct {
	*ui.ScrollArea

	cells *widget.Container
	rows  int
	// height is how tall all the cells are.
	height int
}

func newThingGrid(rows int) *thingGrid {
	g := &thingGrid{rows: rows, cells: widget.NewContainer(widget.ContainerOpts.Layout(widget.NewGridLayout(
		widget.GridLayoutOpts.Columns(gearBagColumns),
		widget.GridLayoutOpts.Spacing(gearGap, gearGap),
	)))}
	g.ScrollArea = ui.NewScrollArea(g.cells, gearInfoWidth)

	return g
}

// show fills the grid with n things, cell making each; for those from n on,
// that fill up the last row and the rows shown, it makes an empty one. The
// grid stays scrolled to where it was.
func (g *thingGrid) show(n int, cell func(i int) widget.PreferredSizeLocateableWidget) {
	rows := max(g.rows, (n+gearBagColumns-1)/gearBagColumns)
	g.cells.RemoveChildren()
	for i := range rows * gearBagColumns {
		g.cells.AddChild(cell(i))
	}

	was := g.height
	_, g.height = g.cells.PreferredSize()
	g.SetMaxHeight((g.height+gearGap)/rows*g.rows - gearGap)
	g.KeepOffset(was, g.height)
	g.FitPreferred()
}
