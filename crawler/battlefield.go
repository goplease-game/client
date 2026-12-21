package crawler

import (
	"slices"

	"github.com/goplease-game/client/ds"
	"github.com/goplease-game/client/grid"
)

// Battlefield is where the party fights the pack it faces: the whole floor
// of the level, but for where the other packs stand. Its cells are the
// level's.
type Battlefield struct {
	Cells  []ds.HexCoord
	Center ds.HexCoord // the cell in the middle of the board
	// Heroes holds where each hero stands, by hero; a fallen hero, who does
	// not fight, where they fell.
	Heroes []ds.HexCoord
	Foes   []Enemy
}

// HeroOutcome is how a hero came out of a battle: their HP left, 0 if
// they fell, and where they stand.
type HeroOutcome struct {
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

	return b, true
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
		r.stats[i].HP = min(h.HP, r.stats[i].MaxHP)
	}
	if changed {
		r.look()
	}
}

// EndBattle closes the battle, as it went: won, the pack is off the level
// and the party goes on, each hero as heroes says, by hero; lost, the
// adventure is over. It does nothing out of battle.
func (r *Run) EndBattle(won bool, heroes []HeroOutcome) {
	if !r.fighting {
		return
	}
	r.fighting = false
	if !won {
		r.lost = true
		for i := range r.stats {
			r.stats[i].HP = 0
		}
		r.facing = -1

		return
	}
	r.packs = slices.Delete(r.packs, r.facing, r.facing+1)
	r.facing = -1

	taken := map[ds.HexCoord]bool{}
	for i, h := range heroes {
		if i >= len(r.heroes) || h.HP <= 0 || !r.Level.IsFloor(h.Cell) {
			continue
		}
		r.stats[i].HP = min(h.HP, r.stats[i].MaxHP)
		r.heroes[i] = walker{cell: h.Cell}
		taken[h.Cell] = true
	}
	// The fallen lie where they fell, or as near as a cell is free.
	for i, h := range heroes {
		if i >= len(r.heroes) || h.HP > 0 {
			continue
		}
		r.stats[i].HP = 0
		c := h.Cell
		if !r.Level.IsFloor(c) {
			c = r.heroes[i].cell
		}
		if taken[c] {
			c = nearest(c, 1, r.Level.IsFloor, func(d ds.HexCoord) bool { return !taken[d] })[0]
		}
		r.heroes[i] = walker{cell: c}
		taken[c] = true
	}
	r.look()
}

// field returns the floor the battle is fought on: all of it but the cells
// of the packs the party does not fight, in rows, top to bottom.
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
