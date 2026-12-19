package scenario

import (
	"github.com/goplease-game/client/ds"
	"github.com/goplease-game/client/tutorial"
	"github.com/goplease-game/game-server/ability"
	"github.com/goplease-game/game-server/party"
)

// AshesToAshes is the Corpse Explosion puzzle. Ash and Grit, both worn
// down, face a goblin pack with a brute behind it. Ash brings Corpse
// Explosion, and the board starts with no corpses on it.
const AshesToAshes ID = "ashes_to_ashes"

func init() {
	addScenario(AshesToAshes, ashesToAshes)
}

// ashesToAshes builds the puzzle. It fields heroes of its own, not the
// player's party. They act in the order Ash, Grit; then the brute, then
// the goblins.
func ashesToAshes(party.Party) *Scenario {
	s := NewSimpleScenario(party.Party{})
	s.Title = ashesToAshesIntro.Name
	s.Description = "The goblins always come as a pack."
	s.P2.Units = nil // the bot's default party: the scenario brings its own
	s.OwnHeroes = true
	s.LoseOnFirstDeath = true
	s.DisablePhantomAP = true
	s.HideGameLog = true
	s.HideInfoPanel = true
	s.HideRoundBanner = true
	s.EndScreen = &ds.EndScreen{
		VictoryText: "Ashes to ashes.",
		ShowUnits:   true,
	}
	s.Tutorial = ashesToAshesIntro

	ash := s.placeNewAt(s.P1, party.Unit{
		Slot: 1, Name: "Ash", Portrait: "kenku-head",
		Description: "Talks to the dead. Mostly they listen.",
		AttackType:  party.Ranged, AttackStyle: party.Magic,
		HP: 10, ATK: 2, MP: 2,
		Abilities: map[party.Slot]ability.ID{party.Active1: ability.CorpseExplosion},
	}, -3, 2)
	grit := s.placeNewAt(s.P1, party.Unit{
		Slot: 2, Name: "Grit", Portrait: "grit",
		Description: "Shows up to every fight already swinging and somehow that counts as a strategy.",
		AttackType:  party.Melee, AttackStyle: party.Physical,
		HP: 10, ATK: 3, MP: 3,
	}, -2, 1)

	ash.CurrentHP = 4
	grit.CurrentHP = 6

	s.placeNewAt(s.P2, party.Unit{
		Slot: 1, Name: "Brute", Portrait: "ogre",
		AttackType: party.Melee, AttackStyle: party.Physical,
		HP: 8, ATK: 4, MP: 3,
	}, 3, -1)
	for i, at := range []struct{ q, r int }{{2, -1}, {2, 0}, {3, -2}, {2, -2}, {3, 0}} {
		s.placeNewAt(s.P2, party.Unit{
			Slot: i + 2, Name: "Goblin", Portrait: "goblin-head",
			AttackType: party.Melee, AttackStyle: party.Physical,
			HP: 3, ATK: 2, MP: 3,
		}, at.q, at.r)
	}

	return s
}

// ashesToAshesIntro states the goal and the danger, without a hint of the
// way.
var ashesToAshesIntro = tutorial.Chapter{
	ID:       string(AshesToAshes),
	Name:     "Ashes to Ashes",
	Briefing: true,
	Objectives: []tutorial.Objective{
		{Text: "Kill all enemies"},
		{Text: "All of your party must survive", FailedBy: tutorial.LossHeroDied},
	},
	Steps: []tutorial.Step{
		{
			Message:    "Ash and Grit are worn out, and a goblin pack is coming, with a brute behind it. Too many to fight one by one.",
			ButtonText: "Next",
			Anchor:     tutorial.AnchorBottomCenter,
		},
	},
}
