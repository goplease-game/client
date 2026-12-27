package crawler

import (
	"cmp"
	"maps"
	"math/rand/v2"
	"slices"

	"github.com/goplease-game/client/ds"
	"github.com/goplease-game/client/grid"
)

const (
	// thiefChance is the chance in a hundred that chalk used brings the thief.
	thiefChance = 5
	// thiefStepTicks is how many ticks the thief takes from a cell to the next: he is
	// a tenth quicker than the heroes, see StepTicks.
	thiefStepTicks = StepTicks * 9 / 10
	// thiefLairs is how many of the nearest packs he picks one of to hide with.
	thiefLairs = 3
	// thiefStream sets the random numbers of the thief apart from others of a level.
	thiefStream = 0xC40C
	// thiefPack is the room his pack is said to be in, see hideoutPack.
	thiefPack = -2
)

// FoeChok is the thief of chalk. He is not among Foes: nobody meets him by chance.
const FoeChok FoeID = "chok"

var chok = Foe{
	ID: FoeChok, Name: "Chok loves chalk", Description: "Yours, mostly.", Portrait: "event/chok",
	HP: 5, ATK: 1, MP: 4, From: 1,
}

// thief is the one who has come for the party's chalk. He runs up to the nearest hero, takes
// it, and runs off to other foes near by, where he becomes a foe as any other. He moves only
// while the party walks.
type thief struct {
	cell ds.HexCoord
	// fled is whether he has the chalk; goal is then where he runs.
	fled bool
	goal ds.HexCoord
	// next is the cell he is stepping to, step ticks on the way; it is cell while he waits.
	next ds.HexCoord
	step int
	// owed is how many ticks he has gone on while the party stood, to end a step: he waits as
	// many once it walks.
	owed int
}

// rouseThief may have the thief come, the party having used its chalk: somewhere out of
// its sight, from where he can get to it. He comes once in an adventure. With no
// foes on the level to run off to he does not come.
func (r *Run) rouseThief() {
	rng := rand.New(rand.NewPCG(uint64(r.Seed)+uint64(r.ticks), r.Level.stream(thiefStream))) //nolint:gosec // a game, not a secret
	if rng.IntN(100) >= thiefChance || r.thiefCame || !r.company() {                          //nolint:mnd
		return
	}
	r.sendThief(rng)
}

// sendThief has the thief come.
func (r *Run) sendThief(rng *rand.Rand) {
	c, ok := r.darkSpot(rng)
	if !ok {
		return
	}
	r.thief = &thief{cell: c, next: c}
	r.thiefCame = true
}

// darkSpot returns a random free cell out of the party's sight, from where there is a way to
// it; ok is false if there is none.
func (r *Run) darkSpot(rng *rand.Rand) (c ds.HexCoord, ok bool) {
	var dark []ds.HexCoord
	for c := range stepsFrom(r.heroes[0].cell, r.thiefWalks) {
		if !r.visible[c] && r.vacant(c) {
			dark = append(dark, c)
		}
	}
	if len(dark) == 0 {
		return c, false
	}
	slices.SortFunc(dark, byPlace)

	return dark[rng.IntN(len(dark))], true
}

// thiefWalks reports whether the thief can pass over c: locked doors and secret rooms not
// found are no floor for him either.
func (r *Run) thiefWalks(c ds.HexCoord) bool {
	return r.Level.IsFloor(c) && !r.enemyAt(c) && !r.SomeoneAt(c)
}

// vacant reports whether there is nothing and nobody on floor cell c.
func (r *Run) vacant(c ds.HexCoord) bool {
	return r.thiefWalks(c) && !r.Level.IsStairs(c) && !r.buttonAt(c) && !r.closedChestAt(c) &&
		!slices.ContainsFunc(r.heroes, func(w walker) bool { return w.cell == c || w.from() == c })
}

// moveThief has the thief go on for a tick. He moves as the party does: while it stands, he
// but ends the step he is taking.
func (r *Run) moveThief() {
	t := r.thief
	if t == nil {
		return
	}
	if !t.fled && !r.company() && !r.visible[t.cell] && !r.visible[t.next] {
		r.thief = nil // those he would run off to are beaten: he leaves, unseen
		return
	}
	if !t.fled && r.robbed() {
		r.hasMap, r.oldMap = false, maps.Clone(r.seen)
		t.fled, t.goal = true, r.lair()
		r.Stop() // for the player to see it, and to choose whether to go after him
	}
	walking := r.Walking()
	if t.step == 0 {
		if t.fled && t.cell == t.goal {
			r.settleThief()
			return
		}
		if !walking {
			return
		}
		if t.owed > 0 {
			t.owed--
			return
		}
		t.next = r.thiefStep()
	}
	if !walking {
		t.owed++
	}
	if t.step++; t.step >= thiefStepTicks {
		t.cell, t.step = t.next, 0
	}
}

// robbed reports whether the thief is next to a hero standing.
func (r *Run) robbed() bool {
	for i := range r.heroes {
		if r.stats[i].HP > 0 && grid.Distance(r.heroes[i].cell, r.thief.cell) <= 1 {
			return true
		}
	}

	return false
}

// thiefStep returns the cell the thief goes to next: that he is on if there is no way.
func (r *Run) thiefStep() ds.HexCoord {
	t := r.thief
	if !t.fled {
		next, _ := r.wayToHero(t.cell)
		return next
	}
	if path := FindPath(t.cell, t.goal, r.thiefWalks); len(path) > 0 {
		return path[0]
	}
	t.goal = t.cell // the way is shut: he hides where he is

	return t.cell
}

// company reports whether there are foes on the level for the thief to hide with. Those of a
// secret room not found are none.
func (r *Run) company() bool {
	return slices.ContainsFunc(r.packs, func(p Pack) bool { return p.Room != thiefPack && !p.hunting })
}

// lair picks where the thief runs with the chalk: to one of the packs near by, out of the
// party's sight if there is one. With none he can get to, to a room.
func (r *Run) lair() ds.HexCoord {
	var packs, rooms []ds.HexCoord
	for _, p := range r.packs {
		if p.Room != thiefPack && !p.hunting {
			packs = append(packs, p.Enemies[0].Cell)
		}
	}
	for _, room := range r.Level.Rooms {
		if !slices.Contains(room.Cells, r.thief.cell) {
			rooms = append(rooms, room.Center)
		}
	}
	steps := stepsFrom(r.thief.cell, r.thiefWalks)
	spots := r.hidingPlaces(packs, steps)
	if len(spots) == 0 {
		spots = r.hidingPlaces(rooms, steps)
	}
	if len(spots) == 0 {
		return r.thief.cell
	}
	slices.SortFunc(spots, func(a, b ds.HexCoord) int { return cmp.Or(steps[a]-steps[b], byPlace(a, b)) })
	rng := rand.New(rand.NewPCG(uint64(r.Seed)+uint64(r.ticks), r.Level.stream(thiefStream))) //nolint:gosec // a game, not a secret

	return spots[rng.IntN(min(thiefLairs, len(spots)))]
}

// hidingPlaces returns a free cell by each of cells that steps has the way to: those out of
// the party's sight, or all if it sees them all.
func (r *Run) hidingPlaces(cells []ds.HexCoord, steps map[ds.HexCoord]int) []ds.HexCoord {
	var unseen, seen []ds.HexCoord
	for _, c := range cells {
		for _, spot := range nearest(c, 1, r.Level.IsFloor, r.vacant) {
			if _, ok := steps[spot]; !ok {
				continue
			}
			if r.visible[spot] {
				seen = append(seen, spot)
			} else {
				unseen = append(unseen, spot)
			}
		}
	}
	if len(unseen) == 0 {
		return seen
	}

	return unseen
}

// settleThief makes the thief, come to where he hides, a foe with the chalk on him.
func (r *Run) settleThief() {
	at := r.thief.cell
	r.thief = nil
	if free := nearest(at, 1, r.Level.IsFloor, r.vacant); len(free) > 0 {
		at = free[0]
	}
	// The key of the level is not kept for him: he came for something else.
	p := Pack{
		Room: thiefPack, hidden: true, prize: ItemChalk,
		Enemies: []Enemy{{Foe: FoeChok, Cell: at, Aggro: minAggro}},
	}
	p.giveSkills(r.Seed, r.Level)
	r.packs = append(r.packs, p)
	r.foes++
	if r.notice() {
		r.Stop()
	}
	r.provoke()
}

// Thief returns the cell the thief is on, and that he is stepping to, t of the way there, 0
// to 1; ok is false if there is no thief about, or he hides already.
func (r *Run) Thief() (at, next ds.HexCoord, t float64, ok bool) {
	if r.thief == nil {
		return at, next, 0, false
	}

	return r.thief.cell, r.thief.next, float64(r.thief.step) / thiefStepTicks, true
}

// ThiefHasChalk reports whether the thief is about with the chalk stolen.
func (r *Run) ThiefHasChalk() bool { return r.thief != nil && r.thief.fled }

// Hiding reports whether the pack is the thief, where the party has not found him yet: it may
// have seen the place before.
func (p Pack) Hiding() bool { return p.Room == thiefPack && !p.noticed }
