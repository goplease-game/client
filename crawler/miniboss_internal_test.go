package crawler

import (
	"math/rand/v2"
	"reflect"
	"testing"

	"github.com/goplease-game/game-server/ability"
)

// There is none on the first level, and ever more of them further down.
func TestMinibossesComeWithDepth(t *testing.T) {
	t.Parallel()

	const levels = 80
	met := make([]int, MaxDepth+1)
	for depth := 1; depth <= MaxDepth; depth++ {
		for seed := range int64(levels) {
			l := Generate(seed, depth)
			packs := Packs(l)
			if seed < 5 && !reflect.DeepEqual(packs, Packs(l)) {
				t.Fatal("the same level has other minibosses")
			}
			for _, p := range packs {
				for i, e := range p.Enemies {
					if !e.Boss {
						continue
					}
					met[depth]++
					if i != 0 || e.Support || len(e.Skills) != len(foeSkills[e.Foe]) {
						t.Fatalf("a miniboss is %+v of %d", e, len(p.Enemies))
					}
					if it := ItemByID(p.prize); it == nil || it.Improved != 1 || it.Level != depth {
						t.Fatalf("a miniboss has %q on it", p.prize)
					}
				}
			}
		}
		t.Logf("level %d: %d minibosses on %d levels", depth, met[depth], levels)
	}
	if met[1] > 0 {
		t.Error("there are minibosses on the first level")
	}
	if met[2] == 0 || met[2] >= met[5] || met[5] >= met[MaxDepth] || met[MaxDepth] < levels {
		t.Errorf("minibosses by level: %v", met)
	}
}

func TestMinibossIsTheStrongestOfItsKind(t *testing.T) {
	for _, f := range Foes {
		e, boss := Enemy{Foe: f.ID, Skills: foeSkills[f.ID]}, Enemy{Foe: f.ID, Skills: foeSkills[f.ID], Boss: true}
		for depth := 1; depth <= MaxDepth; depth++ {
			u, b := e.Unit(1, depth), boss.Unit(1, depth)
			if 2*b.HP < 3*u.HP-1 || b.ATK <= u.ATK || b.MP != u.MP || b.AttackType != u.AttackType {
				t.Errorf("on level %d %s is %+v", depth, b.Name, b)
			}
			if b.Name == "" || b.Name == u.Name || b.Description == "" || b.Description == u.Description || b.Portrait == u.Portrait {
				t.Errorf("%s looks as %s does", b.Name, u.Name)
			}
			if !reflect.DeepEqual(u, f.Unit(1, depth)) {
				t.Errorf("%s is not one of its kind", u.Name)
			}
			plain, better := e.Abilities(depth), boss.Abilities(depth)
			if better[0] != plain[0] || ability.ByID(better[1]).Level != ability.ByID(plain[1]).Level+bossSkillUp {
				t.Errorf("on level %d %s has %v", depth, b.Name, better)
			}
		}
	}
}

// What a miniboss has on it is found once it is beaten.
func TestMinibossLeavesABetterThing(t *testing.T) {
	r := NewRun(1, 1)
	r.packs = r.packs[:1]
	r.packs[0].crown(rand.New(rand.NewPCG(1, 2)), 3) //nolint:gosec // a test
	prize := r.packs[0].prize
	r.facing, r.fighting = 0, true
	r.EndBattle(true, []HeroOutcome{{HP: 5, Cell: r.heroes[0].cell}})
	items, _ := r.TakeFound()
	for _, f := range items {
		if f.ID == prize {
			return
		}
	}
	t.Errorf("found %v, not %s", items, prize)
}
