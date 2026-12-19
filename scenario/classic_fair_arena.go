package scenario

import (
	"github.com/goplease-game/game-server/party"
	"github.com/goplease-game/client/tutorial"
)

// ClassicFairArena is the standard fair arena scenario.
const ClassicFairArena ID = "classic_fair_arena"

// init registers the classic fair arena scenario in the global Scenarios map.
func init() {
	addScenario(ClassicFairArena, classicFairArena)
}

// classicFairArena builds and returns a simple scenario configured
// with the basic tutorial chapter.
func classicFairArena(p1 party.Party) *Scenario {
	s := NewSimpleScenario(p1)
	s.Title = "Classic Fair Arena"
	s.Description = "A regular match against the bot, with the basics tutorial: what Practice plays."
	s.Tutorial = tutorial.Basics

	return s
}
