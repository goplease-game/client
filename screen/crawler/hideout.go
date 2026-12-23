package crawler

import (
	"image/color"
	"math"
	"slices"

	"github.com/goplease-game/client/asset"
	dungeon "github.com/goplease-game/client/crawler"
	"github.com/goplease-game/client/ds"
	"github.com/goplease-game/client/sfx"
	"github.com/goplease-game/client/ui"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	crackWidth = 2
	// buttonR is how large the button in the floor is, from its middle to a
	// corner.
	buttonR = 12
	// buttonShade is how much darker than the floor the seam round it is: a little
	// more than the grid.
	buttonShade = 20
	// The draft is dustCount specks at a time, each dustTime seconds on its way
	// to the wall from dustWay cells away, dustSpread pixels to the sides.
	dustCount  = 3
	dustTime   = 3.6
	dustWay    = 1.2
	dustSpread = 22
	dustAlpha  = 0.4
	dustR      = 1.2
)

var (
	// The crack is darker than the floor, and lighter than the wall.
	crackFloorLit = ui.DarkenRGB(floorLit, 45)
	crackFloorDim = ui.DarkenRGB(floorDim, 18)
	crackWallLit  = ui.RGBFromHex("6a7482")
	crackWallDim  = ui.RGBFromHex("2f3640")
	// The button is a slab of the floor itself: only the seam round it shows.
	// Pressed, it lies in its own shadow.
	buttonSeamLit = ui.DarkenRGB(floorLit, buttonShade)
	buttonSeamDim = ui.DarkenRGB(floorDim, buttonShade)
	dustColor     = ui.RGBFromHex("dfe8ee")
)

// overHiddenWay reports whether the cursor is over a wall the party has noticed
// something about.
func (s *Screen) overHiddenWay() bool { return s.hoverOK && s.run.HiddenWay(s.hover) }

// foundSecret shows the secret room just opened, and says so.
func (s *Screen) foundSecret() {
	s.listCells()
	s.reveal.forgetSight()
	s.hoverPath = nil
	s.addLoot(asset.Image(doorPic, lootIcon), "A secret room!", func() { sfx.Play("shield_attack.ogg") })
}

// drawSign draws what gives the secret room away, once the party has noticed it.
func (s *Screen) drawSign(screen *ebiten.Image) {
	h := s.run.Level.Hideout
	if h == nil || !h.Noticed {
		return
	}
	if h.Sign == dungeon.SignButton {
		s.drawButton(screen, h.Button, h.Open)
		return
	}
	if h.Open {
		return
	}
	face, ok := s.wallFace(h.Entrance())
	if !ok {
		return
	}
	light := s.reveal.lightness(h.Entrance())
	if h.Sign == dungeon.SignDraft {
		drawDraft(screen, face, light)
	} else {
		drawCrack(screen, face, light)
	}
}

// face is an edge a wall shows to the floor: its middle on screen, and the way
// into the wall from it, one pixel long.
type face struct {
	x, y, nx, ny float64
}

// at returns the point in pixels into the wall and along pixels to the side
// from the middle of the edge; in is below 0 on the floor.
func (f face) at(in, along float64) (x, y float64) {
	return f.x + f.nx*in - f.ny*along, f.y + f.ny*in + f.nx*along
}

// wallFace returns the edge wall cell c shows to the floor; ok is false if it
// shows none.
func (s *Screen) wallFace(c ds.HexCoord) (f face, ok bool) {
	nbs := c.Neighbors()
	i := slices.IndexFunc(nbs[:], s.run.Level.IsFloor)
	if i < 0 {
		return face{}, false
	}
	cx, cy := s.cellScreen(c)
	fx, fy := s.cellScreen(nbs[i])
	d := math.Hypot(cx-fx, cy-fy)

	return face{(cx + fx) / 2, (cy + fy) / 2, (cx - fx) / d, (cy - fy) / d}, true //nolint:mnd
}

// The crack's branches, each point as face.at takes it: the part on the floor,
// and that in the wall.
var (
	crackOnFloor = [][][2]float64{
		{{0, 0}, {-5, 3}, {-9, -1}, {-14, 2}},
		{{-5, 3}, {-8, 8}},
	}
	crackInWall = [][][2]float64{
		{{0, 0}, {4, -3}, {7, 1}, {12, -2}},
		{{4, -3}, {7, -9}, {11, -11}},
		{{7, 1}, {10, 7}},
	}
)

// drawCrack draws a crack across the edge f of a wall, light lit.
func drawCrack(screen *ebiten.Image, f face, light float64) {
	draw := func(lines [][][2]float64, c color.Color) {
		var p vector.Path
		for _, line := range lines {
			for i, at := range line {
				x, y := f.at(at[0], at[1])
				if i == 0 {
					p.MoveTo(float32(x), float32(y))
				} else {
					p.LineTo(float32(x), float32(y))
				}
			}
		}
		stroke(screen, &p, crackWidth, c)
	}
	draw(crackOnFloor, ui.LerpColor(crackFloorDim, crackFloorLit, light))
	draw(crackInWall, ui.LerpColor(crackWallDim, crackWallLit, light))
}

// drawDraft draws dust drawn along the floor to the edge f of a wall, light lit:
// there is none out of the party's sight.
func drawDraft(screen *ebiten.Image, f face, light float64) {
	now := float64(ebiten.Tick()) / float64(ebiten.TPS()) / dustTime
	for i := range dustCount {
		round, t := math.Modf(now + float64(i)/dustCount)
		// Each time round a speck comes from elsewhere, and all end in the wall.
		left := 1 - t*t
		side := math.Sin(12.9*float64(i)+7.3*round) * dustSpread //nolint:mnd // looks random
		x, y := f.at(-left*dustWay*hexW, left*side)

		clr := color.NRGBAModel.Convert(dustColor).(color.NRGBA)     //nolint:forcetypeassert // NRGBAModel converts to NRGBA
		clr.A = uint8(255 * math.Sin(math.Pi*t) * dustAlpha * light) //nolint:mnd
		vector.FillCircle(screen, float32(x), float32(y), dustR, clr, true)
	}
}

// drawButton draws the button in the floor of cell c: the seam round it and,
// once pressed, its shade.
func (s *Screen) drawButton(screen *ebiten.Image, c ds.HexCoord, pressed bool) {
	cx, cy := s.cellScreen(c)
	seam := ui.LerpColor(buttonSeamDim, buttonSeamLit, s.reveal.lightness(c))
	var p vector.Path
	appendHexR(&p, cx, cy, buttonR, corners{})
	if pressed {
		fill(screen, &p, seam)
		return
	}
	stroke(screen, &p, gridWidth, seam)
}
