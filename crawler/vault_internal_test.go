package crawler

import (
	"slices"
	"testing"

	"github.com/goplease-game/client/ds"
	"github.com/goplease-game/client/grid"
)

func TestVaultsAreLockedAway(t *testing.T) {
	t.Parallel()

	for seed := int64(1); seed <= 20; seed++ {
		for depth := 1; depth <= MaxDepth; depth++ {
			l := Generate(seed, depth)
			if len(l.Vaults) != vaultCount {
				t.Fatalf("seed %d depth %d: %d vaults", seed, depth, len(l.Vaults))
			}
			for _, v := range l.Vaults {
				room := append([]ds.HexCoord{v.Door}, v.Cells...)
				if slices.ContainsFunc(room, l.IsFloor) || !l.LockedDoor(v.Door) || l.IsStairs(v.Stairs) {
					t.Fatalf("seed %d depth %d: a vault is open from the start", seed, depth)
				}
				if !slices.Contains(v.Cells, v.Stairs) || !slices.Contains(v.Cells, v.Chest) || v.Stairs == v.Chest {
					t.Fatalf("seed %d depth %d: a vault is not fitted out", seed, depth)
				}
				// The only floor by the room is the end of the passage, at the door.
				for _, c := range room {
					for _, nb := range c.Neighbors() {
						if l.IsFloor(nb) && (c != v.Door || nb != v.Passage[0]) {
							t.Fatalf("seed %d depth %d: a vault is reached past its door", seed, depth)
						}
					}
				}
				if FindPath(l.Start, v.Passage[0], l.IsFloor) == nil {
					t.Fatalf("seed %d depth %d: no way to a door", seed, depth)
				}
			}
		}
	}
}

// atDoor returns a run with nothing to fight whose party has seen the whole
// level and stands at the door of its first vault.
func atDoor(t *testing.T, heroes int) (*Run, *Vault) {
	t.Helper()
	r := NewRun(3, heroes)
	r.packs = nil
	v := &r.Level.Vaults[0]
	r.heroes[0] = walker{cell: v.Passage[0]}
	for c := range r.Level.Floor {
		r.seen[c] = true
	}
	r.look()
	if !r.Visible(v.Door) {
		t.Fatal("the door is not seen from before it")
	}

	return r, v
}

// toMiddle returns the way from the stairs to the middle of the vault, and on
// to the door.
func (v *Vault) toMiddle() ds.HexCoord {
	return ds.HexCoord{Q: (v.center.Q - v.Stairs.Q) / vaultRadius, R: (v.center.R - v.Stairs.R) / vaultRadius}
}

// goTo sends the party to c and returns what comes of it.
func goTo(t *testing.T, r *Run, c ds.HexCoord) Event {
	t.Helper()
	if !r.WalkTo(c) {
		t.Fatalf("cannot go to %v", c)
	}
	for range 5000 {
		if ev := r.Tick(); ev != EventNone {
			return ev
		}
		if !r.Walking() {
			break
		}
	}

	return EventNone
}

func TestDoorOpensWithAKey(t *testing.T) {
	r, v := atDoor(t, 1)
	if ev := goTo(t, r, v.Door); ev != EventLocked || v.Open {
		t.Fatalf("without a key: event %v, open %v", ev, v.Open)
	}

	r.Stash(ItemKey)
	chests := len(r.Chests())
	// From afar the hero walks up to the door first.
	r.heroes[0] = walker{cell: r.Level.Start}
	if ev := goTo(t, r, v.Door); ev != EventUnlocked || !v.Open || r.HasKey() {
		t.Fatalf("with a key: event %v, open %v, key left %v", ev, v.Open, r.HasKey())
	}
	if r.Hero(0) != v.Passage[0] || r.Level.LockedDoor(v.Door) || !r.Level.connected() {
		t.Fatal("the vault is not open")
	}
	if len(r.Chests()) != chests+1 {
		t.Fatal("no chest in the vault")
	}

	// The corners of the room are seen from inside.
	goTo(t, r, along(v.Stairs, v.toMiddle(), 1))
	r.OpenChest(v.Chest)
	ticks(r, 60*StepTicks)
	if c := r.Chests()[chests]; !c.Open || c.Cell != v.Chest {
		t.Fatal("the chest in the vault does not open")
	}
	if ev := goTo(t, r, v.Stairs); ev != EventDescended || r.Depth() != 2 {
		t.Fatalf("the stairs in the vault: event %v, level %d", ev, r.Depth())
	}
}

func TestVaultFitsTheParty(t *testing.T) {
	r, v := atDoor(t, PartySize)
	r.Stash(ItemKey)
	if ev := goTo(t, r, v.Door); ev != EventUnlocked {
		t.Fatalf("event %v", ev)
	}
	if ev := goTo(t, r, v.center); ev != keeperEvents[v.Keeper] {
		t.Fatalf("the party does not get to the keeper: event %v", ev)
	}
	for i := range r.Heroes() {
		if grid.Distance(r.Hero(i), v.center) > vaultRadius {
			t.Errorf("hero %d does not fit in", i)
		}
	}
}

func TestOneKeyOnALevel(t *testing.T) {
	early, packs := 0, 0
	for seed := int64(1); seed <= 300; seed++ {
		r := NewRun(seed, 1)
		for len(r.packs) > 0 {
			p := r.packs[0]
			had := r.keyFound
			r.packs = r.packs[1:]
			r.dropKey(p)
			if len(r.packs) > 0 && !had {
				packs += len(p.Enemies)
				if r.keyFound {
					early++
				}
			}
		}
		if keys := slices.DeleteFunc(slices.Clone(r.Bag()), func(id ItemID) bool { return id != ItemKey }); len(keys) != 1 {
			t.Fatalf("seed %d: %d keys on the level", seed, len(keys))
		}
	}
	if share := float64(early) / float64(packs); share < 0.03 || share > 0.07 {
		t.Errorf("%d of %d foes had the key", early, packs)
	}
}

// A level is cleared without its vaults, and stays so once one is opened.
func TestVaultsDoNotCountForClearing(t *testing.T) {
	r, v := atDoor(t, 1)
	r.Level.Hideout = nil // it counts too, see TestHideoutContents
	for i := range r.chests {
		r.chests[i].Open = true
	}
	r.seenFloor = len(r.Level.Floor) // all of it, as atDoor has seen it
	if !r.Cleared() {
		t.Fatalf("not cleared: explored %d%%", r.Explored())
	}
	_, chests := r.ChestsLeft()

	r.Stash(ItemKey)
	for _, step := range []ds.HexCoord{v.Door, along(v.center, v.toMiddle(), 1)} {
		goTo(t, r, step)
		left, all := r.ChestsLeft()
		if !r.Cleared() || r.Explored() != 100 || left != 0 || all != chests {
			t.Fatalf("with a vault open: explored %d%%, %d of %d chests left", r.Explored(), left, all)
		}
	}
	if !v.Open {
		t.Fatal("the vault is not open")
	}
}

// Below the last level there is nothing: a vault there has no way down.
func TestNoStairsInTheVaultsOfTheLastLevel(t *testing.T) {
	for depth, want := range map[int]int{MaxDepth - 1: 1 + vaultCount, MaxDepth: 1} {
		l := Generate(1, depth)
		for i := range l.Vaults {
			l.Vaults[i].Open = true
		}
		if got := l.Stairs(); len(got) != want || got[0] != l.Exit {
			t.Errorf("on level %d of %d the stairs are %v", depth, MaxDepth, got)
		}
		for _, v := range l.Vaults {
			if l.IsStairs(v.Stairs) == l.IsLast() {
				t.Errorf("on level %d there are stairs in a vault: %v", depth, l.IsStairs(v.Stairs))
			}
		}
	}
}
