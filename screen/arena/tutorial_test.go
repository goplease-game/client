package arena_test

import (
	"testing"

	"github.com/goplease-game/client/config"
	"github.com/goplease-game/client/screen/arena"
	"github.com/hajimehoshi/ebiten/v2"
)

func TestExpandTutorialKeys(t *testing.T) {
	move := ebiten.KeyM
	endTurn := ebiten.KeySpace
	kb := &config.Keybindings{Move: &move, EndTurn: &endTurn}

	tests := []struct {
		name string
		msg  string
		kb   *config.Keybindings
		want string
	}{
		{"no placeholders", "Plain text.", kb, "Plain text."},
		{"move", "Press {key:move} to move.", kb, "Press [M] to move."},
		{"end turn", "Press {key:end_turn}.", kb, "Press [Space]."},
		{"both", "{key:move} then {key:end_turn}", kb, "[M] then [Space]"},
		{"unbound", "Press {key:move}.", &config.Keybindings{}, "Press [None]."},
		{"keeps pic tags", "Look [@pic:a.png;1x1] {key:move}", kb, "Look [@pic:a.png;1x1] [M]"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := arena.ExpandTutorialKeys(tt.msg, tt.kb); got != tt.want {
				t.Errorf("expandTutorialKeys(%q) = %q, want %q", tt.msg, got, tt.want)
			}
		})
	}
}
