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

func TestFoesAbilitiesHavePictures(t *testing.T) {
	foes := append(append([]dungeon.Foe{}, dungeon.Foes...), dungeon.Farm...)
	for depth := 1; depth <= dungeon.MaxDepth; depth += 3 {
		for _, f := range foes {
			e := dungeon.Enemy{Foe: f.ID}
			for _, p := range dungeon.Packs(dungeon.Generate(int64(depth), depth)) {
				e.Skills = append(e.Skills, p.Enemies[0].Skills...)
			}
			for _, id := range e.Abilities(depth) {
				if path := ui.AbilityImagePath(string(id)); asset.Load(path) == nil {
					t.Errorf("%s has no picture %s", id, path)
				}
			}
		}
	}
}

// Each miniboss is drawn as its kind is, with a crown on.
func TestMinibossesHavePictures(t *testing.T) {
	for _, f := range dungeon.Foes {
		boss := dungeon.Enemy{Foe: f.ID, Boss: true}
		path := ui.PortraitPath(boss.Portrait(), 1)
		if want := asset.PortraitPath(f.Portrait + asset.Crowned); path != want {
			t.Errorf("%s has the picture %s, not %s", boss.Name(), path, want)
		}
	}
}
