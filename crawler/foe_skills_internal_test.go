package crawler

import (
	"reflect"
	"slices"
	"testing"

	"github.com/goplease-game/game-server/ability"
)

func TestEveryFoeHasSkillsToGet(t *testing.T) {
	all := append([]Foe{chok, chuk}, Foes...)
	for _, f := range append(all, Farm...) {
		for _, id := range supportSkills[f.ID] {
			if ability.ByID(id).ID != id {
				t.Errorf("%s has no skill %q", f.Name, id)
			}
		}
		if len(foeSkills[f.ID]) == 0 {
			t.Errorf("%s can have no skill", f.Name)
		}
		if beasts[f.ID] && f.basicAttack() != ability.AdventureBite {
			t.Errorf("%s does not bite", f.Name)
		}
		for _, id := range foeSkills[f.ID] {
			ab := ability.ByID(id)
			if ab.ID != id || ab.IsBasicAttack() {
				t.Errorf("%s has no skill %q", f.Name, id)
			}
			if f.Ranged && ab.Range == 1 && !ab.IsPassive {
				t.Errorf("%s shoots, and has to come up for %s", f.Name, ab.Name)
			}
		}
	}
}

// One foe of a pack has a skill on the first level, all on the last, and in between ever more.
func TestSkillsComeWithDepth(t *testing.T) {
	share := make([]float64, MaxDepth+1)
	for depth := 1; depth <= MaxDepth; depth++ {
		foes, skilled, two := 0, 0, 0
		for seed := range int64(60) {
			l := Generate(seed, depth)
			packs := Packs(l)
			if !reflect.DeepEqual(packs, Packs(l)) {
				t.Fatal("the same level has other foes")
			}
			for _, p := range packs {
				if _, boss := p.Boss(); boss {
					continue // see courts
				}
				n := 0
				for _, e := range p.Enemies {
					if len(e.Skills) > 0 {
						n++
					}
					if len(e.Skills) > 1 {
						two++
						if e.Skills[0] == e.Skills[1] {
							t.Fatalf("a foe has %s twice", e.Skills[0])
						}
					}
				}
				if depth == 1 && n != 1 || depth == MaxDepth && n != len(p.Enemies) || n == 0 {
					t.Fatalf("level %d: %d of %d have a skill", depth, n, len(p.Enemies))
				}
				foes += len(p.Enemies)
				skilled += n
			}
		}
		share[depth] = float64(skilled) / float64(foes)
		t.Logf("level %d: %.0f%% of the foes have a skill, %.0f%% two", depth, 100*share[depth], 100*float64(two)/float64(foes))
		if depth == 1 && two > 0 {
			t.Error("a foe of the first level has two skills")
		}
	}
	if share[5] >= share[MaxDepth] {
		t.Errorf("no more skills on the last level than halfway: %v", share)
	}
}

func TestFoesUseTheirSkillsAtALevel(t *testing.T) {
	e := Enemy{Foe: FoeSnake, Skills: []ability.ID{ability.AdventureVenomousBite}}
	for depth, level := range map[int]int{1: 1, 2: 1, 3: 2, MaxDepth: 5} {
		want := []ability.ID{ability.AdventureBite, ability.AtLevel(ability.AdventureVenomousBite, level)}
		if got := e.Abilities(depth); !reflect.DeepEqual(got, want) {
			t.Errorf("on level %d it can %v, not %v", depth, got, want)
		}
	}
	e.Depth = MaxDepth
	if got := e.Abilities(1)[1]; got != ability.AtLevel(ability.AdventureVenomousBite, 5) {
		t.Errorf("one as tough as from the last level has %s", got)
	}
}

// Most of a pack are of a kind, and the last of three or more helps the others.
func TestPacksAreOfAKind(t *testing.T) {
	others, same, helped := 0, 0, 0
	for depth := 1; depth <= MaxDepth; depth++ {
		for seed := range int64(60) {
			for _, p := range Packs(Generate(seed, depth)) {
				if _, boss := p.Boss(); boss {
					continue
				}
				last := len(p.Enemies) - 1
				for i, e := range p.Enemies {
					if e.Support != (last >= 2 && i == last) {
						t.Fatalf("number %d of %d helps: %v", i+1, last+1, e.Support)
					}
					if e.Support {
						helped++
						if e.Foe == p.Enemies[0].Foe || len(e.Skills) == 0 || !slices.Contains(supportSkills[e.Foe], e.Skills[0]) {
							t.Fatalf("%s with %v helps %s", e.Foe, e.Skills, p.Enemies[0].Foe)
						}
					} else if i > 0 {
						others++
						if e.Foe == p.Enemies[0].Foe {
							same++
						}
					}
				}
			}
		}
	}
	if share := 100 * same / others; share < 70 || share > 90 || helped == 0 {
		t.Errorf("%d%% are as the first, %d help", share, helped)
	}
}
