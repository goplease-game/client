package crawler

import (
	"strings"
	"testing"

	"github.com/goplease-game/client/asset"
	dungeon "github.com/goplease-game/client/crawler"
	"github.com/goplease-game/client/ui"
	"github.com/goplease-game/game-server/ability"
	"github.com/goplease-game/game-server/party"
)

func TestEachBossHasALookAndAWord(t *testing.T) {
	for _, f := range dungeon.Bosses {
		if got, want := ui.PortraitPath(f.Portrait, 1), "units/"+f.Portrait+".png"; got != want || asset.Load(want) == nil {
			t.Errorf("%s looks like %s, not %s", f.Name, got, want)
		}
		for _, said := range []audience{audiences[f.ID], deepAudiences[f.ID]} {
			if said.greeting == "" || said.why == "" {
				t.Errorf("%s has nothing to say", f.Name)
			}
		}
	}
	for _, id := range []ability.ID{ability.AdventureBloodthirst, ability.AdventureDevour, ability.AdventureRaiseDead} {
		if path := ui.AbilityImagePath(string(id)); asset.Load(path) == nil {
			t.Errorf("%s has no picture %s", id, path)
		}
	}
}

// The way out of the dungeon looks like no stairs down, shut or open.
func TestWayOutLooksOfItsOwn(t *testing.T) {
	seen := map[string]bool{stairsPic: true, doorPic: true}
	for _, tc := range []struct {
		depth  int
		sealed bool
	}{{1, false}, {dungeon.MaxDepth, true}, {dungeon.MaxDepth, false}} {
		pic, lit, dim := exitLook(&dungeon.Level{Depth: tc.depth}, tc.sealed)
		if seen[pic] || asset.Load(pic) == nil || lit == dim {
			t.Errorf("the exit of level %d, sealed %t, looks like %s", tc.depth, tc.sealed, pic)
		}
		seen[pic] = true
	}
}

// All the built-in heroes but Mist are paid with.
func TestWhoIsOnTheList(t *testing.T) {
	units := party.Default().Units
	names := make([]string, 1, 1+len(units))
	names[0] = "Somebody Else"
	for _, u := range units {
		names = append(names, u.Name)
	}
	for _, name := range names {
		line := onList(&Hero{Unit: party.Unit{Name: name}})
		if paid := strings.HasSuffix(line, "Paid."); !strings.Contains(line, name) || paid != (name != "Mist" && name != "Somebody Else") {
			t.Errorf("of %s it says %q", name, line)
		}
	}
}
