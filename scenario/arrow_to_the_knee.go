package scenario

import (
	"github.com/goplease-game/client/ds"
	"github.com/goplease-game/client/tutorial"
	"github.com/goplease-game/game-server/ability"
	"github.com/goplease-game/game-server/party"
)

// ArrowToTheKnee is the Hamstring Shot puzzle: Silver is one hit from
// death, and a goblin fast enough to catch them anywhere is on the way.
// Fletch has to step forward to get the goblin in range and pin it with
// Hamstring Shot, then kill it before it moves again. The ogre goes for
// Fletch and is too quick to kite: it reaches any cell Fletch can still
// shoot from. Down to 1 HP, Fletch steps away and pins the ogre with a
// second Hamstring Shot, and Silver finishes it.
//
// Tuned in simulation against the bot over ten rounds: of some 80 first
// rounds only one wins, Fletch stepping to -1:-1 and pinning the goblin;
// without Hamstring Shot no line wins at all.
const ArrowToTheKnee ID = "arrow_to_the_knee"

func init() {
	addScenario(ArrowToTheKnee, arrowToTheKnee)
}

// arrowToTheKnee builds the puzzle. It fields heroes of its own, not the
// player's party. They act in the order Fletch, Silver.
func arrowToTheKnee(party.Party) *Scenario {
	s := NewSimpleScenario(party.Party{})
	s.Title = arrowToTheKneeIntro.Name
	s.Description = "Silver can't take another hit, and nobody outruns a goblin."
	s.P2.Units = nil // the bot's default party: the scenario brings its own
	s.OwnHeroes = true
	s.LoseOnFirstDeath = true
	s.DisablePhantomAP = true
	s.HideGameLog = true
	s.HideInfoPanel = true
	s.HideRoundBanner = true
	s.EndScreen = &ds.EndScreen{
		VictoryText: "The goblin ran. The ogre ran. Then they didn't.",
		ShowUnits:   true,
	}
	s.Tutorial = arrowToTheKneeIntro

	// Heroes, placed in turn order. Fletch has Hamstring Shot; Silver is
	// down to 2 HP.
	s.placeNewAt(s.P1, party.Unit{
		Slot: 1, Name: "Fletch", Portrait: "fletch",
		Description: "Picks off the scary ones from three rooftops away.",
		AttackType:  party.Ranged, AttackStyle: party.Physical,
		HP: 10, ATK: 3, MP: 2,
		Abilities: map[party.Slot]ability.ID{party.Active1: ability.HamstringShot},
	}, -3, 0)
	silver := s.placeNewAt(s.P1, party.Unit{
		Slot: 2, Name: "Silver", Portrait: "silver",
		Description: "Slips past the main entrance, then makes someone's day very short.",
		AttackType:  party.Melee, AttackStyle: party.Physical,
		HP: 10, ATK: 2, MP: 4,
	}, -3, 2)

	silver.CurrentHP = 2

	// The goblin reaches any cell Silver can run to; the ogre hits hard
	// and keeps up with Fletch.
	s.placeNewAt(s.P2, party.Unit{
		Slot: 1, Name: "Goblin", Portrait: "goblin-head",
		AttackType: party.Melee, AttackStyle: party.Physical,
		HP: 5, ATK: 2, MP: 5,
	}, 2, -1)
	s.placeNewAt(s.P2, party.Unit{
		Slot: 2, Name: "Ogre", Portrait: "ogre",
		AttackType: party.Melee, AttackStyle: party.Physical,
		HP: 10, ATK: 3, MP: 3,
	}, 1, 1)

	return s
}

// arrowToTheKneeIntro states the goal without telling the way.
var arrowToTheKneeIntro = tutorial.Chapter{
	ID:       string(ArrowToTheKnee),
	Name:     "Arrow to the Knee",
	Briefing: true,
	Objectives: []tutorial.Objective{
		{Text: "Kill all enemies"},
		{Text: "All of your party must survive", FailedBy: tutorial.LossHeroDied},
	},
	Steps: []tutorial.Step{
		{
			Message:    "Silver is badly wounded, and the goblin is fast enough to catch up anywhere.",
			ButtonText: "Next",
			Anchor:     tutorial.AnchorBottomCenter,
		},
		{
			Message:    "Keep Silver alive, and leave no enemy standing.",
			ButtonText: "Next",
			Anchor:     tutorial.AnchorBottomCenter,
		},
	},
}
