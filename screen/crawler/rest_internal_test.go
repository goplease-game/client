package crawler

import (
	"testing"

	dungeon "github.com/goplease-game/client/crawler"
	"github.com/goplease-game/game-server/party"
	"github.com/hajimehoshi/ebiten/v2"
)

// A place to rest is called by its name alone: it is no level, and nobody has
// cleared it.
func TestRestIsNoLevel(t *testing.T) {
	s := NewScreen([]Hero{{Unit: party.Unit{Name: "Bas", HP: 20}, Weapon: dungeon.ItemGladius}}, nil, func() int64 { return 1 })
	if got, want := placeName(s.run.Level), "Level 1: "+s.run.Level.Name(); got != want {
		t.Fatalf("the level is called %q, want %q", got, want)
	}
	s.run.Level.Rest = true
	s.enterLevel()
	if got, want := placeName(s.run.Level), s.run.Level.Name(); got != want {
		t.Fatalf("the place to rest is called %q, want %q", got, want)
	}
	if lines := s.knownSecrets(); len(lines) != 0 {
		t.Fatalf("it says %v", lines)
	}
	s.Resize(1200, 800)
	s.drawHUD(ebiten.NewImage(1200, 800))
}
