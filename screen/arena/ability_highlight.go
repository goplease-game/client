package arena

import (
	"slices"

	"github.com/goplease-game/client/ds"
	"github.com/goplease-game/client/grid"
	"github.com/goplease-game/game-server/ability"
	"github.com/hajimehoshi/ebiten/v2"
)

var hexDirections = [6]ds.HexCoord{
	{Q: 1, R: 0}, {Q: -1, R: 0},
	{Q: 0, R: 1}, {Q: 0, R: -1},
	{Q: 1, R: -1}, {Q: -1, R: 1},
}

// highlightAbilityRange is called on hover over an ability card.
// It clears any movement selection, then tints cells within the ability's range:
// empty cells get the range tint, valid targets get the target tint.
// Passive abilities have no targeting and are skipped.
func (s *Screen) highlightAbilityRange(ab ability.Ability) {
	if ab.IsPassive {
		return
	}
	// In targeting mode — don't change highlights.
	if s.selectedAbility != nil {
		return
	}
	s.deselectUnit()
	s.paintAbilityRange(ab)
}

// paintAbilityRange tints the cells within ab's range, see highlightAbilityRange.
func (s *Screen) paintAbilityRange(ab ability.Ability) {
	caster := s.unitByID(s.activeUnitID)
	if caster == nil {
		return
	}

	rangeN := ab.Range
	var cells []ds.HexCoord

	switch ab.Area {
	case ability.AreaCircle:
		cells = grid.CellsInRange(caster.Pos, ab.AreaRadius, s.board)
	case ability.AreaLine:
		cells = hexAllLines(caster.Pos, ab.AreaRadius, s.board)
	default:
		cells = slices.DeleteFunc(grid.CellsInRange(caster.Pos, rangeN, s.board), func(c ds.HexCoord) bool {
			return !s.board.ClearSight(caster.Pos, c)
		})
	}

	s.abilityHighlightCells = cells

	for _, pos := range cells {
		w := s.boardCellWidgets[pos]
		if w == nil {
			continue
		}

		cell := s.board.Cells[pos]
		if cell == nil {
			continue
		}
		switch {
		case cell.Unit == nil:
			w.SetColor(abilityRangeCellColor)
		case s.isValidAbilityTarget(ab, pos):
			col := abilityAllyTargetCellColor
			if cell.Unit.IsDead || cell.Unit.IsEnemy(caster) {
				col = abilityEnemyTargetCellColor
			}

			w.SetColor(col)
		}
	}
}

// clearAbilityHighlight restores all ability-highlighted cells to their default colours.
// Called when the cursor leaves an ability card.
func (s *Screen) clearAbilityHighlight() {
	for _, pos := range s.abilityHighlightCells {
		w := s.boardCellWidgets[pos]
		if w == nil {
			continue
		}

		cell := s.board.Cells[pos]

		bg := boardCellBgColor
		if cell != nil && cell.Unit != nil {
			bg = unitCellColor(cell.Unit)
		}

		w.SetColor(bg)
	}

	s.abilityHighlightCells = nil
}

// hexLine returns cells in a straight line from `from` in direction `dir`
// up to `length` steps. Only returns cells that exist on the board.
func hexLine(from ds.HexCoord, dir ds.HexCoord, length int, board ds.Board) []ds.HexCoord {
	var result []ds.HexCoord
	cur := from
	for range length {
		cur = ds.HexCoord{Q: cur.Q + dir.Q, R: cur.R + dir.R}
		if _, ok := board.Cells[cur]; !ok {
			// Cell doesn't exist on board — stop this ray.
			break
		}
		result = append(result, cur)
	}
	return result
}

// hexAllLines returns cells in all 6 directions from `from` up to `length` steps.
func hexAllLines(from ds.HexCoord, length int, board ds.Board) []ds.HexCoord {
	var result []ds.HexCoord //nolint:prealloc
	for _, dir := range hexDirections {
		result = append(result, hexLine(from, dir, length, board)...)
	}

	return result
}

// hasBlast reports whether ab hits an area around the cell it targets,
// like Fireball or Corpse Explosion. A teleport like Shadow Step has a
// radius too, but only to look for enemies next to where it lands.
func hasBlast(ab ability.Ability) bool {
	return ab.Area == "" && ab.AreaRadius > 0 && ab.Activation != ability.SelectFreeCell
}

// hasTargetPreview reports whether hovering a target of ab tints cells:
// the blast of an area ability, or the landing cell of a teleport.
func hasTargetPreview(ab ability.Ability) bool {
	return hasBlast(ab) || ab.Activation == ability.SelectFreeCell
}

// updateBlastPreview tints the cells an area ability would hit, or the cell
// a teleport would land on, while its target is hovered, and puts the range
// tint back when the cursor moves off.
func (s *Screen) updateBlastPreview() {
	var center *ds.HexCoord
	if ab := s.selectedAbility; ab != nil && hasTargetPreview(*ab) {
		mx, my := ebiten.CursorPosition()
		for coord, w := range s.boardCellWidgets {
			if w.HitTest(mx, my) && s.isValidAbilityTarget(*ab, coord) {
				center = &coord
				break
			}
		}
	}

	if center == s.blastCenter || (center != nil && s.blastCenter != nil && *center == *s.blastCenter) {
		return
	}

	s.blastCenter = center
	if s.selectedAbility == nil {
		return
	}

	s.clearAbilityHighlight()
	s.paintAbilityRange(*s.selectedAbility)
	if center == nil {
		return
	}

	cells, col := []ds.HexCoord{*center}, abilityAllyTargetCellColor
	if hasBlast(*s.selectedAbility) {
		cells, col = grid.CellsInRange(*center, s.selectedAbility.AreaRadius, s.board), abilityBlastCellColor
	}
	for _, pos := range cells {
		w := s.boardCellWidgets[pos]
		if w == nil {
			continue
		}
		w.SetColor(col)
		if !slices.Contains(s.abilityHighlightCells, pos) {
			s.abilityHighlightCells = append(s.abilityHighlightCells, pos)
		}
	}
}
