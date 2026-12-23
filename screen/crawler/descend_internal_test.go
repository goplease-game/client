package crawler

import (
	"testing"

	dungeon "github.com/goplease-game/client/crawler"
	"github.com/goplease-game/game-server/party"
	"github.com/hajimehoshi/ebiten/v2"
)

// The stairs down are asked about while there is something left on the level.
func TestStairsAskBeforeGoingDown(t *testing.T) {
	s := NewScreen([]Hero{{Unit: party.Unit{Name: "Bas", HP: 20}, Weapon: dungeon.ItemGladius}}, nil, func() int64 { return 1 })
	// The stairs are a step away.
	start := s.run.Hero(0)
	for _, nb := range start.Neighbors() {
		if s.run.CanWalkTo(nb) {
			s.run.Level.Exit = nb
			break
		}
	}
	stairs := s.run.Level.Exit

	s.send(stairs, false)
	if s.menu != nil || s.run.Walking() {
		t.Fatal("the cursor drawn over the stairs sends the party down")
	}
	s.send(stairs, true)
	if s.menu == nil || !s.paused || s.run.Walking() {
		t.Fatal("the party goes down unasked")
	}
	s.menu.Draw(ebiten.NewImage(1000, 750))
	s.resume()
	if s.menu != nil || s.run.Walking() {
		t.Fatal("the party goes down though told to wait")
	}

	// Anywhere else it goes at once.
	for _, nb := range start.Neighbors() {
		if nb != stairs && s.run.CanWalkTo(nb) {
			s.send(nb, true)
			break
		}
	}
	if s.menu != nil || !s.run.Walking() {
		t.Fatal("the party is asked about a plain cell")
	}
}
