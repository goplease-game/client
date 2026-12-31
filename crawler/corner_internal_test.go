package crawler

import (
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/goplease-game/client/ds"
)

// Some rectangular rooms lose a corner or more, 1 to maxCut cells each; the round
// halls stay as they are.
func TestSomeRoomsHaveTheirCornersCut(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 2)) //nolint:gosec // a test
	rooms, cut := 0, 0
	for range 5000 {
		room, box, ok := randomShape(rng, 5).anywhere(rng, 100, 80)
		if !ok {
			continue
		}
		was := slices.Clone(room.Cells)
		room.cutCorners(rng, box)
		gone := len(was) - len(room.Cells)
		if len(was) != (box.x1-box.x0+1)*(box.y1-box.y0+1) {
			if gone != 0 {
				t.Fatal("a round hall is cut")
			}
			continue
		}
		rooms++
		if gone > 0 {
			cut++
		}
		if gone > 4*maxCut || len(room.Cells) < roomW*roomH || !slices.Contains(room.Cells, room.Center) {
			t.Fatalf("%d cells are cut off", gone)
		}
		for _, c := range was {
			if x, y := toOffset(c); !slices.Contains(room.Cells, c) &&
				min(x-box.x0, box.x1-x)+min(y-box.y0, box.y1-y) > 1 {
				t.Fatalf("cell %v is cut off, away from the corners", ds.HexCoord{Q: x, R: y})
			}
		}
	}
	if share := 100 * cut / rooms; share < 50 || share > 62 {
		t.Errorf("%d%% of the rooms are cut, want over a half", share)
	}
}
