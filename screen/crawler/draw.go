package crawler

import (
	"fmt"
	"image/color"
	"math"

	dungeon "github.com/goplease-game/client/crawler"
	"github.com/goplease-game/client/ds"
	"github.com/goplease-game/client/ui"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	hexR = float64(ui.HexRadius) // a cell's center-to-corner radius, as the arena's
	// portraitSize is the hero's portrait, a little smaller than a cell.
	portraitSize = 48
	pathDotR     = 4
	hintSize     = 14
	depthSize    = 22
	bannerSize   = 54
	// gridShade is how much darker than a cell the grid round it is.
	gridShade = 10
	gridWidth = 1
	// fillBleed is how much larger than its cell a cell's fill is, so that
	// neighbors overlap rather than leave a seam.
	fillBleed = 0.75
	// wallBand is how thick a wall is drawn along the floor's edge.
	wallBand = 12
)

var (
	// hexW is a pointy-top cell's width, rounded to whole pixels as the
	// arena's board (ui.HexLayout) rounds it: neighbors in a row sit whole
	// pixels apart.
	hexW = math.Round(math.Sqrt(3) * hexR)
	rowH = 1.5 * hexR // how far down the next row of cells is

	// A cell the hero sees is lit; one seen before and out of sight now is
	// dim. Cells never seen are not drawn: the backdrop shows there.
	floorLit = ui.RGBFromHex("55707f")
	floorDim = ui.RGBFromHex("26323b")
	wallLit  = ui.RGBFromHex("2d323b")
	wallDim  = ui.RGBFromHex("171b21")
	// The grid between the floor's cells is barely there, as on the arena's
	// board: a shade darker than the floor. The walls have none.
	gridLit     = ui.DarkenRGB(floorLit, gridShade)
	gridDim     = ui.DarkenRGB(floorDim, gridShade)
	exitLit     = ui.RGBFromHex("d9a93a")
	exitDim     = ui.RGBFromHex("6b5627")
	stairsColor = ui.RGBFromHex("2a2112")
	hoverColor  = color.NRGBA{R: 255, G: 255, B: 255, A: 40}
	pathColor   = ui.RGBFromHex("f5df4d")
	heroBg      = ui.SubtleGreenColor
	foeBg       = ui.RGBFromHex("e08a7a")
	textColor   = ui.RGBFromHex("e3e9ef")
	hintColor   = ui.RGBFromHex("8a9bab")
	bannerColor = ui.RGBFromHex("f5df4d")
)

// world returns where fractional axial coordinates (q, r) are in world
// pixels: for a cell, its middle.
func world(q, r float64) (x, y float64) {
	return hexW * (q + r/2), rowH * r //nolint:mnd
}

// heroesWorld returns where each hero is in world pixels.
func (s *Screen) heroesWorld() [][2]float64 {
	pos := make([][2]float64, s.run.Heroes())
	for i := range pos {
		pos[i][0], pos[i][1] = world(s.run.HeroPos(i))
	}

	return pos
}

// partyWorld returns the middle of the party in world pixels: where the
// camera looks.
func (s *Screen) partyWorld() (x, y float64) {
	pos := s.heroesWorld()
	for _, p := range pos {
		x += p[0]
		y += p[1]
	}
	n := float64(max(1, len(pos)))

	return x / n, y / n
}

// partyCells returns the cells the heroes stand on, by hero.
func (s *Screen) partyCells() []ds.HexCoord {
	cells := make([]ds.HexCoord, s.run.Heroes())
	for i := range cells {
		cells[i] = s.run.Hero(i)
	}

	return cells
}

// offset returns how far the world is shifted on screen: the camera at the
// middle of the screen. It is whole pixels, the same for every cell, so
// the cells keep their places against each other as the camera glides; a
// cell rounded on its own would gain or lose a pixel against its
// neighbor, and the seam between them would flicker.
func (s *Screen) offset() (ox, oy float64) {
	return math.Round(float64(s.w)/2 - s.camX), math.Round(float64(s.h)/2 - s.camY) //nolint:mnd
}

// toScreen converts world pixels to screen pixels.
func (s *Screen) toScreen(x, y float64) (sx, sy float64) {
	ox, oy := s.offset()
	return x + ox, y + oy
}

// cellScreen returns the middle of cell c on screen. As on the arena's
// board, cells sit on whole pixels: a row is hexW wide, and the rows,
// rowH apart, are floored to a pixel.
func (s *Screen) cellScreen(c ds.HexCoord) (sx, sy float64) {
	x, y := world(float64(c.Q), float64(c.R))
	return s.toScreen(x, math.Floor(y))
}

// cellAt returns the cell under screen pixel (sx, sy).
func (s *Screen) cellAt(sx, sy float64) ds.HexCoord {
	ox, oy := s.offset()
	x, y := sx-ox, sy-oy
	r := y / rowH

	return dungeon.RoundHex(x/hexW-r/2, r) //nolint:mnd
}

// appendHex appends the hexagon of a cell centered at (cx, cy) to p: its
// outline, for the grid.
func appendHex(p *vector.Path, cx, cy float64) {
	appendHexR(p, cx, cy, hexR)
}

// appendFill appends the hexagon of a cell centered at (cx, cy) to p,
// fillBleed larger than the cell: filled, neighbors overlap a hair, and no
// gap shows between them where the whole-pixel rows leave one.
func appendFill(p *vector.Path, cx, cy float64) {
	appendHexR(p, cx, cy, hexR+fillBleed)
}

// cellPaths gathers cells of one look to draw at once: their fills and,
// for the grid, their outlines.
type cellPaths struct {
	fill, edge vector.Path
}

func (cp *cellPaths) add(cx, cy float64) {
	appendFill(&cp.fill, cx, cy)
	appendHex(&cp.edge, cx, cy)
}

// appendHexR appends a pointy-top hexagon centered at (cx, cy), r from its
// middle to a corner, to p.
func appendHexR(p *vector.Path, cx, cy, r float64) {
	for i := range 6 {
		angle := float64(i)*math.Pi/3 - math.Pi/2 //nolint:mnd
		x, y := float32(cx+r*math.Cos(angle)), float32(cy+r*math.Sin(angle))
		if i == 0 {
			p.MoveTo(x, y)
		} else {
			p.LineTo(x, y)
		}
	}
	p.Close()
}

// fill fills p with c, alpha opaque. Its edges are smoothed: unsmoothed, a
// hexagon's slanted sides are stairs of pixels, which crawl as the camera
// moves. The seams smoothing would leave between neighbors are closed by
// fillBleed.
func fill(dst *ebiten.Image, p *vector.Path, c color.Color, alpha float64) {
	var opts vector.DrawPathOptions
	opts.AntiAlias = true
	opts.ColorScale.ScaleWithColor(c)
	opts.ColorScale.ScaleAlpha(float32(alpha))
	vector.FillPath(dst, p, &vector.FillOptions{}, &opts)
}

// stroke draws p's outline in c, alpha opaque.
func stroke(dst *ebiten.Image, p *vector.Path, width float32, c color.Color, alpha float64) {
	var opts vector.DrawPathOptions
	opts.AntiAlias = true
	opts.ColorScale.ScaleWithColor(c)
	opts.ColorScale.ScaleAlpha(float32(alpha))
	vector.StrokePath(dst, p, &vector.StrokeOptions{Width: width}, &opts)
}

// drawLevel draws what the hero has seen of the level, the walk planned,
// and the hero.
func (s *Screen) drawLevel(screen *ebiten.Image) {
	l := s.run.Level

	// The walls go first, the floor over them. Cells settled lit or dim are
	// batched by look; those fading in out of the fog, dimming or lighting
	// up are drawn one by one over them.
	var wLit, wDim wallPaths
	var walls []wallPiece
	var lit, dim cellPaths
	var floors []ds.HexCoord
	for _, c := range s.cells {
		a := s.reveal.alpha(c)
		if a == 0 {
			continue
		}
		cx, cy := s.cellScreen(c)
		if cx < -hexW || cy < -hexR*2 || cx > float64(s.w)+hexW || cy > float64(s.h)+hexR*2 {
			continue
		}
		light := s.reveal.lightness(c)

		if !l.IsFloor(c) {
			for _, w := range s.wallPieces(c, cx, cy, a) {
				switch {
				case w.alpha < 1 || (light > 0 && light < 1):
					w.light = light
					walls = append(walls, w)
				case light == 1:
					wLit.add(w)
				default:
					wDim.add(w)
				}
			}

			continue
		}

		switch {
		case a < 1 || (light > 0 && light < 1):
			floors = append(floors, c)
		case light == 1:
			lit.add(cx, cy)
		default:
			dim.add(cx, cy)
		}
	}

	wLit.draw(screen, wallLit, 1)
	wDim.draw(screen, wallDim, 1)
	for _, w := range walls {
		var p wallPaths
		p.add(w)
		p.draw(screen, ui.LerpColor(wallDim, wallLit, w.light), w.alpha)
	}

	fill(screen, &lit.fill, floorLit, 1)
	fill(screen, &dim.fill, floorDim, 1)
	stroke(screen, &lit.edge, gridWidth, gridLit, 1)
	stroke(screen, &dim.edge, gridWidth, gridDim, 1)
	for _, c := range floors {
		s.drawFloor(screen, c, s.reveal.alpha(c), s.reveal.lightness(c))
	}

	if a := s.reveal.alpha(l.Exit); a > 0 {
		s.drawStairs(screen, l.Exit, a, s.reveal.lightness(l.Exit))
	}

	if s.hoverOK && s.menu == nil && !s.underArena && s.run.CanWalkTo(s.hover) {
		var p vector.Path
		cx, cy := s.cellScreen(s.hover)
		appendHex(&p, cx, cy)
		fill(screen, &p, hoverColor, 1)
	}

	// The walk under way is drawn solid; the one the cursor would start,
	// faint. In battle there is no walk: the arena shows the moves.
	if !s.run.Fighting() {
		s.drawPath(screen, s.hoverPath, 90) //nolint:mnd
		for i := range s.run.Heroes() {
			s.drawPath(screen, s.run.Path(i), 230) //nolint:mnd
		}
	}

	s.drawFoes(screen)
	s.drawHeroes(screen)
}

// drawFloor draws floor cell c on its own, alpha opaque and light lit: 0
// dim, as a cell seen before, 1 lit, as one the hero sees.
func (s *Screen) drawFloor(screen *ebiten.Image, c ds.HexCoord, alpha, light float64) {
	var p cellPaths
	p.add(s.cellScreen(c))
	fill(screen, &p.fill, ui.LerpColor(floorDim, floorLit, light), alpha)
	stroke(screen, &p.edge, gridWidth, ui.LerpColor(gridDim, gridLit, light), alpha)
}

// wallPiece is what is drawn of a wall cell: a band along one of its edges
// with the floor, or, for a pillar standing in the floor, the whole cell.
type wallPiece struct {
	pillar         bool
	x0, y0, x1, y1 float64 // the edge, or the pillar's middle in x0, y0
	alpha, light   float64
}

// wallPieces returns what is drawn of wall cell c, its middle on screen at
// (cx, cy) and alpha opaque. A wall is not drawn as a cell, but as a band
// along each edge it shares with the floor; an edge with floor not yet
// seen fades in with that floor. A wall with floor all round is a pillar:
// bands would leave a hole in its middle, so the whole cell is drawn.
func (s *Screen) wallPieces(c ds.HexCoord, cx, cy, alpha float64) []wallPiece {
	l := s.run.Level
	nbs := c.Neighbors()
	pillar := true
	for _, nb := range nbs {
		pillar = pillar && l.IsFloor(nb)
	}
	if pillar {
		return []wallPiece{{pillar: true, x0: cx, y0: cy, alpha: alpha}}
	}

	var pieces []wallPiece
	for _, nb := range nbs {
		if !l.IsFloor(nb) {
			continue
		}
		a := min(alpha, s.reveal.alpha(nb))
		if a == 0 {
			continue
		}
		// The edge between two cells crosses the line between their middles
		// half way, square to it, and is as long as a cell's radius.
		fx, fy := s.cellScreen(nb)
		mx, my := (cx+fx)/2, (cy+fy)/2 //nolint:mnd
		dx, dy := fx-cx, fy-cy
		k := hexR / 2 / math.Hypot(dx, dy) //nolint:mnd
		pieces = append(pieces, wallPiece{
			x0: mx - dy*k, y0: my + dx*k,
			x1: mx + dy*k, y1: my - dx*k,
			alpha: a,
		})
	}

	return pieces
}

// wallPaths gathers wall pieces of one look to draw at once.
type wallPaths struct {
	bands, pillars vector.Path
}

func (wp *wallPaths) add(w wallPiece) {
	if w.pillar {
		appendFill(&wp.pillars, w.x0, w.y0)
		return
	}
	wp.bands.MoveTo(float32(w.x0), float32(w.y0))
	wp.bands.LineTo(float32(w.x1), float32(w.y1))
}

// draw draws the pieces in c, alpha opaque. A band is stroked twice
// wallBand wide along its edge, so that wallBand of it lies in the wall;
// the floor drawn over it covers the rest. Its ends are round, to close
// the corners where bands meet.
func (wp *wallPaths) draw(dst *ebiten.Image, c color.Color, alpha float64) {
	fill(dst, &wp.pillars, c, alpha)

	var opts vector.DrawPathOptions
	opts.AntiAlias = true
	opts.ColorScale.ScaleWithColor(c)
	opts.ColorScale.ScaleAlpha(float32(alpha))
	vector.StrokePath(dst, &wp.bands, &vector.StrokeOptions{
		Width:   2 * wallBand, //nolint:mnd
		LineCap: vector.LineCapRound,
	}, &opts)
}

// drawStairs draws the stairs down on cell c, alpha opaque and light lit,
// as drawFloor: a gold cell with steps going down into it.
func (s *Screen) drawStairs(screen *ebiten.Image, c ds.HexCoord, alpha, light float64) {
	cx, cy := s.cellScreen(c)
	var p cellPaths
	p.add(cx, cy)
	fill(screen, &p.fill, ui.LerpColor(exitDim, exitLit, light), alpha)
	stroke(screen, &p.edge, 2, stairsColor, alpha) //nolint:mnd

	// Four steps, each narrower and further down than the last.
	var steps vector.Path
	const n, stepH, stepW = 4, 6, 34
	for i := range n {
		w := float32(stepW - i*7)                    //nolint:mnd
		y := float32(cy) - 14 + float32(i*(stepH+2)) //nolint:mnd
		x := float32(cx) - w/2                       //nolint:mnd
		steps.MoveTo(x, y)
		steps.LineTo(x+w, y)
		steps.LineTo(x+w, y+stepH)
		steps.LineTo(x, y+stepH)
		steps.Close()
	}
	fill(screen, &steps, stairsColor, alpha)
}

// drawPath draws the cells of path as dots, alpha opaque.
func (s *Screen) drawPath(screen *ebiten.Image, path []ds.HexCoord, alpha uint8) {
	r, g, b, _ := pathColor.RGBA()
	c := color.NRGBA{R: uint8(r >> 8), G: uint8(g >> 8), B: uint8(b >> 8), A: alpha} //nolint:gosec,mnd // 16-bit to 8-bit
	for _, cell := range path {
		cx, cy := s.cellScreen(cell)
		vector.FillCircle(screen, float32(cx), float32(cy), pathDotR, c, true)
	}
}

// drawFoes draws the foes the party sees, each a portrait on a red disc,
// coming out of the dark as their cell lights up.
func (s *Screen) drawFoes(screen *ebiten.Image) {
	facing, fighting := s.run.Facing()
	for _, p := range s.run.Packs() {
		// Under the arena, the pack it fights is the arena's to draw.
		if s.underArena && fighting && p.Room == facing.Room && p.Enemies[0] == facing.Enemies[0] {
			continue
		}
		for _, e := range p.Enemies {
			a := s.reveal.alpha(e.Cell) * s.reveal.lightness(e.Cell)
			if a == 0 {
				continue
			}
			f, _ := dungeon.FoeByID(e.Foe)
			cx, cy := s.cellScreen(e.Cell)
			drawToken(screen, cx, cy, f.Portrait, foeBg, a)
		}
	}
}

// drawHeroes draws each hero's portrait on a disc where they stand.
func (s *Screen) drawHeroes(screen *ebiten.Image) {
	for i := range s.run.Heroes() {
		// Under the arena, the heroes who fight are the arena's to draw.
		if s.underArena && i < len(s.fought) && s.fought[i] {
			continue
		}
		s.drawHero(screen, i)
	}
}

// drawHero draws hero i where they stand, with their HP under them while
// they are hurt; a fallen hero is a grey shade of themselves.
func (s *Screen) drawHero(screen *ebiten.Image, i int) {
	cx, cy := s.toScreen(world(s.run.HeroPos(i)))
	st := s.run.Stats(i)
	if st.HP <= 0 {
		drawToken(screen, cx, cy, s.portrait(i), fallenBg, 0.45) //nolint:mnd
		return
	}
	drawToken(screen, cx, cy, s.portrait(i), heroBg, 1)
	if st.HP < st.MaxHP {
		drawHPBar(screen, cx, cy+portraitSize/2+6, st.HP, st.MaxHP, hpColor(st.HP, st.MaxHP)) //nolint:mnd
	}
}

// drawToken draws portrait on a disc of color bg at (cx, cy),
// alpha opaque.
func drawToken(screen *ebiten.Image, cx, cy float64, portrait string, bg color.Color, alpha float64) {
	disc := color.NRGBAModel.Convert(bg).(color.NRGBA) //nolint:forcetypeassert // NRGBAModel converts to NRGBA
	disc.A = uint8(float64(disc.A) * alpha)
	vector.FillCircle(screen, float32(cx), float32(cy), portraitSize/2+4, disc, true) //nolint:mnd

	img := ui.PortraitImage(portrait, portraitSize)
	bounds := img.Bounds()
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(cx-float64(bounds.Dx())/2, cy-float64(bounds.Dy())/2) //nolint:mnd
	op.ColorScale.ScaleAlpha(float32(alpha))
	screen.DrawImage(img, op)
}

// drawHUD draws the level the hero is on, the controls hint and, on
// arrival, the level's name.
func (s *Screen) drawHUD(screen *ebiten.Image) {
	drawText(screen, fmt.Sprintf("Level %d / %d", s.run.Depth(), dungeon.MaxDepth),
		ui.TextFaceBold(depthSize), hudPadding, hudPadding, textColor, 1, text.AlignStart)
	drawText(screen, "Click to walk, hold to lead.  Right click: stop.  I: gear.  Esc: menu",
		ui.TextFace(hintSize), hudPadding, float64(s.h-hudPadding-hintSize-4), hintColor, 1, text.AlignStart) //nolint:mnd

	if s.bannerT > 0 {
		// Fades in quickly, holds, and fades out over its last second.
		alpha := min(1, s.bannerT, (bannerTime-s.bannerT)*4) //nolint:mnd
		drawText(screen, s.banner, ui.TextFaceBold(bannerSize),
			float64(s.w)/2, float64(s.h)/4, bannerColor, alpha, text.AlignCenter) //nolint:mnd
	}
}

func drawText(dst *ebiten.Image, str string, face text.Face, x, y float64, c color.Color, alpha float64, align text.Align) {
	op := &text.DrawOptions{}
	op.GeoM.Translate(x, y)
	op.PrimaryAlign = align
	op.ColorScale.ScaleWithColor(c)
	op.ColorScale.ScaleAlpha(float32(alpha))
	text.Draw(dst, str, face, op)
}

// dimRect darkens the whole w×h screen with c, under a window.
func dimRect(dst *ebiten.Image, w, h int, c color.Color) {
	vector.FillRect(dst, 0, 0, float32(w), float32(h), c, false)
}

// A hurt hero's HP bar is hpBarW by hpBarH pixels.
const (
	hpBarW = 40
	hpBarH = 5
)

var (
	// fallenBg is the disc of a fallen hero, a grey shade.
	fallenBg    = ui.RGBFromHex("6b6b6b")
	hpHeroColor = ui.RGBFromHex("7ccf6a")
	// hpHurtColor is the bar half spent, hpLowColor all but spent.
	hpHurtColor = ui.RGBFromHex("f0a030")
	hpLowColor  = ui.RGBFromHex("e04848")
	hpBarBg     = color.NRGBA{A: 170} //nolint:mnd
)

// drawHPBar draws a bar centered on cx with its top at y, full as hp is of
// maxHP.
func drawHPBar(screen *ebiten.Image, cx, y float64, hp, maxHP int, c color.Color) {
	x := float32(cx) - hpBarW/2
	vector.FillRect(screen, x-1, float32(y)-1, hpBarW+2, hpBarH+2, hpBarBg, false) //nolint:mnd
	vector.FillRect(screen, x, float32(y), hpBarW*float32(hp)/float32(max(maxHP, 1)), hpBarH, c, false)
}

// hpColor is the colour of a hero's HP bar with hp of maxHP left: green
// when full, through orange at half, to red as it runs out.
func hpColor(hp, maxHP int) color.Color {
	f := float64(hp) / float64(max(maxHP, 1))
	if f >= 0.5 { //nolint:mnd
		return ui.LerpColor(hpHurtColor, hpHeroColor, (f-0.5)*2) //nolint:mnd
	}

	return ui.LerpColor(hpLowColor, hpHurtColor, max(f, 0)*2) //nolint:mnd
}
