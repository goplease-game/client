package scenario

import (
	"github.com/goplease-game/client/ds"
	"github.com/goplease-game/client/tutorial"
	"github.com/goplease-game/game-server/ability"
	"github.com/goplease-game/game-server/party"
)

// RockAndAHardPlace is the Push & Pull puzzle. Gaff and Grit, both hurt,
// face a brute far too tough for a straight fight and an archer shooting
// from afar. Gaff brings the Grappling Hook, Grit brings Power Push.
const RockAndAHardPlace ID = "rock_and_a_hard_place"

func init() {
	addScenario(RockAndAHardPlace, rockAndAHardPlace)
}

// rockAndAHardPlace builds the puzzle. It fields heroes of its own, not the
// player's party. They act in the order Gaff, Grit.
func rockAndAHardPlace(party.Party) *Scenario {
	s := NewSimpleScenario(party.Party{})
	s.Title = rockAndAHardPlaceIntro.Name
	s.Description = "The brute is too big for a fair fight. So don't fight fair."
	s.P2.Units = nil // the bot's default party: the scenario brings its own
	s.OwnHeroes = true
	s.LoseOnFirstDeath = true
	s.DisablePhantomAP = true
	s.HideGameLog = true
	s.HideInfoPanel = true
	s.EndScreen = &ds.EndScreen{
		VictoryText: "Caught between a rock and a hard place.",
		ShowUnits:   true,
	}
	s.Tutorial = rockAndAHardPlaceIntro

	// Heroes, placed in turn order: both wounded, both next to the brute.
	gaff := s.placeNewAt(s.P1, party.Unit{
		Slot: 1, Name: "Gaff", Portrait: "eyepatch",
		Description: "Never met a problem a good hook couldn't drag closer.",
		AttackType:  party.Ranged, AttackStyle: party.Physical,
		HP: 10, ATK: 3, MP: 2,
		Abilities: map[party.Slot]ability.ID{party.Active1: ability.GrapplingHook},
	}, -1, 1)
	grit := s.placeNewAt(s.P1, party.Unit{
		Slot: 2, Name: "Grit", Portrait: "grit",
		Description: "Shows up to every fight already swinging and somehow that counts as a strategy.",
		AttackType:  party.Melee, AttackStyle: party.Physical,
		HP: 10, ATK: 3, MP: 3,
		Abilities: map[party.Slot]ability.ID{party.Active1: ability.PowerPush},
	}, -1, 0)

	gaff.CurrentHP = 4
	grit.CurrentHP = 7

	// One blow from the brute kills Gaff, two kill Grit; the archer stands
	// out of reach.
	s.placeNewAt(s.P2, party.Unit{
		Slot: 1, Name: "Brute", Portrait: "horned-helm",
		AttackType: party.Melee, AttackStyle: party.Physical,
		HP: 18, ATK: 6, MP: 3,
	}, 0, 0)
	s.placeNewAt(s.P2, party.Unit{
		Slot: 2, Name: "Archer", Portrait: "one-eyed",
		AttackType: party.Ranged, AttackStyle: party.Physical,
		HP: 4, ATK: 3, MP: 2,
	}, 3, -2)

	return s
}

// rockAndAHardPlaceIntro states the goal and the danger, without a hint of
// the way.
var rockAndAHardPlaceIntro = tutorial.Chapter{
	ID:       string(RockAndAHardPlace),
	Name:     "A Rock and a Hard Place",
	Briefing: true,
	Objectives: []tutorial.Objective{
		{Text: "Kill all enemies"},
		{Text: "All of your party must survive", FailedBy: tutorial.LossHeroDied},
	},
	Steps: []tutorial.Step{
		{
			Message:    "Gaff and Grit are already hurt. One hit from the brute kills Gaff, and it is too strong to beat in a straight fight.",
			ButtonText: "Next",
			Anchor:     tutorial.AnchorBottomCenter,
		},
	},
}
