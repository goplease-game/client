package arena

import (
	"github.com/goplease-game/client/ds"
	"github.com/goplease-game/client/grid"
	"github.com/goplease-game/game-server/ability"
)

func init() {
	abilityComposerRegistry[ability.CorpseExplosion] = playCorpseExplosionFx
	abilityComposerRegistry[ability.Fireball] = playFireballFx
}

// blastDelay is how long after the cast the blast goes off, in seconds.
const blastDelay = 0.15

// playCorpseExplosionFx plays Corpse Explosion the way the server deals
// it: the corpse goes up, hitting the caster's enemies and the other
// corpses next to it.
func playCorpseExplosionFx(s *Screen, unit *ds.Unit, target ds.HexCoord, onDone func()) {
	s.playBlastFx(unit, target, ability.ByID(ability.CorpseExplosion).AreaRadius, false,
		func(u *ds.Unit) bool { return u.IsDead || u.IsEnemy(unit) }, onDone)
}

// playFireballFx plays Fireball the way the server deals it: everyone on
// the cell and around it is hit, friend, foe, corpse and caster alike.
func playFireballFx(s *Screen, unit *ds.Unit, target ds.HexCoord, onDone func()) {
	s.playBlastFx(unit, target, ability.ByID(ability.Fireball).AreaRadius, true,
		func(*ds.Unit) bool { return true }, onDone)
}

// playBlastFx plays the cast at the caster, then a blast on target and a
// hit on every unit within radius of it that hits accepts; the unit on
// target itself only when withCentre.
func (s *Screen) playBlastFx(unit *ds.Unit, target ds.HexCoord, radius int, withCentre bool,
	hits func(*ds.Unit) bool, onDone func()) {
	// Collect the hit cells now: the server state may land while the
	// cast plays.
	var hit []ds.HexCoord
	for _, at := range grid.CellsInRange(target, radius, s.board) {
		if at == target && !withCentre {
			continue
		}
		cell := s.board.Cells[at]
		if cell != nil && cell.Unit != nil && hits(cell.Unit) {
			hit = append(hit, at)
		}
	}

	// Done once the cast, the blast and every hit have finished.
	remaining := 2 + len(hit)
	done := func() {
		remaining--
		if remaining == 0 {
			onDone()
		}
	}

	s.playFxAt(fxSpellCast, FxContext{Px: s.cellCentrePx(unit.Pos), Coord: unit.Pos}, done)
	s.scheduleDelayed(blastDelay, func() {
		s.playFxAt(fxBlast, FxContext{Px: s.cellCentrePx(target), Coord: target}, done)
		for _, at := range hit {
			s.playFxAt(fxBlastHit, FxContext{Px: s.cellCentrePx(at), Coord: at}, done)
		}
	})
}
