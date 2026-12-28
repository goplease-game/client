package crawler

import (
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/goplease-game/client/ds"
)

// There is a place for a secret room on every level, away from everything, and
// one wall between it and the floor.
func TestHideoutHasAPlace(t *testing.T) {
	t.Parallel()

	for seed := int64(1); seed <= 40; seed++ {
		for depth := 1; depth <= MaxDepth; depth++ {
			l := Generate(seed, depth)
			h := l.digHideout(rand.New(rand.NewPCG(uint64(seed), uint64(depth))))
			if h == nil {
				t.Fatalf("seed %d depth %d: no place", seed, depth)
			}
			for _, c := range slices.Concat(h.Cells, h.Passage) {
				nbs := c.Neighbors()
				if l.IsFloor(c) || l.LockedDoor(c) || l.inVault(c) {
					t.Fatalf("seed %d depth %d: the room is dug through something", seed, depth)
				}
				if got := slices.ContainsFunc(nbs[:], l.IsFloor); got != (c == h.Entrance()) {
					t.Fatalf("seed %d depth %d: %v by the floor: %v", seed, depth, c, got)
				}
			}
			if !l.IsWall(h.Entrance()) {
				t.Fatalf("seed %d depth %d: the way in is no wall", seed, depth)
			}
		}
	}
}

// A level has one in 15 of 100, and in 15 more with each one missed.
func TestHideoutGetsLikelier(t *testing.T) {
	const runs = 150
	for _, misses := range []int{0, 3, 6} {
		had := 0
		for seed := range int64(runs) {
			r := &Run{Seed: seed, size: 1, stats: make([]Stats, 1), gear: make([]Equipment, 1),
				skills: make([]skillBook, 1), hidden: make([]int, 1), hideoutMisses: misses}
			r.enter(1)
			if r.Level.Hideout != nil {
				had++
			}
		}
		want := min(100, hideoutChance*(1+misses))
		if got := 100 * had / runs; got < want-10 || got > want+10 || want == 100 && got != 100 {
			t.Errorf("%d levels missed: %d%% have one, want %d%%", misses, got, want)
		}
	}
}

func TestHideoutMissesAreCounted(t *testing.T) {
	r := NewRun(1, 1)
	r.Level.Hideout = nil
	r.enter(2)
	if r.hideoutMisses != 1 {
		t.Fatalf("%d missed after a level without one", r.hideoutMisses)
	}
	r.Level.Hideout = &Hideout{}
	r.enter(3)
	if r.hideoutMisses != 2 {
		t.Fatalf("%d missed after one not found", r.hideoutMisses)
	}
	r.Level.Hideout = &Hideout{Open: true}
	r.enter(4)
	if r.hideoutMisses != 0 {
		t.Fatalf("%d missed after one found", r.hideoutMisses)
	}
}

// withHideout returns a run on level depth, nobody else on it, with a secret
// room of has given away by sign, all the floor seen.
func withHideout(t *testing.T, seed int64, depth int, sign Sign, has contents) *Run {
	t.Helper()
	r := NewRun(seed, 2)
	r.enter(depth)
	rng := rand.New(rand.NewPCG(uint64(seed), 1))
	r.packs, r.chests, r.foes = nil, nil, 0
	r.hasStranger, r.hasWhisperer = false, false
	h := r.Level.digHideout(rng)
	h.has, h.Sign = has, sign
	h.keeper, _ = r.absentKeeper(rng)
	if sign == SignButton {
		var ok bool
		if h.Button, ok = r.buttonSpot(rng, h.Entrance()); !ok {
			t.Fatal("no place for the button")
		}
	}
	h.fill(rng, depth)
	r.Level.Hideout = h
	r.foes = len(h.foes)
	r.seenFloor = 0
	for c := range r.Level.Floor {
		r.seen[c] = true
		if !r.Level.inVault(c) {
			r.seenFloor++
		}
	}
	r.seen[h.Entrance()] = true

	return r
}

// stand puts the party round c.
func (r *Run) stand(c ds.HexCoord) {
	for i, at := range nearest(c, r.size, r.Level.IsFloor, r.Level.IsFloor) {
		r.heroes[i] = walker{cell: at}
	}
	r.look()
}

func TestSignsOpenTheHideout(t *testing.T) {
	for _, sign := range []Sign{SignCrack, SignDraft, SignButton} {
		for seed := int64(1); seed <= 8; seed++ {
			r := withHideout(t, seed, 1, sign, contents{chests: true})
			h := r.Level.Hideout
			target, from := h.Entrance(), h.Entrance()
			if sign == SignButton {
				target, from = h.Button, h.Button
			}
			if h.Noticed || r.HiddenWay(h.Entrance()) {
				t.Fatalf("sign %d is noticed from far away", sign)
			}
			nbs := from.Neighbors()
			r.stand(nbs[slices.IndexFunc(nbs[:], r.Level.IsFloor)])
			if !h.Noticed {
				t.Fatalf("sign %d is not noticed from by it", sign)
			}
			if sign == SignButton && r.pressButton() {
				continue // a hero of the two happened to stand on it
			}
			if ev := goTo(t, r, target); ev != EventSecret || !h.Open || !r.Level.connected() {
				t.Fatalf("sign %d: event %d, open %v", sign, ev, h.Open)
			}
			if r.HiddenWay(h.Entrance()) || r.pressButton() {
				t.Fatalf("sign %d: it opens again", sign)
			}
		}
	}
}

// What is in it can all be got to, and its floor, foes and chests are needed to clear the level once
// it is found; before, only the whisperer's secrets count them.
func TestHideoutContents(t *testing.T) { //nolint:gocyclo // a list of checks
	for _, has := range hideouts {
		for seed := int64(1); seed <= 12; seed++ {
			r := withHideout(t, seed, 8, SignCrack, has)
			h := r.Level.Hideout
			foes, all := r.FoesLeft()
			if r.Explored() == 100 || !r.Cleared() || (foes > 0) != has.foes || all != foes {
				t.Fatalf("%+v: not found, %d%% explored, %d of %d foes", has, r.Explored(), foes, all)
			}
			if left, all := r.ChestsLeft(); (left > 0) != has.chests || all != left || left != h.chests {
				t.Fatalf("%+v: not found, %d of %d chests left", has, left, all)
			}
			r.openHideout()
			if r.Cleared() {
				t.Fatalf("%+v: cleared as soon as it is found", has)
			}

			if n := len(r.chests); (n > 0) != has.chests || n > maxHideoutChests {
				t.Fatalf("%+v: %d chests", has, n)
			}
			if left, _ := r.FoesLeft(); left != foes || (len(r.packs) == 1) != has.foes {
				t.Fatalf("%+v: %d packs, %d foes counted", has, len(r.packs), left)
			}
			if left, _ := r.ChestsLeft(); left != h.chests || left != len(r.chests) {
				t.Fatalf("%+v: %d of %d chests count", has, left, len(r.chests))
			}
			packs := r.packs
			r.packs = nil
			for _, c := range slices.Concat(h.Passage, h.Cells) {
				r.heroes[0] = walker{cell: c}
				r.look()
			}
			if has.chests == r.Cleared() {
				t.Fatalf("%+v: cleared is %v with the chests closed", has, r.Cleared())
			}
			for i := range r.chests {
				r.chests[i].Open = true
			}
			if !r.Cleared() {
				t.Fatalf("%+v: %d%% explored, walked through and beaten", has, r.Explored())
			}
			r.packs = packs
			posts := r.Keepers()
			if (len(posts) == 1) != has.keeper {
				t.Fatalf("%+v: %d keepers", has, len(posts))
			}
			_, stairs := h.Stairs()
			if stairs != has.stairs {
				t.Fatalf("%+v: stairs %v", has, stairs)
			}

			taken := map[ds.HexCoord]bool{}
			free := func(c ds.HexCoord) bool { return r.Level.IsFloor(c) && !r.SomeoneAt(c) }
			put := func(c ds.HexCoord) {
				if taken[c] || !slices.Contains(h.Cells, c) {
					t.Fatalf("%+v: two on %v, or it is out of the room", has, c)
				}
				taken[c] = true
			}
			for _, c := range r.chests {
				put(c.Cell)
				if FindPath(r.Level.Start, c.Cell, free) == nil {
					t.Fatalf("%+v: no way to a chest", has)
				}
			}
			for _, p := range posts {
				put(p.Cell)
			}
			for _, p := range r.packs {
				if len(p.Enemies) < minHideoutPack || (p.prize == "") != has.chests {
					t.Fatalf("%+v: a pack of %d, prize %q", has, len(p.Enemies), p.prize)
				}
				for _, e := range p.Enemies {
					put(e.Cell)
					if e.Depth != 10 || e.Aggro < minAggro {
						t.Fatalf("a foe of level %d", e.Depth)
					}
				}
			}
		}
	}
}

// A secret found is worth it: there are never only foes.
func TestHideoutHasMoreThanFoes(t *testing.T) {
	for _, has := range hideouts {
		if !has.chests && !has.keeper && !has.stairs {
			t.Errorf("there may be only %+v", has)
		}
	}
}

func TestHideoutFoesLeaveAThing(t *testing.T) {
	r := withHideout(t, 1, 1, SignCrack, contents{foes: true})
	r.openHideout()
	prize := r.packs[0].prize
	r.facing, r.fighting = 0, true
	r.EndBattle(true, []HeroOutcome{{HP: 5, Cell: r.Hero(0)}, {HP: 5, Cell: r.Hero(1)}})
	if found, _ := r.TakeFound(); !slices.Contains(idsOf(found), prize) {
		t.Fatalf("found %v, not %s", found, prize)
	}
}

func TestHideoutStairsLeadTwoLevelsDown(t *testing.T) {
	r := withHideout(t, 1, 3, SignCrack, contents{stairs: true})
	r.openHideout()
	c, ok := r.Level.Hideout.Stairs()
	if !ok || !r.Level.IsStairs(c) {
		t.Fatal("no stairs in it")
	}
	for _, c := range r.Level.Hideout.Cells {
		r.seen[c] = true
	}
	for _, c := range r.Level.Hideout.Passage {
		r.seen[c] = true
	}
	if ev := goTo(t, r, c); ev != EventDescended || !r.Level.Rest {
		t.Fatalf("event %d, on level %d, past the place to rest", ev, r.Depth())
	}
	if ev := walkToExit(t, r); ev != EventDescended || r.Level.Rest || r.Depth() != 5 {
		t.Fatalf("event %d, on level %d", ev, r.Depth())
	}
	rng := rand.New(rand.NewPCG(1, 2))
	for depth, may := range map[int]bool{
		MaxDepth - 2: true, MaxDepth - 1: false, MaxDepth: false, MaxDepth + 1: true,
		2*MaxDepth - 2: true, 2*MaxDepth - 1: false, 2 * MaxDepth: false,
	} {
		r.Level = &Level{Depth: depth}
		found := false
		for range 1000 {
			found = found || r.contentsOf(rng).stairs
		}
		if found != may {
			t.Errorf("stairs of a secret room on level %d: %t", depth, found)
		}
	}
}
