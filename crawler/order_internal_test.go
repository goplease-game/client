package crawler

import (
	"testing"

	"github.com/goplease-game/game-server/ability"
)

func TestHeroMovesWithAllTheyHave(t *testing.T) {
	for _, tc := range []struct {
		i, to int
		want  []int
	}{
		{0, 2, []int{1, 2, 0}},
		{2, 0, []int{2, 0, 1}},
		{0, 1, []int{1, 0, 2}},
	} {
		r := NewRun(1, 3)
		cells := make([]walker, 3)
		for i := range 3 {
			r.SetStats(i, 10+i, i, 3)
			r.hidden[i] = i
			r.order[i] = make([]ability.ID, i)
			r.skills[i] = skillBook{{Level: i}}
			cells[i] = r.heroes[i]
		}
		r.Give(0, ItemGladius)
		if !r.MoveHero(tc.i, tc.to) {
			t.Fatalf("hero %d does not move to %d", tc.i, tc.to)
		}
		for i, was := range tc.want {
			if r.stats[i].MaxHP != 10+was || r.hidden[i] != was || r.skills[i][0].Level != was || len(r.order[i]) != was ||
				r.heroes[i].cell != cells[was].cell || (r.gear[i] != Equipment{}) != (was == 0) {
				t.Errorf("%d to %d: in place %d is not all of hero %d", tc.i, tc.to, i, was)
			}
		}
	}

	r := NewRun(1, 2)
	for _, m := range [][2]int{{0, 0}, {-1, 0}, {0, 2}, {2, 0}} {
		if r.MoveHero(m[0], m[1]) {
			t.Errorf("hero %d moves to %d of 2", m[0], m[1])
		}
	}
	r.fighting = true
	if r.MoveHero(0, 1) {
		t.Error("the order changes in a battle")
	}
}
