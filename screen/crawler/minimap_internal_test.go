package crawler

import (
	"testing"

	dungeon "github.com/goplease-game/client/crawler"
)

// TestMinimapFitsWholeLevel checks that a level seen all over fits the
// mini-map, margin kept, on every depth.
func TestMinimapFitsWholeLevel(t *testing.T) {
	for depth := 1; depth <= dungeon.MaxDepth; depth++ {
		cells := levelCells(dungeon.Generate(7, depth))
		var m minimap
		m.frame(cellBounds(cells))

		for _, c := range cells {
			x, y := m.toMap(world(float64(c.Q), float64(c.R)))
			if x < minimapPad-1 || y < minimapPad-1 || x > minimapW-minimapPad+1 || y > minimapH-minimapPad+1 {
				t.Fatalf("depth %d: %v is at (%.1f, %.1f), outside the %d×%d map", depth, c, x, y, minimapW, minimapH)
			}
		}
	}
}

// TestMinimapCentersSeen checks that what is seen sits in the map's middle
// and is not blown up past minimapMaxScale: the map tells nothing of where
// the level's edges are.
func TestMinimapCentersSeen(t *testing.T) {
	var m minimap
	m.frame(1000, 2000, 1200, 2100)
	if m.scale != minimapMaxScale {
		t.Fatalf("a small seen part is drawn %.3f to a pixel, not %.3f", m.scale, minimapMaxScale)
	}
	if x, y := m.toMap(1100, 2050); x != minimapW/2 || y != minimapH/2 {
		t.Fatalf("the seen part's middle is at (%.1f, %.1f)", x, y)
	}
}

func TestMinimapRectRightMiddle(t *testing.T) {
	var m minimap
	r := m.rect(1280, 720)
	if r.Max.X != 1280-hudPadding || r.Min.Y != (720-minimapH)/2 || r.Dx() != minimapW || r.Dy() != minimapH {
		t.Fatalf("mini-map at %v", r)
	}
}
