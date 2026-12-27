package crawler

import (
	"math/rand/v2"
	"slices"

	"github.com/goplease-game/client/ds"
	"github.com/goplease-game/client/grid"
	"github.com/goplease-game/game-server/ability"
	"github.com/goplease-game/game-server/party"
)

// Battlefield is where the party fights the pack it faces: the whole floor
// of the level, but for where the other packs stand. Its cells are the
// level's.
type Battlefield struct {
	Cells []ds.HexCoord
	// Walls are the cells round the floor: nobody sees or shoots through them.
	Walls  []ds.HexCoord
	Center ds.HexCoord // the cell in the middle of the board
	// Heroes holds where each hero stands, by hero; a fallen hero, who does
	// not fight, where they fell.
	Heroes []ds.HexCoord
	Foes   []Enemy
	// Packs are all the foes on the level, the pack the party faces, Foes, being
	// number Facing: the others stand off the board until they join, see
	// Lookout.Joins.
	Packs  []Pack
	Facing int
	// FoesFirst has a foe take the first turn, not a hero. Seed is what the foes decide by.
	// Both come of the seed of the adventure: the same battle begins the same.
	FoesFirst bool
	Seed      uint64
	// Allies are those who join the party for this battle, and fight as they like.
	Allies []Ally
}

// Ally is one who fights for the party, and where they stand.
type Ally struct {
	ID   FoeID // FoeCat, or one of Farm
	Cell ds.HexCoord
}

// Unit returns the ally, on level depth, as a unit of the arena in slot.
func (a *Ally) Unit(slot, depth int) party.Unit {
	if f, ok := farmFoe(a.ID); ok {
		return f.Unit(slot, depth)
	}

	return catUnit(slot, depth)
}

// Abilities returns what the ally can do: the basic attack, for they come only to help.
func (a *Ally) Abilities() []ability.ID {
	if f, ok := farmFoe(a.ID); ok {
		return []ability.ID{f.basicAttack()}
	}

	return []ability.ID{ability.AdventureBite}
}

// HeroOutcome is how a hero came out of a battle: their HP left, 0 if
// they fell, where they stand, what became of the consumable they wore, and
// what they learnt.
type HeroOutcome struct {
	HP   int
	Cell ds.HexCoord
	// UsedItem is set if they have used up their consumable and have no other on.
	UsedItem bool
	// Refills is how many more like it they put on from the bag, see Supply.
	Refills int
	// Practice is what they learnt in it, from Run.Practice; nil if nothing.
	Practice *Practice
}

// FoeOutcome is how a foe came out of a battle the party got away from: its HP
// left, 0 if it fell, and where it stands.
type FoeOutcome struct {
	HP   int
	Cell ds.HexCoord
}

// Fighting reports whether the party is in a battle with the pack it
// faces, from EventEncounter until EndBattle.
func (r *Run) Fighting() bool { return r.fighting }

// Battlefield returns where the battle the party is in is fought; ok is
// false while it is in none. Every fighter stands on a cell of the board
// of their own: one whose cell is off it stands on the free cell nearest.
func (r *Run) Battlefield() (b Battlefield, ok bool) {
	if !r.fighting {
		return Battlefield{}, false
	}
	pack := r.packs[r.facing]

	var units []ds.HexCoord
	for i := range r.heroes {
		if r.stats[i].HP > 0 {
			units = append(units, r.heroes[i].cell)
		}
	}
	for _, e := range pack.Enemies {
		units = append(units, e.Cell)
	}
	b.Center = middle(units)
	b.Cells = r.field()
	b.Walls = r.Level.walls()

	on := map[ds.HexCoord]bool{}
	for _, c := range b.Cells {
		on[c] = true
	}
	taken := map[ds.HexCoord]bool{}
	place := func(c ds.HexCoord) ds.HexCoord {
		if !on[c] || taken[c] {
			c = nearestFree(c, b.Cells, taken)
		}
		taken[c] = true

		return c
	}
	// The foes keep their cells first: they stand in the room, on the board.
	b.Packs, b.Facing = clonePacks(r.packs), r.facing
	b.Foes = slices.Clone(pack.Enemies)
	for i := range b.Foes {
		b.Foes[i].Cell = place(b.Foes[i].Cell)
	}
	b.Heroes = make([]ds.HexCoord, len(r.heroes))
	for i := range r.heroes {
		b.Heroes[i] = r.heroes[i].cell
		if r.stats[i].HP > 0 {
			b.Heroes[i] = place(b.Heroes[i])
		}
	}
	rng := rand.New(rand.NewPCG(uint64(r.Seed)+uint64(r.tally.Battles), uint64(r.Level.Depth)<<32|battleStream)) //nolint:gosec // a game, not a secret
	b.FoesFirst, b.Seed = rng.IntN(2) == 0, rng.Uint64()                                                         //nolint:mnd // a toss of a coin
	first := slices.IndexFunc(r.stats, func(st Stats) bool { return st.HP > 0 })
	if rng.IntN(100) < r.lore.Joins && len(taken) < len(b.Cells) && first >= 0 { //nolint:mnd // percent
		b.Allies = append(b.Allies, Ally{FoeCat, place(b.Heroes[first])})
	}
	if r.friend != "" && len(taken) < len(b.Cells) {
		b.Allies = append(b.Allies, Ally{r.friend, place(r.mate.cell)})
	}

	return b, true
}

// InBattle reports whether pack n of Packs is in the battle the party is in.
func (r *Run) InBattle(n int) bool { return r.fighting && (n == r.facing || r.joined[n]) }

// JoinBattle has pack n of Packs join the battle the party is in.
func (r *Run) JoinBattle(n int) {
	if !r.fighting || n < 0 || n >= len(r.packs) {
		return
	}
	if r.joined == nil {
		r.joined = make(map[int]bool)
	}
	r.joined[n] = true
}

// MoveInBattle has the heroes stand as heroes says, by hero, while the
// battle is on, and look round from there: the party sees what it sees
// from where it fights. A hero with HP below 0 there is not on the board,
// and stays as they are.
func (r *Run) MoveInBattle(heroes []HeroOutcome) {
	if !r.fighting {
		return
	}
	changed := false
	for i, h := range heroes {
		if i >= len(r.heroes) || h.HP < 0 || !r.Level.IsFloor(h.Cell) {
			continue
		}
		if r.heroes[i].cell != h.Cell || r.stats[i].HP != h.HP {
			changed = true
		}
		r.heroes[i] = walker{cell: h.Cell}
		r.stats[i].HP = min(h.HP, r.maxHP(i))
	}
	if changed {
		r.look()
	}
}

// EndBattle closes the battle, as it went: won, the foes in it are off the level
// and the party goes on, each hero as heroes says, by hero; lost, the
// adventure is over. A hero who fell in it is gone for good, what they wore
// going to the bag: fallen lists them, by who they were in the battle, in order.
// It does nothing out of battle.
func (r *Run) EndBattle(won bool, heroes []HeroOutcome) (fallen []int) {
	if !r.fighting {
		return nil
	}
	if !won {
		r.lost, r.fighting = true, false
		for i := range r.stats {
			r.stats[i].HP = 0
		}
		r.facing, r.joined = -1, nil

		return nil
	}

	return r.settle(heroes, nil)
}

// Escape closes the battle the party got away from: the foes left stand where
// foes says, by pack and foe of Battlefield.Packs, and are as hurt as it
// says; a pack with nobody left is beaten. The heroes are as EndBattle has
// them, and it returns the same.
func (r *Run) Escape(heroes []HeroOutcome, foes [][]FoeOutcome) (fallen []int) {
	if !r.fighting {
		return nil
	}
	r.tally.Escapes++

	return r.settle(heroes, foes)
}

// settle has the party go on from a battle, the foes in it being as foes
// says, by pack; those it does not hold are beaten.
func (r *Run) settle(heroes []HeroOutcome, foes [][]FoeOutcome) (fallen []int) {
	r.countBattle(heroes)
	var beaten, left []Pack
	for i, p := range r.packs {
		if !r.InBattle(i) {
			left = append(left, p)
			continue
		}
		var out []FoeOutcome
		if i < len(foes) {
			out = foes[i]
		}
		r.countSlain(p, out)
		if rest := p.survivors(out); len(rest.Enemies) > 0 {
			left = append(left, rest)
		} else {
			beaten = append(beaten, p)
		}
	}
	r.packs = left
	r.fighting, r.facing, r.joined = false, -1, nil
	r.stride = stride{} // the hunter may have to step aside

	for i, h := range heroes {
		if i < len(r.gear) {
			r.restock(i, h.Refills, h.UsedItem)
		}
	}
	for i, h := range heroes {
		if i >= len(r.heroes) || h.HP <= 0 || !r.Level.IsFloor(h.Cell) {
			continue
		}
		r.stats[i].HP = min(h.HP, r.maxHP(i))
		r.heroes[i] = walker{cell: h.Cell}
		if h.Practice != nil {
			r.skills[i] = h.Practice.book
		}
	}
	fallen = r.bury(heroes)
	if len(r.heroes) == 0 {
		r.lost = true
		return fallen
	}
	r.makeRoom()
	r.callMate()
	// The things come last: the potions drunk do not count any more, and what
	// a hero puts on adds to the HP they came out of the battle with.
	for _, p := range beaten {
		r.find(dropsOf(r.Level, p)...)
		if p.Room == thiefPack {
			r.swearRevenge()
		}
		if p.prize != "" {
			r.find(p.prize)
		}
		r.treasure(packSource + uint64(p.Room)) //nolint:gosec // an index
		r.dropKey(p)
	}
	r.look()
	r.notice() // the party stands already, there is nothing to stop

	return fallen
}

// makeRoom has those to talk to back where they were before the battle: whoever ended it
// there steps aside, to the nearest cell free. So does whoever ended it on the stairs.
func (r *Run) makeRoom() {
	aside := func(c ds.HexCoord) ds.HexCoord {
		if !r.SomeoneAt(c) && !r.Level.IsStairs(c) {
			return c
		}
		free := nearest(c, 1, r.Level.IsFloor, func(c ds.HexCoord) bool {
			return !r.SomeoneAt(c) && !r.enemyAt(c) && !r.Level.IsStairs(c) && !r.buttonAt(c) && !r.closedChestAt(c) &&
				!slices.ContainsFunc(r.heroes, func(w walker) bool { return w.cell == c })
		})
		if len(free) == 0 {
			return c
		}

		return free[0]
	}
	for i := range r.heroes {
		r.heroes[i].cell = aside(r.heroes[i].cell)
	}
	for _, p := range r.packs {
		for i := range p.Enemies {
			p.Enemies[i].Cell = aside(p.Enemies[i].Cell)
		}
	}
}

func (r *Run) closedChestAt(c ds.HexCoord) bool {
	return slices.ContainsFunc(r.chests, func(ch Chest) bool { return ch.Cell == c && !ch.Open })
}

// survivors returns the pack as it is after a battle its foes came out of as
// out says, by foe; those out does not hold fell.
func (p Pack) survivors(out []FoeOutcome) Pack {
	rest := p
	rest.Enemies, rest.hunting = nil, false
	for i, e := range p.Enemies {
		if i >= len(out) || out[i].HP <= 0 {
			rest.fallen++
			continue
		}
		e.HP, e.Cell = out[i].HP, out[i].Cell
		rest.Enemies = append(rest.Enemies, e)
	}

	return rest
}

// bury takes the heroes who fell, as heroes says, out of the party, and puts
// what they wore in the bag. It returns who they were.
func (r *Run) bury(heroes []HeroOutcome) (fallen []int) {
	for i := range min(len(heroes), len(r.heroes)) {
		if heroes[i].HP <= 0 {
			fallen = append(fallen, i)
		}
	}
	for _, i := range slices.Backward(fallen) {
		for _, s := range Slots {
			if id := r.gear[i].Unequip(s); id != "" {
				r.bag = append(r.bag, id)
			}
		}
		r.drop(i)
	}

	return fallen
}

// field returns the floor the battle is fought on: all of it but the cells
// of the packs the party does not fight, in rows, top to bottom. Those to talk to keep
// out of the way: see makeRoom.
func (r *Run) field() []ds.HexCoord {
	cells := make([]ds.HexCoord, 0, len(r.Level.Floor))
	for c := range r.Level.Floor {
		if i := r.packAt(c); i < 0 || i == r.facing {
			cells = append(cells, c)
		}
	}
	slices.SortFunc(cells, func(a, b ds.HexCoord) int {
		if a.R != b.R {
			return a.R - b.R
		}
		return a.Q - b.Q
	})

	return cells
}

// middle returns the cell nearest the middle of cells.
func middle(cells []ds.HexCoord) ds.HexCoord {
	var q, r float64
	for _, c := range cells {
		q += float64(c.Q)
		r += float64(c.R)
	}
	n := float64(len(cells))

	return RoundHex(q/n, r/n)
}

// nearestFree returns the cell of cells nearest c that taken does not
// hold, the first in cells' order among the nearest.
func nearestFree(c ds.HexCoord, cells []ds.HexCoord, taken map[ds.HexCoord]bool) ds.HexCoord {
	best, bestD := c, -1
	for _, d := range cells {
		if taken[d] {
			continue
		}
		if n := grid.Distance(c, d); bestD < 0 || n < bestD {
			best, bestD = d, n
		}
	}

	return best
}
