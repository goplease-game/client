package scenario

import "github.com/goplease-game/game-server/party"

// Graveyard is the scenario with corpses of both sides on the board.
const Graveyard ID = "graveyard"

// init registers the "Graveyard" scenario in the global Scenarios map.
func init() {
	addScenario(Graveyard, graveyard)
}

// graveyard builds a scenario where each side has three corpses (3, 2 and 1 HP
// at the start of round 1) and three living units with 1 HP each.
func graveyard(p1 party.Party) *Scenario {
	s := NewSimpleScenario(p1)
	s.Title = "Graveyard"
	s.Description = "Test corpses mechanics"

	// Player 1 (top)
	for _, u := range []struct{ id, q, r int }{
		{BasID, 0, -2},
		{GritID, 1, -1},
		{SilverID, -1, -1},
	} {
		s.placeUnitAt(s.P1, u.id, u.q, u.r).CurrentHP = 1
	}
	s.placeCorpseAt(s.P1, FletchID, 0, 0, 3)
	s.placeCorpseAt(s.P1, JulyID, 2, -1, 2)
	s.placeCorpseAt(s.P1, MistID, -2, 0, 1)

	// Player 2 (bottom)
	for _, u := range []struct{ id, q, r int }{
		{FletchID, 0, 3},
		{MistID, -1, 2},
		{JulyID, 1, 2},
	} {
		s.placeEnemyAt(s.P2, u.id, u.q, u.r).CurrentHP = 1
	}
	s.placeCorpseAt(s.P2, GritID, 0, 1, 3)
	s.placeCorpseAt(s.P2, SilverID, 1, 0, 2)
	s.placeCorpseAt(s.P2, BasID, -1, 1, 1)

	s.P1.Units = nil
	s.P2.Units = nil

	return s
}
