package scenario

import (
	"github.com/goplease-game/client/ds"
	"github.com/goplease-game/client/tutorial"
	"github.com/goplease-game/game-server/ability"
	"github.com/goplease-game/game-server/party"
)

// BackInABlink is the Silver puzzle: Silver, at 1 HP, is pinned against a
// brute, and a shaman out of everyone else's reach would finish the job.
// It takes all of Silver's kit on one borrowed turn:
//
//  1. Mist casts Time Warp on Silver: an extra AP, and Silver will be back
//     where they started when the turn ends.
//  2. Silver Shadow Steps next to an enemy, for +1 Attack.
//  3. Eliminate kills the shaman and gives the AP back.
//  4. Silver walks round the brute to face Grit across it and Gangs Up.
//  5. Time Warp brings Silver back beside the brute; Grit hits it, and
//     Silver's Opportunity strike finishes it.
//
// Tuned in simulation against the bot: without any one of Time Warp,
// Shadow Step, Eliminate, Gang Up or Opportunity no line wins, and a brute
// one HP tougher cannot be beaten at all.
const BackInABlink ID = "back_in_a_blink"

func init() {
	addScenario(BackInABlink, backInABlink)
}

// backInABlink builds the puzzle. It fields heroes of its own, not the
// player's party. They act in the order Mist, Silver, Grit.
func backInABlink(party.Party) *Scenario {
	s := NewSimpleScenario(party.Party{})
	s.Title = backInABlinkIntro.Name
	s.Description = "Silver is one hit from death and pinned against a brute. A little borrowed time could change everything."
	s.P2.Units = nil // the bot's default party: the scenario brings its own
	s.OwnHeroes = true
	s.LoseOnFirstDeath = true
	s.DisablePhantomAP = true
	s.HideGameLog = true
	s.HideInfoPanel = true
	s.HideRoundBanner = true
	s.EndScreen = &ds.EndScreen{
		VictoryText: "In, out, and back before anyone noticed.",
		ShowUnits:   true,
	}
	s.Tutorial = backInABlinkIntro

	// Heroes, placed in turn order. Mist is within Time Warp's range of
	// Silver; Silver starts next to the brute; Grit stands across the
	// brute from a free cell.
	mist := s.placeNewAt(s.P1, party.Unit{
		Slot: 1, Name: "Mist", Portrait: "mist",
		Description: "Folds time and space like laundry. Do not interfere.",
		AttackType:  party.Ranged, AttackStyle: party.Magic,
		HP: 10, ATK: 2, MP: 3,
		Abilities: map[party.Slot]ability.ID{party.Active1: ability.TimeWarp},
	}, -2, 2)
	silver := s.placeNewAt(s.P1, party.Unit{
		Slot: 2, Name: "Silver", Portrait: "silver",
		Description: "Slips past the main entrance, then makes someone's day very short.",
		AttackType:  party.Melee, AttackStyle: party.Physical,
		HP: 10, ATK: 2, MP: 4,
		Abilities: map[party.Slot]ability.ID{
			party.Active1: ability.ShadowStep,
			party.Active2: ability.GangUp,
			party.Active3: ability.Eliminate,
			party.Passive: ability.Opportunity,
		},
	}, 0, 1)
	s.placeNewAt(s.P1, party.Unit{
		Slot: 3, Name: "Grit", Portrait: "grit",
		Description: "Shows up to every fight already swinging and somehow that counts as a strategy.",
		AttackType:  party.Melee, AttackStyle: party.Physical,
		HP: 10, ATK: 3, MP: 3,
	}, -1, 0)

	mist.CurrentHP = 2
	silver.CurrentHP = 1

	// The brute takes everything Silver and Grit have; the shaman stands
	// beyond Grit's and Mist's reach.
	s.placeNewAt(s.P2, party.Unit{
		Slot: 1, Name: "Brute", Portrait: "horned-helm",
		AttackType: party.Melee, AttackStyle: party.Physical,
		HP: 12, ATK: 3, MP: 3,
	}, 0, 0)
	s.placeNewAt(s.P2, party.Unit{
		Slot: 2, Name: "Shaman", Portrait: "wizard-face",
		AttackType: party.Ranged, AttackStyle: party.Magic,
		HP: 3, ATK: 2, MP: 3,
	}, 4, -2)

	return s
}

// backInABlinkIntro states the goal without telling the way.
var backInABlinkIntro = tutorial.Chapter{
	ID:       string(BackInABlink),
	Name:     "Back in a Blink",
	Briefing: true,
	Objectives: []tutorial.Objective{
		{Text: "Kill all enemies"},
		{Text: "All of your party must survive", FailedBy: tutorial.LossHeroDied},
	},
	Steps: []tutorial.Step{
		{
			Message:    "Silver is cornered and barely standing, and the shaman will finish the job from afar.",
			ButtonText: "Next",
			Anchor:     tutorial.AnchorBottomCenter,
		},
		{
			Message:    "Defeat both enemies before anyone falls. Silver will need every trick they know.",
			ButtonText: "Next",
			Anchor:     tutorial.AnchorBottomCenter,
		},
	},
}
