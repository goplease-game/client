package crawler

import (
	"bytes"
	"image"
	"testing"

	"github.com/goplease-game/client/asset"
	dungeon "github.com/goplease-game/client/crawler"
	"github.com/goplease-game/game-server/party"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/audio/vorbis"
)

func TestLootShowsInTurnAndFades(t *testing.T) {
	s := &Screen{}
	for range 3 {
		s.addLoot(nil, "a thing", nil)
	}
	for i, n := range s.loot {
		if n.line != i || n.alpha() != 0 {
			t.Fatalf("note %d starts on line %d, %v opaque", i, n.line, n.alpha())
		}
	}

	s.updateLoot(lootFadeIn / 2)
	if a := s.loot[0].alpha(); a <= 0 || a >= 1 || s.loot[1].alpha() != 0 {
		t.Fatal("the first note does not fade in ahead of the second")
	}
	s.updateLoot(2 * lootStagger)
	if s.loot[0].alpha() != 1 || s.loot[1].alpha() != 1 || s.loot[2].alpha() <= 0 {
		t.Fatal("the notes do not show in turn")
	}
	s.updateLoot(lootTime - lootFadeOut/2 - s.loot[0].age)
	if a := s.loot[0].alpha(); a <= 0 || a >= 1 {
		t.Fatalf("the first note does not fade out: %v", a)
	}

	// Once it is gone the others keep their lines, and a new one takes its.
	s.updateLoot(lootFadeOut/2 + 0.01) //nolint:mnd
	if len(s.loot) != 2 || s.loot[0].line != 1 {
		t.Fatalf("notes left: %+v", s.loot)
	}
	s.addLoot(nil, "another", nil)
	if n := s.loot[2]; n.line != 0 || n.age != 0 {
		t.Fatalf("the new note is on line %d, %v seconds old", n.line, n.age)
	}
	s.updateLoot(2 * lootTime)
	if len(s.loot) != 0 {
		t.Fatal("the notes did not run out")
	}
}

// Each note sounds once, as it begins to show: one after another.
func TestLootSoundsInTurn(t *testing.T) {
	s := &Screen{}
	var heard []string
	for _, name := range []string{"coins", "sword", "chalk"} {
		s.addLoot(nil, name, func() { heard = append(heard, name) })
	}
	if len(heard) != 0 {
		t.Fatalf("heard %v before anything shows", heard)
	}
	s.updateLoot(0.01) //nolint:mnd
	for n := 1; n <= 3; n++ {
		if len(heard) != n || heard[n-1] != s.loot[n-1].text {
			t.Fatalf("heard %v with %d notes begun", heard, n)
		}
		s.updateLoot(lootStagger)
	}
	if len(heard) != 3 {
		t.Fatalf("heard %v, each is to sound once", heard)
	}
}

// The sounds of coins and things are there and can be played.
func TestLootSoundsAreThere(t *testing.T) {
	for _, name := range append([]string{itemSound, chalkSound}, coinSounds...) {
		_, err := vorbis.DecodeWithoutResampling(bytes.NewReader(asset.Load("sfx/" + name)))
		if err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}

// A thing made for the dungeon shows by its card and longer than the rest, the
// cards on the screen and apart from each other and from the notes.
func TestThingsFoundShowTheirCards(t *testing.T) {
	const sw, sh = 1200, 800
	s := NewScreen([]Hero{{Unit: party.Unit{Name: "Bas", HP: 20}, Weapon: dungeon.ItemGladius}}, nil, func() int64 { return 1 })
	s.merchantThings(t, 5)
	s.addLoot(ebiten.NewImage(lootIcon, lootIcon), "Key", nil)
	place, top := s.cardPlaces(lootArea(sw, sh))

	var taken []image.Rectangle
	for _, n := range s.loot {
		if n.card == nil {
			continue
		}
		x, y := place(n)
		r := n.card.Bounds().Add(image.Pt(int(x), int(y)))
		if !r.In(image.Rect(0, int(top), sw, sh)) || r.Dx() < tipWidth || r.Dy() < tipIcon {
			t.Fatalf("a card is at %v", r)
		}
		for _, o := range taken {
			if r.Overlaps(o) {
				t.Fatalf("cards at %v and %v", r, o)
			}
		}
		taken = append(taken, r)
	}
	if len(taken) != 5 || s.loot[5].line != 0 {
		t.Fatalf("%d cards, the note on line %d", len(taken), s.loot[5].line)
	}

	s.updateLoot(lootTime + 5*lootStagger + 0.1)
	if len(s.loot) != 5 || s.loot[0].alpha() != 1 {
		t.Fatalf("%d are left once the note is gone", len(s.loot))
	}
	s.drawLoot(ebiten.NewImage(sw, sh), lootArea(sw, sh))
}

// merchantThings tells of n things such as the merchant has, all made for the
// dungeon.
func (s *Screen) merchantThings(t *testing.T, n int) {
	t.Helper()
	for _, w := range s.run.Goods() {
		if it := *dungeon.ItemByID(w.ID); it.Level > 0 && n > 0 {
			it.Tint = "" // a picture cannot be tinted out of a running game
			s.addNote(lootNote{text: it.Name, card: cardImage(&it, "In the bag")})
			n--
		}
	}
	if n > 0 {
		t.Fatalf("%d things too few", n)
	}
}

func TestWhereaboutsOfThingsFound(t *testing.T) {
	s := &Screen{heroes: []Hero{{Unit: party.Unit{Name: "Bas"}}, {Unit: party.Unit{Name: "Silver"}}}}
	for wearer, want := range map[int]string{-1: "In the bag", 0: "Worn by Bas", 1: "Worn by Silver"} {
		if got := s.whereabouts(dungeon.Found{Wearer: wearer}); got != want {
			t.Errorf("a thing with hero %d is said to be %q", wearer, got)
		}
	}
}

// All the player is told is at the bottom left, clear of the bar of buttons.
func TestThingsFoundAreAtTheLeft(t *testing.T) {
	s := NewScreen([]Hero{{Unit: party.Unit{Name: "Bas", HP: 20}, Weapon: dungeon.ItemGladius}}, nil, func() int64 { return 1 })
	s.merchantThings(t, 5)
	for _, sw := range []int{1000, 1280, 1920} {
		place, _ := s.cardPlaces(lootArea(sw, 800))
		for i, n := range s.loot {
			x, y := place(n)
			if i == 0 && (x > hudPadding || y+float64(n.card.Bounds().Dy()) != 800-lootBottom) {
				t.Errorf("%v wide: the first card is at %v, %v", sw, x, y)
			}
			if x+float64(n.card.Bounds().Dx()) > float64(sw-lootRight) {
				t.Errorf("%v wide: card %d is at %v", sw, i, x)
			}
		}
	}
}

// In a battle it is all in the corner of the board, clear of the log and the bars.
func TestNotesInABattleAreOnTheBoard(t *testing.T) {
	s := NewScreen([]Hero{{Unit: party.Unit{Name: "Bas", HP: 20}, Weapon: dungeon.ItemGladius}}, nil, func() int64 { return 1 })
	s.merchantThings(t, 2)
	s.addLoot(ebiten.NewImage(lootIcon, lootIcon), "Key", nil)
	board := image.Rect(300, 80, 1200, 700)
	place, top := s.cardPlaces(board.Inset(lootInset))
	for _, n := range s.loot[:2] {
		x, y := place(n)
		if r := n.card.Bounds().Add(image.Pt(int(x), int(y))); !r.In(board) {
			t.Errorf("a card is at %v, the board at %v", r, board)
		}
	}
	if top <= float64(board.Min.Y) {
		t.Errorf("the notes begin at %v", top)
	}
	s.DrawNotes(ebiten.NewImage(1200, 822), board)
}
