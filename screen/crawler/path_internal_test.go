package crawler

import (
	"math"
	"testing"
)

func TestPathGlow(t *testing.T) {
	const n = 6
	for i := 1; i < n; i++ {
		if pathGlow(i, n, 0) <= pathGlow(i-1, n, 0) {
			t.Errorf("dot %d is no brighter than the one before it", i)
		}
	}
	if first, last := pathGlow(0, n, 0), pathGlow(n-1, n, 0); first > 0.2 || last != 1 || pathGlow(0, 1, 0.5) != 1 {
		t.Errorf("the path goes from %v to %v", first, last)
	}
	// Nothing jumps as a step ends and its dot goes.
	for i := 1; i < n; i++ {
		if was, is := pathGlow(i, n, 0.9999), pathGlow(i-1, n-1, 0); math.Abs(was-is) > 0.01 {
			t.Errorf("dot %d goes from %v to %v", i, was, is)
		}
	}
}
