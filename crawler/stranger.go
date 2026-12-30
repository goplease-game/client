package crawler

import (
	"math/rand/v2"

	"github.com/goplease-game/client/ds"
	"github.com/goplease-game/client/grid"
)

const (
	// A stranger is met on level firstMeeting, and on every meetingStep-th
	// one after it: 2, 5, 8.
	firstMeeting = 2
	meetingStep  = 3
	// strangerStream picks the random numbers strangers are placed and fitted
	// out with, apart from the level's own.
	strangerStream = 0x57A6
)

// strangerClothes are what a stranger wears besides their weapon.
var strangerClothes = []Kind{KindArmor, KindPants, KindBoots}

// Stranger returns where on this level a hero stands who would join the
// party; ok is false if there is none.
func (r *Run) Stranger() (c ds.HexCoord, ok bool) {
	return r.stranger, r.hasStranger
}

// Join has the stranger on this level join the party, as tough as st says,
// and returns which hero they are now. They come with a weapon like
// weapon and clothes, as good as what is found on this level.
func (r *Run) Join(weapon ItemID, st Stats) (hero int, ok bool) {
	hero, ok = r.enlist(st)
	if !ok {
		return 0, false
	}

	rng := strangerRand(r.Level)
	r.gear[hero].Equip(weaponLike(rng, weapon, r.Level.Depth))
	for _, k := range strangerClothes {
		r.gear[hero].Equip(r.fresh(loot{kind: k, level: r.Level.Depth, seed: rng.Uint32()}.id()))
	}
	r.stats[hero].HP = r.maxHP(hero)
	r.look()

	return hero, true
}

// enlist puts the stranger on this level in the party, last, with nothing on.
func (r *Run) enlist(st Stats) (hero int, ok bool) {
	if !r.hasStranger || r.fighting || len(r.heroes) >= PartySize {
		return 0, false
	}
	hero = len(r.heroes)
	r.heroes = append(r.heroes, walker{cell: r.stranger})
	r.gear = append(r.gear, Equipment{})
	r.stats = append(r.stats, st)
	r.skills = append(r.skills, nil)
	r.hidden = append(r.hidden, 0)
	r.order = append(r.order, nil)
	r.size++
	r.Strangers--
	r.hasStranger, r.talking = false, false

	return hero, true
}

// strangerRand returns the random numbers for the stranger on level l.
func strangerRand(l *Level) *rand.Rand {
	return rand.New(rand.NewPCG(uint64(l.Seed), uint64(l.Depth)<<32|strangerStream)) //nolint:gosec // a game's hero, not a secret
}

// weaponLike returns a weapon made for level that is the base one of id, or
// id itself if there is none.
func weaponLike(rng *rand.Rand, id ItemID, level int) ItemID {
	base := ItemByID(id)
	if base == nil {
		return id
	}
	for range 200 { // one in six is
		it := loot{kind: KindWeapon, level: level, seed: rng.Uint32()}.make()
		if it.Icon == base.Icon {
			return it.ID
		}
	}

	return id
}

// placeStranger puts a stranger on the level, if one is met here. A full party
// meets them too: one may stay behind for them, see Swap.
func (r *Run) placeStranger() {
	r.hasStranger, r.talking = false, false
	l := r.Level
	if r.Strangers <= 0 || l.Depth < firstMeeting || (l.Depth-firstMeeting)%meetingStep != 0 {
		return
	}

	r.stranger, r.hasStranger = r.freeSpot(strangerRand(l))
}

// takenCells returns the cells nobody else is to stand on: the stairs, the
// chests, the foes and the stranger.
func (r *Run) takenCells() map[ds.HexCoord]bool {
	taken := map[ds.HexCoord]bool{r.Level.Start: true, r.Level.Exit: true}
	for _, c := range r.chests {
		taken[c.Cell] = true
	}
	for _, p := range r.packs {
		for _, e := range p.Enemies {
			taken[e.Cell] = true
		}
	}
	if r.hasStranger {
		taken[r.stranger] = true
	}
	for _, p := range r.Level.Posts {
		taken[p.Cell] = true
	}

	return taken
}

// freeSpot returns a random cell for someone to talk to: in a room that is
// not the one the party comes in by nor, if there is another, one with foes.
// There is floor all round it, so they block no way.
func (r *Run) freeSpot(rng *rand.Rand) (c ds.HexCoord, ok bool) {
	l := r.Level
	taken := r.takenCells()
	guarded := map[int]bool{}
	for _, p := range r.packs {
		guarded[p.Room] = true
	}

	rooms := rng.Perm(len(l.Rooms))
	for _, foes := range [2]bool{false, true} {
		for _, i := range rooms {
			if guarded[i] != foes || l.Rooms[i].Center == l.Start {
				continue
			}
			var spots []ds.HexCoord
			for _, c := range l.Rooms[i].Cells {
				if l.IsFloor(c) && l.surrounded(c) && !taken[c] {
					spots = append(spots, c)
				}
			}
			if len(spots) > 0 {
				return spots[rng.IntN(len(spots))], true
			}
		}
	}

	return ds.HexCoord{}, false
}

// strangerAt reports whether a stranger stands on c.
func (r *Run) strangerAt(c ds.HexCoord) bool {
	return r.hasStranger && r.stranger == c
}

// beside returns the cell from which at is a step away, to go to: of
// those round it, the one a hero gets to first.
func (r *Run) beside(at ds.HexCoord) (c ds.HexCoord, ok bool) {
	best := 0
	for i := range r.heroes {
		steps := stepsFrom(r.heroes[i].from(), r.CanWalkTo)
		for _, nb := range at.Neighbors() {
			n, there := steps[nb]
			if there && !r.Level.IsStairs(nb) && r.CanWalkTo(nb) && (!ok || n < best) {
				c, best, ok = nb, n, true
			}
		}
	}

	return c, ok
}

// near reports whether a hero stands next to c.
func (r *Run) near(c ds.HexCoord) bool {
	for i := range r.heroes {
		if grid.Distance(r.heroes[i].cell, c) == 1 {
			return true
		}
	}

	return false
}
