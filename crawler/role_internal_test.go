package crawler

import (
	"testing"

	"github.com/goplease-game/client/ds"
	"github.com/goplease-game/client/grid"
)

// Lairs are full, those in an ambush are not seen from the ways in, and barracks have two
// packs of one kind.
func TestRoles(t *testing.T) {
	t.Parallel()

	met, split := map[role]int{}, 0
	const levels = 200
	for seed := range int64(levels) {
		depth := 1 + int(seed%(MaxDepth+2))
		l := Generate(seed, depth)
		packs := Packs(l)
		for i, as := range rolesOf(l) {
			met[as]++
			var here []Pack
			for _, p := range packs {
				if p.Room == i {
					here = append(here, p)
				}
			}
			if len(here) == 0 {
				t.Errorf("seed %d depth %d: nobody in a room of role %d", seed, depth, as)
				continue
			}
			switch as {
			case roleLair:
				if n := len(here[0].Enemies); n != min(maxPack, mostTogether(depth)+1) {
					t.Errorf("seed %d depth %d: %d foes in a lair", seed, depth, n)
				}
			case roleAmbush:
				seen := map[ds.HexCoord]bool{}
				for _, m := range l.mouth(i) {
					for c := range Visible(l, m, SightRadius) {
						seen[c] = true
					}
				}
				for _, e := range here[0].Enemies {
					if seen[e.Cell] {
						t.Errorf("seed %d depth %d: a foe in an ambush is seen from the way in", seed, depth)
					}
				}
			case roleBarracks:
				if len(here) == barracksPacks {
					split++
				}
				for _, p := range here {
					for _, e := range p.Enemies {
						if !e.Support && e.Foe != here[0].Enemies[0].Foe {
							t.Errorf("seed %d depth %d: %s and %s in barracks", seed, depth, e.Foe, here[0].Enemies[0].Foe)
						}
						if p.Spot != here[0].Spot && grid.Distance(e.Cell, here[0].Enemies[0].Cell) < packsApart {
							t.Errorf("seed %d depth %d: the packs in barracks are too near", seed, depth)
						}
					}
				}
			case roleNone:
			}
		}
	}
	t.Logf("of %d levels: %v, %d barracks with two packs", levels, met, split)
	for _, as := range []role{roleLair, roleAmbush, roleBarracks} {
		if met[as] < levels/10 {
			t.Errorf("role %d is met %d times", as, met[as])
		}
	}
	if 10*split < 8*met[roleBarracks] {
		t.Errorf("only %d of %d barracks have two packs", split, met[roleBarracks])
	}
}
