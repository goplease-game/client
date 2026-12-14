package scenario

import (
	"slices"
	"strings"
)

// Challenge is a scenario the Challenges screen offers: for players, a
// short tactical puzzle.
type Challenge struct {
	Name Name
	// Dev marks a scenario for developers: one being made or tuned, or a
	// test bed. The screen offers it, marked "dev", only in dev mode.
	Dev bool
}

// Challenges lists the challenges for players, in the order the screen
// offers them. Every other scenario is for developers.
var Challenges = []Challenge{
	{Name: Ambush},
}

// ChallengesFor lists the challenges a player sees: those for players,
// and in dev mode after them every other scenario, by name, for developers.
func ChallengesFor(devMode bool) []Challenge {
	shown := slices.Clone(Challenges)
	if !devMode {
		return shown
	}

	var dev []Challenge
	for name := range Scenarios {
		if !slices.ContainsFunc(Challenges, func(c Challenge) bool { return c.Name == name }) {
			dev = append(dev, Challenge{Name: name, Dev: true})
		}
	}
	slices.SortFunc(dev, func(a, b Challenge) int { return strings.Compare(string(a.Name), string(b.Name)) })

	return append(shown, dev...)
}
