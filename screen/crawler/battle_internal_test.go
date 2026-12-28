package crawler

import (
	"slices"
	"testing"

	dungeon "github.com/goplease-game/client/crawler"
	"github.com/goplease-game/client/ds"
	"github.com/goplease-game/game-server/party"
)

// TestShownIsWhatIsSeenNow checks that a cell seen before is not shown in a
// battle once it is out of sight: the heroes may not walk there.
func TestShownIsWhatIsSeenNow(t *testing.T) {
	s := &Screen{run: dungeon.NewRun(3, 1)}
	first := map[ds.HexCoord]bool{}
	for c := range s.run.Level.Floor {
		first[c] = s.Shown(c)
	}
	if !s.run.WalkTo(furthestInSight(s.run, levelCells(s.run.Level))) {
		t.Fatal("cannot walk")
	}
	for s.run.Walking() {
		s.run.Tick()
	}
	lost := 0
	for c, was := range first {
		if was && !s.run.Visible(c) {
			lost++
			if s.Shown(c) || !s.run.Seen(c) {
				t.Fatalf("%v is out of sight, and shown: %v", c, s.Shown(c))
			}
		}
	}
	if lost == 0 {
		t.Fatal("the hero lost sight of nothing: pick another walk")
	}
}

// A hero who falls in a battle won is gone from the party, and the others
// stay who they are.
func TestFallenHeroIsLost(t *testing.T) {
	heroes := make([]Hero, 0, 3)
	for _, name := range []string{"Bas", "Grit", "Silver"} {
		heroes = append(heroes, Hero{Unit: party.Unit{Name: name, HP: 20, ATK: 2, MP: 3}, Weapon: dungeon.ItemGladius})
	}
	s := NewScreen(heroes, nil, func() int64 { return 3 })

	// Toward the first foe, as near as the party sees, until it attacks.
	foe := s.run.Packs()[0].Enemies[0].Cell
	way := dungeon.FindPath(s.run.Hero(0), foe, s.run.Level.IsFloor)
	for range 100000 {
		if s.run.Fighting() {
			break
		}
		if !s.run.Walking() {
			for _, c := range slices.Backward(way) {
				if s.run.WalkTo(c) {
					break
				}
			}
		}
		s.run.Tick()
	}
	b, ok := s.battle()
	if !ok {
		t.Fatal("no battle")
	}

	out := make([]dungeon.HeroOutcome, len(b.Heroes))
	for i := range out {
		out[i] = dungeon.HeroOutcome{HP: 5 + i, Cell: b.Field.Heroes[i]}
	}
	out[1].HP = 0
	s.EndBattle(&dungeon.Outcome{End: dungeon.Won, Heroes: out}, [][]Better{{{dungeon.SkillStab, dungeon.MaxSkillLevel}}, {{dungeon.SkillCleave, 2}}, nil})
	if s.run.Heroes() != 2 || len(s.heroes) != 2 || s.heroes[0].Name != "Bas" || s.heroes[1].Name != "Silver" { //nolint:goconst // a name in a test
		t.Fatalf("%d heroes left, %d on screen", s.run.Heroes(), len(s.heroes))
	}
	if cards := heroCards(s.run, s.heroes); cards[1].name != "Silver" || cards[1].hp != 7 {
		t.Fatalf("the second card is %+v", cards[1])
	}
	// What the fallen had learnt is of no interest any more.
	if len(s.loot) != 2 || said(s.loot[0]) != "Bas has mastered Stab" || !s.loot[0].gold || s.loot[1].gold || s.loot[1].text != "Grit is lost forever" {
		t.Fatalf("the player is told %v", s.loot)
	}
	if len(s.party) != 3 {
		t.Fatal("a new adventure begins without the fallen")
	}
}
