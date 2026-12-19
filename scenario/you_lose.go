package scenario

import "github.com/goplease-game/game-server/party"

// YouLose ...
const YouLose ID = "you_lose"

func init() {
	addScenario(YouLose, youLoseScenario)
}

func youLoseScenario(p1 party.Party) *Scenario {
	s := NewSimpleScenario(p1)
	s.Title = "You lose"
	s.Description = "Grit on 1 HP against four enemies: a quick way to the defeat screen."

	grit := s.placeUnitAt(s.P1, GritID, 0, -1)
	grit.CurrentHP = 1

	// enemy
	s.placeEnemyAt(s.P2, SilverID, 0, 0)
	s.placeEnemyAt(s.P2, FletchID, 1, 1)
	s.placeEnemyAt(s.P2, GritID, -1, 0)
	s.placeEnemyAt(s.P2, MistID, -2, 0)

	s.P1.Units = nil
	s.P2.Units = nil

	return s
}
