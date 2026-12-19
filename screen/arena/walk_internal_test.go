package arena

import (
	"image"
	"testing"
)

// A walking unit passes through the cells of its path and takes longer the
// longer it is.
func TestWalkFollowsPath(t *testing.T) {
	path := []image.Point{{X: 0, Y: 0}, {X: 100, Y: 0}, {X: 100, Y: 100}, {X: 0, Y: 100}, {X: 0, Y: 200}}
	a := &unitMoveAnim{fromPx: path[0], toPx: path[4], pathPx: path}

	if got, want := a.duration(), 4*walkStepFrames; got != want {
		t.Errorf("duration = %d, want %d", got, want)
	}

	at := func(tick int) image.Point {
		a.tick = tick
		x, y := a.currentCentre()
		return image.Pt(int(x), int(y))
	}
	if got := at(0); got != path[0] {
		t.Errorf("starts at %v, want %v", got, path[0])
	}
	if got := at(a.duration() / 2); got != path[2] {
		t.Errorf("halfway at %v, want %v", got, path[2])
	}
	if got := at(a.duration() + 1); got != path[4] {
		t.Errorf("ends at %v, want %v", got, path[4])
	}
}
