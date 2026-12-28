package crawler

import (
	"testing"

	dungeon "github.com/goplease-game/client/crawler"
	"github.com/goplease-game/client/ui"
)

// The brothers have portraits of their own, that no player is offered.
func TestTheBrothersHavePortraits(t *testing.T) {
	for id, want := range map[dungeon.FoeID]string{dungeon.FoeChok: "event/chok.png", dungeon.FoeChuk: "event/chuk.png"} {
		f, ok := dungeon.FoeByID(id)
		if got := ui.PortraitPath(f.Portrait, 1); !ok || got != want || ui.PortraitImage(f.Portrait, portraitSize) == nil {
			t.Errorf("%s is drawn as %s", id, got)
		}
		for _, key := range ui.Portraits() {
			if key == f.Portrait {
				t.Errorf("a player may be drawn as %s", id)
			}
		}
	}
}
