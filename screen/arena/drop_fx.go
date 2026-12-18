package arena

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/goplease-game/client/ds"
	"github.com/goplease-game/client/sfx"
	"github.com/goplease-game/client/ui"
)

// An enemy placed on the board drops onto its cell from above: it falls
// faster and faster, its shadow growing under it, and lands with a puff of
// dust.
const (
	dropFrames     = 16  // the fall, in frames
	dropHeight     = 180 // where the fall starts, in pixels above the cell
	dropDustFrames = 14  // the puff of dust after the landing, in frames
)

// playDropFx drops the unit, just placed on the board, onto its cell. The
// cell is empty until it lands.
func (s *Screen) playDropFx(u *ds.Unit) {
	img := unitImage(u, unitIconSize)
	s.hideUnitOnBoard(u)
	sfx.Play("swoosh.ogg")

	s.activeFxAnims = append(s.activeFxAnims, &ActiveFxAnim{
		pos:             s.cellCentrePx(u.Pos),
		coord:           u.Pos,
		programFx:       fxUnitDrop(img),
		programDuration: dropFrames,
		onDone: func() {
			sfx.Play(unitPlacedSound)
			s.activeFxAnims = append(s.activeFxAnims, &ActiveFxAnim{
				pos:             s.cellCentrePx(u.Pos),
				coord:           u.Pos,
				programFx:       fxDropDust,
				programDuration: dropDustFrames,
			})

			// The unit may have left the cell while it fell.
			cur := s.unitByID(u.ID)
			if cur == nil || cur.Pos != u.Pos {
				return
			}
			s.showUnitOnBoard(cur)
			if w := s.boardCellWidgets[cur.Pos]; w != nil {
				if cur.ID == s.activeUnitID {
					s.setPulseHexTargets([]*ui.HexCellWidget{w})
				} else {
					w.SetColor(unitCellColor(cur))
				}
			}
		},
	})
}

// fxUnitDrop draws the unit falling onto the cell: from dropHeight above,
// faster and faster, a little larger the higher it is, over its growing shadow.
func fxUnitDrop(img *ebiten.Image) ProgramFx {
	return func(ctx ProgramFxContext) {
		if img == nil {
			return
		}
		t := ctx.T
		cx, cy := float32(ctx.Px.X), float32(ctx.Px.Y)

		shadow := color.NRGBA{A: uint8(110 * t)}
		vector.FillCircle(ctx.DrawTarget, cx, cy+unitIconSize*0.3, unitIconSize*(0.15+0.3*float32(t)), shadow, true)

		w := float64(img.Bounds().Dx())
		h := float64(img.Bounds().Dy())
		scale := 1.25 - 0.25*t
		lift := dropHeight * (1 - t*t) // falling under gravity: slow at the top, fastest at the end

		op := &ebiten.DrawImageOptions{}
		op.GeoM.Translate(-w/2, -h/2)
		op.GeoM.Scale(scale, scale)
		op.GeoM.Translate(float64(ctx.Px.X), float64(ctx.Px.Y)-lift)
		op.ColorScale.ScaleAlpha(float32(min(1, 3*t)))
		ctx.DrawTarget.DrawImage(img, op)
	}
}

// fxDropDust draws the puff of dust of a landing: a ring that spreads from
// the cell and fades.
func fxDropDust(ctx ProgramFxContext) {
	t := float32(ctx.T)
	cx, cy := float32(ctx.Px.X), float32(ctx.Px.Y)
	dust := color.NRGBA{R: 200, G: 185, B: 160, A: uint8(180 * (1 - t))}
	vector.StrokeCircle(ctx.DrawTarget, cx, cy, unitIconSize*(0.45+0.5*t), 4*(1-t)+1, dust, true)
}
