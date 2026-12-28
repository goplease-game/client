package crawler

import (
	"testing"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/goplease-game/client/ds"
	"github.com/goplease-game/client/grid"
)

func TestPocketShaderCompiles(t *testing.T) {
	_, err := ebiten.NewShader([]byte(pocketShader))
	if err != nil {
		t.Fatal(err)
	}
}

// Only what has ground seen all round it is a pocket.
func TestPocketsAreClosedInByGround(t *testing.T) {
	shown := map[ds.HexCoord]bool{}
	var middle, edge ds.HexCoord
	for q := -5; q <= 5; q++ {
		for r := -5; r <= 5; r++ {
			c := ds.HexCoord{Q: q, R: r}
			if d := grid.Distance(c, middle); d >= 2 && d <= 4 {
				shown[c] = true
				if d == 2 {
					edge = c
				}
			}
		}
	}
	ground := func(ds.HexCoord) bool { return true }
	if got := findPockets(shown, ground); len(got) != 7 || !got[middle] {
		t.Errorf("the pocket is %v, want 7 cells", got)
	}
	if got := findPockets(shown, func(c ds.HexCoord) bool { return c != edge }); len(got) != 0 {
		t.Errorf("by a wall of the level there is a pocket %v", got)
	}
	for r := 2; r <= 4; r++ {
		delete(shown, ds.HexCoord{R: r})
	}
	if got := findPockets(shown, ground); len(got) != 0 {
		t.Errorf("with a way out there is a pocket %v", got)
	}
}
