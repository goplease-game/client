package crawler

import (
	"testing"

	dungeon "github.com/goplease-game/client/crawler"
	"github.com/goplease-game/game-server/party"
	"github.com/hajimehoshi/ebiten/v2"
)

// The secrets bought show between the mini-map and the button to the stairs.
func TestSecretsShowUnderTheMiniMap(t *testing.T) {
	s := NewScreen([]Hero{{Unit: party.Unit{Name: "Bas", HP: 20}, Weapon: dungeon.ItemGladius}}, nil, func() int64 { return 1 })
	s.Resize(1200, 800)
	canvas := ebiten.NewImage(1200, 800)

	said := s.greeting
	s.whisper()
	if s.menu == nil || !s.paused || s.greeting == said {
		t.Fatal("the talk does not open with something new")
	}
	s.menu.Draw(canvas)
	s.resume()
	if s.menu != nil || len(s.knownSecrets()) != 0 {
		t.Fatal("the talk does not close, or tells for free")
	}

	// The stairs are found, on a map, and off the screen: the button shows.
	s.run.Stash(dungeon.ItemChalk)
	s.run.Use(len(s.run.Bag()) - 1)
	s.run.Level.Exit = s.run.Hero(0)
	s.camX += 5000

	s.run.AddCoins(6 * s.run.SecretPrice(dungeon.SecretLand))
	for n, o := range offers {
		if !s.run.Buy(o.secret) || len(s.knownSecrets()) != n+1 {
			t.Fatalf("%q is not told", o.asks)
		}
		s.updateStairsBtn()
		s.hud.Draw(canvas)
		s.drawSecrets(canvas)
		top := s.mini.rect(1200, 800).Max.Y + secretsHeight(n+1) + stairsBtnGap
		if btn := s.stairsBtn.GetWidget().Rect; btn.Min.Y != top {
			t.Errorf("with %d secrets the button is at %d, want %d", n+1, btn.Min.Y, top)
		}
	}
	s.whisper() // with all of them told
	s.menu.Draw(canvas)
}

// A line is ticked once nothing is left to do about it. With nothing left at
// all the level is cleared, known by the secrets or not.
func TestSecretsAreTickedOff(t *testing.T) {
	s := NewScreen([]Hero{{Unit: party.Unit{Name: "Bas", HP: 20}, Weapon: dungeon.ItemGladius}}, nil, func() int64 { return 1 })
	s.run.AddCoins(6 * s.run.SecretPrice(dungeon.SecretLand))
	s.run.Buy(dungeon.SecretLand)
	s.run.Buy(dungeon.SecretChests)
	for i := range s.run.Chests() {
		s.run.Chests()[i].Open = true
	}
	if l := s.knownSecrets(); len(l) != 2 || l[0].done || !l[1].done {
		t.Fatalf("the land, not explored, and the chests, all open, show as %v", l)
	}

	// Nothing is left but what the hero sees from the start.
	for _, known := range [2]bool{true, false} {
		s.start()
		if known {
			s.run.AddCoins(s.run.SecretPrice(dungeon.SecretLand))
			s.run.Buy(dungeon.SecretLand)
		}
		clearOfFoes(s.run)
		for i := range s.run.Chests() {
			s.run.Chests()[i].Open = true
		}
		for c := range s.run.Level.Floor {
			if !s.run.Seen(c) {
				delete(s.run.Level.Floor, c)
			}
		}
		if l := s.knownSecrets(); len(l) != 1 || l[0].text != "Level cleared!" || !l[0].done {
			t.Fatalf("a cleared level shows as %v", l)
		}
	}
	s.drawSecrets(ebiten.NewImage(1200, 800))

	s.run.Level.Exit = s.run.Hero(0)
	s.camX += 5000
	s.backToStairs()
	if x, _ := s.partyWorld(); s.run.Walking() || s.camX != x {
		t.Fatal("the party is not by the stairs at once, with the camera on it")
	}
}

// clearOfFoes leaves no foes on the level: their packs are run's own.
func clearOfFoes(run *dungeon.Run) {
	packs := run.Packs()
	for i := range packs {
		packs[i].Enemies = nil
	}
}

// A secret bought moves the button to the stairs down at once, while the talk
// is still on.
func TestStairsButtonMovesDuringTheTalk(t *testing.T) {
	s := NewScreen([]Hero{{Unit: party.Unit{Name: "Bas", HP: 20}, Weapon: dungeon.ItemGladius}}, nil, func() int64 { return 1 })
	s.Resize(1200, 800)
	canvas := ebiten.NewImage(1200, 800)
	s.run.Stash(dungeon.ItemChalk)
	s.run.Use(len(s.run.Bag()) - 1)
	s.run.Level.Exit = s.run.Hero(0)
	s.camX += 5000
	s.updateStairsBtn()
	s.hud.Draw(canvas)
	before := s.stairsBtn.GetWidget().Rect.Min.Y

	s.whisper()
	s.run.AddCoins(s.run.SecretPrice(dungeon.SecretLand))
	if !s.run.Buy(dungeon.SecretLand) {
		t.Fatal("the secret is not sold")
	}
	_, err := s.Update(nil)
	if err != nil {
		t.Fatal(err)
	}
	s.hud.Draw(canvas)
	if got, want := s.stairsBtn.GetWidget().Rect.Min.Y-before, secretsHeight(1); got != want {
		t.Errorf("the button moved by %d, want %d", got, want)
	}
}

// With all told the whisperer stays, secret room or not: leaving would tell which.
func TestWhispererStaysOnceAllIsTold(t *testing.T) {
	s := NewScreen([]Hero{{Unit: party.Unit{Name: "Bas", HP: 20}, Weapon: dungeon.ItemGladius}}, nil, func() int64 { return 1 })
	s.run.AddCoins(6 * s.run.SecretPrice(dungeon.SecretLand))
	for _, o := range offers {
		s.run.Buy(o.secret)
	}
	for _, room := range []*dungeon.Hideout{nil, {}, {Open: true}} {
		s.run.Level.Hideout = room
		s.letGo()
		if _, ok := s.run.Whisperer(); !ok || len(s.leaving) != 0 {
			t.Errorf("with the secret room %+v the whisperer leaves", room)
		}
	}
}
