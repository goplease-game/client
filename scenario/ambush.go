package scenario

import (
	"github.com/goplease-game/client/ds"
	"github.com/goplease-game/client/tutorial"
	"github.com/goplease-game/game-server/ability"
	"github.com/goplease-game/game-server/party"
)

// Ambush is the Fortify puzzle: three fragile heroes win only if they
// keep together. Next to Doran (Bodyguard) shields do not decay, next to
// Isolde (Focus Field) Bram's Fortify comes back a turn sooner, so the
// shields pile up.
const Ambush ID = "ambush"

func init() {
	addScenario(Ambush, ambush)
}

// ambush builds the puzzle. It fields heroes of its own, not the
// player's party. The heroes act first, Bram before all: without
// Fortify on the first turn the enemies kill someone in round 1.
func ambush(party.Party) *Scenario {
	s := NewSimpleScenario(party.Party{})
	s.P2.Units = nil // the bot's default party: the scenario brings its own
	s.Title = ambushIntro.Name
	s.Description = "Ambushed, outnumbered and bleeding. They expect you to panic and scatter."
	s.OwnHeroes = true
	s.LoseOnFirstDeath = true
	s.DisablePhantomAP = true
	s.HideGameLog = true   // the briefing tells the story; a log would only clutter it
	s.HideInfoPanel = true // the board says all the puzzle needs
	s.HideRoundBanner = true
	s.EndScreen = &ds.EndScreen{
		VictoryText: "Lesson taught: they will think twice before ambushing you again.",
		ShowUnits:   true,
	}
	s.Tutorial = ambushIntro

	// Heroes (left). Scattered, yet both within the radius of Bram's Fortify.
	guard := s.placeNewAt(s.P1, party.Unit{
		Slot: 1, Name: "Bram", Portrait: "bas",
		Description: "Raises shields for everyone close by.",
		AttackType:  party.Melee, AttackStyle: party.Physical,
		HP: 15, ATK: 2, MP: 3,
		Abilities: map[party.Slot]ability.ID{party.Active1: ability.Fortify},
	}, -2, 0)
	mystic := s.placeNewAt(s.P1, party.Unit{
		Slot: 3, Name: "Isolde", Portrait: "mist",
		Description: "Her calm makes everyone around her quicker.",
		AttackType:  party.Ranged, AttackStyle: party.Magic,
		HP: 10, ATK: 3, MP: 3,
		Abilities: map[party.Slot]ability.ID{party.Passive: ability.FocusField},
	}, -3, -1)
	bodyguard := s.placeNewAt(s.P1, party.Unit{
		Slot: 2, Name: "Doran", Portrait: "centurion-helmet",
		Description: "Watches the backs of those next to him.",
		AttackType:  party.Melee, AttackStyle: party.Physical,
		HP: 15, ATK: 1, MP: 3,
		Abilities: map[party.Slot]ability.ID{party.Passive: ability.Bodyguard},
	}, -3, 2)

	guard.CurrentHP = 4
	mystic.CurrentHP = 2
	bodyguard.CurrentHP = 5

	// Enemies (right): four brutes and a crossbowman. Each takes three hits to
	// kill, so they cannot be rushed down; they win unless the heroes hold
	// together, keep their shields (Doran's Bodyguard) and recast Fortify
	// every other turn (Isolde's Focus Field). Heroes act Bram, Isolde,
	// Doran: Isolde softens a target from range and Doran finishes it.
	for i, e := range []struct {
		name, portrait string
		atk            int
		ranged         bool
		q, r           int
	}{
		{"Brute", "brutal-helm", 1, false, 3, -2},
		{"Crossbowman", "bandit", 2, true, 4, -1},
		{"Brute", "brutal-helm", 1, false, 3, 0},
		{"Brute", "brutal-helm", 1, false, 2, 0},
		{"Brute", "brutal-helm", 1, false, 0, 4},
	} {
		u := party.Unit{
			Slot: i + 1, Name: e.name, Portrait: e.portrait,
			AttackType: party.Melee, AttackStyle: party.Physical,
			HP: 6, ATK: e.atk, MP: 3,
		}
		if e.ranged {
			u.AttackType = party.Ranged
		}
		s.placeNewAt(s.P2, u, e.q, e.r)
	}

	return s
}

// ambushIntro states the goal and hints at the way, without telling it.
var ambushIntro = tutorial.Chapter{
	ID:       string(Ambush),
	Name:     "Ambush!",
	Briefing: true,
	Objectives: []tutorial.Objective{
		{Text: "Kill all enemies"},
		{Text: "All of your party must survive", FailedBy: tutorial.LossHeroDied},
	},
	Steps: []tutorial.Step{
		{
			Message:    "Ambush! Your squad is outnumbered and battered. Apart, you are easy targets.",
			ButtonText: "Next",
			Anchor:     tutorial.AnchorBottomCenter,
		},
		{
			Message:    "Teach them that ambushing you was a mistake: cut down every last one of them, and leave none of your own behind.",
			ButtonText: "Next",
			Anchor:     tutorial.AnchorBottomCenter,
		},
	},
}
