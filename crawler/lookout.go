package crawler

import (
	"slices"

	"github.com/goplease-game/client/ds"
	"github.com/goplease-game/client/grid"
)

// Lookout tells who sees whom in a battle, as it goes on. It holds the foes
// as they stood when the battle began, and nothing that the battle changes, so
// it may be asked on another goroutine.
type Lookout struct {
	level *Level
	packs []Pack
}

// Lookout returns the lookout for a battle beginning now.
func (r *Run) Lookout() *Lookout {
	return &Lookout{level: r.Level, packs: clonePacks(r.packs)}
}

// Joins reports whether pack n of Battlefield.Packs, not in the battle yet,
// joins it, the heroes still standing being on the cells heroes: one is
// within the aggression radius of a foe, as out of battle. The one at the end of the dungeon
// joins nobody: they wait to be met.
func (l *Lookout) Joins(n int, heroes []ds.HexCoord) bool {
	if _, boss := l.packs[n].Boss(); boss {
		return false
	}

	return slices.ContainsFunc(l.packs[n].Enemies, func(e Enemy) bool {
		return slices.ContainsFunc(heroes, func(h ds.HexCoord) bool { return e.attacks(l.level, h) })
	})
}

// Sees reports whether a hero on cell from sees cell at.
func (l *Lookout) Sees(from, at ds.HexCoord) bool {
	return grid.Distance(from, at) <= SightRadius && Visible(l.level, from, SightRadius)[at]
}

// attacks reports whether e attacks a hero on cell hero: they are within its
// aggression radius, with no wall between.
func (e Enemy) attacks(l *Level, hero ds.HexCoord) bool {
	return grid.Distance(hero, e.Cell) <= e.Aggro && Visible(l, hero, e.Aggro)[e.Cell]
}

// clonePacks returns packs with foes of their own.
func clonePacks(packs []Pack) []Pack {
	out := slices.Clone(packs)
	for i := range out {
		out[i].Enemies = slices.Clone(out[i].Enemies)
	}

	return out
}
