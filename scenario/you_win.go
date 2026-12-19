package scenario

import "github.com/goplease-game/game-server/party"

// YouWin ...
const YouWin ID = "you_win"

func init() {
	addScenario(YouWin, youWinScenario)
}

func youWinScenario(p1 party.Party) *Scenario {
	s := NewSimpleScenario(p1)
	s.Title = "You win"
	s.Description = "Your whole party against Silver on 1 HP: a quick way to the victory screen."

	s.placeUnitAt(s.P1, BasID, 0, 0)
	s.placeUnitAt(s.P1, GritID, 0, -1)
	s.placeUnitAt(s.P1, FletchID, 1, -1)
	s.placeUnitAt(s.P1, SilverID, -1, 0)
	s.placeUnitAt(s.P1, MistID, -1, 1)
	s.placeUnitAt(s.P1, JulyID, 0, 1)

	silver := s.placeEnemyAt(s.P2, SilverID, 0, 3)
	silver.CurrentHP = 1

	s.P2.Units = nil

	return s
}
