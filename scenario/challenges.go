package scenario

import (
	"slices"
	"strings"
)

// Difficulty is how hard a challenge is: only to sort the list by, the
// easiest first. The player does not see it.
type Difficulty int

// Difficulties, from the easiest. A scenario for developers has none.
const (
	Easy Difficulty = iota + 1
	Medium
	Hard
)

// Challenge is a scenario the Challenges screen offers: for players, a
// short tactical puzzle.
type Challenge struct {
	ID         ID
	Difficulty Difficulty
	// Dev marks a scenario for developers: one being made or tuned, or a
	// test bed. The screen offers it, marked "dev", only in dev mode.
	Dev bool
}

// Challenges lists the challenges for players. The screen offers them by
// difficulty, the easiest first; those of one difficulty keep this order.
// Every other scenario is for developers.
var Challenges = []Challenge{
	{ID: EyeOfTheStorm},
	{ID: ArrowToTheKnee},
	{ID: KnivesInTheDark},
	{ID: BackInABlink},
	{ID: HangInThere},
	{ID: RockAndAHardPlace},
	{ID: AshesToAshes},
	{ID: BoxedIn},
	{ID: Cornered},
	{ID: Ambush},
}

// ChallengesFor lists the challenges a player sees: those for players, the
// easiest first, and in dev mode after them every other scenario, by ID,
// for developers.
func ChallengesFor(devMode bool) []Challenge {
	shown := slices.Clone(Challenges)
	slices.SortStableFunc(shown, func(a, b Challenge) int { return int(a.Difficulty - b.Difficulty) })
	if !devMode {
		return shown
	}

	var dev []Challenge
	for id := range Scenarios {
		if !slices.ContainsFunc(Challenges, func(c Challenge) bool { return c.ID == id }) {
			dev = append(dev, Challenge{ID: id, Dev: true})
		}
	}
	slices.SortFunc(dev, func(a, b Challenge) int { return strings.Compare(string(a.ID), string(b.ID)) })

	return append(shown, dev...)
}
