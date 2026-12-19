package arena

import (
	"image"
	"image/color"

	"github.com/goplease-game/client/asset"
	"github.com/goplease-game/client/ds"
	"github.com/goplease-game/client/ui"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// moveHoverIconSize is the size of the Move icon drawn on the hovered cell,
// the same as on the Move button.
const moveHoverIconSize = moveButtonSize

// updateMoveHover tints the reachable cell under the cursor while a unit is
// selected to move, in the active Move button's colour, so the player sees
// where the unit will go before clicking. The Move icon is drawn on it by
// drawMoveHoverIcon.
func (s *Screen) updateMoveHover() {
	var hovered *ds.HexCoord
	if s.selectedUnitID != "" {
		mx, my := ebiten.CursorPosition()
		for _, pos := range s.reachableCells {
			if w := s.boardCellWidgets[pos]; w != nil && w.HitTest(mx, my) {
				hovered = &pos
				break
			}
		}
	}

	if hovered == s.moveHoverCell || (hovered != nil && s.moveHoverCell != nil && *hovered == *s.moveHoverCell) {
		return
	}

	// The cell left behind goes back to the move tint, if it is still one to
	// move to.
	if prev := s.moveHoverCell; prev != nil && isReachableHex(s.reachableCells, *prev) {
		if w := s.boardCellWidgets[*prev]; w != nil {
			w.SetColor(unitMoveToCellColor)
		}
	}

	s.moveHoverCell = hovered
	if hovered != nil {
		s.moveHoverPath = nil
		if u := s.unitByID(s.selectedUnitID); u != nil {
			s.moveHoverPath = s.board.Path(u.Pos, *hovered)
		}
		if w := s.boardCellWidgets[*hovered]; w != nil {
			w.SetColor(moveButtonActiveBgColor)
		}
	}
}

// moveCellIconAlpha is how faint the still Move icon is on the cells a unit
// can move to: a hint, much fainter than the walking man on the hovered one.
const moveCellIconAlpha = 0.1

// moveHoverIconAlpha is how faint the walking man is on the hovered cell:
// plainer than the still icons around it, but not loud.
const moveHoverIconAlpha = 0.45

// movePathWidth is the width of the line along the way the unit would go.
const movePathWidth = 6

// movePathColor is the color of that line.
var movePathColor = color.NRGBA{R: 0xFF, G: 0xFF, B: 0xFF, A: 0xB0}

// drawMoveHoverPath draws a line along the way the selected unit would go to
// the hovered cell, from the edge of the unit's cell to the edge of that one,
// where the walking man is. No-op when no such cell is hovered, or when it is
// next to the unit: the two edges are one then.
func (s *Screen) drawMoveHoverPath(screen *ebiten.Image) {
	if s.selectedUnitID == "" || s.moveHoverCell == nil || len(s.moveHoverPath) < 3 {
		return
	}

	centres := s.cellCentresPx(s.moveHoverPath)
	last := len(centres) - 1
	var path vector.Path
	path.MoveTo(midpoint(centres[0], centres[1]))
	for _, c := range centres[1:last] {
		path.LineTo(float32(c.X), float32(c.Y))
	}
	path.LineTo(midpoint(centres[last-1], centres[last]))

	var opts vector.DrawPathOptions
	opts.AntiAlias = true
	opts.ColorScale.ScaleWithColor(movePathColor)
	vector.StrokePath(screen, &path, &vector.StrokeOptions{
		Width:    movePathWidth,
		LineCap:  vector.LineCapRound,
		LineJoin: vector.LineJoinRound,
	}, &opts)
}

// midpoint returns the point halfway between a and b: for the centres of two
// neighbouring cells, the middle of the edge they share.
func midpoint(a, b image.Point) (x, y float32) {
	return float32(a.X+b.X) / 2, float32(a.Y+b.Y) / 2
}

// drawMoveHoverIcon draws the Move icons on the cells the selected unit can
// move to: a faint still one on each, and the walking man, the icon in
// motion, on the hovered one. No-op when no unit is selected to move.
func (s *Screen) drawMoveHoverIcon(screen *ebiten.Image) {
	if s.selectedUnitID == "" {
		return
	}
	still := asset.Image("move.png", moveHoverIconSize)
	for _, pos := range s.reachableCells {
		if s.moveHoverCell != nil && pos == *s.moveHoverCell {
			continue
		}
		if w := s.boardCellWidgets[pos]; w != nil {
			drawCentredOnCell(screen, w, still, moveCellIconAlpha)
		}
	}

	if s.moveHoverCell == nil || animMoveWalk == nil {
		return
	}
	if w := s.boardCellWidgets[*s.moveHoverCell]; w != nil {
		drawCentredOnCell(screen, w, animMoveWalk.CurrentFrame, moveHoverIconAlpha)
	}
}

// drawCentredOnCell draws img in the centre of the board cell w, at alpha.
func drawCentredOnCell(screen *ebiten.Image, w *ui.HexCellWidget, img *ebiten.Image, alpha float32) {
	rect := w.GetWidget().Rect
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(
		float64(rect.Min.X+rect.Dx()/2-img.Bounds().Dx()/2),
		float64(rect.Min.Y+rect.Dy()/2-img.Bounds().Dy()/2),
	)
	op.ColorScale.ScaleAlpha(alpha)
	screen.DrawImage(img, op)
}
