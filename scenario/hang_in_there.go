package scenario

import (
	"github.com/goplease-game/client/ds"
	"github.com/goplease-game/client/tutorial"
	"github.com/goplease-game/game-server/ability"
	"github.com/goplease-game/game-server/party"
)

// HangInThere is the July puzzle, won by holding out, not by killing:
// Fletch is down and can't walk, Bas won't leave her, and a poisoner, a
// bandit and an archer close in. July has five rounds to keep them alive.
//
// The poisoner's venom eats at whoever it bites until Purify clears it;
// Heal and Equalize, which pours Bas's HP into the others, take turns as
// the cooldowns allow, and July can stand in the bandit's way.
//
// Tuned in simulation against the bot: one line holds out with Heal,
// Equalize and Purify, and July blocking the bandit; lines without Heal or
// without Equalize hold out too. An archer with ATK 3 left too little HP to
// spare for any line to be found.
const HangInThere ID = "hang_in_there"

// hangInThereRounds is how long the party must hold out.
const hangInThereRounds = 5

func init() {
	addScenario(HangInThere, hangInThere)
}

// hangInThere builds the puzzle. It fields heroes of its own, not the
// player's party. They act in the order July, Bas, Fletch.
func hangInThere(party.Party) *Scenario {
	s := NewSimpleScenario(party.Party{})
	s.Title = hangInThereIntro.Name
	s.Description = "Fletch can't walk, and Bas won't leave her. Help is five rounds away."
	s.P2.Units = nil // the bot's default party: the scenario brings its own
	s.OwnHeroes = true
	s.LoseOnFirstDeath = true
	s.DisablePhantomAP = true
	s.SurviveRounds = hangInThereRounds
	s.HideGameLog = true
	s.HideInfoPanel = true
	s.EndScreen = &ds.EndScreen{
		VictoryText: "Help arrived. July had it handled.",
		ShowUnits:   true,
	}
	s.Tutorial = hangInThereIntro

	// Heroes, placed in turn order. Bas and Fletch hold their ground: they
	// can still strike, but not move.
	s.placeNewAt(s.P1, party.Unit{
		Slot: 1, Name: "July", Portrait: "july",
		Description: "Loves fixing leaks, cleans up messes, and keeps everyone from dying. Sometimes.",
		AttackType:  party.Ranged, AttackStyle: party.Magic,
		HP: 15, ATK: 1, MP: 3,
		Abilities: map[party.Slot]ability.ID{
			party.Active1: ability.Heal,
			party.Active2: ability.Equalize,
			party.Active3: ability.Purify,
			party.Passive: ability.BottomlessVial,
		},
	}, -3, 1)
	s.placeNewAt(s.P1, party.Unit{
		Slot: 2, Name: "Bas", Portrait: "bas",
		Description: "Won't take a step back while a friend is down.",
		AttackType:  party.Melee, AttackStyle: party.Physical,
		HP: 20, ATK: 1, MP: 0,
	}, 0, 0)
	fletch := s.placeNewAt(s.P1, party.Unit{
		Slot: 3, Name: "Fletch", Portrait: "fletch",
		Description: "Took an arrow, can't walk, still shoots.",
		AttackType:  party.Ranged, AttackStyle: party.Physical,
		HP: 10, ATK: 3, MP: 0,
	}, -1, 1)
	fletch.CurrentHP = 3

	s.placeNewAt(s.P2, party.Unit{
		Slot: 1, Name: "Poisoner", Portrait: "horned-reptile",
		AttackType: party.Melee, AttackStyle: party.Physical,
		HP: 12, ATK: 4, MP: 3,
		Abilities: map[party.Slot]ability.ID{party.Active1: ability.VenomBlade},
	}, 2, -1)
	s.placeNewAt(s.P2, party.Unit{
		Slot: 2, Name: "Bandit", Portrait: "bandit",
		AttackType: party.Melee, AttackStyle: party.Physical,
		HP: 12, ATK: 4, MP: 3,
	}, 3, 0)
	s.placeNewAt(s.P2, party.Unit{
		Slot: 3, Name: "Archer", Portrait: "one-eyed",
		AttackType: party.Ranged, AttackStyle: party.Physical,
		HP: 8, ATK: 2, MP: 2,
	}, 3, -2)

	return s
}

// hangInThereIntro states the goal without telling the way.
var hangInThereIntro = tutorial.Chapter{
	ID:       string(HangInThere),
	Name:     "Hang In There",
	Briefing: true,
	Objectives: []tutorial.Objective{
		{Text: "Hold out for 5 rounds"},
		{Text: "All of your party must survive", FailedBy: tutorial.LossHeroDied},
	},
	Steps: []tutorial.Step{
		{
			Message:    "Fletch is down, and Bas won't leave her. Neither of them is going anywhere.",
			ButtonText: "Next",
			Anchor:     tutorial.AnchorBottomCenter,
		},
		{
			Message:    "Help arrives in five rounds. Until then, keep everyone breathing.",
			ButtonText: "Next",
			Anchor:     tutorial.AnchorBottomCenter,
		},
	},
}
