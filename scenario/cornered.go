package scenario

import (
	"github.com/goplease-game/client/ds"
	"github.com/goplease-game/client/tutorial"
	"github.com/goplease-game/game-server/ability"
	"github.com/goplease-game/game-server/party"
)

// Cornered is the Provoke + Cover Fire puzzle. Fletch, one hit from
// death, is backed into a corner with Bas beside her, and a goblin pack
// comes for her. Bas brings Provoke, Fletch brings Cover Fire.
const Cornered ID = "cornered"

func init() {
	addScenario(Cornered, cornered)
}

// cornered builds the puzzle. It fields heroes of its own, not the
// player's party. They act in the order Bas, Fletch; then the goblins.
func cornered(party.Party) *Scenario {
	s := NewSimpleScenario(party.Party{})
	s.Title = corneredIntro.Name
	s.Description = "Six goblins, one corner, and Fletch in it."
	s.P2.Units = nil // the bot's default party: the scenario brings its own
	s.OwnHeroes = true
	s.LoseOnFirstDeath = true
	s.DisablePhantomAP = true
	s.HideGameLog = true
	s.HideInfoPanel = true
	s.HideRoundBanner = true
	s.EndScreen = &ds.EndScreen{
		VictoryText: "Not a scratch on Fletch. Well, not a new one.",
		ShowUnits:   true,
	}
	s.Tutorial = corneredIntro

	s.placeNewAt(s.P1, party.Unit{
		Slot: 1, Name: "Bas", Portrait: "bas",
		Description: "That guy in the hood who never lets you down.",
		AttackType:  party.Melee, AttackStyle: party.Physical,
		HP: 10, ATK: 3, MP: 3,
		Abilities: map[party.Slot]ability.ID{party.Active1: ability.Provoke},
	}, -3, 3)
	fletch := s.placeNewAt(s.P1, party.Unit{
		Slot: 2, Name: "Fletch", Portrait: "fletch",
		Description: "Picks off the scary ones from three rooftops away.",
		AttackType:  party.Ranged, AttackStyle: party.Physical,
		HP: 10, ATK: 2, MP: 2,
		Abilities: map[party.Slot]ability.ID{party.Passive: ability.CoverFire},
	}, -4, 4)

	fletch.CurrentHP = 2

	// The pack, across the board from the corner.
	for i, at := range []struct{ q, r int }{{2, -2}, {1, -1}, {2, -1}, {3, -2}, {1, -2}, {3, -1}} {
		s.placeNewAt(s.P2, party.Unit{
			Slot: i + 1, Name: "Goblin", Portrait: "goblin-head",
			AttackType: party.Melee, AttackStyle: party.Physical,
			HP: 3, ATK: 3, MP: 3,
		}, at.q, at.r)
	}

	return s
}

// corneredIntro states the goal and the danger, without a hint of the
// way.
var corneredIntro = tutorial.Chapter{
	ID:       string(Cornered),
	Name:     "Cornered",
	Briefing: true,
	Objectives: []tutorial.Objective{
		{Text: "Kill all enemies"},
		{Text: "All of your party must survive", FailedBy: tutorial.LossHeroDied},
	},
	Steps: []tutorial.Step{
		{
			Message:    "Fletch has nowhere left to run, and the whole pack is heading her way.",
			ButtonText: "Next",
			Anchor:     tutorial.AnchorBottomCenter,
		},
	},
}
