package scenario

import (
	"github.com/goplease-game/client/ds"
	"github.com/goplease-game/client/tutorial"
	"github.com/goplease-game/game-server/ability"
	"github.com/goplease-game/game-server/party"
)

// BoxedIn is the Fireball + Undying Will puzzle. Bas, barely standing,
// is ringed by goblins, with an archer further off. Cinder brings
// Fireball, which burns everyone in the blast, Bas included; Bas brings
// Undying Will.
const BoxedIn ID = "boxed_in"

func init() {
	addScenario(BoxedIn, boxedIn)
}

// boxedIn builds the puzzle. It fields heroes of its own, not the
// player's party. They act in the order Cinder, Bas; then the goblins,
// then the archer.
func boxedIn(party.Party) *Scenario {
	s := NewSimpleScenario(party.Party{})
	s.Title = boxedInIntro.Name
	s.Description = "Bas is surrounded, and Cinder only knows one spell."
	s.P2.Units = nil // the bot's default party: the scenario brings its own
	s.OwnHeroes = true
	s.LoseOnFirstDeath = true
	s.DisablePhantomAP = true
	s.HideGameLog = true
	s.HideInfoPanel = true
	s.HideRoundBanner = true
	s.EndScreen = &ds.EndScreen{
		VictoryText: "Bas would like a word with Cinder.",
		ShowUnits:   true,
	}
	s.Tutorial = boxedInIntro

	s.placeNewAt(s.P1, party.Unit{
		Slot: 1, Name: "Cinder", Portrait: "ceremonial-mask",
		Description: "Solves every problem with fire. So far it has worked.",
		AttackType:  party.Ranged, AttackStyle: party.Magic,
		HP: 10, ATK: 6, MP: 2,
		Abilities: map[party.Slot]ability.ID{party.Active1: ability.Fireball},
	}, -3, 2)
	bas := s.placeNewAt(s.P1, party.Unit{
		Slot: 2, Name: "Bas", Portrait: "bas",
		Description: "That guy in the hood who never lets you down.",
		AttackType:  party.Melee, AttackStyle: party.Physical,
		HP: 10, ATK: 3, MP: 3,
		Abilities: map[party.Slot]ability.ID{party.Passive: ability.UndyingWill},
	}, 0, 0)

	bas.CurrentHP = 2

	// Goblins on every side of Bas; the archer out of everyone's reach.
	for i, at := range []struct{ q, r int }{{1, 0}, {1, -1}, {0, -1}, {0, 1}, {-1, 0}, {-1, 1}} {
		s.placeNewAt(s.P2, party.Unit{
			Slot: i + 1, Name: "Goblin", Portrait: "goblin-head",
			AttackType: party.Melee, AttackStyle: party.Physical,
			HP: 3, ATK: 4, MP: 3,
		}, at.q, at.r)
	}
	s.placeNewAt(s.P2, party.Unit{
		Slot: 7, Name: "Archer", Portrait: "one-eyed",
		AttackType: party.Ranged, AttackStyle: party.Physical,
		HP: 4, ATK: 3, MP: 2,
	}, 3, 0)
	s.placeNewAt(s.P2, party.Unit{
		Slot: 8, Name: "Archer", Portrait: "one-eyed",
		AttackType: party.Ranged, AttackStyle: party.Physical,
		HP: 4, ATK: 3, MP: 2,
	}, -3, 0)

	return s
}

// boxedInIntro states the goal and the danger, without a hint of the
// way.
var boxedInIntro = tutorial.Chapter{
	ID:       string(BoxedIn),
	Name:     "Boxed In",
	Briefing: true,
	Objectives: []tutorial.Objective{
		{Text: "Kill all enemies"},
		{Text: "All of your party must survive", FailedBy: tutorial.LossHeroDied},
	},
	Steps: []tutorial.Step{
		{
			Message:    "Goblins on every side, and Bas has almost nothing left. One more round of this and Bas is done.",
			ButtonText: "Next",
			Anchor:     tutorial.AnchorBottomCenter,
		},
	},
}
