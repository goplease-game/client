package crawler

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	game "github.com/goplease-game/client"
	dungeon "github.com/goplease-game/client/crawler"
	"github.com/goplease-game/game-server/party"
)

// saver keeps what a screen saves.
type saver struct {
	data   []byte
	saves  int
	forgot int
	err    error
}

func (k *saver) on(s *Screen) {
	s.OnSave = func(data []byte) error {
		if k.err != nil {
			return k.err
		}
		k.data, k.saves = data, k.saves+1

		return nil
	}
	s.OnForget = func() { k.data, k.forgot = nil, k.forgot+1 }
}

func fixedSeed() int64 { return 3 }

// adventurer is a Hero with every field set but those of the way.
func adventurer(name string, trait int) Hero {
	return Hero{
		Unit: party.Unit{
			Slot: 1, Name: name, Description: "Two\nlines", Portrait: "bas",
			AttackType: party.Melee, AttackStyle: party.Physical, HP: 20, ATK: 2, MP: 3,
		},
		Weapon: dungeon.ItemGladius, Personality: dungeon.Personalities[trait],
	}
}

func TestAdventureIsLoadedAsItWas(t *testing.T) {
	var k saver
	s := NewScreen([]Hero{adventurer("Bas", 0)}, []Hero{adventurer("Grit", 1), adventurer("Mist", 2)}, fixedSeed)
	k.on(s)
	s.reasons["Grit"] = "Lost my way"
	s.greeting = 2
	s.tell(s.heroes[0], fateJoined)
	left := &dungeon.Companion{}
	s.strangers[1].back = left
	if !s.save() {
		t.Fatal("not saved")
	}

	info, err := PeekSave(k.data)
	if err != nil || info.Hero != "Bas" || info.Place != "level 1" {
		t.Errorf("the save is of %+v, %v", info, err)
	}
	got, err := LoadScreen(k.data, fixedSeed)
	if err != nil {
		t.Fatal(err)
	}
	for name, pair := range map[string][2]any{
		"heroes": {got.heroes, s.heroes}, "party": {got.party, s.party}, "others": {got.others, s.others},
		"strangers": {got.strangers, s.strangers}, "turns": {got.turns, s.turns},
		"reasons": {got.reasons, s.reasons}, "greeting": {got.greeting, s.greeting},
		"stats":       {got.run.Stats(0), s.run.Stats(0)},
		"gear":        {*got.run.Gear(0), *s.run.Gear(0)},
		"personality": {got.run.Personality(0), s.run.Personality(0)},
	} {
		if !reflect.DeepEqual(pair[0], pair[1]) {
			t.Errorf("%s are %+v, were %+v", name, pair[0], pair[1])
		}
	}
	if !got.heroes[0].own {
		t.Error("the hero may be left behind")
	}
}

// toBattle has the party walk to the first pack, and the battle with it about to begin.
func toBattle(s *Screen) {
	foe := s.run.Packs()[0].Enemies[0].Cell
	way := dungeon.FindPath(s.run.Hero(0), foe, s.run.Level.IsFloor)
	for range 100000 {
		if s.run.Fighting() {
			break
		}
		if !s.run.Walking() {
			for i := len(way) - 1; i >= 0 && !s.run.WalkTo(way[i]); i-- {
				continue
			}
		}
		s.run.Tick()
	}
	s.fight()
}

// A battle restarted is the one that was: the wounds got in it are gone, whether the
// adventure can be saved or not.
func TestBattleIsRestarted(t *testing.T) {
	s := NewScreen([]Hero{adventurer("Bas", 0)}, nil, fixedSeed)
	s.OnBattle = func(Battle) game.Screen { return s }
	toBattle(s)
	want, began := *s.pending, s.run.Tally()
	s.heardBoss = true
	s.run.MoveInBattle([]dungeon.HeroOutcome{{HP: 1, Cell: want.Field.Heroes[0]}})
	if s.run.Stats(0).HP != 1 {
		t.Fatal("the hero is not hurt")
	}

	for range 2 { // and once more, from the battle restarted
		got, err := s.BeforeBattle()
		if err != nil {
			t.Fatal(err)
		}
		got.OnBattle = func(Battle) game.Screen { return got }
		_, err = got.Update(nil)
		if err != nil {
			t.Fatal(err)
		}
		if got.pending == nil {
			t.Fatal("no battle begins")
		}
		b := *got.pending
		for name, pair := range map[string][2]any{
			"foes": {b.Field.Foes, want.Field.Foes}, "heroes": {b.Field.Heroes, want.Field.Heroes},
			"cells": {b.Field.Cells, want.Field.Cells}, "center": {b.Field.Center, want.Field.Center},
			"first turn": {b.Field.FoesFirst, want.Field.FoesFirst}, "seed": {b.Field.Seed, want.Field.Seed},
			"HP": {b.HP, want.HP}, "abilities": {b.Abilities, want.Abilities},
		} {
			if !reflect.DeepEqual(pair[0], pair[1]) {
				t.Errorf("%s: %+v, was %+v", name, pair[0], pair[1])
			}
		}
		if !reflect.DeepEqual(got.run.Tally(), began) || !got.heardBoss {
			t.Error("the adventure is not as it was")
		}
		s = got
	}
}

// Closed in the middle of a battle, the game goes on from the start of that battle.
func TestBattleBeginsAnewOnceLoaded(t *testing.T) {
	var k saver
	s := NewScreen([]Hero{adventurer("Bas", 0)}, nil, fixedSeed)
	k.on(s)
	battles := func(s *Screen) *[]Battle {
		var got []Battle
		s.OnBattle = func(b Battle) game.Screen { got = append(got, b); return s }
		return &got
	}
	battles(s)
	toBattle(s)
	want := *s.pending

	got, err := LoadScreen(k.data, fixedSeed)
	if err != nil {
		t.Fatal(err)
	}
	k.on(got)
	now := battles(got)
	for range 1000 {
		if len(*now) > 0 {
			break
		}
		_, err := got.Update(nil)
		if err != nil {
			t.Fatal(err)
		}
	}
	if len(*now) != 1 {
		t.Fatalf("%d battles began", len(*now))
	}
	b := (*now)[0]
	if !reflect.DeepEqual(b.Field.Foes, want.Field.Foes) || !reflect.DeepEqual(b.Field.Heroes, want.Field.Heroes) ||
		!reflect.DeepEqual(b.HP, want.HP) || !reflect.DeepEqual(b.Abilities, want.Abilities) {
		t.Errorf("the battle is another: %+v, was %+v", b.Field.Foes, want.Field.Foes)
	}
}

func TestAdventureOverIsNotSaved(t *testing.T) {
	var k saver
	s := NewScreen([]Hero{adventurer("Bas", 0)}, nil, fixedSeed)
	k.on(s)
	s.save()
	s.finish()
	s.finish()
	s.save()
	s.autosave(2 * saveLate)
	if k.data != nil || k.forgot != 1 || k.saves != 1 {
		t.Fatalf("saved %d times, forgotten %d", k.saves, k.forgot)
	}

	// The next one is saved from its first moment.
	s.start()
	s.autosave(0)
	if k.data == nil {
		t.Error("a new adventure is not saved")
	}
}

func TestAdventureIsSavedInTime(t *testing.T) {
	var k saver
	s := NewScreen([]Hero{adventurer("Bas", 0)}, nil, fixedSeed)
	k.on(s)
	s.autosave(0)
	saves := func(dt float64, want int) {
		t.Helper()
		s.autosave(dt)
		if k.saves != want {
			t.Fatalf("saved %d times, want %d", k.saves, want)
		}
	}
	saves(saveSoon, 1) // it stood all along
	saves(saveLate-saveSoon, 2)
	s.walked = true
	saves(saveSoon/2, 2) // stopped, but too soon
	s.walked = true
	saves(saveSoon, 3)
	s.resume()
	saves(0, 4)
}

func TestPartyStaysIfItCannotBeSaved(t *testing.T) {
	k := saver{err: errors.New("no room")} //nolint:err113 // a test
	s := NewScreen([]Hero{adventurer("Bas", 0)}, nil, fixedSeed)
	k.on(s)
	exits := 0
	s.OnExit = func() game.Screen { exits++; return nil }
	s.pause()
	s.saveAndLeave()
	if exits != 0 || s.menu != nil || len(s.loot) != 1 {
		t.Fatalf("left %d times, told %d times", exits, len(s.loot))
	}
	s.save()
	if len(s.loot) != 1 {
		t.Error("told of it again")
	}
	k.err = nil
	s.saveAndLeave()
	if exits != 1 || k.data == nil {
		t.Error("the party does not leave")
	}
}

func TestSavesNotToBeRead(t *testing.T) {
	var k saver
	s := NewScreen([]Hero{adventurer("Bas", 0)}, nil, fixedSeed)
	k.on(s)
	s.save()
	good := string(k.data)
	_, err := LoadScreen([]byte(strings.Replace(good, `"Version":1`, `"Version":999`, 1)), fixedSeed)
	if !errors.Is(err, ErrOtherVersion) {
		t.Errorf("a save of another version: %v", err)
	}
	for _, bad := range []string{"", "{", "{}", `{"Version":1}`, good[:len(good)/2]} {
		_, err := LoadScreen([]byte(bad), fixedSeed)
		if err == nil {
			t.Errorf("%.20q is loaded", bad)
		}
	}
}

// What the party has seen of the level is still there once the adventure is loaded.
func TestLoadedAdventureShowsWhatWasSeen(t *testing.T) {
	var k saver
	s := NewScreen([]Hero{adventurer("Bas", 0)}, nil, fixedSeed)
	k.on(s)
	s.follow(tick)
	for range 12 {
		s.run.WalkTo(frontier(s.run))
		for s.run.Walking() {
			s.run.Tick()
			s.follow(tick)
		}
	}
	if !s.save() {
		t.Fatal("not saved")
	}
	got, err := LoadScreen(k.data, fixedSeed)
	if err != nil {
		t.Fatal(err)
	}
	got.follow(tick)
	dim := 0
	for _, c := range got.cells {
		if s.run.Seen(c) != got.run.Seen(c) {
			t.Fatalf("%v was seen: %v, is now: %v", c, s.run.Seen(c), got.run.Seen(c))
		}
		if got.run.Visible(c) {
			continue // fading in
		}
		if shown := got.reveal.alpha(c) == 1; shown != got.run.Seen(c) {
			t.Errorf("%v, seen: %v, is shown: %v", c, got.run.Seen(c), shown)
		}
		if got.run.Seen(c) {
			dim++
		}
	}
	if dim == 0 {
		t.Error("the party has not been anywhere")
	}
}

// The picture of a save has room for the level's name and a card for each hero.
func TestSaveHasAPicture(t *testing.T) {
	heights := make([]int, 0, 2)
	for _, heroes := range [][]Hero{
		{adventurer("Bas", 0)},
		{adventurer("Bas", 0), adventurer("Grit", 1)},
	} {
		var k saver
		s := NewScreen(heroes, nil, fixedSeed)
		k.on(s)
		if !s.save() {
			t.Fatal("not saved")
		}
		img, err := SavePicture(k.data)
		if err != nil {
			t.Fatal(err)
		}
		heights = append(heights, img.Bounds().Dy())
	}
	if got := heights[1] - heights[0]; got < cardPortrait {
		t.Errorf("another hero makes the picture %d taller, want at least %d", got, cardPortrait)
	}

	_, err := SavePicture([]byte(`{"Version":0}`))
	if !errors.Is(err, ErrOtherVersion) {
		t.Errorf("the picture of another version's save: %v", err)
	}
}
