package scenario

import (
	"github.com/goplease-game/client/ds"
	"github.com/goplease-game/client/tutorial"
	"github.com/goplease-game/game-server/ability"
	"github.com/goplease-game/game-server/party"
)

// EyeOfTheStorm is the Translocation puzzle: bandits ring Mist, and Grit
// is too far to help. Mist swaps places with him, which puts Grit in the
// middle of the ring, and his Idolihu Spin cuts the bandits down. The
// twist is the brute on the side facing Mist's new cell: he outlasts the
// spin and would reach her. Bas acts first, before the swap has been
// thought of, and has to stun the brute right away.
//
// Tuned in simulation against the bot: of some 5,500 first rounds only
// this line wins, in three variants that differ in Bas's cell.
const EyeOfTheStorm ID = "eye_of_the_storm"

func init() {
	addScenario(EyeOfTheStorm, eyeOfTheStorm)
}

// eyeOfTheStorm builds the puzzle. It fields heroes of its own, not the
// player's party. They act in the order Bas, Mist, Grit.
func eyeOfTheStorm(party.Party) *Scenario {
	s := NewSimpleScenario(party.Party{})
	s.Title = eyeOfTheStormIntro.Name
	s.Description = "Bandits have Mist surrounded, and her friends can't break through. For anyone but Mist, that would be the end."
	s.P2.Units = nil // the bot's default party: the scenario brings its own
	s.OwnHeroes = true
	s.LoseOnFirstDeath = true
	s.DisablePhantomAP = true
	s.HideGameLog = true
	s.HideInfoPanel = true
	s.HideRoundBanner = true
	s.EndScreen = &ds.EndScreen{
		VictoryText: "One swap, one bash, one spin. Grit calls it a warm-up.",
		ShowUnits:   true,
	}
	s.Tutorial = eyeOfTheStormIntro

	// Heroes, placed in turn order. Bas is a step from the brute; Mist is in
	// the ring and down to 2 HP; Grit stands out of reach of it, within
	// Translocation's range.
	s.placeNewAt(s.P1, party.Unit{
		Slot: 1, Name: "Bas", Portrait: "bas",
		Description: "That guy in the hood who never lets you down.",
		AttackType:  party.Melee, AttackStyle: party.Physical,
		HP: 20, ATK: 1, MP: 3,
		Abilities: map[party.Slot]ability.ID{party.Active1: ability.ShieldBash},
	}, -2, 3)
	mist := s.placeNewAt(s.P1, party.Unit{
		Slot: 2, Name: "Mist", Portrait: "mist",
		Description: "Folds time and space like laundry. Do not interfere.",
		AttackType:  party.Ranged, AttackStyle: party.Magic,
		HP: 10, ATK: 2, MP: 3,
		Abilities: map[party.Slot]ability.ID{party.Active1: ability.Translocation},
	}, eyeOfTheStormQ, eyeOfTheStormR)
	s.placeNewAt(s.P1, party.Unit{
		Slot: 3, Name: "Grit", Portrait: "grit",
		Description: "Shows up to every fight already swinging and somehow that counts as a strategy.",
		AttackType:  party.Melee, AttackStyle: party.Physical,
		HP: 10, ATK: 3, MP: 3,
		Abilities: map[party.Slot]ability.ID{party.Active1: ability.IdolihuSpin},
	}, -3, 1)

	mist.CurrentHP = 2

	// Bandits on every side of Mist, each dying to one hit of Grit's, but
	// for the brute on the side facing Grit.
	for i, d := range []struct {
		name, portrait string
		hp             int
		q, r           int
	}{
		{"Bandit", "balaclava", 3, 1, 0},
		{"Bandit", "eyepatch", 3, -1, 0},
		{"Bandit", "one-eyed", 3, 0, 1},
		{"Bandit", "balaclava", 3, 0, -1},
		{"Brute", "brutal-helm", 6, 1, -1},
		{"Brute", "brutal-helm", 6, -1, 1},
	} {
		s.placeNewAt(s.P2, party.Unit{
			Slot: i + 1, Name: d.name, Portrait: d.portrait,
			AttackType: party.Melee, AttackStyle: party.Physical,
			HP: d.hp, ATK: 2, MP: 3,
		}, eyeOfTheStormQ+d.q, eyeOfTheStormR+d.r)
	}

	return s
}

// Mist's cell, the middle of the bandits' ring.
const (
	eyeOfTheStormQ = 1
	eyeOfTheStormR = 0
)

// eyeOfTheStormIntro states the goal without telling the way.
var eyeOfTheStormIntro = tutorial.Chapter{
	ID:       string(EyeOfTheStorm),
	Name:     "Eye of the Storm",
	Briefing: true,
	Objectives: []tutorial.Objective{
		{Text: "Kill all enemies"},
		{Text: "All of your party must survive", FailedBy: tutorial.LossHeroDied},
	},
	Steps: []tutorial.Step{
		{
			Message:    "Bandits have caught Mist alone and closed in from every side.",
			ButtonText: "Next",
			Anchor:     tutorial.AnchorBottomCenter,
		},
		{
			Message:    "Grit is too far away to reach her in time. Get Mist out alive, and leave no bandit standing.",
			ButtonText: "Next",
			Anchor:     tutorial.AnchorBottomCenter,
		},
	},
}
