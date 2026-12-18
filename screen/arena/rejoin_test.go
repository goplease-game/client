package arena_test

import (
	"testing"

	"github.com/goplease-game/client/ds"
	"github.com/goplease-game/client/screen/arena"
)

// Rejoining during placement: a deploy cell the player's unit already
// stands on is taken, so dragging the next unit neither clears it nor
// drops onto it.
func TestRejoinedDeployCellIsTaken(t *testing.T) {
	taken := ds.HexCoord{Q: -3, R: 1}
	free := ds.HexCoord{Q: -3, R: 2}

	board := ds.Board{Cells: ds.BoardCells{
		taken: {IsSafeZone: true, Unit: &ds.Unit{ID: "u1", OwnerID: "me", Name: "Bas", Pos: taken}},
		free:  {IsSafeZone: true},
	}}
	coords := []ds.HexCoord{taken, free}

	if !arena.DeployCellTaken(board, coords, taken) {
		t.Error("the deploy cell under the player's unit is free")
	}
	if arena.DeployCellTaken(board, coords, free) {
		t.Error("an empty deploy cell is taken")
	}
}

// A unit teleporting off a deploy cell (Shadow Step) frees it: the next
// placement must not paint it in the unit's color as if it still stood
// there. A deploy cell it lands on is taken.
func TestTeleportMovesDeployCell(t *testing.T) {
	from := ds.HexCoord{Q: -3, R: 3}
	onDeploy := ds.HexCoord{Q: -3, R: 2}
	offDeploy := ds.HexCoord{Q: 0, R: 1}

	newBoard := func() ds.Board {
		return ds.Board{Cells: ds.BoardCells{
			from:      {IsSafeZone: true, Unit: &ds.Unit{ID: "u1", OwnerID: "me", Name: "Silver", Pos: from}},
			onDeploy:  {IsSafeZone: true},
			offDeploy: {},
		}}
	}
	coords := []ds.HexCoord{from, onDeploy}

	taken := arena.DeployCellsAfterTeleport(newBoard(), coords, from, offDeploy)
	if taken[from] {
		t.Error("the deploy cell the unit teleported off is still taken")
	}

	taken = arena.DeployCellsAfterTeleport(newBoard(), coords, from, onDeploy)
	if taken[from] {
		t.Error("the deploy cell the unit teleported off is still taken")
	}
	if !taken[onDeploy] {
		t.Error("the deploy cell the unit teleported onto is free")
	}
}

// An endless enemy enters the board on a deploy cell where the player's
// hero once stood. Once a dragged unit's deploy highlight is cleared, the
// cell must take the enemy's color, not the hero's from before.
func TestDeployCellTakesEnemyColor(t *testing.T) {
	at := ds.HexCoord{Q: 1, R: -4}
	board := ds.Board{Cells: ds.BoardCells{at: {IsSafeZone: true}}}

	hero := &ds.Unit{ID: "hero", OwnerID: "me", Pos: at}
	if got := arena.DeployCellColor(board, at, hero); got != arena.FriendlyCellColor {
		t.Errorf("hero's cell: got %v, want the friendly color", got)
	}

	enemy := &ds.Unit{ID: "enemy", OwnerID: "bot", Pos: at, IsOpponent: true}
	if got := arena.DeployCellColor(board, at, enemy); got != arena.EnemyCellColor {
		t.Errorf("enemy's cell: got %v, want the enemy color", got)
	}

	if !arena.DeployCellTaken(board, []ds.HexCoord{at}, at) {
		t.Error("a hero could be dropped onto the enemy's deploy cell")
	}
}
