package screen_test

import (
	"testing"

	"github.com/goplease-game/client/ds"
	"github.com/goplease-game/client/screen"
)

// Rejoining a match in play: the units already deployed are marked by
// owner, on the board and in the turn queue.
func TestOnlineSnapshotMarksOpponentUnits(t *testing.T) {
	mine := &ds.Unit{ID: "u1", OwnerID: "me"}
	theirs := &ds.Unit{ID: "u2", OwnerID: "them"}
	mineQ := &ds.Unit{ID: "u1", OwnerID: "me"}
	theirsQ := &ds.Unit{ID: "u2", OwnerID: "them"}

	snap := screen.OnlineSnapshot(ds.NewGamePayload{
		Player: &ds.Player{ID: "me"},
		Board: ds.Board{Cells: ds.BoardCells{
			{Q: -3, R: 1}: {Unit: mine},
			{Q: 3, R: -2}: {Unit: theirs},
			{Q: 0, R: 0}:  {},
		}},
		Queue: []*ds.Unit{mineQ, theirsQ},
	})

	if mine.IsOpponent || mineQ.IsOpponent {
		t.Error("the player's own unit is marked as the opponent's")
	}
	if !theirs.IsOpponent || !theirsQ.IsOpponent {
		t.Error("the opponent's unit is not marked as theirs")
	}
	if len(snap.UnitsQueue) != 2 {
		t.Errorf("queue has %d units, want 2", len(snap.UnitsQueue))
	}
}
