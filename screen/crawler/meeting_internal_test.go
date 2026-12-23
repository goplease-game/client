package crawler

import (
	"testing"

	dungeon "github.com/goplease-game/client/crawler"
	"github.com/goplease-game/client/ui"
	"github.com/goplease-game/game-server/party"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

// A hero met tells why they are here, and joins only once asked to.
func TestHeroMetIsAskedToJoin(t *testing.T) {
	hero := func(name string) Hero {
		return Hero{Unit: party.Unit{Name: name, Portrait: "grit", HP: 20, ATK: 2, MP: 3}, Weapon: dungeon.ItemGladius}
	}
	s := NewScreen([]Hero{hero("Bas")}, []Hero{hero("Grit")}, func() int64 { return 1 })
	s.meet()
	story := s.reasons["Grit"]
	if s.menu == nil || !s.paused || story == "" || len(s.heroes) != 1 || len(s.strangers) != 1 {
		t.Fatalf("no talk, or they joined unasked: %d heroes", len(s.heroes))
	}
	s.menu.Draw(ebiten.NewImage(1200, 800))

	s.resume() // told to wait
	if s.menu != nil || len(s.strangers) != 1 {
		t.Fatal("they do not wait")
	}
	for range 20 {
		if s.meet(); s.reasons["Grit"] != story {
			t.Fatal("their story changes")
		}
	}
	s.resume()
	s.enterLevel()
	if len(s.reasons) != 0 {
		t.Fatal("the story of one level is told on the next")
	}
}

// What the party may say fits on its line.
func TestMeetingLinesFit(t *testing.T) {
	for _, lines := range [][]string{inviteLines, waitLines} {
		for _, l := range lines {
			if w, _ := text.Measure(l, ui.TextFace(talkText), 0); w > talkWidth-2*talkPad-talkIcon-gearGap {
				t.Errorf("%q is %v pixels wide", l, w)
			}
		}
	}
}

func TestHeroMetJoinsWhenAsked(t *testing.T) {
	hero := func(name string) Hero {
		return Hero{Unit: party.Unit{Name: name, Portrait: "grit", HP: 20, ATK: 2, MP: 3}, Weapon: dungeon.ItemGladius}
	}
	s := NewScreen([]Hero{hero("Bas")}, []Hero{hero("Grit")}, func() int64 { return 1 })
	descend(t, s)
	s.meet()
	s.resume()
	s.takeAlong()
	if _, ok := s.run.Stranger(); ok || len(s.heroes) != 2 || s.heroes[1].Name != "Grit" || s.run.Heroes() != 2 || len(s.strangers) != 0 {
		t.Fatalf("asked to join, %d heroes, still there: %v", len(s.heroes), ok)
	}
}

// A fifth hero takes the place of one of the party, who stays as they are and
// can be taken back.
func TestHeroStaysForAnother(t *testing.T) {
	hero := func(name string) Hero {
		return Hero{Unit: party.Unit{Name: name, Portrait: "grit", HP: 20, ATK: 2, MP: 3}, Weapon: dungeon.ItemGladius}
	}
	s := NewScreen([]Hero{hero("Bas"), hero("Grit"), hero("Mist"), hero("July")}, []Hero{hero("Fletch")},
		func() int64 { return 1 })
	for i := 1; i < len(s.heroes); i++ {
		s.heroes[i].own = false // as if met on the way
	}
	descend(t, s)
	if s.run.Heroes() != dungeon.PartySize {
		t.Fatalf("%d heroes", s.run.Heroes())
	}
	s.takeAlong()
	if len(s.heroes) != dungeon.PartySize {
		t.Fatal("a fifth has joined")
	}

	s.meet()
	s.askWhoStays()
	s.menu.Draw(ebiten.NewImage(1200, 800))
	s.resume()

	at, _ := s.run.Stranger()
	stays, comes, cell := s.heroes[2].Name, s.strangers[0].Name, s.run.Hero(2)
	worn, st := *s.run.Gear(2), s.run.Stats(2)
	s.swap(2)
	if c, ok := s.run.Stranger(); !ok || c != at || s.strangers[0].Name != stays || s.heroes[3].Name != comes ||
		len(s.heroes) != 4 || s.run.Heroes() != 4 || s.run.Hero(3) != cell {
		t.Fatalf("%s is to stay for %s: %+v", stays, comes, s.heroes)
	}

	s.swap(3) // and back
	if s.heroes[3].Name != stays || s.strangers[0].Name != comes || *s.run.Gear(3) != worn || s.run.Stats(3) != st {
		t.Fatalf("%s has not come back as they were", stays)
	}
	if !s.heroes[0].own || s.heroes[3].own {
		t.Fatal("it is not known who set out")
	}
}

// descend takes the party down to the next level, where a hero is to be met.
func descend(t *testing.T, s *Screen) {
	t.Helper()
	clearOfFoes(s.run)
	s.run.Level.Exit = s.run.Hero(0)
	for c := range s.run.Level.Floor { // off the stairs and back
		if s.run.CanWalkTo(c) && c != s.run.Level.Exit && s.run.WalkTo(c) {
			break
		}
	}
	for s.run.Walking() {
		s.run.Update(0.1)
	}
	s.run.WalkTo(s.run.Level.Exit)
	for range 1000 {
		if s.run.Update(0.1) == dungeon.EventDescended {
			break
		}
	}
	if _, ok := s.run.Stranger(); !ok {
		t.Fatalf("nobody to meet on level %d", s.run.Depth())
	}
}
