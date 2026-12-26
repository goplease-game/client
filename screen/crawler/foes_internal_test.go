package crawler

import (
	"testing"

	"github.com/goplease-game/client/asset"
	dungeon "github.com/goplease-game/client/crawler"
	"github.com/goplease-game/client/ui"
)

// A picture not found would be another one's, not none.
func TestFoesHaveTheirOwnPictures(t *testing.T) {
	for _, f := range dungeon.Foes {
		if got, want := ui.PortraitPath(f.Portrait, 1), "units/"+f.Portrait+".png"; got != want || asset.Load(want) == nil {
			t.Errorf("%s looks like %s, not %s", f.Name, got, want)
		}
	}
}
