package crawler

import (
	"math"

	game "github.com/goplease-game/client"
	dungeon "github.com/goplease-game/client/crawler"
	"github.com/goplease-game/client/ds"
	"github.com/goplease-game/client/screen/arena"
	"github.com/goplease-game/game-server/party"
	"github.com/hajimehoshi/ebiten/v2"
)

// Battle is the fight the party is in, for the arena to play.
type Battle struct {
	Field dungeon.Battlefield
	// Heroes are the heroes as units of the arena, by hero: as tough as
	// they are, fighting with what they wear. HP is how many each has left;
	// a fallen hero, 0, does not fight.
	Heroes []party.Unit
	HP     []int
	// Foes are the foes as units of the arena, by foe of Field.Foes.
	Foes []party.Unit
}

// battle returns the battle the party is in; ok is false while it is in
// none.
func (s *Screen) battle() (b Battle, ok bool) {
	b.Field, ok = s.run.Battlefield()
	if !ok {
		return Battle{}, false
	}
	for i := range s.run.Heroes() {
		u := s.heroes[i].Unit
		st := s.run.Stats(i)
		u.Slot = i + 1
		u.HP, u.ATK, u.MP = st.MaxHP, st.ATK+s.run.Gear(i).ATK(), st.MP
		u.AttackType, u.AttackStyle, u.Abilities = s.run.Gear(i).Fighting()
		b.Heroes = append(b.Heroes, u)
		b.HP = append(b.HP, st.HP)
	}
	for i, e := range b.Field.Foes {
		f, _ := dungeon.FoeByID(e.Foe)
		b.Foes = append(b.Foes, f.Unit(i+1))
	}

	return b, true
}

// fight begins the battle with the pack the party faces: the camera moves
// to where the arena will show its board, and the arena takes over there.
func (s *Screen) fight() {
	b, ok := s.battle()
	if !ok || s.OnBattle == nil {
		return
	}
	s.pending = &b
	s.field = b.Field
	s.fought = make([]bool, len(b.HP))
	for i, hp := range b.HP {
		s.fought[i] = hp > 0
	}
}

// EndBattle brings the party back from a battle it won, each hero as
// heroes says, by hero, and returns this screen to go on with.
func (s *Screen) EndBattle(heroes []dungeon.HeroOutcome) game.Screen {
	s.next = nil
	s.field = dungeon.Battlefield{}
	s.run.EndBattle(true, heroes)
	s.hoverPath = nil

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
	s.motes.Update()
	s.reveal.update(s.run, 1/float64(ebiten.TPS()))
	s.underArena = true
	s.bg.Draw(screen)
	s.drawLevel(screen)
	s.motes.Draw(screen)
	s.underArena = false
}

// MoveInBattle has the heroes stand as the arena shows them, by hero, so
// the light and the fog go with them; see dungeon.Run.MoveInBattle.
func (s *Screen) MoveInBattle(heroes []dungeon.HeroOutcome) {
	s.run.MoveInBattle(heroes)
}

// Shown reports whether the party sees cell c of the level now: what the
// arena may show of the battle.
func (s *Screen) Shown(c ds.HexCoord) bool { return s.run.Visible(c) }

// Explored reports whether the party has seen cell c of the level: in
// battle, as out of it, the heroes walk only where they have seen.
func (s *Screen) Explored(c ds.HexCoord) bool { return s.run.Seen(c) }
