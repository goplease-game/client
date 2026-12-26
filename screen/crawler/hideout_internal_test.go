package crawler

import (
	"fmt"
	"math"
	"slices"
	"testing"

	dungeon "github.com/goplease-game/client/crawler"
	"github.com/goplease-game/client/ui"
	"github.com/goplease-game/game-server/party"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

// Each sign is drawn on the wall or the floor it is on, and nothing of the room
// is on the map before it is found.
func TestSignsAreDrawn(t *testing.T) {
	signs := map[dungeon.Sign]bool{}
	for seed := int64(1); seed < 200 && len(signs) < 3; seed++ {
		s := NewScreen([]Hero{{Unit: party.Unit{Name: "Bas", HP: 20, ATK: 2, MP: 3}, Weapon: dungeon.ItemGladius}}, nil,
			func() int64 { return seed })
		h := s.run.Level.Hideout
		if h == nil || signs[h.Sign] {
			continue
		}
		signs[h.Sign] = true
		if slices.Contains(s.cells, h.Cells[0]) || s.run.HiddenWay(h.Entrance()) {
			t.Fatalf("seed %d: the room is shown", seed)
		}
		f, ok := s.wallFace(h.Entrance())
		if !ok || math.Abs(math.Hypot(f.nx, f.ny)-1) > 1e-9 {
			t.Fatalf("seed %d: no face to draw a sign on: %+v", seed, f)
		}
		h.Noticed = true
		s.drawSign(ebiten.NewImage(64, 64))
	}
	if len(signs) < 3 {
		t.Fatalf("only signs %v", signs)
	}
}

// A level with only the secret room left is cleared, and the secrets bought say
// that something is missing.
func TestSecretsHintAtTheSecretRoom(t *testing.T) {
	for seed := int64(1); seed < 300; seed++ {
		s := NewScreen([]Hero{{Unit: party.Unit{Name: "Bas", HP: 20, ATK: 2, MP: 3}, Weapon: dungeon.ItemGladius}}, nil,
			func() int64 { return seed })
		if s.run.Level.Hideout == nil {
			continue
		}
		// Nothing is left but what the hero sees from the start.
		clearOfFoes(s.run)
		for i := range s.run.Chests() {
			s.run.Chests()[i].Open = true
		}
		for c := range s.run.Level.Floor {
			if !s.run.Seen(c) {
				delete(s.run.Level.Floor, c)
			}
		}
		if lines := s.knownSecrets(); len(lines) != 1 || !lines[0].done {
			t.Fatalf("seed %d: %v with no secret bought", seed, lines)
		}
		s.run.AddCoins(s.run.SecretPrice(dungeon.SecretLand))
		if !s.run.Buy(dungeon.SecretLand) {
			t.Fatal("no secret sold")
		}
		if lines := s.knownSecrets(); len(lines) != 2 || lines[1].done {
			t.Fatalf("seed %d: the secret does not tell of the room: %v", seed, lines)
		}
		askForTheRoom(t, s)

		return
	}
	t.Fatal("no level to test on")
}

// askForTheRoom buys the other secrets, and where the secret room is on the next
// visit: the mini-map shows it, all of it within the frame.
func askForTheRoom(t *testing.T, s *Screen) {
	t.Helper()
	s.run.AddCoins(4 * s.run.SecretPrice(dungeon.SecretHideout))
	s.run.Buy(dungeon.SecretFoes)
	s.run.Buy(dungeon.SecretChests)
	s.whisper()
	s.follow(tick)
	if s.mini.told || !s.run.Buy(dungeon.SecretHideout) {
		t.Fatal("the room is shown already, or not sold")
	}
	s.whisper()
	s.follow(tick)
	if !s.mini.told || !s.run.HasMap() {
		t.Fatal("the mini-map does not show the room")
	}
	for _, c := range s.run.ToldHideout() {
		x, y := s.mini.toMap(world(float64(c.Q), float64(c.R)))
		if x < 0 || y < 0 || x > minimapW || y > minimapH {
			t.Fatalf("%v is at (%.1f, %.1f), outside the map", c, x, y)
		}
	}
}

func TestWhatIsAskedFits(t *testing.T) {
	icon := coinsImage(gearCoins).Bounds().Dx()
	lines := slices.Clone(doubts)
	for _, o := range offers {
		lines = append(lines, o.asks...)
	}
	for _, l := range lines {
		str := fmt.Sprintf("%d - %s", 275, l) // on the last level
		if w, _ := text.Measure(str, ui.TextFace(talkText), 0); w > float64(talkWidth-2*talkPad-icon-gearGap) {
			t.Errorf("%q is %v pixels wide", str, w)
		}
	}
}
