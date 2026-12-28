package crawler

import (
	"image"
	"log"
	"math"
	"slices"

	game "github.com/goplease-game/client"
	"github.com/goplease-game/client/adventure"
	"github.com/goplease-game/client/asset"
	dungeon "github.com/goplease-game/client/crawler"
	"github.com/goplease-game/client/ds"
	"github.com/goplease-game/client/screen/arena"
	"github.com/goplease-game/client/ui"
	"github.com/goplease-game/game-server/party"
	"github.com/hajimehoshi/ebiten/v2"
)

// Battle is the fight the party is in, for the arena to play.
type Battle = adventure.Battle

// battle returns the battle the party is in; ok is false while it is in
// none.
func (s *Screen) battle() (b Battle, ok bool) {
	units := make([]party.Unit, 0, len(s.heroes))
	for _, h := range s.heroes {
		units = append(units, h.Unit)
	}

	return adventure.NewBattle(s.run, units)
}

// fight begins the battle with the pack the party faces: the camera moves
// to where the arena will show its board, and the arena takes over there.
func (s *Screen) fight() {
	b, ok := s.battle()
	if !ok || s.OnBattle == nil {
		return
	}
	s.save() // closed in the middle of it, the game goes on from here
	s.keepBattle()
	s.pending = &b
	s.field = b.Field
	s.fought = make([]bool, len(b.HP))
	for i, hp := range b.HP {
		s.fought[i] = hp > 0
	}
}

// keepBattle keeps the adventure as the battle begins, for BeforeBattle.
func (s *Screen) keepBattle() {
	data, err := s.saveData()
	if err != nil {
		log.Printf("keep battle: %v", err)
	}
	s.before = data
}

// BeforeBattle returns a screen of the adventure as it was when its last battle began, which
// begins that battle anew once OnBattle is set. This screen is not to be used any more.
func (s *Screen) BeforeBattle() (*Screen, error) {
	b, err := LoadScreen(s.before, s.seed)
	if err != nil {
		return nil, err
	}
	// What is not saved, for it matters only while the game is open.
	b.bg, b.motes, b.mapHidden = s.bg, s.motes, s.mapHidden
	b.heardBoss, b.hunted = s.heardBoss, s.hunted
	b.Resize(s.w, s.h)
	b.bannerT = 0 // the party has not just come to the level

	return b, nil
}

// EndBattle brings the party back from the battle over, won or got away from, as o says,
// and returns this screen to go on with. Those who
// fell are not in the party any more. untold are the skills each hero has got
// better at and the player was not told of in the battle, by hero.
func (s *Screen) EndBattle(o *dungeon.Outcome, untold [][]Better) game.Screen {
	if o.End == dungeon.Escaped {
		s.addLoot(asset.Image("walk.png", lootIcon), "You got away", nil)
	}

	sealed := s.run.Sealed()
	next := s.goOn(s.run.Settle(o), untold)
	if sealed && !s.run.Lost() && !s.run.Sealed() {
		s.opened()
	}

	return next
}

// goOn has the party go on after a battle, in which the heroes fallen fell.
func (s *Screen) goOn(fallen []int, untold [][]Better) game.Screen {
	s.next = nil
	s.field = dungeon.Battlefield{}
	for i, better := range untold {
		if slices.Contains(fallen, i) {
			continue
		}
		for _, b := range better {
			s.TellBetter(i, b)
		}
	}
	for _, i := range slices.Backward(fallen) {
		h := s.heroes[i]
		s.tell(h, fateFell)
		s.heroes = slices.Delete(s.heroes, i, i+1)
		s.addLoot(ui.PortraitImage(h.Portrait, lootIcon), h.Name+" is lost forever", nil)
	}
	s.fought = nil
	if s.run.Lost() {
		return s.NewAdventure()
	}
	s.hoverPath = nil
	s.save()

	return s
}

// NewAdventure starts the heroes on a new adventure, after the party fell,
// and returns this screen to play it on.
func (s *Screen) NewAdventure() game.Screen {
	s.next = nil
	s.start()

	return s
}

// panToBattle moves the camera on until the middle of the battle about to
// begin, Field.Center, is where the arena's camera starts, and reports
// whether it is there.
func (s *Screen) panToBattle() bool {
	c := s.pending.Field.Center
	mx, my := world(float64(c.Q), float64(c.R))
	ax, ay := arena.BoardMiddle(s.w, s.h)
	tx := mx - (ax - float64(s.w)/2)
	ty := my - (ay - float64(s.h)/2)
	s.camX += (tx - s.camX) * cameraFollow
	s.camY += (ty - s.camY) * cameraFollow

	return math.Abs(tx-s.camX) < 1 && math.Abs(ty-s.camY) < 1
}

// DrawBattle draws the level under the arena's board, the cell of the
// board's middle, Field.Center, at (x, y) on screen. The fighters are
// the arena's to draw: the level shows the rest.
func (s *Screen) DrawBattle(screen *ebiten.Image, x, y float64) {
	c := s.field.Center
	wx, wy := world(float64(c.Q), float64(c.R))
	s.camX = wx + float64(s.w)/2 - x             //nolint:mnd
	s.camY = math.Floor(wy) + float64(s.h)/2 - y //nolint:mnd

	s.bg.Update()
	dt := 1 / float64(ebiten.TPS())
	s.updateLoot(dt)
	s.motes.Update()
	s.updateFog(dt)
	s.underArena = true
	s.bg.Draw(screen)
	s.drawLevel(screen)
	s.motes.Draw(screen)
	s.underArena = false
}

// JoinBattle has pack n of Battle.Packs in the battle: it is the arena's to
// draw now.
func (s *Screen) JoinBattle(n int) { s.run.JoinBattle(n) }

// DrawNotes draws what the player is being told over the arena, as
// outside of battles, in the bottom left corner of board, where the arena has its board.
func (s *Screen) DrawNotes(screen *ebiten.Image, board image.Rectangle) {
	s.drawLoot(screen, board.Inset(lootInset))
}

// MoveInBattle has the heroes stand as the arena shows them, by hero, so
// the light and the fog go with them; see dungeon.Run.MoveInBattle.
func (s *Screen) MoveInBattle(heroes []dungeon.HeroOutcome) {
	s.run.MoveInBattle(heroes)
}

// Shown reports whether the party sees cell c of the level now: what the
// arena may show of the battle, and where the heroes may walk in it.
func (s *Screen) Shown(c ds.HexCoord) bool { return s.run.Visible(c) }
