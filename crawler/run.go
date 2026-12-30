package crawler

import (
	"slices"
	"time"

	"github.com/goplease-game/client/ds"
	"github.com/goplease-game/client/grid"
	"github.com/goplease-game/game-server/ability"
)

const (
	// PartySize is how many heroes at most go down the dungeon together.
	PartySize = 4
	// TicksPerSecond is how many times a second Tick is to be called.
	TicksPerSecond = 60
	// StepTicks is how many ticks a hero walks from a cell to the next. They are
	// whole numbers for an adventure to go the same anywhere, see Journal.
	StepTicks = 10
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
	EventMet             // a hero sent to the stranger is next to them: a talk begins
	EventWhisper         // a hero sent to the whisperer is next to them: a talk begins
	EventUnlocked        // a hero sent to a locked door has opened it
	EventLocked          // a hero sent to a locked door is next to it, and has no key
	// A hero sent to the keeper of a vault is next to them: a talk begins.
	EventMerchant
	EventSmith
	EventTeacher
	EventHealer
	EventGambler
	EventSecret // the party has opened the secret room
	EventCat    // the party has caught the cat
	EventFarm   // the party has come up to the farmer and his animals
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
	// found are the things found that the player has not been told of yet,
	// see TakeFound.
	found []Found
	// coins are the party's; foundCoins, those not told of yet.
	coins, foundCoins int
	// hasMap is whether the party has used chalk on this level; chalkMisses,
	// how many times in a row it has found none.
	hasMap      bool
	chalkMisses int
	// thief is the one who has come for the chalk, while he is about; thiefCame is whether he
	// ever has: he comes once in an adventure.
	thief     *thief
	thiefCame bool
	// revenge is the level from which on the avenger comes, 0 for none; stride is the step he
	// takes, once he is there.
	revenge int
	stride  stride
	// cat is the cat on the level, nil if it is not there; lore is what was between them.
	cat  *cat
	lore catLore
	// farm is the farmer and his animals, nil if they are not there; farmCame is whether they
	// ever were; friend is who of them goes with the party, "" for nobody, and mate where they are.
	farm     *farm
	farmCame bool
	friend   FoeID
	mate     mate
	// oldMap is what the party had drawn of the level when its chalk was stolen; empty if it
	// was not, or the party has a whole map again.
	oldMap map[ds.HexCoord]bool
	// hideoutMisses is how many levels in a row the party found no secret room on.
	hideoutMisses int
	// afterRest is the level the stairs of the place to rest lead to.
	afterRest int

	// stats are how tough each hero is and how hurt, by hero: wounds stay
	// from battle to battle, and the stairs down heal them. What their gear
	// adds is not in it, but for HP, which is out of all they have: see Stats.
	stats []Stats
	// skills are what each hero has learnt, by hero.
	skills []skillBook
	// hidden is how many wounds a hero has past their last HP, by hero: taking
	// off a thing that gives HP kills no one, see rewear.
	hidden []int
	// order is in what order the player has put the abilities of a hero, by hero, each as
	// placeOf has it, those they have no thing for now too; nil if in none.
	order [][]ability.ID

	// packs are the foes on this level not yet beaten; facing is the index
	// of the one the party faces, or -1; fighting is set once the heroes
	// have stopped before it, while the battle with it is on.
	packs    []Pack
	facing   int
	fighting bool
	// joined are the other packs that have joined the battle, by index.
	joined map[int]bool

	chests []Chest // the chests on this level
	foes   int     // how many foes there were on it
	// keyFound is whether the party has found the key of this level.
	keyFound bool
	// goods are what the merchant on this level sells; taught is whether the
	// teacher on it has given their point.
	goods  []Ware
	taught bool
	// noGambler is set once the party has sworn off dice.
	noGambler bool
	// dismissed are the keepers who have left this level, with nothing more to
	// offer.
	dismissed []Keeper
	// smithed is how many improvements the smith on this level has made.
	smithed int
	// games is how many times the party has played dice on this level.
	games int
	// winnings are the coins won at them, less those lost.
	winnings int

	// Strangers is how many heroes may still be met in the dungeon and join
	// the party. One stands on stranger if hasStranger is set.
	Strangers   int
	stranger    ds.HexCoord
	hasStranger bool
	// The one who sells secrets stands on whisperer if hasWhisperer is set;
	// secrets are those bought on this level.
	whisperer    ds.HexCoord
	hasWhisperer bool
	secrets      map[Secret]bool
	// talking is set while the party is on its way to talk to whoever stands
	// on talkTo, or to open the door there.
	talking bool
	talkTo  ds.HexCoord
	// opening is set while the party is on its way to open the chest on toOpen.
	opening bool
	toOpen  ds.HexCoord

	seen      map[ds.HexCoord]bool // every cell the party has seen on this level
	seenFloor int                  // how many of the seen are floor, but for the vaults'
	visible   map[ds.HexCoord]bool // the cells the party sees now
	won       bool
	lost      bool // every hero fell

	tally Tally // what the adventure came to on the levels before, and in battles
	// legs are the parts of the adventure before this level, and before is what it had
	// come to by then, see Legs.
	legs   []Leg
	before Tally

	// ticks is how many times Tick was called; journal is what the player has done, and
	// acting is not 0 while something is being done, see act.
	ticks   int
	journal Journal
	acting  int
	// unfought is what the party had seen before the battle it is in, see retrace.
	unfought *sight
}

// Stats are how tough a hero is, and how hurt: HP left of MaxHP.
type Stats struct {
	HP, MaxHP, ATK, MP int
}

// walker is a hero on the move: where they stand and where they walk.
type walker struct {
	cell ds.HexCoord   // the cell the hero stands on, or leaves
	path []ds.HexCoord // the cells still to walk, the next one first
	// step is how many ticks of StepTicks the hero is on the way from cell to path[0].
	step int
}

// NewRun starts an adventure from seed on the first level for a party of
// heroes, 1 to PartySize.
func NewRun(seed int64, heroes int) *Run {
	r := &Run{Seed: seed, size: min(max(heroes, 1), PartySize), journal: Journal{Whole: true}, lore: catLore{Chance: catChance}}
	r.gear = make([]Equipment, r.size)
	r.stats = make([]Stats, r.size)
	r.skills = make([]skillBook, r.size)
	r.hidden = make([]int, r.size)
	r.order = make([][]ability.ID, r.size)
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

// Stats returns how tough hero i is in what they wear, and how hurt.
func (r *Run) Stats(i int) Stats {
	st := r.stats[i]
	st.MaxHP = r.maxHP(i)
	st.ATK += r.gear[i].ATK()

	return st
}

// SetStats makes hero i as tough as hp, atk and mp say, without what they
// wear, and unhurt.
func (r *Run) SetStats(i, hp, atk, mp int) {
	r.hidden[i] = 0
	r.stats[i] = Stats{HP: hp + r.gear[i].HP(), MaxHP: hp, ATK: atk, MP: mp}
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

	return float64(w.cell.Q) + float64(next.Q-w.cell.Q)*w.done(),
		float64(w.cell.R) + float64(next.R-w.cell.R)*w.done()
}

// NextStep returns the cell hero i is stepping to and how far along the
// step they are, 0 to 1; ok is false while they stand still.
func (r *Run) NextStep(i int) (next ds.HexCoord, t float64, ok bool) {
	w := &r.heroes[i]
	if len(w.path) == 0 {
		return w.cell, 0, false
	}

	return w.path[0], w.done(), true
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
// has seen, with no foe and nobody to talk to on it.
func (r *Run) CanWalkTo(c ds.HexCoord) bool {
	return r.Level.IsFloor(c) && r.seen[c] && !r.enemyAt(c) && !r.sealedAt(c) && (!r.SomeoneAt(c) || r.catUnseen(c))
}

// PlanPath returns the walk the hero sent to c itself would take, over the
// floor the party has seen; nil if there is no way there. To someone to
// talk to, a locked door or a wall with something about it, it is the walk up to them.
func (r *Run) PlanPath(c ds.HexCoord) []ds.HexCoord {
	if r.goneUpTo(c) {
		if r.near(c) {
			return nil
		}
		next, ok := r.beside(c)
		if !ok {
			return nil
		}
		c = next
	}
	paths, lead := r.plan(c)
	if lead < 0 {
		return nil
	}

	return paths[lead]
}

// WalkTo sends the party to c, over the floor it has seen. It reports
// whether there is a way there; there is none while the party faces foes.
// Sent to the stranger or the whisperer, a hero goes up to them, and EventMet
// or EventWhisper follows; sent to a locked door, EventUnlocked or EventLocked; to a
// HiddenWay, EventSecret; to the cat, EventCat, if it is still there.
func (r *Run) WalkTo(c ds.HexCoord) bool {
	defer r.act(DoWalk, c.Q, c.R)()
	if r.won || r.lost || r.facing >= 0 {
		return false
	}
	at, talk := c, r.goneUpTo(c)
	if talk {
		if r.near(c) {
			r.Stop()
			r.talking, r.talkTo = true, at

			return true
		}
		next, ok := r.beside(c)
		if !ok {
			return false
		}
		c = next
	}
	paths, lead := r.plan(c)
	if lead < 0 {
		return false
	}
	r.talking, r.talkTo = talk, at
	r.opening = false
	for i := range r.heroes {
		r.heroes[i].path = paths[i]
	}

	return true
}

// WalkToStairs sends the party up to the stairs down, once it has seen them,
// but not down them: a hero stops beside. It reports whether they set out.
func (r *Run) WalkToStairs() bool {
	defer r.act(DoWalkToStairs)()
	if !r.seen[r.Level.Exit] {
		return false
	}
	c, ok := r.beside(r.Level.Exit)

	return ok && r.WalkTo(c)
}

// JumpToStairs puts the party right by the stairs down, once the level is
// cleared: there is nothing left to meet on the way. It reports whether it
// did.
func (r *Run) JumpToStairs() bool {
	defer r.act(DoJumpToStairs)()
	if r.won || r.lost || r.facing >= 0 || !r.Cleared() {
		return false
	}
	cells := nearest(r.Level.Exit, len(r.heroes), r.CanWalkTo, func(c ds.HexCoord) bool { return c != r.Level.Exit && !r.buttonAt(c) && !r.ShutChestAt(c) })
	if len(cells) < len(r.heroes) {
		return false
	}
	r.talking, r.opening = false, false
	for i, c := range cells {
		r.heroes[i] = walker{cell: c}
	}
	r.look()

	return true
}

// Stop has every hero stop at their next cell. Two who would stop on one
// cell are parted: the later goes on to the nearest free one.
func (r *Run) Stop() {
	defer r.act(DoStop)()
	r.talking, r.opening = false, false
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
		free := nearest(end, 1, r.CanWalkTo, func(c ds.HexCoord) bool {
			return !taken[c] && !r.Level.IsStairs(c) && !r.buttonAt(c) && !r.ShutChestAt(c)
		})
		if len(free) == 0 {
			continue
		}
		taken[free[0]] = true
		w.path = w.walk(free[0], r.CanWalkTo)
	}
}

// Tick walks the heroes on for one tick of TicksPerSecond. A hero who stops on the
// stairs takes the party down a level, or out of the dungeon from the
// last one. The party stops when it first sees a pack of foes, to choose a
// way, and when a hero comes within the aggression radius of one: then,
// once the heroes stand still, a battle with it begins, and nothing moves
// on its own until EndBattle.
func (r *Run) Tick() Event {
	r.acting++ // what comes of it by itself is no doing of the player
	defer func() { r.acting-- }()
	r.ticks++
	if r.won || r.lost || r.fighting {
		return EventNone
	}
	r.tally.Time += time.Second / TicksPerSecond
	r.tally.Exploring += time.Second / TicksPerSecond

	moved, down := false, false
	for i := range r.heroes {
		w := &r.heroes[i]
		w.step++
		arrived := false
		for len(w.path) > 0 && w.step >= StepTicks {
			w.step = 0
			w.cell = w.path[0]
			w.path = w.path[1:]
			arrived = true
		}
		if len(w.path) == 0 {
			w.step = 0
			down = down || (arrived && r.Level.IsStairs(w.cell))
		}
		moved = moved || arrived
	}
	// Not only as a hero steps on it: they may have been standing there.
	r.openChest()
	if moved {
		r.look()
		if r.notice() {
			r.Stop()
		}
		r.provoke()
	}
	r.moveMate()
	if r.facing < 0 {
		r.moveThief()
	}
	if r.facing < 0 {
		r.moveHunter()
	}
	if r.facing < 0 {
		r.moveCat()
	}
	if r.facing >= 0 {
		if r.Walking() {
			return EventNone
		}
		r.fighting = true
		r.keepSight()

		return EventEncounter
	}
	if r.pressButton() {
		return EventSecret
	}
	if r.talking && !r.Walking() {
		r.talking = false
		if r.near(r.talkTo) {
			return r.meet(r.talkTo)
		}
	}
	if !down || r.Sealed() {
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
	r.descend()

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
	defer r.rewear(i, r.maxHP(i))
	off, ok := r.gear[i].Equip(id)
	r.bag = append(r.bag, off...)

	return ok
}

// Wear has hero i put on the thing at index n of the bag, in slot s; what
// it takes off goes to the bag in its place. It reports false, and
// changes nothing, if there is no such thing or it does not fit s.
func (r *Run) Wear(i, n int, s Slot) bool {
	defer r.act(DoWear, i, n, int(s))()
	if n < 0 || n >= len(r.bag) {
		return false
	}
	defer r.rewear(i, r.maxHP(i))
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
	defer r.act(DoWearAny, i, n)()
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
	defer r.act(DoTakeOff, i, int(s))()
	defer r.rewear(i, r.maxHP(i))
	id := r.gear[i].Unequip(s)
	if id == "" {
		return false
	}
	r.bag = append(r.bag, id)

	return true
}

// Use uses up the bag's n-th thing and reports whether it could: only chalk
// is used from the bag, once on a level. The party draws a map of the level
// from then on, unless it is robbed of the chalk, see rouseThief.
func (r *Run) Use(n int) bool {
	defer r.act(DoUse, n)()
	if n < 0 || n >= len(r.bag) || r.bag[n] != ItemChalk || r.hasMap || r.Level.Rest {
		return false
	}
	r.bag = slices.Delete(r.bag, n, n+1)
	r.hasMap, r.oldMap = true, nil
	r.rouseThief()

	return true
}

// HasMap reports whether the party draws a map of this level.
func (r *Run) HasMap() bool { return r.hasMap }

// OldMap returns the cells on the map the party goes by since its chalk was stolen: nothing
// new is drawn on it. It is empty if the party has no such map.
func (r *Run) OldMap() map[ds.HexCoord]bool { return r.oldMap }

// OnMap reports whether c is on the map the party has, if any.
func (r *Run) OnMap(c ds.HexCoord) bool { return r.hasMap && r.seen[c] || r.oldMap[c] }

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

// goneUpTo reports whether the party sent to c stops beside it: someone to
// talk to stands there, or it is a locked door or a HiddenWay.
func (r *Run) goneUpTo(c ds.HexCoord) bool {
	return r.SomeoneAt(c) && !r.catUnseen(c) || r.Level.LockedDoor(c) || r.HiddenWay(c)
}

// meet returns what comes of a hero having gone up to c; a door there is
// opened if the party has a key.
func (r *Run) meet(c ds.HexCoord) Event {
	if k, ok := r.keeperAt(c); ok {
		return keeperEvents[k]
	}
	switch {
	case r.whispererAt(c):
		return EventWhisper
	case r.strangerAt(c):
		return EventMet
	case r.catAt(c):
		return EventCat
	case r.farmAt(c):
		return EventFarm
	case r.HiddenWay(c):
		r.openHideout()
		return EventSecret
	case r.unlock(c):
		return EventUnlocked
	case r.Level.LockedDoor(c):
		return EventLocked
	}

	return EventNone
}

// maxHP returns hero i's full HP in what they wear.
func (r *Run) maxHP(i int) int { return r.stats[i].MaxHP + r.gear[i].HP() }

// rewear fits hero i's HP to what they have changed into, was being their
// full HP before. Their wounds stay as they are, so that changing back and
// forth neither heals nor hurts; a hero has 1 HP at least.
func (r *Run) rewear(i, was int) {
	st := &r.stats[i]
	if st.HP <= 0 {
		return
	}
	hp := st.HP - r.hidden[i] + r.maxHP(i) - was
	st.HP = max(hp, 1)
	r.hidden[i] = st.HP - hp
}

// plan works out the party's walks to c: paths, by hero, and which hero
// goes to c itself, lead; lead is -1 if the party cannot go there.
//
// The cells the party goes to are c and those nearest round it. They are
// handed out one by one, c first, each to the nearest hero without one,
// so the party arrives without anyone crossing the whole group. The
// stairs, the button of a secret room and a shut chest are only gone to when sent there: a
// hero standing round c does not take the party down by chance.
func (r *Run) plan(c ds.HexCoord) (paths [][]ds.HexCoord, lead int) {
	if !r.CanWalkTo(c) {
		return nil, -1
	}
	dests := nearest(c, len(r.heroes), r.CanWalkTo, func(d ds.HexCoord) bool {
		return d == c || !r.Level.IsStairs(d) && !r.buttonAt(d) && !r.ShutChestAt(d)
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

// enter puts the party on level depth.
func (r *Run) enter(depth int) { r.arrive(Generate(r.Seed, depth)) }

// arrive puts the party at the way in of level l: the first hero on it, the
// others on the floor nearest round.
func (r *Run) arrive(l *Level) {
	if r.Level != nil {
		r.countLevel(&r.tally)
	}
	if r.Level != nil && !r.Level.Rest {
		r.tally.Passed++
		if h := r.Level.Hideout; h != nil && h.Open {
			r.hideoutMisses = 0
		} else {
			r.hideoutMisses++
		}
	}
	if r.Level != nil {
		r.closeLeg()
	}
	r.keyFound, r.taught = false, false
	r.games, r.winnings, r.smithed = 0, 0, 0
	r.dismissed = nil
	r.hasMap, r.oldMap = false, nil
	r.thief = nil
	if r.hunter() >= 0 { // he does not give up
		r.revenge = l.Depth
	}
	r.stride = stride{}
	r.Level = l
	cells := nearest(r.Level.Start, r.size, r.Level.IsFloor, func(c ds.HexCoord) bool {
		return c != r.Level.Exit
	})
	r.heroes = make([]walker, len(cells))
	for i, c := range cells {
		r.heroes[i] = walker{cell: c}
	}
	// The way down heals the party.
	for i := range r.stats {
		r.hidden[i] = 0
		r.stats[i].HP = r.maxHP(i)
	}
	r.packs, r.chests = nil, nil
	r.cat, r.farm = nil, nil
	r.hasStranger, r.hasWhisperer, r.talking, r.opening = false, false, false, false
	if l.Rest {
		r.furnishRest()
	} else {
		r.populate()
	}
	r.stockGoods()
	r.foes, _ = r.FoesLeft()
	r.secrets = make(map[Secret]bool)
	r.facing = -1
	r.fighting = false
	r.joined = nil
	r.seen = make(map[ds.HexCoord]bool)
	r.seenFloor = 0
	r.callMate()
	r.look()
}

// populate puts on the level all there is to meet and to find.
func (r *Run) populate() {
	r.packs = Packs(r.Level)
	r.chests = chestsOf(r.Level, r.packs)
	for i := range r.chests {
		r.chests[i].item = r.fresh(r.chests[i].item)
	}
	for i := range r.packs {
		if p := &r.packs[i]; p.prize != "" {
			p.prize = r.fresh(p.prize)
		}
	}
	r.replaceGambler()
	r.placeStranger()
	r.placeWhisperer()
	r.placeHideout()
	r.placeFarm()
	r.placeCat()
}

// look marks what the party sees from where the heroes still standing
// stand.
func (r *Run) look() {
	var from []ds.HexCoord
	for i := range r.heroes {
		if r.stats[i].HP > 0 {
			from = append(from, r.heroes[i].cell)
		}
	}
	r.lookFrom(from)
}

// lookFrom marks what heroes on cells from see.
func (r *Run) lookFrom(from []ds.HexCoord) {
	r.visible = make(map[ds.HexCoord]bool)
	for _, at := range from {
		for c := range Visible(r.Level, at, SightRadius) {
			r.visible[c] = true
			if !r.seen[c] && r.Level.IsFloor(c) && !r.Level.inVault(c) {
				r.seenFloor++
			}
			r.seen[c] = true
		}
	}
	r.noticeSign(from)
}

// notice marks the packs the party sees as noticed, and reports whether it
// has not seen one of them before.
func (r *Run) notice() bool {
	fresh := false
	for i := range r.packs {
		p := &r.packs[i]
		if !p.noticed && slices.ContainsFunc(p.Enemies, func(e Enemy) bool { return r.visible[e.Cell] }) {
			p.noticed, fresh = true, true
		}
	}

	return fresh
}

// provoke has the party face the first pack a hero has come too near to,
// stopping it where it is.
func (r *Run) provoke() {
	if r.facing >= 0 {
		return
	}
	for i, p := range r.packs {
		if slices.ContainsFunc(p.Enemies, r.provokes) {
			r.facing = i
			r.Stop()

			return
		}
	}
}

// provokes reports whether a hero still standing is within the aggression
// radius of e, with no wall between them.
func (r *Run) provokes(e Enemy) bool {
	for i, w := range r.heroes {
		if r.stats[i].HP > 0 && e.attacks(r.Level, w.cell) {
			return true
		}
	}

	return false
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

// done is how far the hero is on the step under way, 0 to 1.
func (w *walker) done() float64 { return float64(w.step) / StepTicks }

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
// it. The floor a hero looks across is seen too, so nothing is seen that
// stands apart from the rest. A wall is seen by the floor next to it: a line to the wall itself
// would graze the walls beside it, and a corridor would show no walls.
func Visible(l *Level, from ds.HexCoord, radius int) map[ds.HexCoord]bool {
	vis := map[ds.HexCoord]bool{from: true}
	for dq := -radius; dq <= radius; dq++ {
		for dr := max(-radius, -dq-radius); dr <= min(radius, -dq+radius); dr++ {
			c := ds.HexCoord{Q: from.Q + dq, R: from.R + dr}
			if !l.IsFloor(c) {
				continue
			}
			for _, nudge := range [2]float64{1, -1} {
				if !clearLine(l, from, c, nudge) {
					continue
				}
				for _, on := range Line(from, c, nudge) {
					vis[on] = true
				}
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
