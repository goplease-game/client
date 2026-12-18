package screen

import "github.com/goplease-game/client/ds"

// onlineSnapshot builds the arena's starting state from the server's
// new_game: at the start of an online match, or where it stands when the
// player rejoins it.
func onlineSnapshot(data ds.NewGamePayload) ds.GameSnapshot {
	markOpponentUnits(data)

	return ds.GameSnapshot{
		ArenaID:                    data.ArenaID,
		Board:                      data.Board,
		UnitsQueue:                 data.Queue,
		Player:                     *data.Player,
		OpponentName:               data.Opponent,
		OpponentIsBot:              data.OpponentIsBot,
		ActiveUnitID:               data.ActiveUnitID,
		Round:                      max(data.Round, 1),
		TurnTimeSeconds:            data.TurnTimeSeconds,
		MaxPhantomAPPerUnitPerTurn: data.MaxPhantomAPPerUnitPerTurn,
		RejoinToken:                data.RejoinToken,
		Endless:                    data.Endless,
	}
}

// markOpponentUnits flags the units already in play that the opponent
// owns, as the server only says who owns each unit. Units are in play when
// the player rejoins a match.
func markOpponentUnits(data ds.NewGamePayload) {
	me := data.Player.ID
	for _, cell := range data.Board.Cells {
		if cell != nil && cell.Unit != nil {
			cell.Unit.IsOpponent = cell.Unit.OwnerID != me
		}
	}
	for _, u := range data.Queue {
		if u != nil {
			u.IsOpponent = u.OwnerID != me
		}
	}
}
