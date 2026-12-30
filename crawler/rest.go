package crawler

import (
	"math/rand/v2"

	"github.com/goplease-game/client/ds"
	"github.com/goplease-game/client/grid"
)

const (
	// restEvery is after how many levels the party comes to a place to rest.
	restEvery = 3
	// restName is what such a place is called.
	restName = "Traveler's Rest"
	// restRadius is how many cells it reaches from its middle, and restMiddle the
	// column and the row its middle is in.
	restRadius = 4
	restMiddle = 10
	// restStream picks who else is there, besides the merchant.
	restStream = 0x4E57
	// restChestChance, restHideoutChance and restGuestChance are the chances in a
	// hundred that there is a chest there, a secret room, and one more keeper.
	restChestChance   = 10
	restHideoutChance = 10
	restGuestChance   = 10
	// restBit tells the random numbers of a place to rest from those of the level
	// before it, see Level.stream.
	restBit = 1 << 31
)

// restAfter returns the last level the party has gone past, on its way from
// level from down to level to, that has a place to rest after it; ok is false
// if none has.
func restAfter(from, to int) (depth int, ok bool) {
	depth = (to - 1) / restEvery * restEvery
	return depth, depth >= from
}

// newRest builds the place to rest after level depth: a small hall with no
// foes, where the merchant and other are. The party comes in on one side, and the
// stairs down are on the other. What else there may be, furnishRest puts in.
func newRest(seed int64, depth int, other Keeper) *Level {
	center := toAxial(restMiddle, restMiddle)
	at := func(q, r int) ds.HexCoord { return ds.HexCoord{Q: center.Q + q, R: center.R + r} }
	l := &Level{
		Depth: depth, Seed: seed, Rest: true,
		Floor: make(map[ds.HexCoord]bool), Rocks: make(map[ds.HexCoord]bool),
		Start: at(-restRadius+1, 0), Exit: at(restRadius-1, 0),
		// Straight up and down from the middle.
		Posts: []KeeperPost{{KeeperMerchant, at(1, -2)}, {other, at(-1, 2)}}, //nolint:mnd
	}
	for _, c := range disc(center, restRadius) {
		l.Floor[c] = true
	}
	// Two pillars by each of them.
	for _, c := range [...]ds.HexCoord{at(0, -3), at(3, -3), at(-3, 3), at(0, 3)} { //nolint:mnd
		delete(l.Floor, c)
		l.Rocks[c] = true
	}
	l.Rooms = []Room{{Cells: disc(center, restRadius), Center: center}}

	return l
}

// restKeeper picks who is in the place to rest after level depth besides the
// merchant. It is never the healer: the stairs down have just healed the party.
func (r *Run) restKeeper(depth int) Keeper {
	may := []Keeper{KeeperSmith, KeeperTeacher}
	if !r.noGambler {
		may = append(may, KeeperGambler)
	}
	rng := rand.New(rand.NewPCG(uint64(r.Seed), uint64(depth)<<32|restStream)) //nolint:gosec // who is met in a game, not a secret

	return may[rng.IntN(len(may))]
}

// furnishRest puts in the place to rest what it seldom has: a chest at the wall, one
// more keeper in the middle, and a secret room.
func (r *Run) furnishRest() {
	l := r.Level
	rng := rand.New(rand.NewPCG(uint64(r.Seed), l.stream(restStream))) //nolint:gosec // a game's map, not a secret
	// All are rolled whatever comes of it, so that one does not change another.
	chest, guest, hideout := rng.IntN(100) < restChestChance, rng.IntN(100) < restGuestChance, rng.IntN(100) < restHideoutChance //nolint:mnd
	middle := l.Rooms[0].Center
	if chest {
		var spots []ds.HexCoord
		for _, c := range l.Rooms[0].Cells {
			if l.IsFloor(c) && grid.Distance(c, middle) == restRadius &&
				grid.Distance(c, l.Start) > startRoom && grid.Distance(c, l.Exit) > 1 {
				spots = append(spots, c)
			}
		}
		r.chests = append(r.chests, Chest{Cell: spots[rng.IntN(len(spots))], item: r.fresh(rollLoot(rng, l.Depth))})
	}
	if guest {
		if k, ok := r.absentKeeper(rng); ok {
			l.Posts = append(l.Posts, KeeperPost{k, middle})
		}
	}
	if hideout {
		r.digSecret(rng)
	}
}

// descend takes the party down the stairs it stands on: to the level they lead
// to, or to the place to rest on the way there.
func (r *Run) descend() {
	if r.Level.Rest {
		r.enter(r.afterRest)
		return
	}
	to := r.Level.Depth + r.levelsDown()
	if depth, ok := restAfter(r.Level.Depth, to); ok {
		r.afterRest = to
		r.arrive(newRest(r.Seed, depth, r.restKeeper(depth)))

		return
	}
	r.enter(to)
}

// stream returns the stream of the random numbers of the kind stream for level l.
func (l *Level) stream(stream uint64) uint64 {
	if l.Rest {
		stream |= restBit
	}

	return uint64(l.Depth)<<32 | stream //nolint:gosec // a depth
}
