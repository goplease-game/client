package crawler

import (
	"slices"
	"testing"

	dungeon "github.com/goplease-game/client/crawler"
	"github.com/goplease-game/client/ds"
	"github.com/goplease-game/client/grid"
	"github.com/goplease-game/game-server/party"
	"github.com/hajimehoshi/ebiten/v2"
)

func TestAdventureStartsWithThoseWhoSetOut(t *testing.T) {
	hero := func(name string) Hero {
		return Hero{Unit: party.Unit{Name: name, HP: 20, ATK: 2, MP: 3}, Weapon: dungeon.ItemGladius}
	}
	s := NewScreen([]Hero{hero("Bas")}, []Hero{hero("Grit"), hero("Mist")}, func() int64 { return 1 })
	s.heroes = append(s.heroes, s.strangers[0])
	s.strangers = s.strangers[1:]

	s.NewAdventure()
	if len(s.heroes) != 1 || s.heroes[0].Name != "Bas" || len(s.strangers) != 2 || s.run.Strangers != 2 {
		t.Errorf("a new adventure has %d heroes, %d to meet", len(s.heroes), len(s.strangers))
	}
}

func TestStairsButtonShowsOnlyWhenOfUse(t *testing.T) {
	s := NewScreen([]Hero{{Unit: party.Unit{Name: "Bas", HP: 20}, Weapon: dungeon.ItemGladius}}, nil, func() int64 { return 1 })
	s.Resize(1200, 800)
	if s.stairsOffScreen() {
		t.Fatal("the button shows without a map")
	}
	s.run.Stash(dungeon.ItemChalk)
	if !s.run.Use(len(s.run.Bag()) - 1) {
		t.Fatal("the chalk was not used")
	}
	if s.run.Seen(s.run.Level.Exit) || s.stairsOffScreen() {
		t.Fatal("the button shows before the stairs are found")
	}

	// The party comes to know of the stairs where it stands.
	s.run.Level.Exit = s.run.Hero(0)
	if s.stairsOffScreen() {
		t.Fatal("the button shows with the stairs on the screen")
	}
	s.camX += 5000
	if !s.stairsOffScreen() {
		t.Fatal("the button does not show with the stairs off the screen")
	}

	s.updateStairsBtn()
	s.hud.Draw(ebiten.NewImage(1200, 800)) // lays it out
	if btn, m := s.stairsBtn.GetWidget().Rect, s.mini.rect(1200, 800); btn.Min.X != m.Min.X || btn.Max.X != m.Max.X ||
		btn.Min.Y != m.Max.Y+stairsBtnGap {
		t.Errorf("the button is at %v, the mini-map at %v", btn, m)
	}
}

// Whoever is found to talk to stays in view out of sight, faint, as the foes.
func TestNPCsShowInTheFog(t *testing.T) {
	const tick = 1.0 / 60
	s := NewScreen([]Hero{{Unit: party.Unit{Name: "Bas", HP: 20}, Weapon: dungeon.ItemGladius}}, nil, func() int64 { return 1 })
	clearOfFoes(s.run)
	npc, ok := s.run.Whisperer()
	if !ok {
		t.Fatal("there is no whisperer")
	}
	// goTo walks the hero to the first cell known that to accepts.
	goTo := func(to func(ds.HexCoord) bool) {
		for _, c := range s.cells {
			if c != s.run.Level.Exit && s.run.CanWalkTo(c) && to(c) && s.run.WalkTo(c) {
				break
			}
		}
		for s.run.Walking() {
			s.run.Update(tick)
			s.reveal.update(s.run, tick)
		}
	}
	for range 500 {
		if s.run.Seen(npc) {
			break
		}
		// On to the edge of what is known.
		goTo(func(c ds.HexCoord) bool {
			return slices.ContainsFunc(s.cells, func(n ds.HexCoord) bool {
				return grid.Distance(c, n) == 1 && !s.run.Seen(n)
			})
		})
	}
	goTo(func(c ds.HexCoord) bool { return !dungeon.Visible(s.run.Level, c, dungeon.SightRadius)[npc] })
	if !s.run.Seen(npc) || s.run.Visible(npc) {
		t.Fatalf("the whisperer is found: %v, in sight: %v", s.run.Seen(npc), s.run.Visible(npc))
	}
	for range 120 {
		s.reveal.update(s.run, tick)
	}
	if a := s.tokenAlpha(npc); a < fogAlpha-0.01 || a > fogAlpha+0.01 {
		t.Fatalf("in the fog the whisperer is %v opaque, want %v", a, fogAlpha)
	}
}
