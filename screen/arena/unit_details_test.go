package arena_test

import (
	"testing"

	"github.com/goplease-game/client/ds"
	"github.com/goplease-game/client/screen/arena"
)

func TestIsDetailsTarget(t *testing.T) {
	tests := []struct {
		name string
		u    *ds.Unit
		want bool
	}{
		{"no unit", nil, false},
		{"active unit", &ds.Unit{ID: "a"}, false},
		{"other own unit", &ds.Unit{ID: "b"}, true},
		{"enemy unit", &ds.Unit{ID: "c", IsOpponent: true}, true},
	}
	for _, tt := range tests {
		if got := arena.IsDetailsTarget("a", tt.u); got != tt.want {
			t.Errorf("%s: isDetailsTarget = %v, want %v", tt.name, got, tt.want)
		}
	}
}
