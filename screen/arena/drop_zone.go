package arena

import (
	"image/color"

	"github.com/goplease-game/client/ds"
	"github.com/goplease-game/client/ui"
	"github.com/hajimehoshi/ebiten/v2"
)

// DropZoneCell tracks the state of a safe-zone hex cell that can accept unit drops.
// It wraps the underlying HexCellWidget and manages the drop-arrow animation
// and highlight color. Whether a unit stands on it, and so its color without
// the highlight, it reads from the board each time: a copy of its own went
// stale whenever a unit came or went by a way that forgot to update it, such
// as an endless enemy entering the board.
type DropZoneCell struct {
	cell          *ui.HexCellWidget
	activeGraphic *ebiten.Image // current animation frame; nil when not highlighted
	coord         ds.HexCoord
	// unit returns the unit on the cell on the board, nil if none.
	unit func() *ds.Unit
}

// newDropZoneCell returns the deploy cell at coord of the board s plays on.
func (s *Screen) newDropZoneCell(coord ds.HexCoord) *DropZoneCell {
	return &DropZoneCell{coord: coord, unit: func() *ds.Unit {
		if cell := s.board.Cells[coord]; cell != nil {
			return cell.Unit
		}
		return nil
	}}
}

// SetHighlight toggles the drop-zone highlight on this cell.
// When active, the cell is tinted and the drop-arrow animation starts.
// When inactive, the cell color is restored and the animation is cleared.
func (sc *DropZoneCell) SetHighlight(active bool) {
	if !active {
		if sc.activeGraphic != nil {
			if !sc.occupied() {
				sc.cell.RemoveChildren()
			}
			sc.activeGraphic = nil
		}
		sc.cell.SetColor(sc.baseColor())
		return
	}

	if sc.occupied() {
		return
	}

	sc.cell.SetColor(unitDropZoneColor)
	if sc.activeGraphic == nil {
		sc.activeGraphic = animDropArrow.CurrentFrame
	}
}

// SetHover tints the cell when the dragged card hovers directly over it.
// Has no effect if the cell is already occupied.
func (sc *DropZoneCell) SetHover(hover bool) {
	if sc.occupied() {
		return
	}
	if hover {
		sc.cell.SetColor(unitDropZoneHoverColor)
	} else {
		sc.cell.SetColor(unitDropZoneColor)
	}
}

// RenderAnim draws the drop-arrow animation frame centered on the hex cell.
// Called from Screen.PostRenderHook between the unit layer and HUD layer.
// No-ops if there is no active animation frame.
func (sc *DropZoneCell) RenderAnim(screen *ebiten.Image) {
	if sc.activeGraphic == nil {
		return
	}
	rect := sc.cell.GetWidget().Rect
	cx := float64(rect.Min.X+rect.Dx()/2) - float64(sc.activeGraphic.Bounds().Dx()/2)
	cy := float64(rect.Min.Y+rect.Dy()/2) - float64(sc.activeGraphic.Bounds().Dy()/2)
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(cx, cy)
	screen.DrawImage(sc.activeGraphic, op)
}

// occupied reports whether a unit, alive or a corpse, stands on the cell.
func (sc *DropZoneCell) occupied() bool {
	return sc.unit() != nil
}

// baseColor is the cell's color without the highlight: the color of the
// unit on it, or the board's.
func (sc *DropZoneCell) baseColor() color.Color {
	if u := sc.unit(); u != nil {
		return unitCellColor(u)
	}
	return boardCellBgColor
}
