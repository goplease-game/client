package crawler

import (
	"testing"

	dungeon "github.com/goplease-game/client/crawler"
)

func TestNamesOfThoseWhoHaveTheSkill(t *testing.T) {
	s := &Screen{heroes: []Hero{adventurer("July", 0), adventurer("Bas", 0), adventurer("Mist", 0)}}
	for want, heroes := range map[string][]int{
		"July has this skill too":                {0},
		"July and Bas have this skill too":       {0, 1},
		"July, Bas and Mist have this skill too": {0, 1, 2},
	} {
		if got := s.haveToo(heroes); got != want {
			t.Errorf("%q, want %q", got, want)
		}
	}
	if s.tellClash(nil) != nil {
		t.Error("told of nobody")
	}
	if !dungeon.LearnsWith(1) || dungeon.LearnsWith(2) {
		t.Error("the card says otherwise than it is")
	}
}
