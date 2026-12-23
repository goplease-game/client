package crawler

import (
	"slices"
	"testing"

	dungeon "github.com/goplease-game/client/crawler"
	"github.com/goplease-game/game-server/party"
)

// A locked door is drawn, but nothing of what is behind it, and it is not on
// the mini-map before it is found.
func TestLockedDoorHidesItsRoom(t *testing.T) {
	s := NewScreen([]Hero{{Unit: party.Unit{Name: "Bas", HP: 20, ATK: 2, MP: 3}, Weapon: dungeon.ItemGladius}}, nil,
		func() int64 { return 3 })
	l := s.run.Level
	door := l.Vaults[0].Door
	marked := func() bool {
		return slices.ContainsFunc(marksOf(s.run), func(m minimapMark) bool { return m.at == door })
	}
	if marked() {
		t.Fatal("a door not found is on the map")
	}
	if got := stairsOf(l); len(got) != 1 || got[0] != l.Exit {
		t.Fatalf("the stairs behind a locked door are shown: %v", got)
	}
	s.listCells()
	if !slices.Contains(s.cells, door) || slices.Contains(s.cells, l.Vaults[0].Stairs) {
		t.Fatal("the door is not drawn, or what is behind it is")
	}
}
