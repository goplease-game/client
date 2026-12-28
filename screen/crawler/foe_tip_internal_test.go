package crawler

import (
	"testing"

	dungeon "github.com/goplease-game/client/crawler"
	"github.com/goplease-game/client/ds"
	"github.com/goplease-game/game-server/party"
)

func TestFoeUnderCursor(t *testing.T) {
	s := NewScreen([]Hero{{Unit: party.Unit{Name: "Bas", HP: 20, ATK: 2, MP: 3, Portrait: "bas"}, Weapon: dungeon.ItemGladius}},
		nil, func() int64 { return 3 })
	s.Resize(1000, 750)
	e := s.run.Packs()[0].Enemies[0]
	s.hover, s.hoverOK = e.Cell, true
	if _, _, _, ok := s.foeUnderCursor(); ok {
		t.Fatal("tells of a foe the party has not seen")
	}

	s.reveal.shown = map[ds.HexCoord]bool{e.Cell: true}
	c, _, _, ok := s.foeUnderCursor()
	f, _ := dungeon.FoeByID(e.Foe)
	u := f.Unit(1, s.run.Depth())
	if want := (foeCard{name: f.Name, hp: u.HP, maxHP: u.HP, atk: u.ATK}); !ok || c != want {
		t.Fatalf("tells %+v, %v, not %+v", c, ok, want)
	}

	s.hoverOK = false
	if _, _, _, ok := s.foeUnderCursor(); ok {
		t.Error("tells of a foe under the HUD")
	}
	s.hoverOK, s.hover = true, ds.HexCoord{Q: 999, R: 999}
	if _, _, _, ok := s.foeUnderCursor(); ok {
		t.Error("tells of a foe where there is none")
	}

	e.Depth, e.HP = 10, 1
	hp, atk := f.StatsOn(10)
	if got := s.foeCard(e); got.hp != 1 || got.maxHP != hp || got.atk != atk {
		t.Errorf("a hurt foe of level 10: %+v", got)
	}
}
