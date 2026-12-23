package arena

import (
	"image"
	"testing"

	"github.com/goplease-game/client/ds"
	"github.com/goplease-game/client/ui"
	"github.com/hajimehoshi/ebiten/v2"
)

// The camera goes after a unit that teleports: the effect stays on the cell
// it plays on as the board moves under it.
func TestEffectsGoWithTheBoard(t *testing.T) {
	at := ds.HexCoord{Q: 1, R: 0}
	cell := ui.NewHexCellWidget(at, nil)
	s := &Screen{board: ds.Board{}, boardCellWidgets: map[ds.HexCoord]*ui.HexCellWidget{at: cell}}

	var drawn []image.Point
	s.playFxStep(FxStep{
		ProgramFx:       func(ctx ProgramFxContext) { drawn = append(drawn, ctx.Px) },
		ProgramDuration: 10,
	}, FxContext{Coord: at}, func() {})

	screen := ebiten.NewImage(1, 1)
	want := []image.Point{{X: 110, Y: 210}, {X: 80, Y: 260}}
	for _, p := range want {
		cell.SetLocation(image.Rect(p.X-10, p.Y-10, p.X+10, p.Y+10))
		s.drawActiveFxAnims(screen)
	}
	if len(drawn) != 2 || drawn[0] != want[0] || drawn[1] != want[1] {
		t.Fatalf("the effect is drawn at %v, its cell is at %v", drawn, want)
	}
}
