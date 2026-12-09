package screen_test

import (
	"image/color"
	"testing"

	"github.com/goplease-game/client/screen"
)

// A fading menu description keeps its color and scales only its opacity.
func TestWithAlpha(t *testing.T) {
	c := color.NRGBA{R: 10, G: 20, B: 30, A: 200}
	for _, tc := range []struct {
		a    float64
		want uint8
	}{{0, 0}, {0.5, 100}, {1, 200}} {
		got := screen.WithAlpha(c, tc.a)
		if got.A != tc.want || got.R != 10 || got.G != 20 || got.B != 30 {
			t.Errorf("WithAlpha(%v, %v) = %v, want alpha %d, same color", c, tc.a, got, tc.want)
		}
	}
}
