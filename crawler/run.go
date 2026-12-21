package crawler

import (
	"slices"

	"github.com/goplease-game/client/ds"
	"github.com/goplease-game/client/grid"
)

const (
	// PartySize is how many heroes at most go down the dungeon together.
	PartySize = 4
	// HeroSpeed is how many cells a second a hero walks.
	HeroSpeed = 6.0
	// SightRadius is how many cells far a hero sees, walls permitting.
	SightRadius = 7
	// A hero whose stats are not set has these.
	defaultHP  = 15
	defaultATK = 2
	defaultMP  = 3
)

// Event is what happened to a run in one Update.
type Event int

// The events of a run.
const (
	EventNone      Event = iota
	EventDescended       // the party took the stairs down to the next level
	EventWon             // the party took the stairs out of the last level
	EventEncounter       // the party met a pack of foes: a battle begins
)

// Run is one adventure through the dungeon: the level the party is on,
// where on it the heroes are and where they walk, and what of it they
// have seen.
//
// The party moves as a group: sent somewhere, the hero nearest goes to
// that very cell and the others to the free cells closest round it, each
// by their own way. On the way the heroes pass through each other; where
// they stop, each has a cell of their own.
type Run struct {
	Seed  int64
	Level *Level

	heroes []walker
	size   int // how many heroes there are

	// gear is what each hero wears, by hero; bag holds the party's things
	// nobody wears.
	gear []Equipment
	bag  []ItemID

	// stats are how tough each hero is and how hurt, by hero: wounds stay
	// from battle to battle, and the stairs down heal them.
	stats []Stats

	// packs are the foes on this level not yet beaten; facing is the index
	// of the one the party faces, or -1; fighting is set once the heroes
	// have stopped before it, while the battle with it is on.
	packs    []Pack
	facing   int
	fighting bool

	seen    map[ds.HexCoord]bool // every cell the party has seen on this level
	visible map[ds.HexCoord]bool // the cells the party sees now
	won     bool
	lost    bool // every hero fell
}

// Stats are how tough a hero is, and how hurt: HP left of MaxHP.
type Stats struct {
	HP, MaxHP, ATK, MP int
}

// walker is a hero on the move: where they stand and where they walk.
type walker struct {
	cell ds.HexCoord   // the cell the hero stands on, or leaves
	path []ds.HexCoord // the cells still to walk, the next one first
	// step is how far the hero is from cell to path[0], 0 to 1.
	step float64
}

// NewRun starts an adventure from seed on the first level for a party of
// heroes, 1 to PartySize.
func NewRun(seed int64, heroes int) *Run {
	r := &Run{Seed: seed, size: min(max(heroes, 1), PartySize)}
	r.gear = make([]Equipment, r.size)
	r.stats = make([]Stats, r.size)
	for i := range r.stats {
		r.stats[i] = Stats{HP: defaultHP, MaxHP: defaultHP, ATK: defaultATK, MP: defaultMP}
	}
	r.enter(1)

	return r
}

// Depth returns which level the party is on, from 1.
func (r *Run) Depth() int { return r.Level.Depth }

// Won reports whether the party has left the dungeon by its last stairs.
func (r *Run) Won() bool { return r.won }

// Lost reports whether every hero fell: the adventure is over.
func (r *Run) Lost() bool { return r.lost }

// Stats returns how tough hero i is, and how hurt.
func (r *Run) Stats(i int) Stats { return r.stats[i] }

// SetStats makes hero i as tough as hp, atk and mp say, unhurt.
func (r *Run) SetStats(i, hp, atk, mp int) {
	r.stats[i] = Stats{HP: hp, MaxHP: hp, ATK: atk, MP: mp}
}

// Heroes returns how many heroes there are in the party.
func (r *Run) Heroes() int { return len(r.heroes) }

// Hero returns the cell hero i stands on: the one they are leaving, while
// they walk to the next.
func (r *Run) Hero(i int) ds.HexCoord { return r.heroes[i].cell }

// HeroPos returns where hero i is in fractional axial coordinates, part
// way between two cells while they walk.
func (r *Run) HeroPos(i int) (q, r2 float64) {
	w := &r.heroes[i]
	if len(w.path) == 0 {
		return float64(w.cell.Q), float64(w.cell.R)
	}
	next := w.path[0]

	return float64(w.cell.Q) + float64(next.Q-w.cell.Q)*w.step,
		float64(w.cell.R) + float64(next.R-w.cell.R)*w.step
}

// NextStep returns the cell hero i is stepping to and how far along the
// step they are, 0 to 1; ok is false while they stand still.
func (r *Run) NextStep(i int) (next ds.HexCoord, t float64, ok bool) {
	w := &r.heroes[i]
	if len(w.path) == 0 {
		return w.cell, 0, false
	}

	return w.path[0], w.step, true
}

// Path returns the cells hero i still has to walk, the next one first.
func (r *Run) Path(i int) []ds.HexCoord { return r.heroes[i].path }

// Walking reports whether any hero is on the way somewhere.
func (r *Run) Walking() bool {
	for i := range r.heroes {
		if len(r.heroes[i].path) > 0 {
			return true
		}
	}

	return false
}

// Seen reports whether the party has seen c on this level.
func (r *Run) Seen(c ds.HexCoord) bool { return r.seen[c] }

// Visible reports whether the party sees c now.
func (r *Run) Visible(c ds.HexCoord) bool { return r.visible[c] }

// CanWalkTo reports whether the party may be sent to c: a floor cell it
// has seen, with no foe on it.
func (r *Run) CanWalkTo(c ds.HexCoord) bool {
	return r.Level.IsFloor(c) && r.seen[c] && !r.enemyAt(c)
}

// PlanPath returns the walk the hero sent to c itself would take, over the
// floor the party has seen; nil if there is no way there.
func (r *Run) PlanPath(c ds.HexCoord) []ds.HexCoord {
	paths, lead := r.plan(c)
	if lead < 0 {
		return nil
	}

	return paths[lead]
}

// WalkTo sends the party to c, over the floor it has seen. It reports
// whether there is a way there; there is none while the party faces foes.
func (r *Run) WalkTo(c ds.HexCoord) bool {
	if r.won || r.lost || r.facing >= 0 {
		return false
	}
	paths, lead := r.plan(c)
	if lead < 0 {
		return false
	}
	for i := range r.heroes {
		r.heroes[i].path = paths[i]
	}

	return true
}

// Stop has every hero stop at their next cell. Two who would stop on one
// cell are parted: the later goes on to the nearest free one.
func (r *Run) Stop() {
	for i := range r.heroes {
		w := &r.heroes[i]
		if len(w.path) > 1 {
			w.path = w.path[:1]
		}
		if w.step == 0 {
			w.path = nil
		}
	}

	taken := make(map[ds.HexCoord]bool)
	for i := range r.heroes {
		w := &r.heroes[i]
		end := w.end()
		if !taken[end] {
			taken[end] = true
			continue
		}
		free := nearest(end, 1, r.CanWalkTo, func(c ds.HexCoord) bool { return !taken[c] && c != r.Level.Exit })
		if len(free) == 0 {
			continue
		}
		taken[free[0]] = true
		w.path = w.walk(free[0], r.CanWalkTo)
	}
}

// Update walks the heroes dt seconds further. A hero who stops on the
// stairs takes the party down a level, or out of the dungeon from the
// last one. The party stops when it sees a pack of foes, and once the
// heroes stand still a battle with it begins: nothing moves on its own
// then, until EndBattle.
func (r *Run) Update(dt float64) Event {
	if r.won || r.lost || r.fighting {
		return EventNone
	}

	moved, down := false, false
	for i := range r.heroes {
		w := &r.heroes[i]
		w.step += dt * HeroSpeed
		arrived := false
		for len(w.path) > 0 && w.step >= 1 {
			w.step--
			w.cell = w.path[0]
			w.path = w.path[1:]
			arrived = true
		}
		if len(w.path) == 0 {
			w.step = 0
			down = down || (arrived && w.cell == r.Level.Exit)
		}
		moved = moved || arrived
	}
	if moved {
		r.look()
		r.spot()
	}
	if r.facing >= 0 {
		if r.Walking() {
			return EventNone
		}
		r.fighting = true

		return EventEncounter
	}
	if !down {
		return EventNone
	}

	if r.Level.IsLast() {
		r.won = true
		for i := range r.heroes {
			r.heroes[i].path = nil
			r.heroes[i].step = 0
		}

		return EventWon
	}
	r.enter(r.Level.Depth + 1)

	return EventDescended
}

// Gear returns what hero i wears.
func (r *Run) Gear(i int) *Equipment { return &r.gear[i] }

// Bag returns the party's things that nobody wears, in the order they
// came.
func (r *Run) Bag() []ItemID { return r.bag }

// Stash puts item id in the bag.
func (r *Run) Stash(id ItemID) { r.bag = append(r.bag, id) }

// Give has hero i put item id on, what it takes off going to the bag. It
// reports false if the item is worn nowhere.
func (r *Run) Give(i int, id ItemID) bool {
	off, ok := r.gear[i].Equip(id)
	r.bag = append(r.bag, off...)

	return ok
}

// Wear has hero i put on the thing at index n of the bag, in slot s; what
// it takes off goes to the bag in its place. It reports false, and
// changes nothing, if there is no such thing or it does not fit s.
func (r *Run) Wear(i, n int, s Slot) bool {
	if n < 0 || n >= len(r.bag) {
		return false
	}
	off, ok := r.gear[i].EquipIn(r.bag[n], s)
	if !ok {
		return false
	}
	r.bag = slices.Delete(r.bag, n, n+1)
	r.bag = slices.Insert(r.bag, n, off...)

	return true
}

// WearAny has hero i put on the thing at index n of the bag, in the slot
// Equipment.SlotFor chooses. It reports whether they did.
func (r *Run) WearAny(i, n int) bool {
	if n < 0 || n >= len(r.bag) {
		return false
	}
	s, ok := r.gear[i].SlotFor(r.bag[n])
	if !ok {
		return false
	}

	return r.Wear(i, n, s)
}

// TakeOff has hero i take off what they wear in slot s, into the bag. It
// reports whether they wore anything there.
func (r *Run) TakeOff(i int, s Slot) bool {
	id := r.gear[i].Unequip(s)
	if id == "" {
		return false
	}
	r.bag = append(r.bag, id)

	return true
}

// Packs returns the foes on this level not yet beaten.
func (r *Run) Packs() []Pack { return r.packs }

// Facing returns the pack of foes the party faces; ok is false while it
// faces none.
func (r *Run) Facing() (p Pack, ok bool) {
	if r.facing < 0 {
		return Pack{}, false
	}

	return r.packs[r.facing], true
}

// plan works out the party's walks to c: paths, by hero, and which hero
// goes to c itself, lead; lead is -1 if the party cannot go there.
//
// The cells the party goes to are c and those nearest round it. They are
// handed out one by one, c first, each to the nearest hero without one,
// so the party arrives without anyone crossing the whole group. The
// stairs are only gone to when sent there: a hero standing round c does
// not take the party down by chance.
func (r *Run) plan(c ds.HexCoord) (paths [][]ds.HexCoord, lead int) {
	if !r.CanWalkTo(c) {
		return nil, -1
	}
	dests := nearest(c, len(r.heroes), r.CanWalkTo, func(d ds.HexCoord) bool {
		return d == c || d != r.Level.Exit
	})

	steps := make([]map[ds.HexCoord]int, len(r.heroes))
	for i := range r.heroes {
		steps[i] = stepsFrom(r.heroes[i].from(), r.CanWalkTo)
	}

	paths = make([][]ds.HexCoord, len(r.heroes))
	sent := make([]bool, len(r.heroes))
	lead = -1
	for _, d := range dests {
		best := -1
		for i := range r.heroes {
			n, ok := steps[i][d]
			if !ok || sent[i] {
				continue
			}
			if best < 0 || n < steps[best][d] {
				best = i
			}
		}
		if best < 0 {
			continue
		}
		sent[best] = true
		paths[best] = r.heroes[best].walk(d, r.CanWalkTo)
		if d == c {
			lead = best
		}
	}
	// A hero left without a cell stays where they are, after the step
	// under way.
	for i := range r.heroes {
		if !sent[i] {
			paths[i] = r.heroes[i].walk(r.heroes[i].from(), r.CanWalkTo)
		}
	}

	return paths, lead
}

// enter puts the party at the way in of level depth: the first hero on
// it, the others on the floor nearest round.
func (r *Run) enter(depth int) {
	r.Level = Generate(r.Seed, depth)
	cells := nearest(r.Level.Start, r.size, r.Level.IsFloor, func(c ds.HexCoord) bool {
		return c != r.Level.Exit
	})
	r.heroes = make([]walker, len(cells))
	for i, c := range cells {
		r.heroes[i] = walker{cell: c}
	}
	// The way down heals the living, and raises the fallen at half their HP.
	for i := range r.stats {
		st := &r.stats[i]
		if st.HP > 0 {
			st.HP = st.MaxHP
		} else {
			st.HP = max(1, st.MaxHP/2) //nolint:mnd
		}
	}
	r.packs = Packs(r.Level)
	r.facing = -1
	r.fighting = false
	r.seen = make(map[ds.HexCoord]bool)
	r.look()
}

// look marks what the party sees from where the heroes still standing
// stand.
func (r *Run) look() {
	r.visible = make(map[ds.HexCoord]bool)
	for i := range r.heroes {
		if r.stats[i].HP <= 0 {
			continue
		}
		for c := range Visible(r.Level, r.heroes[i].cell, SightRadius) {
			r.visible[c] = true
			r.seen[c] = true
		}
	}
}

// spot has the party face the first pack it sees a foe of, stopping it
// where it is.
func (r *Run) spot() {
	if r.facing >= 0 {
		return
	}
	for i, p := range r.packs {
		for _, e := range p.Enemies {
			if r.visible[e.Cell] {
				r.facing = i
				r.Stop()

				return
			}
		}
	}
}

// enemyAt reports whether a foe not yet beaten stands on c.
func (r *Run) enemyAt(c ds.HexCoord) bool { return r.packAt(c) >= 0 }

// packAt returns the index of the pack a foe of which stands on c, or -1.
func (r *Run) packAt(c ds.HexCoord) int {
	for i, p := range r.packs {
		for _, e := range p.Enemies {
			if e.Cell == c {
				return i
			}
		}
	}

	return -1
}

// from returns the cell the hero is about to stand on: a step under way is
// finished before any new walk.
func (w *walker) from() ds.HexCoord {
	if len(w.path) > 0 && w.step > 0 {
		return w.path[0]
	}

	return w.cell
}

// end returns the cell the hero stops on.
func (w *walker) end() ds.HexCoord {
	if len(w.path) == 0 {
		return w.cell
	}

	return w.path[len(w.path)-1]
}

// walk returns the hero's way to c over walkable cells, the step under way
// first; nil if there is none.
func (w *walker) walk(c ds.HexCoord, walkable func(ds.HexCoord) bool) []ds.HexCoord {
	from := w.from()
	path := FindPath(from, c, walkable)
	if from != c && len(path) == 0 {
		return nil
	}
	if from != w.cell {
		path = append([]ds.HexCoord{from}, path...)
	}

	return path
}

// nearest returns up to n cells nearest to from, from itself first, going
// over walkable cells: those that take accepts.
func nearest(from ds.HexCoord, n int, walkable, take func(ds.HexCoord) bool) []ds.HexCoord {
	var found []ds.HexCoord
	seen := map[ds.HexCoord]bool{from: true}
	queue := []ds.HexCoord{from}
	for len(queue) > 0 && len(found) < n {
		c := queue[0]
		queue = queue[1:]
		if take(c) {
			found = append(found, c)
		}
		for _, nb := range c.Neighbors() {
			if !seen[nb] && walkable(nb) {
				seen[nb] = true
				queue = append(queue, nb)
			}
		}
	}

	return found
}

// stepsFrom returns how many steps over walkable cells from is from every
// cell it reaches.
func stepsFrom(from ds.HexCoord, walkable func(ds.HexCoord) bool) map[ds.HexCoord]int {
	steps := map[ds.HexCoord]int{from: 0}
	queue := []ds.HexCoord{from}
	for len(queue) > 0 {
		c := queue[0]
		queue = queue[1:]
		for _, nb := range c.Neighbors() {
			if _, ok := steps[nb]; !ok && walkable(nb) {
				steps[nb] = steps[c] + 1
				queue = append(queue, nb)
			}
		}
	}

	return steps
}

// Visible returns the cells of l seen from from: the floor up to radius
// cells away that no wall stands in the way of, and the walls that bound
// it. A wall is seen by the floor next to it: a line to the wall itself
// would graze the walls beside it, and a corridor would show no walls.
func Visible(l *Level, from ds.HexCoord, radius int) map[ds.HexCoord]bool {
	vis := map[ds.HexCoord]bool{from: true}
	for dq := -radius; dq <= radius; dq++ {
		for dr := max(-radius, -dq-radius); dr <= min(radius, -dq+radius); dr++ {
			c := ds.HexCoord{Q: from.Q + dq, R: from.R + dr}
			if l.IsFloor(c) && (clearLine(l, from, c, 1) || clearLine(l, from, c, -1)) {
				vis[c] = true
			}
		}
	}

	for c := range vis {
		if !l.IsFloor(c) {
			continue
		}
		for _, n := range c.Neighbors() {
			if !l.IsFloor(n) {
				vis[n] = true
			}
		}
	}

	return vis
}

// clearLine reports whether no wall stands between a and b.
func clearLine(l *Level, a, b ds.HexCoord, nudge float64) bool {
	if grid.Distance(a, b) <= 1 {
		return true
	}
	line := Line(a, b, nudge)
	for _, c := range line[1 : len(line)-1] {
		if !l.IsFloor(c) {
			return false
		}
	}

	return true
}
