package config

import (
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

// A config saved before the adventure had keys gets them, but for those in use.
func TestAdventureKeysAreAdded(t *testing.T) {
	key := func(k ebiten.Key) *ebiten.Key { return &k }
	conf := &Config{Resolution: "1000x750", Keybindings: &Keybindings{Move: key(ebiten.KeyQ), EndTurn: key(ebiten.KeyS)}}
	normalizeConfig(conf)
	k := conf.Keybindings
	if k.AutoBattle != nil || *k.Move != ebiten.KeyQ {
		t.Errorf("auto battle is on %v, though the player moves by Q", k.AutoBattle)
	}
	// What is of use only between battles may share a key with what is only in them.
	if k.UseChalk == nil || *k.UseChalk != ebiten.KeyS || k.ToggleMinimap == nil || *k.ToggleMinimap != ebiten.KeyM {
		t.Errorf("chalk is on %v and the mini-map on %v, want S and M", k.UseChalk, k.ToggleMinimap)
	}

	conf.Keybindings = &Keybindings{AutoBattle: key(ebiten.KeyG)}
	normalizeConfig(conf)
	if *conf.Keybindings.AutoBattle != ebiten.KeyG || *conf.Keybindings.UseChalk != ebiten.KeyS {
		t.Error("the player's own key is lost, or chalk has none")
	}
}

func TestOnlyKeysOfOnePlaceClash(t *testing.T) {
	k := &Keybindings{}
	if k.Clash(&k.Move, &k.ToggleMinimap) || !k.Clash(&k.Move, &k.AutoBattle) || !k.Clash(&k.UseChalk, &k.ToggleMinimap) ||
		!k.Clash(&k.UseChalk, &k.AutoBattle) {
		t.Error("a battle and the dungeon do not each have keys of their own")
	}
}

// The fifth and the sixth ability get B and N, and auto battle, once on B, makes way.
func TestSixAbilitiesHaveKeys(t *testing.T) {
	key := func(k ebiten.Key) *ebiten.Key { return &k }
	for name, c := range map[string]struct {
		k                        Keybindings
		fifth, sixth, autoBattle *ebiten.Key
	}{
		"saved before":     {Keybindings{AutoBattle: key(ebiten.KeyB)}, key(ebiten.KeyB), key(ebiten.KeyN), key(ebiten.KeyQ)},
		"Q is in use":      {Keybindings{AutoBattle: key(ebiten.KeyB), Move: key(ebiten.KeyQ)}, nil, key(ebiten.KeyN), key(ebiten.KeyB)},
		"the player's own": {Keybindings{AutoBattle: key(ebiten.KeyB), Ability6: key(ebiten.KeyN)}, nil, key(ebiten.KeyN), key(ebiten.KeyB)},
	} {
		conf := &Config{Resolution: "1000x750", Keybindings: &c.k}
		normalizeConfig(conf)
		k := conf.Keybindings
		if (k.Ability5 != nil || c.fifth != nil) && !same(k.Ability5, c.fifth) || !same(k.Ability6, c.sixth) || !same(k.AutoBattle, c.autoBattle) {
			t.Errorf("%s: the abilities are on %v and %v, auto battle on %v", name, k.Ability5, k.Ability6, k.AutoBattle)
		}
	}
}
