package crawler

import (
	"cmp"
	"math"
	"slices"

	game "github.com/goplease-game/client"
	"github.com/goplease-game/client/asset"
	dungeon "github.com/goplease-game/client/crawler"
	"github.com/goplease-game/client/ds"
	"github.com/goplease-game/client/screen/arena"
	"github.com/goplease-game/client/ui"
	"github.com/goplease-game/game-server/ability"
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
	// Abilities are what each hero can do, their basic attack first, by hero.
	Abilities [][]ability.ID
	// Practice is where each hero learns from what they do in it, by hero.
	Practice []*dungeon.Practice
	// Items are the consumables the heroes wear, by hero; nil if none.
	Items []*dungeon.Item
	// Supply is where the heroes get another when they have used theirs up.
	Supply *dungeon.Supply
	// Packs are all the foes on the level as units of the arena, by pack and foe
	// of Field.Packs, each in a slot of its own.
	Packs [][]party.Unit
	// Lookout tells who sees whom as the battle goes on.
	Lookout *dungeon.Lookout
}

// battle returns the battle the party is in; ok is false while it is in
// none.
func (s *Screen) battle() (b Battle, ok bool) {
	b.Field, ok = s.run.Battlefield()
	if !ok {
		return Battle{}, false
	}
	for i := range s.run.Heroes() {
		u, abilities := s.heroUnit(i)
		b.Heroes = append(b.Heroes, u)
		b.Abilities = append(b.Abilities, abilities)
		b.Practice = append(b.Practice, s.run.Practice(i))
		b.HP = append(b.HP, s.run.Stats(i).HP)
		b.Items = append(b.Items, dungeon.ItemByID(s.run.Gear(i).In(dungeon.SlotConsumable)))
	}
	slot := 0
	b.Packs = make([][]party.Unit, len(b.Field.Packs))
	for n, p := range b.Field.Packs {
		for _, e := range p.Enemies {
			f, _ := dungeon.FoeByID(e.Foe)
			slot++
			b.Packs[n] = append(b.Packs[n], f.Unit(slot, cmp.Or(e.Depth, s.run.Depth())))
		}
	}
	b.Lookout = s.run.Lookout()
	b.Supply = s.run.Supply()

	return b, true
}

// heroUnit returns hero i as a unit of the arena, fighting with what they
// wear, and what their gear lets them do, the basic attack first.
func (s *Screen) heroUnit(i int) (u party.Unit, abilities []ability.ID) {
	u = s.heroes[i].Unit
	st := s.run.Stats(i)
	u.Slot = i + 1
	u.HP, u.ATK, u.MP = st.MaxHP, st.ATK, st.MP
	u.AttackType, u.AttackStyle, _ = s.run.Gear(i).Fighting()
	u.Abilities = nil

	return u, s.run.Abilities(i)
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
// heroes says, by hero, and returns this screen to go on with. Those who
// fell are not in the party any more. untold are the skills each hero has got
// better at and the player was not told of in the battle, by hero.
func (s *Screen) EndBattle(heroes []dungeon.HeroOutcome, untold [][]dungeon.SkillID) game.Screen {
	return s.goOn(s.run.EndBattle(true, heroes), untold)
}

// Escape brings the party back from a battle it got away from, as EndBattle
// does; foes are as Run.Escape takes them.
func (s *Screen) Escape(heroes []dungeon.HeroOutcome, foes [][]dungeon.FoeOutcome, untold [][]dungeon.SkillID) game.Screen {
	s.addLoot(asset.Image("walk.png", lootIcon), "You got away", nil)

	return s.goOn(s.run.Escape(heroes, foes), untold)
}

// goOn has the party go on after a battle, in which the heroes fallen fell.
func (s *Screen) goOn(fallen []int, untold [][]dungeon.SkillID) game.Screen {
	s.next = nil
	s.field = dungeon.Battlefield{}
	for i, skills := range untold {
		if slices.Contains(fallen, i) {
			continue
		}
		for _, id := range skills {
			s.TellBetter(id)
		}
	}
	for _, i := range slices.Backward(fallen) {
		h := s.heroes[i]
		s.heroes = slices.Delete(s.heroes, i, i+1)
		s.addLoot(ui.PortraitImage(h.Portrait, lootIcon), h.Name+" is lost forever", nil)
	}
	s.fought = nil
	if s.run.Lost() {
		return s.NewAdventure()
	}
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
	dt := 1 / float64(ebiten.TPS())
	s.updateLoot(dt)
	s.motes.Update()
	s.reveal.update(s.run, dt)
	s.underArena = true
	s.bg.Draw(screen)
	s.drawLevel(screen)
	s.motes.Draw(screen)
	s.underArena = false
}

// JoinBattle has pack n of Battle.Packs in the battle: it is the arena's to
// draw now.
func (s *Screen) JoinBattle(n int) { s.run.JoinBattle(n) }

// TellBetter tells the player that a hero has got better at skill id.
func (s *Screen) TellBetter(id dungeon.SkillID) {
	if sk := dungeon.SkillByID(id); sk != nil {
		s.addLoot(asset.Image(sk.Icon, lootIcon), sk.Name+" gets better", nil)
	}
}

// DrawNotes draws what the player is being told over the arena, as
// outside of battles.
func (s *Screen) DrawNotes(screen *ebiten.Image) { s.drawLoot(screen) }

// MoveInBattle has the heroes stand as the arena shows them, by hero, so
// the light and the fog go with them; see dungeon.Run.MoveInBattle.
func (s *Screen) MoveInBattle(heroes []dungeon.HeroOutcome) {
	s.run.MoveInBattle(heroes)
}

// Shown reports whether the party sees cell c of the level now: what the
// arena may show of the battle, and where the heroes may walk in it.
func (s *Screen) Shown(c ds.HexCoord) bool { return s.run.Visible(c) }
