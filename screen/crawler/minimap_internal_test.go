package crawler

import (
	"testing"

	dungeon "github.com/goplease-game/client/crawler"
)

func TestMinimapFitsLevel(t *testing.T) {
	for depth := 1; depth <= dungeon.MaxDepth; depth++ {
		l := dungeon.Generate(7, depth)
		cells := levelCells(l)
		var m minimap
		m.fit(l, cells)

		if m.w > minimapMaxW || m.h > minimapMaxH {
			t.Fatalf("depth %d: mini-map is %d×%d, more than %d×%d", depth, m.w, m.h, minimapMaxW, minimapMaxH)
		}
		// The map fills its box one way or the other.
		if m.w < minimapMaxW-2 && m.h < minimapMaxH-2 {
			t.Fatalf("depth %d: mini-map is only %d×%d", depth, m.w, m.h)
		}
		for _, c := range cells {
			x, y := m.toMap(world(float64(c.Q), float64(c.R)))
			if x < minimapPad || y < minimapPad || x > float64(m.w-minimapPad) || y > float64(m.h-minimapPad) {
				t.Fatalf("depth %d: %v is at (%.1f, %.1f), outside the %d×%d map", depth, c, x, y, m.w, m.h)
			}
		}
	}
}

func TestMinimapRectRightMiddle(t *testing.T) {
	m := minimap{w: 200, h: 150}
	r := m.rect(1280, 720)
	if r.Max.X != 1280-hudPadding || r.Min.Y != (720-150)/2 || r.Dx() != 200 || r.Dy() != 150 {
		t.Fatalf("mini-map at %v", r)
	}
}
