package crawler

import (
	"testing"

	dungeon "github.com/goplease-game/client/crawler"
	"github.com/goplease-game/client/ds"
	"github.com/hajimehoshi/ebiten/v2"
)

func TestThingUnderCursor(t *testing.T) {
	s := NewScreen([]Hero{adventurer("Bas", 0)}, nil, fixedSeed)
	s.Resize(1000, 750)
	s.menu = nil
	says := func(want string) {
		t.Helper()
		if does, _, ok := s.thingUnderCursor(); does != want || ok != (want != "") {
			t.Errorf("over the thing it says %q, not %q", does, want)
		}
	}

	s.hover, s.hoverOK = s.run.Level.Exit, true
	says("") // the party has not seen it
	s.hover = s.run.Chests()[0].Cell
	says("")

	// Things right by the party.
	clearOfFoes(s.run)
	var near []ds.HexCoord
	for _, c := range s.run.Hero(0).Neighbors() {
		if s.run.CanWalkTo(c) {
			near = append(near, c)
		}
	}
	if len(near) < 3 {
		t.Fatalf("%d cells by the party", len(near))
	}
	s.run.Level.Exit, s.run.Chests()[0].Cell = near[0], near[1]
	s.hover = near[0]
	says("Descend")
	s.hover = near[2]
	says("")
	s.hover = near[1]
	says("Open chest")
	s.drawThingName(ebiten.NewImage(1000, 750))

	s.hoverOK = false
	says("") // under the HUD
	s.hoverOK = true
	s.run.Chests()[0].Open = true
	says("")

	// A vault: its door, and the stairs in it once it is open.
	s.run.Level.Vaults = []dungeon.Vault{{Door: near[1], Stairs: near[2]}}
	s.hover = near[1]
	says("Open door")
	s.hover = near[2]
	says("")
	s.run.Level.Vaults[0].Open = true
	says("Descend")
	s.hover = near[1]
	says("")

	s.hover = near[0]
	s.run.Level.Depth = dungeon.MaxDepth
	says("Leave the dungeon")
}

// The party led over a chest leaves it shut; sent to it by a click, it opens it.
func TestChestOpensByAClick(t *testing.T) {
	s := NewScreen([]Hero{adventurer("Bas", 0)}, nil, fixedSeed)
	clearOfFoes(s.run)
	chest := &s.run.Chests()[0]
	start := s.run.Hero(0)
	for _, c := range start.Neighbors() {
		if s.run.CanWalkTo(c) {
			chest.Cell = c
			break
		}
	}
	for _, clicked := range []bool{false, true} {
		s.send(chest.Cell, clicked)
		for range 3 * dungeon.StepTicks {
			s.run.Tick()
		}
		if s.run.Hero(0) != chest.Cell || chest.Open != clicked {
			t.Fatalf("clicked %t, it is open: %t", clicked, chest.Open)
		}
	}
}
