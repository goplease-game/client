package crawler

import (
	"math/rand/v2"
	"slices"

	"github.com/goplease-game/client/ds"
	"github.com/goplease-game/client/grid"
	"github.com/goplease-game/game-server/party"
)

const (
	// catChance is the chance in a hundred that the cat is on a level, once in an adventure;
	// each time it is fed it comes again, catFedChance more likely.
	catChance    = 5
	catFedChance = 10
	// Eaten, it is catEatenChance less likely to be met, but for catForgives for each time it
	// was fed before.
	catEatenChance = 15
	catForgives    = 5
	// catJoins is the chance in a hundred that the cat petted joins a battle, and
	// catFedJoins what each time it was fed before adds to that.
	catJoins    = 50
	catFedJoins = 10

	// The cat runs from a hero catFear cells away or nearer, a little slower than they are. With nobody
	// near it goes a step one time in catIdle.
	catFear      = 3
	catStepTicks = StepTicks * 11 / 10
	catIdle      = 3
	// catDawdles is the chance in a hundred that it stays for a step instead of running.
	catDawdles = 35
	// catStream sets the random numbers of the cat apart from others of a level.
	catStream = 0xCA70

	// The cat in a battle has catHP HP and one more for each level, and catATK ATK and one more
	// for each catATKStep levels.
	catHP      = 8
	catATK     = 1
	catATKStep = 3
	catMP      = 5
)

// CatName is what the cat is called, and CatPortrait how it looks.
const (
	CatName     = "Puxel"
	CatPortrait = "event/cat"
)

// FoeCat is the cat as an Ally. There is no such foe.
const FoeCat FoeID = "cat"

// CatDeed is what may be done to the cat once it is caught.
type CatDeed int

// All that may be done to it.
const (
	PetCat CatDeed = iota
	FeedCat
	EatCat
)

// cat is the cat on the level: it goes about its room, and has to be driven into a corner. It
// moves only while the party walks, as the thief does.
type cat struct {
	stride

	cell ds.HexCoord
	room int // the one of Level.Rooms it does not leave
}

// catLore is what there has been between the party and the cat.
type catLore struct {
	Chance int // the chance in a hundred that it is on the next level
	Fed    int // how many times it was fed, less those forgotten
	// Came is whether it was on a level. It is not on another unless Friend: it has been fed.
	Came, Friend bool
	Joins        int // the chance in a hundred that it joins a battle
}

// next returns the chance in a hundred that the cat is on the next level.
func (l *catLore) next() int {
	if l.Came && !l.Friend {
		return 0
	}

	return l.Chance
}

// did settles what comes of deed.
func (l *catLore) did(deed CatDeed) {
	switch deed {
	case PetCat:
		l.Joins = max(l.Joins, min(100, catJoins+catFedJoins*l.Fed)) //nolint:mnd // percent
	case FeedCat:
		l.Fed++
		l.Friend = true
		l.Chance = min(100, l.Chance+catFedChance) //nolint:mnd // percent
	case EatCat:
		l.Chance = max(0, l.Chance-max(0, catEatenChance-catForgives*l.Fed))
		l.Fed = max(0, l.Fed-1)
		l.Joins = 0
	}
}

// placeCat may put the cat on the level. All others are placed before it.
func (r *Run) placeCat() {
	r.cat = nil
	rng := rand.New(rand.NewPCG(uint64(r.Seed), r.Level.stream(catStream))) //nolint:gosec // a game, not a secret
	if rng.IntN(100) < r.lore.next() {                                      //nolint:mnd // percent
		r.bringCat(rng)
	}
}

// bringCat puts the cat in a random empty room. Deep down there may be none: then it is in one
// with a chest, or else with foes, which is empty once they are beaten.
func (r *Run) bringCat(rng *rand.Rand) {
	foes, chests := make(map[int]bool), make(map[int]bool)
	for i, room := range r.Level.Rooms {
		foes[i] = slices.ContainsFunc(room.Cells, r.enemyAt)
		chests[i] = slices.ContainsFunc(room.Cells, func(c ds.HexCoord) bool {
			return slices.ContainsFunc(r.chests, func(ch Chest) bool { return ch.Cell == c })
		})
	}
	order := rng.Perm(len(r.Level.Rooms))
	for _, fits := range []func(i int) bool{
		func(i int) bool { return !foes[i] && !chests[i] },
		func(i int) bool { return !foes[i] },
		func(int) bool { return true },
	} {
		for _, i := range order {
			if fits(i) && r.catIn(i, rng) {
				return
			}
		}
	}
}

// catIn puts the cat in room i, unless the party comes in by it or someone is there to talk to.
func (r *Run) catIn(i int, rng *rand.Rand) bool {
	cells := r.Level.Rooms[i].Cells
	if slices.ContainsFunc(cells, func(c ds.HexCoord) bool {
		return c == r.Level.Start || r.SomeoneAt(c) || r.Level.LockedDoor(c)
	}) {
		return false
	}
	free := slices.DeleteFunc(slices.Clone(cells), func(c ds.HexCoord) bool { return !r.vacant(c) })
	if len(free) == 0 {
		return false
	}
	slices.SortFunc(free, byPlace)
	r.cat = &cat{cell: free[rng.IntN(len(free))], room: i}
	r.lore.Came = true

	return true
}

// moveCat has the cat go on for a tick.
func (r *Run) moveCat() {
	c := r.cat
	if c == nil {
		return
	}
	for i := range r.heroes {
		w := &r.heroes[i]
		if len(w.path) > 0 && w.step <= 1 && (w.path[0] == c.cell || c.step > 0 && w.path[0] == c.next) {
			w.step = 0
			r.Stop() // nobody walks through it
			break
		}
	}
	walking := r.Walking()
	if c.step == 0 {
		if !walking {
			return
		}
		if c.owed > 0 {
			c.owed--
			return
		}
		c.next = r.catStep()
	}
	if !walking {
		c.owed++
	}
	if c.step++; c.step >= catStepTicks {
		c.cell, c.step = c.next, 0
	}
}

// catStep returns the cell the cat goes to next, or that it is on: away from the heroes if one
// is near, looking no further than a step, so that a corner is the end of it.
func (r *Run) catStep() ds.HexCoord {
	c := r.cat
	rng := rand.New(rand.NewPCG(uint64(r.Seed)+uint64(r.ticks), r.Level.stream(catStream))) //nolint:gosec // a game, not a secret
	near := r.heroNear(c.cell)
	if near > catFear && rng.IntN(catIdle) > 0 || near <= catFear && rng.IntN(100) < catDawdles { //nolint:mnd // percent
		return c.cell
	}
	around := c.cell.Neighbors()
	best, far := c.cell, near
	for _, i := range rng.Perm(len(around)) {
		to := around[i]
		if !r.vacant(to) || !slices.Contains(r.Level.Rooms[c.room].Cells, to) {
			continue
		}
		if near > catFear {
			return to
		}
		// With no way further off it slips along the wall, until a hero is right by it.
		if d := r.heroNear(to); d > far || d == near && near > 1 && best == c.cell {
			best, far = to, d
		}
	}

	return best
}

// heroNear returns how many cells away from c the nearest hero standing is.
func (r *Run) heroNear(c ds.HexCoord) int {
	least := -1
	for i := range r.heroes {
		if d := grid.Distance(c, r.heroes[i].cell); r.stats[i].HP > 0 && (least < 0 || d < least) {
			least = d
		}
	}

	return least
}

// catAt reports whether the cat is on c.
func (r *Run) catAt(c ds.HexCoord) bool { return r.cat != nil && r.cat.cell == c }

// catUnseen reports whether the cat is on c, and the party does not know.
func (r *Run) catUnseen(c ds.HexCoord) bool { return r.catAt(c) && !r.visible[c] }

// Cat returns the cell the cat is on, and that it is stepping to, t of the way there, 0 to 1;
// ok is false if it is not on the level.
func (r *Run) Cat() (at, next ds.HexCoord, t float64, ok bool) {
	if r.cat == nil {
		return at, next, 0, false
	}
	if r.cat.step == 0 {
		return r.cat.cell, r.cat.cell, 0, true
	}

	return r.cat.cell, r.cat.next, float64(r.cat.step) / catStepTicks, true
}

// HandleCat does deed to the cat a hero has caught, and it is gone from the level. Petted, it
// may join the battles from then on, see Battlefield.Allies; fed, it comes again; eaten, it
// heals the party, each of whom has 1 HP at most less from then on. It reports false, and
// changes nothing, if no hero has it.
func (r *Run) HandleCat(deed CatDeed) bool {
	defer r.act(DoCat, int(deed))()
	if r.cat == nil || r.fighting || !r.near(r.cat.cell) || deed < PetCat || deed > EatCat {
		return false
	}
	r.cat = nil
	r.lore.did(deed)
	if deed == EatCat {
		for i := range r.stats {
			st := &r.stats[i]
			st.MaxHP = max(1, st.MaxHP-1)
			st.HP, r.hidden[i] = r.maxHP(i), 0
		}
	}

	return true
}

// catUnit returns the cat, on level depth, as a unit of the arena in slot.
func catUnit(slot, depth int) party.Unit {
	return party.Unit{
		Slot: slot, Name: CatName, Description: "Fights only when in the mood.", Portrait: CatPortrait,
		AttackType: party.Melee, AttackStyle: party.Physical,
		HP: catHP + depth, ATK: catATK + depth/catATKStep, MP: catMP,
	}
}
