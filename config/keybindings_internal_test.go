package config

import (
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

// A config saved before the adventure had keys gets them, but for those in use.
func TestAdventureKeysAreAdded(t *testing.T) {
	key := func(k ebiten.Key) *ebiten.Key { return &k }
	conf := &Config{Resolution: "1000x750", Keybindings: &Keybindings{Move: key(ebiten.KeyB), EndTurn: key(ebiten.KeyS)}}
	normalizeConfig(conf)
	k := conf.Keybindings
	if k.AutoBattle != nil || *k.Move != ebiten.KeyB {
		t.Errorf("auto battle is on %v, though the player moves by B", k.AutoBattle)
	}
	// What is of use only between battles may share a key with what is only in them.
	if k.UseChalk == nil || *k.UseChalk != ebiten.KeyS || k.ToggleMinimap == nil || *k.ToggleMinimap != ebiten.KeyM {
		t.Errorf("chalk is on %v and the mini-map on %v, want S and M", k.UseChalk, k.ToggleMinimap)
	}

	conf.Keybindings = &Keybindings{AutoBattle: key(ebiten.KeyQ)}
	normalizeConfig(conf)
	if *conf.Keybindings.AutoBattle != ebiten.KeyQ || *conf.Keybindings.UseChalk != ebiten.KeyS {
		t.Error("the player's own key is lost, or chalk has none")
	}
}

func TestOnlyKeysOfOnePlaceClash(t *testing.T) {
	k := &Keybindings{}
	if k.Clash(&k.Move, &k.ToggleMinimap) || !k.Clash(&k.Move, &k.AutoBattle) || !k.Clash(&k.UseChalk, &k.ToggleMinimap) {
		t.Error("a battle and the dungeon do not each have keys of their own")
	}
}
