package scenario

import "github.com/goplease-game/game-server/party"

// BasWithFriends is the scenario featuring Bas alongside friendly units.
const BasWithFriends ID = "bas_with_friends"

// init registers the "Bas with friends" scenario in the global Scenarios map.
func init() {
	addScenario(BasWithFriends, basWithFriends)
}

// basWithFriends builds and returns a scenario where Player 1 starts with
// a full squad on the board, game over conditions are disabled, and Player 2 has no units.
func basWithFriends(p1 party.Party) *Scenario {
	s := NewSimpleScenario(p1)
	s.Title = "Bas with friends"
	s.Description = "Your whole party on the board, no enemies and no game over: try moves and abilities freely."
	s.DisableGameOver = true

	s.placeUnitAt(s.P1, BasID, 0, 0)
	s.placeUnitAt(s.P1, GritID, 0, -1)
	s.placeUnitAt(s.P1, FletchID, 1, -1)
	s.placeUnitAt(s.P1, SilverID, -1, 0)
	s.placeUnitAt(s.P1, MistID, -1, 1)
	s.placeUnitAt(s.P1, JulyID, 0, 1)

	s.P2.Units = nil
	s.DisableBot = true

	return s
}
