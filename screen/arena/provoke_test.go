package arena_test

import (
	"testing"

	"github.com/goplease-game/client/ds"
	"github.com/goplease-game/client/screen/arena"
	"github.com/goplease-game/game-server/ability"
	"github.com/goplease-game/game-server/ability/status"
)

// A provoked unit aims its direct damage at the provoker only while the
// provoker lives, as the server checks it. Once the provoker dies or is
// gone, any enemy is a target again.
func TestProvokedTargetsFollowProvoker(t *testing.T) {
	rooAt := ds.HexCoord{Q: 0, R: 0}
	basAt := ds.HexCoord{Q: 0, R: 1}
	mistAt := ds.HexCoord{Q: 0, R: 2}

	type provoker int
	const (
		alive provoker = iota
		dead
		gone
	)

	setup := func(p provoker) (ds.Board, []*ds.Unit) {
		roo := &ds.Unit{ID: "roo", OwnerID: "me", Name: "Roo", Pos: rooAt}
		roo.AddStatus(status.Value{
			Status: status.ByType(status.Provoked),
			Meta:   map[string]any{"provoker": "bas"},
		})
		bas := &ds.Unit{ID: "bas", OwnerID: "foe", Name: "Bas", Pos: basAt}
		mist := &ds.Unit{ID: "mist", OwnerID: "foe", Name: "Mist", Pos: mistAt}

		cells := ds.BoardCells{
			rooAt:  {Unit: roo},
			basAt:  {},
			mistAt: {Unit: mist},
		}
		queue := []*ds.Unit{roo, mist}

		switch p {
		case alive:
			cells[basAt].Unit = bas
			queue = append(queue, bas)
		case dead:
			bas.IsDead = true
			cells[basAt].Unit = bas
		case gone:
		}

		return ds.Board{Cells: cells}, queue
	}

	cases := []struct {
		name     string
		provoker provoker
		ability  ability.ID
		want     bool
	}{
		{"provoker alive, shot at another enemy", alive, ability.BasicRangeAttack, false},
		{"provoker alive, mark on another enemy", alive, ability.HuntersMark, true},
		{"provoker dead, shot at another enemy", dead, ability.BasicRangeAttack, true},
		{"provoker gone, shot at another enemy", gone, ability.BasicRangeAttack, true},
	}
	for _, c := range cases {
		board, queue := setup(c.provoker)
		if got := arena.CanTarget(board, queue, "roo", c.ability, mistAt); got != c.want {
			t.Errorf("%s: can target = %v, want %v", c.name, got, c.want)
		}
	}

	board, queue := setup(alive)
	if !arena.CanTarget(board, queue, "roo", ability.BasicRangeAttack, basAt) {
		t.Error("a provoked unit cannot shoot its living provoker")
	}
}
