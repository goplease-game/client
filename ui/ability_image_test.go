package ui_test

import (
	"testing"

	"github.com/goplease-game/client/asset"
	"github.com/goplease-game/client/ui"
	"github.com/goplease-game/game-server/ability"
)

// An ability of the adventure has an icon at every level.
func TestAbilityIconAtAnyLevel(t *testing.T) {
	for _, base := range []ability.ID{ability.BasicMeleeAttack, ability.AdventureHaste, ability.AdventureHeal} {
		for level := 1; level <= ability.MaxLevel; level++ {
			id := ability.AtLevel(base, level)
			if p := ui.AbilityImagePath(string(id)); asset.Load(p) == nil {
				t.Errorf("%s has no icon %s", id, p)
			}
		}
	}
}
