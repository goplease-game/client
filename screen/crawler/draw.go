package crawler

import (
	"fmt"
	"image/color"
	"math"

	"github.com/goplease-game/client/asset"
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
	stairsSize   = 44                        // the picture on the stairs down
	gatePic      = "dungeon_gate_stairs.png" // the way down in the open
	stairsPic    = "stairs.png"              // the way down in a vault
	doorPic      = "closed-doors.png"
	wayOutPic    = "way_out.png"      // the way out of the dungeon
	shutOutPic   = "way_out_shut.png" // the same, until the boss is beaten
	pathDotR     = 4
	depthSize    = 16
	bannerSize   = 54
	// bannerLevelSize is the size of the level's number over its name.
	bannerLevelSize = 26
	// gridShade is how much darker than a cell the grid round it is.
	gridShade = 10
	gridWidth = 1
	// fillBleed is how much larger than its cell a cell's fill is, so that
	// neighbors overlap rather than leave a seam.
	fillBleed = 0.75
	// wallBand is how thick a wall is drawn along the floor's edge.
	wallBand = 12
	// rimWidth is how thick the rim of a rock is.
	rimWidth = 3
	// fogAlpha is how opaque a foe or a stranger is, found and out of sight
	// now.
	fogAlpha = 0.45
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
	// The rocks in the rooms have a dark rim, to stand out from the floor.
	rimLit = ui.RGBFromHex("14171c")
	rimDim = ui.RGBFromHex("0b0d11")
	// The grid between the floor's cells is barely there, as on the arena's
	// board: a shade darker than the floor. The walls have none.
	gridLit = ui.DarkenRGB(floorLit, gridShade)
	gridDim = ui.DarkenRGB(floorDim, gridShade)
	exitLit = ui.RGBFromHex("d9a93a")
	exitDim = ui.RGBFromHex("6b5627")
	// A locked door is a cell of its own, as the stairs are.
	doorLit = ui.RGBFromHex("b0713f")
	doorDim = ui.RGBFromHex("573a24")
	// So is the way out of the dungeon: daylight comes in there, once it is open.
	wayOutLit   = ui.RGBFromHex("a9e1f7")
	wayOutDim   = ui.RGBFromHex("4f7787")
	shutOutLit  = ui.RGBFromHex("a3aeb8")
	shutOutDim  = ui.RGBFromHex("4d565e")
	stairsColor = ui.RGBFromHex("2a2112")
	hoverColor  = color.NRGBA{R: 255, G: 255, B: 255, A: 40}
	pathColor   = ui.RGBFromHex("f5df4d")
	heroBg      = ui.SubtleGreenColor
	foeBg       = ui.RGBFromHex("e08a7a")
	textColor   = ui.RGBFromHex("e3e9ef")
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

// corners tells which corners of a cell are rounded, from the top one
// clockwise.
type corners [6]bool

// edgeDirs are the steps to the cells across a cell's edges: edge i runs
// from corner i to the next.
var edgeDirs = [6]ds.HexCoord{{Q: 1, R: -1}, {Q: 1}, {R: 1}, {Q: -1, R: 1}, {Q: -1}, {R: -1}}

// cornersOf returns the rounded corners of floor cell c: as on the arena's
// board, those that stick out of the map, with nothing across either edge.
// A rock is something, and so is a locked door, if doors are drawn: they are drawn whole,
// right up to the corner.
func cornersOf(l *dungeon.Level, c ds.HexCoord, doors bool) corners {
	var open corners
	for i, d := range edgeDirs {
		nb := ds.HexCoord{Q: c.Q + d.Q, R: c.R + d.R}
		open[i] = !l.IsFloor(nb) && !isRock(l, nb) && (!doors || !l.LockedDoor(nb))
	}

	return open.round()
}

func (s *Screen) cornersOf(c ds.HexCoord) corners {
	return cornersOf(s.run.Level, c, !s.underArena)
}

// doorAt reports whether a locked door is drawn on c. In a battle it is a wall as any other.
func (s *Screen) doorAt(c ds.HexCoord) bool {
	return !s.underArena && s.run.Level.LockedDoor(c)
}

// rockCornersOf returns the rounded corners of rock c: those with no rock
// across either edge.
func rockCornersOf(l *dungeon.Level, c ds.HexCoord) corners {
	var open corners
	for i, d := range edgeDirs {
		open[i] = !isRock(l, ds.HexCoord{Q: c.Q + d.Q, R: c.R + d.R})
	}

	return open.round()
}

// appendRim appends the edges of rock c, drawn at (cx, cy) with the corners round, that have
// no rock across them to p.
func appendRim(p *vector.Path, l *dungeon.Level, c ds.HexCoord, cx, cy float64, round corners) {
	for i, d := range edgeDirs {
		if !isRock(l, ds.HexCoord{Q: c.Q + d.Q, R: c.R + d.R}) {
			appendEdge(p, cx, cy, hexR, i, round)
		}
	}
}

// round returns the corners between two edges of open, where edge i runs
// from corner i to the next.
func (open corners) round() corners {
	var r corners
	for i := range r {
		r[i] = open[i] && open[(i+5)%6] //nolint:mnd // the edge before
	}

	return r
}

// isRock reports whether c is a wall cell that stands in the floor, and so is drawn
// whole: a rock in a room, or a wall with floor all round it.
func isRock(l *dungeon.Level, c ds.HexCoord) bool {
	if l.IsFloor(c) {
		return false
	}
	if l.Rocks[c] {
		return true
	}
	for _, nb := range c.Neighbors() {
		if !l.IsFloor(nb) {
			return false
		}
	}

	return true
}

// hexCorner returns corner i of a hexagon centered at (cx, cy), r from its
// middle to a corner.
func hexCorner(cx, cy, r float64, i int) (x, y float64) {
	angle := float64(i)*math.Pi/3 - math.Pi/2 //nolint:mnd

	return cx + r*math.Cos(angle), cy + r*math.Sin(angle)
}

// appendHex appends the hexagon of a cell centered at (cx, cy) to p: its
// outline, for the grid.
func appendHex(p *vector.Path, cx, cy float64, round corners) {
	appendHexR(p, cx, cy, hexR, round)
}

// appendFill appends the hexagon of a cell centered at (cx, cy) to p,
// fillBleed larger than the cell: filled, neighbors overlap a hair, and no
// gap shows between them where the whole-pixel rows leave one.
func appendFill(p *vector.Path, cx, cy float64, round corners) {
	appendHexR(p, cx, cy, hexR+fillBleed, round)
}

// cellPaths gathers cells of one look to draw at once: their fills and,
// for the grid, their outlines.
type cellPaths struct {
	fill, edge vector.Path
}

func (cp *cellPaths) add(cx, cy float64, round corners) {
	appendFill(&cp.fill, cx, cy, round)
	appendHex(&cp.edge, cx, cy, round)
}

// appendHexR appends a pointy-top hexagon centered at (cx, cy), r from its
// middle to a corner, to p. A rounded corner is a curve between the middles
// of the edges it joins, as on the arena's board.
func appendHexR(p *vector.Path, cx, cy, r float64, round corners) {
	for i := range 6 {
		x, y := hexCorner(cx, cy, r, i)
		x0, y0, x1, y1 := x, y, x, y
		if round[i] {
			px, py := hexCorner(cx, cy, r, i-1)
			nx, ny := hexCorner(cx, cy, r, i+1)
			x0, y0 = (x+px)/2, (y+py)/2 //nolint:mnd
			x1, y1 = (x+nx)/2, (y+ny)/2 //nolint:mnd
		}
		if i == 0 {
			p.MoveTo(float32(x0), float32(y0))
		} else {
			p.LineTo(float32(x0), float32(y0))
		}
		if round[i] {
			p.QuadTo(float32(x), float32(y), float32(x1), float32(y1))
		}
	}
	p.Close()
}

// appendEdge appends edge i of a hexagon as appendHexR draws it to p: of a
// rounded corner, the half of the curve on the edge's side.
func appendEdge(p *vector.Path, cx, cy, r float64, i int, round corners) {
	x0, y0 := hexCorner(cx, cy, r, i)
	x1, y1 := hexCorner(cx, cy, r, i+1)
	mx, my := (x0+x1)/2, (y0+y1)/2 //nolint:mnd

	// half returns where the edge ends at corner (x, y), whose other edge
	// leads to (ox, oy), and what the curve from there to the edge's middle
	// bends toward.
	half := func(x, y, ox, oy float64, rounded bool) (ex, ey, bx, by float32) {
		if !rounded {
			return float32(x), float32(y), float32((x + mx) / 2), float32((y + my) / 2) //nolint:mnd
		}
		qx, qy := (x+ox)/2, (y+oy)/2 //nolint:mnd // the other edge's middle

		return float32((qx + 2*x + mx) / 4), float32((qy + 2*y + my) / 4), //nolint:mnd
			float32((x + mx) / 2), float32((y + my) / 2) //nolint:mnd
	}
	px, py := hexCorner(cx, cy, r, i-1)
	nx, ny := hexCorner(cx, cy, r, i+2) //nolint:mnd
	ax, ay, abx, aby := half(x0, y0, px, py, round[i])
	ex, ey, ebx, eby := half(x1, y1, nx, ny, round[(i+1)%6]) //nolint:mnd

	p.MoveTo(ax, ay)
	p.QuadTo(abx, aby, float32(mx), float32(my))
	p.QuadTo(ebx, eby, ex, ey)
}

// fill fills p with c. Its edges are smoothed: unsmoothed, a
// hexagon's slanted sides are stairs of pixels, which crawl as the camera
// moves. The seams smoothing would leave between neighbors are closed by
// fillBleed.
func fill(dst *ebiten.Image, p *vector.Path, c color.Color) {
	var opts vector.DrawPathOptions
	opts.AntiAlias = true
	opts.ColorScale.ScaleWithColor(c)
	vector.FillPath(dst, p, &vector.FillOptions{}, &opts)
}

// stroke draws p's outline in c.
func stroke(dst *ebiten.Image, p *vector.Path, width float32, c color.Color) {
	var opts vector.DrawPathOptions
	opts.AntiAlias = true
	opts.ColorScale.ScaleWithColor(c)
	vector.StrokePath(dst, p, &vector.StrokeOptions{Width: width}, &opts)
}

// drawLevel draws what the hero has seen of the level, the walk planned,
// and the hero.
func (s *Screen) drawLevel(screen *ebiten.Image) {
	s.drawGround(screen)
	// In a battle there are only those who fight or may join, on bare floor.
	if s.underArena {
		s.drawFoes(screen)
		s.drawHeroes(screen)

		return
	}
	s.drawSign(screen)
	s.drawWind(screen)
	s.drawChests(screen)

	if s.hoverOK && s.menu == nil && (s.run.CanWalkTo(s.hover) || s.overDoor() || s.overHiddenWay()) {
		var p vector.Path
		cx, cy := s.cellScreen(s.hover)
		appendHex(&p, cx, cy, s.cornersOf(s.hover))
		fill(screen, &p, hoverColor)
	}

	// The walk under way is drawn solid; the one the cursor would start,
	// faint. In battle there is no walk: the arena shows the moves.
	if !s.run.Fighting() {
		s.drawPath(screen, s.hoverPath, 0, 150) //nolint:mnd
		for i := range s.run.Heroes() {
			_, done, _ := s.run.NextStep(i)
			s.drawPath(screen, s.run.Path(i), done, 230) //nolint:mnd
		}
	}

	s.drawFoes(screen)
	s.drawThief(screen)
	s.drawStranger(screen)
	s.drawWhisperer(screen)
	s.drawCat(screen)
	s.drawFarm(screen)
	s.drawKeepers(screen)
	s.drawLeaving(screen)
	s.drawFriend(screen)
	s.drawHeroes(screen)
	s.drawTheft(screen)
	s.drawTalkBubble(screen)
	s.drawFoeTip(screen)
	s.drawThingName(screen)
}

// appendBands appends what is drawn of wall cell c to p: a band along each
// edge it shares with the floor and the locked doors seen. It is not drawn as a cell.
func (s *Screen) appendBands(p *vector.Path, c ds.HexCoord) {
	l := s.run.Level
	for i, d := range edgeDirs {
		nb := ds.HexCoord{Q: c.Q - d.Q, R: c.R - d.R} // c is across its edge i
		if !l.IsFloor(nb) && !s.doorAt(nb) || s.reveal.alpha(nb) == 0 {
			continue
		}
		x, y := s.cellScreen(nb)
		appendEdge(p, x, y, hexR, i, s.cornersOf(nb))
	}
}

// exitLook returns how the exit of level l is drawn: its picture, and the color of its cell in
// sight and out of it. The last one leads out of the dungeon. One with a boss by it is sealed at first.
func exitLook(l *dungeon.Level, sealed bool) (pic string, lit, dim color.Color) {
	switch {
	case sealed:
		return shutOutPic, shutOutLit, shutOutDim
	case l.IsLast():
		return wayOutPic, wayOutLit, wayOutDim
	default:
		return gatePic, exitLit, exitDim
	}
}

// drawPictured draws cell c of the ground, the stairs down or a locked door:
// a cell of color bg with picture pic on it.
func (s *Screen) drawPictured(dst *ebiten.Image, c ds.HexCoord, pic string, bg color.Color) {
	cx, cy := s.cellScreen(c)
	var p cellPaths
	p.add(cx, cy, s.cornersOf(c))
	fill(dst, &p.fill, bg)
	stroke(dst, &p.edge, 2, stairsColor) //nolint:mnd

	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(cx-stairsSize/2, cy-stairsSize/2)
	dst.DrawImage(asset.TintedImage(pic, stairsColor, stairsSize), op)
}

// drawPath draws the cells of path as dots, from a faint one next to the hero to the last,
// alpha opaque. done is how far the hero is on the step to the first, 0 to 1.
func (s *Screen) drawPath(screen *ebiten.Image, path []ds.HexCoord, done float64, alpha uint8) {
	r, g, b, _ := pathColor.RGBA()
	for i, cell := range path {
		a := float64(alpha) * pathGlow(i, len(path), done)
		c := color.NRGBA{R: uint8(r >> 8), G: uint8(g >> 8), B: uint8(b >> 8), A: uint8(a)} //nolint:gosec,mnd // 16-bit to 8-bit
		cx, cy := s.cellScreen(cell)
		vector.FillCircle(screen, float32(cx), float32(cy), pathDotR, c, true)
	}
}

// pathGlow returns how bright dot i of the n of a path is, up to 1 for the last. The dots
// fade evenly as the hero walks: a step done, the next dot is as faint as the first was.
func pathGlow(i, n int, done float64) float64 {
	const faint = 0.12
	if i == n-1 {
		return 1
	}

	return faint + (1-faint)*max(0, float64(i)-done)/(float64(n-1)-done)
}

// drawFoes draws the foes the party has found, each a portrait on a red
// disc, fainter while out of sight: they stand where they were seen.
func (s *Screen) drawFoes(screen *ebiten.Image) {
	for n, p := range s.run.Packs() {
		// Under the arena, the packs it fights are the arena's to draw.
		if s.underArena && s.run.InBattle(n) || p.Hiding() {
			continue
		}
		if p.Hunting() {
			s.drawHunter(screen)
			continue
		}
		for _, e := range p.Enemies {
			a := s.tokenAlpha(e.Cell)
			if a == 0 {
				continue
			}
			cx, cy := s.cellScreen(e.Cell)
			drawToken(screen, cx, cy, e.Portrait(), foeBg, a)
		}
	}
}

// drawHunter draws the foe who goes after the party, while it sees him.
func (s *Screen) drawHunter(screen *ebiten.Image) {
	at, next, t, _, _ := s.run.Hunter()
	alpha := s.sightAlpha(at, next, t)
	if alpha == 0 {
		return
	}
	f, _ := dungeon.FoeByID(dungeon.FoeChuk)
	cx, cy := s.toScreen(between(at, next, t))
	drawToken(screen, cx, cy, f.Portrait, foeBg, alpha)
}

// sightAlpha returns how opaque one who is t of the way from cell at to next is drawn: not at
// all out of the party's sight.
func (s *Screen) sightAlpha(at, next ds.HexCoord, t float64) float64 {
	seen := func(c ds.HexCoord) float64 { return s.reveal.alpha(c) * s.reveal.lightness(c) }

	return seen(at)*(1-t) + seen(next)*t
}

// between returns where one who is t of the way from cell at to next is in world pixels.
func between(at, next ds.HexCoord, t float64) (x, y float64) {
	return world(float64(at.Q)+float64(next.Q-at.Q)*t, float64(at.R)+float64(next.R-at.R)*t)
}

// drawThief draws the one who runs for the chalk, or off with it, while the party sees him.
func (s *Screen) drawThief(screen *ebiten.Image) {
	at, next, t, ok := s.run.Thief()
	if !ok {
		return
	}
	alpha := s.sightAlpha(at, next, t)
	if alpha == 0 {
		return
	}
	f, _ := dungeon.FoeByID(dungeon.FoeChok)
	cx, cy := s.thiefScreen()
	drawToken(screen, cx, cy, f.Portrait, foeBg, alpha)
	if s.carried() {
		drawChalk(screen, cx+portraitSize/2, cy-portraitSize/2, carriedChalk, 0, alpha) //nolint:mnd
	}
}

// tokenAlpha returns how opaque one who stands still on c is drawn: not at
// all before the party has seen c, and fogAlpha while it is out of sight.
func (s *Screen) tokenAlpha(c ds.HexCoord) float64 {
	return s.reveal.alpha(c) * (fogAlpha + (1-fogAlpha)*s.reveal.lightness(c))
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
// they are hurt.
func (s *Screen) drawHero(screen *ebiten.Image, i int) {
	cx, cy := s.toScreen(world(s.run.HeroPos(i)))
	cx += s.theft.shake(i)
	st := s.run.Stats(i)
	drawToken(screen, cx, cy, s.portrait(i), heroBg, 1)
	if st.HP < st.MaxHP {
		drawHPBar(screen, cx, cy+portraitSize/2+6, st.HP, st.MaxHP, hpColor(st.HP, st.MaxHP)) //nolint:mnd
	}
}

// drawToken draws portrait on a disc of color bg at (cx, cy),
// alpha opaque.
func drawToken(screen *ebiten.Image, cx, cy float64, portrait string, bg color.Color, alpha float64) {
	drawPortrait(screen, cx, cy, ui.PortraitImage(portrait, portraitSize), bg, alpha)
}

// drawPortrait draws img on a disc of bg, as drawToken does.
func drawPortrait(screen *ebiten.Image, cx, cy float64, img *ebiten.Image, bg color.Color, alpha float64) {
	disc := color.NRGBAModel.Convert(bg).(color.NRGBA) //nolint:forcetypeassert // NRGBAModel converts to NRGBA
	disc.A = uint8(float64(disc.A) * alpha)
	vector.FillCircle(screen, float32(cx), float32(cy), portraitSize/2+4, disc, true) //nolint:mnd

	bounds := img.Bounds()
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(cx-float64(bounds.Dx())/2, cy-float64(bounds.Dy())/2) //nolint:mnd
	op.ColorScale.ScaleAlpha(float32(alpha))
	screen.DrawImage(img, op)
}

// drawHUD draws the level the hero is on and, on arrival, the level's name.
func (s *Screen) drawHUD(screen *ebiten.Image) {
	drawText(screen, placeName(s.run.Level),
		ui.TextFaceBold(depthSize), hudPadding, hudPadding, textColor, 1, text.AlignStart)

	if s.bannerT > 0 {
		// Fades in quickly, holds, and fades out over its last second.
		alpha := min(1, s.bannerT, (bannerTime-s.bannerT)*4) //nolint:mnd
		x, y := float64(s.w)/2, float64(s.h)/4               //nolint:mnd
		if !s.run.Level.Rest {
			drawText(screen, fmt.Sprintf("LEVEL %d", s.run.Depth()), ui.TextFaceBold(bannerLevelSize),
				x, y-bannerLevelSize*1.4, textColor, alpha, text.AlignCenter) //nolint:mnd
		}
		drawText(screen, s.banner, bannerFace(s.banner, float64(s.w-4*hudPadding)), //nolint:mnd
			x, y, bannerColor, alpha, text.AlignCenter)
	}
}

// placeName returns what place l is: which level, if it is one, and its name.
func placeName(l *dungeon.Level) string {
	if l.Rest {
		return l.Name()
	}

	return fmt.Sprintf("Level %d: %s", l.Depth, l.Name())
}

// bannerFace returns the face a level's name is shown in: bannerSize, or as
// much smaller as a long one takes to fit width.
func bannerFace(name string, width float64) text.Face {
	face := ui.TextFaceBold(bannerSize)
	if w, _ := text.Measure(name, face, 0); w > width {
		return ui.TextFaceBold(bannerSize * width / w)
	}

	return face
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
