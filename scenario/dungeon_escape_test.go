package scenario_test

import (
	"encoding/json"
	"testing"

	"github.com/goplease-game/client/scenario"
	server "github.com/goplease-game/game-server"
	"github.com/goplease-game/game-server/api"
	"github.com/goplease-game/game-server/party"
)

// corridor is a battle in a corridor from 0:0 to 9:0: a hero at 0:0, a foe at
// 1:0, and a pack of two further on, which is off the board. The battle is
// at the hero's turn.
func corridor(t *testing.T, around scenario.Around) (*server.Session, *scenario.Scenario, *scenario.Fielded) {
	t.Helper()
	at := func(q int) server.HexCoord { return server.HexCoord{Q: q, R: 0} }
	goblin := party.Unit{Slot: 1, Name: "Goblin", Portrait: "goblin-head", AttackType: party.Melee, HP: 5, ATK: 1, MP: 4}
	hero := party.Unit{Slot: 1, Name: "Bas", Portrait: "bas", AttackType: party.Melee, HP: 20, ATK: 2, MP: 3}

	var board []server.HexCoord
	for q := -9; q <= 9; q++ {
		if q != 5 && q != 6 {
			board = append(board, at(q))
		}
	}
	around.Packs = [][]scenario.Fighter{nil, {{Unit: goblin, HP: 5, At: at(5)}, {Unit: goblin, HP: 2, At: at(6)}}}
	sc, units := scenario.Dungeon(board, nil, []scenario.Fighter{{Unit: hero, HP: 20, At: at(0)}},
		[]scenario.Fighter{{Unit: goblin, HP: 5, At: at(-1)}}, around)
	session := server.NewSessionFromSnapshot(sc.Arena())
	t.Cleanup(session.Close)
	session.Handle(sc.P1.ID, api.ReadyToPlay, nil)
	session.Handle(sc.P2.ID, api.ReadyToPlay, nil)

	return session, sc, units
}

// walk has the first hero go to q:0.
func walk(t *testing.T, session *server.Session, sc *scenario.Scenario, units *scenario.Fielded, q int) {
	t.Helper()
	to := server.HexCoord{Q: q, R: 0}
	data, err := json.Marshal(server.UnitMovedPayload{UnitID: units.Heroes[0].ID, Coord: to})
	if err != nil {
		t.Fatal(err)
	}
	session.Handle(sc.P1.ID, api.UnitMovedAction, data)
	if units.Heroes[0].PosVal() != to {
		t.Fatalf("the hero is at %v, not %v", units.Heroes[0].PosVal(), to)
	}
}

// endTurn ends the turn of whoever acts.
func endTurn(session *server.Session, sc *scenario.Scenario) {
	owner := sc.P2.ID
	if u := session.Arena.ActingUnit(); u != nil {
		owner = u.OwnerID
	}
	session.Handle(owner, api.EndTurnAction, nil)
}

// told counts the player's messages with action, taking all there are.
func told(session *server.Session, action api.Action) int {
	n := 0
	for {
		select {
		case m := <-session.P1Events:
			if m.Action == action {
				n++
			}
		default:
			return n
		}
	}
}

func TestPackJoinsWhenAHeroComesNear(t *testing.T) {
	session, sc, units := corridor(t, scenario.Around{
		Joins: func(n int, heroes []server.HexCoord) bool {
			return n == 1 && heroes[0].Distance(server.HexCoord{Q: 5, R: 0}) <= 2
		},
	})
	ar := session.Arena
	walk(t, session, sc, units, 1)
	if len(ar.UnitsQueue) != 2 || told(session, api.UnitPlacedAction) != 0 {
		t.Fatal("the pack joins from afar")
	}
	walk(t, session, sc, units, 3)
	if len(ar.UnitsQueue) != 4 || told(session, api.UnitPlacedAction) != 2 {
		t.Fatalf("%d units fight, want 4", len(ar.UnitsQueue))
	}
	if c := ar.Board.Cells[server.HexCoord{Q: 5, R: 0}]; c == nil || c.Unit != units.Packs[1][0] || !c.Unit.IsOpponent {
		t.Fatal("the foe is not on the board")
	}
	if units.Packs[1][1].CurrentHP != 2 {
		t.Fatal("the hurt foe joins unhurt")
	}

	// They have their turns in the same round.
	round := ar.CurrentRound
	endTurn(session, sc)
	endTurn(session, sc)
	if ar.ActingUnit() != units.Packs[1][0] || ar.CurrentRound != round {
		t.Fatal("the foe who joined has no turn")
	}
	endTurn(session, sc)
	endTurn(session, sc)
	if ar.ActingUnit() != units.Heroes[0] || len(ar.UnitsQueue) != 4 {
		t.Fatal("the round does not go on, or the pack joins again")
	}
}

func TestPartyGetsAwayAfterTwoTurnsUnseen(t *testing.T) {
	seen := true
	session, sc, _ := corridor(t, scenario.Around{Sees: func(_, _ server.HexCoord) bool { return seen }})
	var over *server.Result
	session.OnGameOver = func(r server.Result) { over = &r }

	for range 6 {
		endTurn(session, sc)
	}
	seen = false
	for range 3 {
		endTurn(session, sc)
	}
	if over != nil {
		t.Fatal("the party got away before everyone had two turns")
	}
	endTurn(session, sc)
	if over == nil {
		t.Fatal("two turns unseen are over, and the battle is not")
	}
}

func TestASightInMidTurnKeepsTheBattleGoing(t *testing.T) {
	seen := false
	session, sc, units := corridor(t, scenario.Around{Sees: func(_, _ server.HexCoord) bool { return seen }})
	var over *server.Result
	session.OnGameOver = func(r server.Result) { over = &r }

	endTurn(session, sc)
	endTurn(session, sc)
	seen = true
	walk(t, session, sc, units, 2)
	seen = false
	for range 3 {
		endTurn(session, sc)
	}
	if over != nil {
		t.Fatal("the sight in mid-turn did not count")
	}
	endTurn(session, sc)
	if over == nil || over.WinnerIndex != -1 || over.Reason != server.EndReasonEscape {
		t.Fatalf("the battle is over as %+v", over)
	}
	if told(session, api.EscapedAction) != 1 || session.Arena.Phase != server.GameOverPhase {
		t.Fatal("the player is not told")
	}
}
