package crawler

import (
	"slices"
	"testing"

	"github.com/goplease-game/client/asset"
	"github.com/goplease-game/client/ds"
	"github.com/goplease-game/client/grid"
)

func TestEveryFoeHasItsPortrait(t *testing.T) {
	for _, f := range Foes {
		if asset.Load("units/"+f.Portrait+".png") == nil {
			t.Errorf("%s has no portrait %q", f.Name, f.Portrait)
		}
		if got, ok := FoeByID(f.ID); !ok || got.Name != f.Name {
			t.Errorf("%s is not found by its id", f.Name)
		}
	}
}

func TestPacksStandApart(t *testing.T) {
	t.Parallel()

	packs := 0
	for seed := range int64(20) {
		for depth := 1; depth <= MaxDepth; depth++ {
			l := Generate(seed, depth)
			taken := make(map[ds.HexCoord]bool)
			for _, p := range Packs(l) {
				packs++
				if len(p.Enemies) == 0 || len(p.Enemies) > maxPack {
					t.Fatalf("seed %d depth %d: a pack of %d", seed, depth, len(p.Enemies))
				}
				for _, e := range p.Enemies {
					f, ok := FoeByID(e.Foe)
					switch {
					case !ok:
						t.Fatalf("no foe %q", e.Foe)
					case f.From > depth:
						t.Fatalf("depth %d: %s is met from %d", depth, f.Name, f.From)
					case !l.IsFloor(e.Cell) || e.Cell == l.Exit || taken[e.Cell]:
						t.Fatalf("seed %d depth %d: a foe on %v", seed, depth, e.Cell)
					case grid.Distance(e.Cell, l.Start) <= quietRadius:
						t.Fatalf("seed %d depth %d: a foe by the way in", seed, depth)
					}
					taken[e.Cell] = true
				}
			}
			if !samePacks(Packs(l), Packs(Generate(seed, depth))) {
				t.Fatalf("seed %d depth %d: the foes change", seed, depth)
			}
		}
	}
	if packs == 0 {
		t.Fatal("no level has foes")
	}
}

func TestPartyFacesFoesItComesNear(t *testing.T) {
	r := NewRun(3, PartySize)
	for c := range r.Level.Floor {
		r.seen[c] = true
	}
	if len(r.packs) == 0 {
		t.Skip("no foes on this level")
	}
	before := len(r.packs)
	foe := r.packs[0].Enemies[0].Cell
	if r.CanWalkTo(foe) {
		t.Fatal("the party may walk onto a foe")
	}

	walkIntoFoes(t, r, foe)
	p, ok := r.Facing()
	if !ok || len(p.Enemies) == 0 {
		t.Fatal("the party faces nobody")
	}
	if r.WalkTo(r.Level.Exit) {
		t.Fatal("the party walks away from the foes it faces")
	}
	for range 60 {
		r.Update(1.0 / 60) //nolint:mnd
	}
	if r.Walking() {
		t.Fatal("the party walks on, facing foes")
	}
	b, ok := r.Battlefield()
	if !ok || !r.Fighting() || len(b.Foes) != len(p.Enemies) || len(b.Heroes) != PartySize {
		t.Fatal("no battle with the pack")
	}
	checkBattlefield(t, b)

	checkSeesFromBattle(t, r, b)

	r.gear[1], r.bag = Equipment{}, nil
	r.gear[1].Equip(ItemGladius)
	r.gear[2].Equip(ItemStiletto)
	fallen := r.EndBattle(true, []HeroOutcome{{HP: 3, Cell: b.Heroes[0]}, {HP: 0, Cell: b.Heroes[1]}})
	if !slices.Equal(fallen, []int{1}) || r.Heroes() != PartySize-1 || !slices.Contains(r.Bag(), ItemGladius) {
		t.Fatalf("fallen %v, %d heroes left, bag %v", fallen, r.Heroes(), r.Bag())
	}
	if r.Fighting() || len(r.packs) != before-1 {
		t.Fatal("the beaten pack is still on the level")
	}
	if r.Stats(0).HP != 3 || r.Gear(1).In(SlotMainHand) != ItemStiletto || r.Hero(0) != b.Heroes[0] {
		t.Fatal("the heroes did not come out of the battle as it went")
	}
	if _, ok := r.Facing(); ok || !r.WalkTo(r.Level.Exit) {
		t.Fatal("the party cannot go on after the fight")
	}
}

// walkIntoFoes sends the party at the foe on cell until a battle begins. It
// fails t unless that is when a hero is within a foe's aggression radius, and
// the party has stopped on seeing the pack before. The rocks are taken away
// first: from behind one a pack may attack the moment it is seen.
func walkIntoFoes(t *testing.T, r *Run, foe ds.HexCoord) {
	t.Helper()
	for c := range r.Level.Rocks {
		r.Level.Floor[c], r.seen[c] = true, true
	}
	round := foe.Neighbors()
	i := slices.IndexFunc(round[:], r.CanWalkTo)
	if i < 0 {
		t.Fatal("no way to the foe")
	}
	goal := round[i]
	stopped := false
	for range 100000 {
		if _, facing := r.Facing(); !facing && !r.Walking() {
			stopped = stopped || slices.ContainsFunc(r.packs, func(p Pack) bool { return p.noticed })
			r.WalkTo(goal)
		}
		switch r.Update(1.0 / 60) { //nolint:mnd
		case EventEncounter:
			p, _ := r.Facing()
			if !slices.ContainsFunc(p.Enemies, r.provokes) {
				t.Fatal("a battle begins with no hero near the foes")
			}
			if !stopped {
				t.Fatal("the party did not stop on seeing the foes")
			}

			return
		case EventNone:
			if _, facing := r.Facing(); !facing && slices.ContainsFunc(r.packs, func(p Pack) bool {
				return slices.ContainsFunc(p.Enemies, r.provokes)
			}) {
				t.Fatal("a hero is near a foe and it does nothing")
			}
		default:
			t.Fatal("the party left the level")
		}
	}
	t.Fatal("the party never met a foe")
}

func TestAggroGrowsWithDepth(t *testing.T) {
	t.Parallel()

	for depth, most := range map[int]int{1: 3, 3: 3, 4: 4, 6: 4, 7: 5, MaxDepth: 5} {
		met := map[int]bool{}
		for seed := range int64(20) {
			for _, p := range Packs(Generate(seed, depth)) {
				for _, e := range p.Enemies {
					met[e.Aggro] = true
				}
			}
		}
		for ar := range met {
			if ar < minAggro || ar > most {
				t.Errorf("depth %d: a foe with aggression radius %d", depth, ar)
			}
		}
		if len(met) != most-minAggro+1 {
			t.Errorf("depth %d: aggression radii %v, want every one up to %d", depth, met, most)
		}
	}
}

// checkSeesFromBattle fails t unless a hero moved in battle b sees from
// where they stand, and the heroes not on the board stay as they are.
func checkSeesFromBattle(t *testing.T, r *Run, b Battlefield) {
	t.Helper()
	to := b.Foes[0].Cell
	for _, nb := range to.Neighbors() {
		if r.Level.IsFloor(nb) && !slices.Contains(b.Heroes, nb) && !slices.Contains(foeCells(b.Foes), nb) {
			to = nb
			break
		}
	}
	r.MoveInBattle([]HeroOutcome{{HP: 5, Cell: to}, {HP: -1}})
	if r.Hero(0) != to || r.Stats(0).HP != 5 || !r.Visible(to) || r.Hero(1) != b.Heroes[1] {
		t.Fatal("the party does not see from where it fights")
	}
}

// checkBattlefield fails t unless every fighter of b stands on a board cell
// of their own, on a board of the level's floor.
func checkBattlefield(t *testing.T, b Battlefield) {
	t.Helper()
	on := map[ds.HexCoord]bool{}
	for _, c := range b.Cells {
		on[c] = true
	}
	taken := map[ds.HexCoord]bool{}
	for _, c := range append(slices.Clone(b.Heroes), foeCells(b.Foes)...) {
		if !on[c] || taken[c] {
			t.Fatalf("fighter at %v is off the board or shares a cell", c)
		}
		taken[c] = true
	}
	if len(b.Cells) < len(b.Heroes)+len(b.Foes) {
		t.Fatal("the board is smaller than the fighters")
	}
}

func foeCells(foes []Enemy) []ds.HexCoord {
	cells := make([]ds.HexCoord, 0, len(foes))
	for _, e := range foes {
		cells = append(cells, e.Cell)
	}

	return cells
}

func samePacks(a, b []Pack) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].Room != b[i].Room || len(a[i].Enemies) != len(b[i].Enemies) {
			return false
		}
		for j := range a[i].Enemies {
			if a[i].Enemies[j] != b[i].Enemies[j] {
				return false
			}
		}
	}

	return true
}

func TestFoesGrowWithDepth(t *testing.T) {
	for _, f := range Foes {
		if u := f.Unit(1, f.From); f.HP <= 0 || u.HP != f.HP || u.ATK != f.ATK || u.MP != f.MP {
			t.Errorf("%s first has %d HP, %d ATK and %d MP", f.Name, u.HP, u.ATK, u.MP)
		}
		for depth := f.From + 1; depth <= MaxDepth; depth++ {
			was, now := f.Unit(1, depth-1), f.Unit(1, depth)
			if now.HP <= was.HP || now.ATK < was.ATK || now.MP != was.MP {
				t.Errorf("%s on level %d: %d HP, %d ATK; a level above: %d and %d", f.Name, depth, now.HP, now.ATK, was.HP, was.ATK)
			}
		}
		hp, atk := f.StatsOn(MaxDepth)
		t.Logf("%s on level %d: %d HP, %d ATK", f.Name, MaxDepth, hp, atk)
	}
	if hp, atk := Foes[0].StatsOn(9); hp != 13 || atk != 6 {
		t.Errorf("a goblin on level 9 has %d HP and %d ATK", hp, atk)
	}
}
