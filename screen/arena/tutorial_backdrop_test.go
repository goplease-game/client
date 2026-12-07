package arena_test

import (
	"image"
	"testing"

	"github.com/goplease-game/client/screen/arena"
)

func TestDimRects(t *testing.T) {
	bounds := image.Rect(0, 0, 800, 600)

	if got := arena.DimRects(bounds, image.Rectangle{}); len(got) != 1 || got[0] != bounds {
		t.Fatalf("no hole: got %v, want the whole screen", got)
	}

	hole := image.Rect(100, 200, 300, 260)
	rects := arena.DimRects(bounds, hole)

	// Every pixel is dimmed exactly once, except the hole's, which are not.
	area := 0
	for i, r := range rects {
		if r.Overlaps(hole) {
			t.Errorf("rect %v overlaps the hole", r)
		}
		for _, o := range rects[i+1:] {
			if r.Overlaps(o) {
				t.Errorf("rects %v and %v overlap", r, o)
			}
		}
		area += r.Dx() * r.Dy()
	}
	if want := bounds.Dx()*bounds.Dy() - hole.Dx()*hole.Dy(); area != want {
		t.Errorf("dimmed area = %d, want %d", area, want)
	}

	// A hole against the screen edge leaves no empty strips.
	for _, r := range arena.DimRects(bounds, image.Rect(0, 0, 800, 100)) {
		if r.Empty() {
			t.Errorf("empty rect %v", r)
		}
	}
}
