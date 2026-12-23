package arena

import (
	"bytes"
	"testing"

	"github.com/goplease-game/client/asset"
	"github.com/goplease-game/client/ds"
	"github.com/hajimehoshi/ebiten/v2/audio/vorbis"
)

// A potion drunk has a sound of its own, which can be played.
func TestDrinkSoundIsThere(t *testing.T) {
	step, ok := fxRegistry[fxDrink].(FxStep)
	if !ok {
		t.Fatal("drinking has no effect")
	}
	_, err := vorbis.DecodeWithoutResampling(bytes.NewReader(asset.Load("sfx/" + step.Sound)))
	if err != nil {
		t.Fatalf("%s: %v", step.Sound, err)
	}
}

func TestItemHealIsThirtyPercentRoundedUp(t *testing.T) {
	for hp, want := range map[int]int{20: 6, 25: 8, 1: 1} {
		if got := itemHeal(&ds.Unit{BaseHP: hp, Item: &ds.Item{HealPercent: 30}}); got != want {
			t.Errorf("of %d HP the potion restores %d, want %d", hp, got, want)
		}
	}
}

func TestOneItemATurn(t *testing.T) {
	u := &ds.Unit{BaseHP: 20, CurrentHP: 5, Item: &ds.Item{HealPercent: 30}}
	if !canUseItem(u) {
		t.Fatal("a hurt unit cannot use its item")
	}
	if u.ItemUsedThisTurn = true; canUseItem(u) {
		t.Fatal("a unit can use another item in the same turn")
	}
}
