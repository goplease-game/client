package crawler

import (
	"math/rand/v2"
	"slices"

	"github.com/goplease-game/client/ds"
	"github.com/goplease-game/client/grid"
)

// role is what the foes make of a room; most have none.
type role int

const (
	roleNone role = iota
	// roleLair is a room with as many foes as there may be together, and a chest.
	roleLair
	// roleAmbush is one where they stand behind a rock, not to be seen from the ways in.
	roleAmbush
	// roleBarracks is one with two packs of one kind.
	roleBarracks
)

const (
	// The chances in a hundred that a level has a room of each role: never two of one.
	lairChance     = 45
	ambushChance   = 50
	barracksChance = 35
	// ambushSight is how many cells from a way in those in an ambush are still not seen.
	ambushSight = 12
	// ambushReach is how many cells apart those in an ambush are at most from the first.
	ambushReach = 3
	// barracksLong is how long a room is at least to be barracks, and barracksPacks how
	// many packs it has.
	barracksLong  = 14
	barracksPacks = 2

	// roleStream picks the rooms with a role, apart from the level's own numbers.
	roleStream = 0x401E
)

// rolesOf returns the roles of the rooms of l that have one. The same level always has the
// same ones.
func rolesOf(l *Level) map[int]role {
	rng := rand.New(rand.NewPCG(uint64(l.Seed), l.stream(roleStream))) //nolint:gosec // a game's foes, not a secret
	roles := map[int]role{}
	give := func(as role, chance int, may func(i int) bool) {
		if rng.IntN(100) >= chance { //nolint:mnd // percent
			return
		}
		for _, i := range rng.Perm(len(l.Rooms)) {
			room := l.Rooms[i]
			if roles[i] != roleNone || len(room.Cells) >= hugeCells || grid.Distance(room.Center, l.Start) <= quietRadius ||
				room.Center == l.Exit || !may(i) {
				continue
			}
			roles[i] = as

			return
		}
	}
	give(roleBarracks, barracksChance, func(i int) bool {
		long, _ := boxOf(l.Rooms[i].Cells).sides()
		return long >= barracksLong
	})
	give(roleAmbush, ambushChance, func(i int) bool { return l.ambushIn(i, maxPack) != nil })
	give(roleLair, lairChance, func(int) bool { return true })

	return roles
}

// ambushIn returns size cells of room i, close together behind a rock, that are not seen
// from any way into it; nil if there are none.
func (l *Level) ambushIn(i, size int) []ds.HexCoord {
	seen := map[ds.HexCoord]bool{}
	for _, m := range l.mouth(i) {
		for c := range Visible(l, m, ambushSight) {
			seen[c] = true
		}
	}
	inside := cellsOf(l.Rooms[i])
	for _, c := range l.Rooms[i].Cells {
		nbs := c.Neighbors()
		if !slices.ContainsFunc(nbs[:], func(n ds.HexCoord) bool { return l.Rocks[n] }) {
			continue
		}
		hides := func(o ds.HexCoord) bool {
			return inside[o] && l.IsFloor(o) && !seen[o] && o != l.Exit &&
				grid.Distance(o, c) <= ambushReach && grid.Distance(o, l.Start) > quietRadius
		}
		if !hides(c) {
			continue
		}
		if cells := nearest(c, size, func(o ds.HexCoord) bool { return inside[o] && l.IsFloor(o) }, hides); len(cells) == size {
			return cells
		}
	}

	return nil
}

// packAs puts in room i of l the foes there are for its role, but for barracks: see garrison.
func packAs(rng *rand.Rand, l *Level, i int, as role) (p Pack, ok bool) {
	size := max(2, packSize(rng, l.Depth)) //nolint:mnd // or nobody would be together
	if as == roleAmbush {
		cells := l.ambushIn(i, maxPack)
		if cells == nil {
			return Pack{}, false
		}

		return packOn(rng, l, i, 0, cells[:size]), true
	}

	return packIn(rng, l, i, min(maxPack, mostTogether(l.Depth)+1))
}

// garrison adds to packs those of room i of l, barracks: all of the kind of the first but
// those who help, and at least two together. They begin as far from its middle as they can, to have place.
func garrison(rng *rand.Rand, l *Level, packs []Pack, i int) []Pack {
	had := len(packs)
	middle := l.Rooms[i].Center
	packs = scatter(rng, l, packs, i, barracksPacks, 2, func(a, b ds.HexCoord) int { //nolint:mnd // a pair at least
		return grid.Distance(b, middle) - grid.Distance(a, middle)
	})
	if len(packs) == had {
		return packs
	}
	kind, _ := FoeByID(packs[had].Enemies[0].Foe)
	for n := had; n < len(packs); n++ {
		for j := range packs[n].Enemies {
			if e := &packs[n].Enemies[j]; e.Support {
				e.Foe = supportOf(rng, kind.Tier, kind.ID)
			} else {
				e.Foe = kind.ID
			}
		}
		packs[n].giveSkills(l.Seed, l)
	}

	return packs
}
