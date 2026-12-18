package game

import "testing"

func TestWindowTrackerSavesOnceSettled(t *testing.T) {
	start := windowState{width: 1000, height: 750}
	tr := &windowTracker{last: start}

	for range 100 {
		if tr.step(start) {
			t.Fatal("saved a window that never changed")
		}
	}

	// Dragging the edge: a new size every tick saves nothing.
	for i := range 50 {
		if tr.step(windowState{width: 1000 + i, height: 750}) {
			t.Fatalf("saved while still resizing, tick %d", i)
		}
	}

	resized := windowState{width: 1200, height: 800}
	saves := 0
	for i := range windowSaveDelay * 3 {
		if tr.step(resized) {
			saves++
			if i != windowSaveDelay {
				t.Errorf("saved on tick %d, want %d", i, windowSaveDelay)
			}
		}
	}
	if saves != 1 {
		t.Errorf("saved %d times, want once", saves)
	}

	maximized := resized
	maximized.maximized = true
	saves = 0
	for range windowSaveDelay * 2 {
		if tr.step(maximized) {
			saves++
		}
	}
	if saves != 1 {
		t.Errorf("maximizing saved %d times, want once", saves)
	}
}
