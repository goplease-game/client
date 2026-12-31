package crawler

import (
	"math/rand/v2"
	"slices"

	"github.com/goplease-game/client/ds"
	"github.com/goplease-game/client/grid"
)

const (
	// vaultCount is how many locked rooms every level has.
	vaultCount = 3
	// vaultRadius is how many cells from its middle a locked room reaches: it
	// has 19 cells, room for the stairs, a chest, someone to talk to and the
	// party. Its door is one cell further out, and the passage begins past it.
	vaultRadius = 2
	vaultDoor   = vaultRadius + 1
	vaultReach  = vaultDoor + 1
	// maxPassage is how many cells long the passage to a door is at most.
	maxPassage = 8

	// keyChance is the chance in a hundred that a beaten foe leaves the
	// level's key; the last ones on the level always do.
	keyChance = 5

	// vaultStream picks the random numbers the locked rooms are placed and
	// filled with, apart from the level's own; keyStream, those of the key.
	vaultStream = 0x7A17
	keyStream   = 0x6E75
)

// Vault is a small room of a level behind a locked door, off by itself in
// the rock. Until the door is opened neither the room nor the door is floor.
type Vault struct {
	Cells []ds.HexCoord
	Door  ds.HexCoord
	// Passage are the cells dug from the door to the rest of the level.
	Passage []ds.HexCoord
	Stairs  ds.HexCoord // a second way down, but on the last level
	Chest   ds.HexCoord
	Keeper  Keeper // who stands in the middle
	Open    bool

	center ds.HexCoord
}

// ring are the six ways out of a cell, each a sixth of a turn from the one
// before.
var ring = [hexSides]ds.HexCoord{{Q: 1}, {R: 1}, {Q: -1, R: 1}, {Q: -1}, {R: -1}, {Q: 1, R: -1}}

// along returns the cell n steps from c the way dir goes.
func along(c, dir ds.HexCoord, n int) ds.HexCoord {
	return ds.HexCoord{Q: c.Q + n*dir.Q, R: c.R + n*dir.R}
}

// LockedDoor reports whether there is a door on c, still locked.
func (l *Level) LockedDoor(c ds.HexCoord) bool {
	return l.vaultBehind(c) >= 0
}

// vaultBehind returns the index of the vault whose locked door is on c, or -1.
func (l *Level) vaultBehind(c ds.HexCoord) int {
	return slices.IndexFunc(l.Vaults, func(v Vault) bool { return !v.Open && v.Door == c })
}

// inVault reports whether c is a cell of a vault or its door.
func (l *Level) inVault(c ds.HexCoord) bool {
	return slices.ContainsFunc(l.Vaults, func(v Vault) bool {
		return c == v.Door || grid.Distance(c, v.center) <= vaultRadius
	})
}

// Stairs returns the stairs down the party can get to: those in the open, and
// those of the vaults opened and of the secret room, once found. On a level with a boss
// there is only the exit: no way leads round the boss.
func (l *Level) Stairs() []ds.HexCoord {
	stairs := []ds.HexCoord{l.Exit}
	if l.HasBoss() {
		return stairs
	}
	for _, v := range l.Vaults {
		if v.Open {
			stairs = append(stairs, v.Stairs)
		}
	}
	if c, ok := l.Hideout.Stairs(); ok {
		stairs = append(stairs, c)
	}

	return stairs
}

// IsStairs reports whether stairs down the party can get to are on c.
func (l *Level) IsStairs(c ds.HexCoord) bool { return slices.Contains(l.Stairs(), c) }

// digVaults puts vaultCount locked rooms in the solid rock of a cols×rows
// level, and digs a passage to the door of each. It reports false if there
// is no place for them all.
func (l *Level) digVaults(cols, rows int) bool {
	rng := rand.New(rand.NewPCG(uint64(l.Seed), uint64(l.Depth)<<32|vaultStream)) //nolint:gosec // a game's map, not a secret
	// A room, and every cell of a passage, has rock round it for the walls.
	inside := func(c ds.HexCoord, margin int) bool {
		x, y := toOffset(c)
		return x >= margin && y >= margin && x < cols-margin && y < rows-margin
	}

	cells, keepers := rng.Perm(cols*rows), rng.Perm(keeperCount) // no two alike
	for _, n := range cells {
		if len(l.Vaults) == vaultCount {
			break
		}
		center := toAxial(n%cols, n/cols)
		if !inside(center, vaultRadius+1) || !l.solid(center, vaultReach) ||
			slices.ContainsFunc(l.Vaults, func(v Vault) bool { return grid.Distance(v.center, center) < 2*vaultReach }) {
			continue
		}
		for _, side := range rng.Perm(hexSides) {
			passage := l.passage(center, ring[side], func(c ds.HexCoord) bool { return inside(c, 1) })
			if passage == nil {
				continue
			}
			for _, c := range passage {
				l.Floor[c] = true
			}
			l.Vaults = append(l.Vaults, Vault{
				Cells:   disc(center, vaultRadius),
				Door:    along(center, ring[side], vaultDoor),
				Passage: passage,
				// Across the room from the door, and beside them.
				Stairs: along(center, ring[(side+3)%hexSides], vaultRadius), //nolint:mnd
				Chest:  along(center, ring[(side+2)%hexSides], vaultRadius), //nolint:mnd
				Keeper: Keeper(keepers[len(l.Vaults)%keeperCount]),
				center: center,
			})

			break
		}
	}

	return len(l.Vaults) == vaultCount
}

// passage returns the cells to dig from the door of a vault with its middle
// at center straight on the way dir goes, up to the level's floor; nil if
// there is none near enough, or another vault is in the way.
func (l *Level) passage(center, dir ds.HexCoord, inside func(ds.HexCoord) bool) []ds.HexCoord {
	var cells []ds.HexCoord
	for n := range maxPassage {
		c := along(center, dir, vaultReach+n)
		if !inside(c) || slices.ContainsFunc(l.Vaults, func(v Vault) bool { return grid.Distance(v.center, c) <= vaultReach }) {
			return nil
		}
		cells = append(cells, c)
		nbs := c.Neighbors()
		if slices.ContainsFunc(nbs[:], l.IsFloor) {
			return cells
		}
	}

	return nil
}

// solid reports whether there is no floor up to radius cells from c.
func (l *Level) solid(c ds.HexCoord, radius int) bool {
	return !slices.ContainsFunc(disc(c, radius), l.IsFloor)
}

// disc returns the cells up to radius steps from c.
func disc(c ds.HexCoord, radius int) []ds.HexCoord {
	cells := make([]ds.HexCoord, 0, 1+hexSides*radius*(radius+1)/2) //nolint:mnd
	for q := -radius; q <= radius; q++ {
		for r := max(-radius, -q-radius); r <= min(radius, -q+radius); r++ {
			cells = append(cells, ds.HexCoord{Q: c.Q + q, R: c.R + r})
		}
	}

	return cells
}

// HasKey reports whether the party has a key to a locked door.
func (r *Run) HasKey() bool { return slices.Contains(r.bag, ItemKey) }

// unlock opens the locked door on c with a key of the party's, which is used
// up: the room behind is floor from then on, with a chest in it. It reports
// false if there is no such door or no key.
func (r *Run) unlock(c ds.HexCoord) bool {
	n, key := r.Level.vaultBehind(c), slices.Index(r.bag, ItemKey)
	if n < 0 || key < 0 {
		return false
	}
	r.bag = slices.Delete(r.bag, key, key+1)

	v := &r.Level.Vaults[n]
	v.Open = true
	r.Level.Floor[v.Door] = true
	for _, c := range v.Cells {
		r.Level.Floor[c] = true
	}
	rng := rand.New(rand.NewPCG(uint64(r.Seed)+uint64(n)+1, uint64(r.Level.Depth)<<32|vaultStream)) //nolint:gosec // a game's loot, not a secret
	r.chests = append(r.chests, Chest{Cell: v.Chest, vault: true, item: r.fresh(rollLoot(rng, r.Level.Depth))})
	r.look()

	return true
}

// dropKey gives the party the level's key if the foes of pack p, just
// beaten, had it: each may, and the last ones on the level do. There is one
// key on a level.
func (r *Run) dropKey(p Pack) {
	if r.keyFound {
		return
	}
	rng := rand.New(rand.NewPCG(uint64(r.Seed)+uint64(p.source()), uint64(r.Level.Depth)<<32|keyStream)) //nolint:gosec // a game's loot, not a secret
	found := !slices.ContainsFunc(r.packs, func(p Pack) bool { return !p.hidden })
	for range p.size() {
		found = found || rng.IntN(100) < keyChance //nolint:mnd
	}
	if found {
		r.keyFound = true
		r.find(ItemKey)
	}
}
