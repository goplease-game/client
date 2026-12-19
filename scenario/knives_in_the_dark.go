package scenario

import (
	"github.com/goplease-game/client/ds"
	"github.com/goplease-game/client/tutorial"
	"github.com/goplease-game/game-server/ability"
	"github.com/goplease-game/game-server/party"
)

// KnivesInTheDark is the Provoke puzzle: assassins go for two wounded
// heroes, and only Aldric, their warden, can take the blows. No cell is
// next to all three, so Provoke catches the pair and the wounded must kill
// the lone one first, Wren before Aldric has even moved. Provoke is then
// down for a turn: he stuns one of the pair with Shield Bash while the
// wounded kill the other.
//
// Tuned in simulation against the bot: of some 4,000 first rounds only
// these win, and the second round is as forced.
const KnivesInTheDark ID = "knives_in_the_dark"

func init() {
	addScenario(KnivesInTheDark, knivesInTheDark)
}

// knivesInTheDark builds the puzzle. It fields heroes of its own, not the
// player's party. They act before the assassins, in the order Wren,
// Aldric, Tobin, so the first move is the wounded archer's.
func knivesInTheDark(party.Party) *Scenario {
	s := NewSimpleScenario(party.Party{})
	s.Title = knivesInTheDarkIntro.Name
	s.Description = "Your wounded cannot take another blow, and the assassins know it."
	s.P2.Units = nil // the bot's default party: the scenario brings its own
	s.OwnHeroes = true
	s.LoseOnFirstDeath = true
	s.DisablePhantomAP = true
	s.HideGameLog = true
	s.HideInfoPanel = true
	s.HideRoundBanner = true
	s.EndScreen = &ds.EndScreen{
		VictoryText: "Their knives expected butter. They got Aldric.",
		ShowUnits:   true,
	}
	s.Tutorial = knivesInTheDarkIntro

	// Heroes (left), placed in turn order. Aldric is whole; the other two
	// can take one hit at most. Undying Will is left out on purpose: a
	// tank at 1 HP lures the lone assassin away from the wounded, which
	// solves the puzzle by itself.
	wren := s.placeNewAt(s.P1, party.Unit{
		Slot: 1, Name: "Wren", Portrait: "elf-helmet",
		Description: "Badly hurt, but still the best shot around.",
		AttackType:  party.Ranged, AttackStyle: party.Physical,
		HP: 8, ATK: 3, MP: 1,
	}, -1, -1)
	aldric := s.placeNewAt(s.P1, party.Unit{
		Slot: 2, Name: "Aldric", Portrait: "closed-barbute",
		Description: "Stands between his friends and harm.",
		AttackType:  party.Melee, AttackStyle: party.Physical,
		HP: 20, ATK: 1, MP: 3,
		Abilities: map[party.Slot]ability.ID{
			party.Active1: ability.Provoke,
			party.Active2: ability.ShieldBash,
		},
	}, -2, 0)
	tobin := s.placeNewAt(s.P1, party.Unit{
		Slot: 3, Name: "Tobin", Portrait: "light-helm",
		Description: "Wounded, and eager to prove himself all the same.",
		AttackType:  party.Melee, AttackStyle: party.Physical,
		HP: 8, ATK: 2, MP: 2,
	}, -3, 2)

	aldric.CurrentHP = 14
	wren.CurrentHP = 1
	tobin.CurrentHP = 1

	// Assassins (right): a pair Aldric can provoke from 0:-1, and a lone one
	// by the wounded, too far for the same Provoke. Each dies to Wren and
	// Tobin together; Eliminate and Executioner make any of them kill a
	// wounded hero at a stroke. With 4 MP they reach every cell, so the
	// wounded cannot hide.
	for i, e := range []struct {
		portrait string
		q, r     int
	}{
		{"ninja-mask", 1, -2},
		{"balaclava", 1, -1},
		{"ninja-mask", -1, 3},
	} {
		s.placeNewAt(s.P2, party.Unit{
			Slot: i + 1, Name: "Assassin", Portrait: e.portrait,
			AttackType: party.Melee, AttackStyle: party.Physical,
			HP: 5, ATK: 6, MP: 4,
			Abilities: map[party.Slot]ability.ID{
				party.Passive: ability.Executioner,
			},
		}, e.q, e.r)
	}

	return s
}

// knivesInTheDarkIntro states the goal and hints at the way, without
// telling it.
var knivesInTheDarkIntro = tutorial.Chapter{
	ID:       string(KnivesInTheDark),
	Name:     "Knives in the Dark",
	Briefing: true,
	Objectives: []tutorial.Objective{
		{Text: "Kill all enemies"},
		{Text: "All of your party must survive", FailedBy: tutorial.LossHeroDied},
	},
	Steps: []tutorial.Step{
		{
			Message:    "Knives in the dark! Assassins have tracked down your wounded, and they can smell blood.",
			ButtonText: "Next",
			Anchor:     tutorial.AnchorBottomCenter,
		},
		{
			Message:    "Only Aldric is still fit to fight. Cut down every assassin, and do not let them claim a single one of yours.",
			ButtonText: "Next",
			Anchor:     tutorial.AnchorBottomCenter,
		},
	},
}
