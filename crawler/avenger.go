package crawler

import (
	"math/rand/v2"
	"slices"

	"github.com/goplease-game/client/ds"
)

const (
	// The avenger comes one to avengerWait levels after the thief was beaten, once the party has
	// explored avengerExplored percent of the level.
	avengerWait     = 3
	avengerExplored = 25
	// avengerStepTicks is how many ticks he takes from a cell to the next: he is fat, and slower
	// than the heroes, see StepTicks.
	avengerStepTicks = StepTicks * 12 / 10
	// avengerStream sets the random numbers of the avenger apart from others of a level.
	avengerStream = 0xC4CB
	// avengerPack is the room his pack is said to be in, see hideoutPack.
	avengerPack = -3
)

// FoeChuk is the brother of the thief of chalk, who comes for the party that has beaten the
// thief. He is not among Foes: nobody meets him by chance.
const FoeChuk FoeID = "chuk"

var chuk = Foe{
	ID: FoeChuk, Name: "Chuk loves Chok", Description: "You know what you did.", Portrait: "event/chuk",
	HP: 20, ATK: 2, MP: 2, From: 1,
}

// stride is the step a hunting foe is taking.
type stride struct {
	// next is the cell he is stepping to, step ticks on the way; step is 0 while he waits.
	next ds.HexCoord
	step int
	owed int // as in thief
}

// swearRevenge has the avenger come on one of the next levels, the thief being beaten on this
// one. He does not come from the last to those below it.
func (r *Run) swearRevenge() {
	rng := rand.New(rand.NewPCG(uint64(r.Seed), r.Level.stream(avengerStream))) //nolint:gosec // a game, not a secret
	left := MaxDepth - r.Level.Depth
	if left < 0 { // there is no end below the last
		left = avengerWait
	}
	if left > 0 {
		r.revenge = r.Level.Depth + 1 + rng.IntN(min(avengerWait, left))
	}
}

// hunter returns the index of the pack that hunts the party, or -1.
func (r *Run) hunter() int {
	return slices.IndexFunc(r.packs, func(p Pack) bool { return p.hunting })
}

// moveHunter has the avenger come if it is time, and go on for a tick: to the nearest hero,
// and only while the party walks, as the thief does.
func (r *Run) moveHunter() {
	n := r.hunter()
	if n < 0 {
		r.sendAvenger()
		return
	}
	e, h := &r.packs[n].Enemies[0], &r.stride
	walking := r.Walking()
	if h.step == 0 {
		if !walking {
			return
		}
		if h.owed > 0 {
			h.owed--
			return
		}
		next, ok := r.wayToHero(e.Cell)
		if !ok {
			return
		}
		h.next = next
	}
	if !walking {
		h.owed++
	}
	if h.step++; h.step < avengerStepTicks {
		return
	}
	h.step = 0
	if !r.thiefWalks(h.next) || slices.ContainsFunc(r.heroes, func(w walker) bool { return w.cell == h.next }) {
		return // somebody has come to stand there
	}
	e.Cell = h.next
	if r.notice() {
		r.Stop()
	}
	r.provoke()
}

// sendAvenger has the avenger come, if it is time: out of the party's sight.
func (r *Run) sendAvenger() {
	if r.revenge == 0 || r.Level.Rest || r.Level.Depth < r.revenge || r.Explored() < avengerExplored {
		return
	}
	rng := rand.New(rand.NewPCG(uint64(r.Seed)+1, r.Level.stream(avengerStream))) //nolint:gosec // a game, not a secret
	c, ok := r.darkSpot(rng)
	if !ok {
		return
	}
	r.revenge, r.stride = 0, stride{}
	// The key of the level is not kept for him: he came from elsewhere.
	p := Pack{
		Room: avengerPack, hidden: true, hunting: true,
		Enemies: []Enemy{{Foe: FoeChuk, Cell: c, Aggro: minAggro}},
	}
	p.giveSkills(r.Seed, r.Level)
	r.packs = append(r.packs, p)
	r.foes++
}

// wayToHero returns the next cell on the way from cell from to the nearest hero standing; ok is
// false if there is no way.
func (r *Run) wayToHero(from ds.HexCoord) (next ds.HexCoord, ok bool) {
	steps := stepsFrom(from, r.thiefWalks)
	var goal ds.HexCoord
	for i := range r.heroes {
		c := r.heroes[i].cell
		if n, there := steps[c]; there && r.stats[i].HP > 0 && (!ok || n < steps[goal]) {
			goal, ok = c, true
		}
	}
	path := FindPath(from, goal, r.thiefWalks)
	if !ok || len(path) == 0 {
		return from, false
	}

	return path[0], true
}

// Hunter returns the cell the foe who hunts the party is on, and that he is stepping to, t of
// the way there, 0 to 1. noticed is whether the party has seen him; ok is false if nobody hunts it.
func (r *Run) Hunter() (at, next ds.HexCoord, t float64, noticed, ok bool) {
	n := r.hunter()
	if n < 0 {
		return at, next, 0, false, false
	}
	p := r.packs[n]
	at = p.Enemies[0].Cell
	if r.stride.step == 0 {
		return at, at, 0, p.noticed, true
	}

	return at, r.stride.next, float64(r.stride.step) / avengerStepTicks, p.noticed, true
}

// Hunting reports whether the pack goes about after the party: where it is is known only while
// it is in sight.
func (p Pack) Hunting() bool { return p.hunting }
