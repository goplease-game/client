package crawler

import (
	"image"
	"image/color"
	"math"
	"slices"

	dungeon "github.com/goplease-game/client/crawler"
	"github.com/goplease-game/client/ds"
	"github.com/goplease-game/client/ui"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	// The mini-map is a minimapW×minimapH frame that fits all of the level
	// the party has seen, minimapPad pixels in from its edge, and nothing of
	// the rest: neither its frame nor where the seen part sits in it tells
	// where the level ends.
	minimapW   = 220
	minimapH   = 160
	minimapPad = 10
	// minimapMaxScale is the most mini-map pixels a world pixel takes: while
	// little is seen, the map shows it this large, not blown up to fill the
	// frame.
	minimapMaxScale = 0.1
	// minimapCell is how much larger than its share of the map a cell is
	// drawn, so that neighbors overlap and no gaps show between them.
	minimapCell   = 1.15
	minimapHeroR  = 3.5
	minimapExitR  = 3
	minimapBorder = 1
)

var (
	minimapBg       = color.NRGBA{R: 0x0b, G: 0x0f, B: 0x14, A: 230}
	minimapEdge     = ui.RGBFromHex("464e5b")
	minimapFloorLit = ui.RGBFromHex("7d97a6")
	minimapFloorDim = ui.RGBFromHex("3c4c58")
	minimapWall     = ui.RGBFromHex("20252c")
	minimapView     = color.NRGBA{R: 255, G: 255, B: 255, A: 90}
)

// minimap is the level as far as the party has seen it, small, at the
// right edge of the screen: where the heroes are, where they have been, and
// the stairs once found. Its picture is drawn again only when a hero steps
// to another cell; the heroes and the view over it move every frame.
type minimap struct {
	img    *ebiten.Image
	level  *dungeon.Level
	heroes []ds.HexCoord // where the heroes stood when img was drawn

	// scale is mini-map pixels per world pixel; (offX, offY) is where on
	// the map the world's origin falls.
	scale      float64
	offX, offY float64
}

// frame fits the world box (minX, minY)–(maxX, maxY) in the middle of the
// map, as large as the frame allows, up to minimapMaxScale.
func (m *minimap) frame(minX, minY, maxX, maxY float64) {
	inner := func(n int) float64 { return float64(n - 2*minimapPad) } //nolint:mnd
	m.scale = minimapMaxScale
	if w := maxX - minX; w > 0 {
		m.scale = min(m.scale, inner(minimapW)/w)
	}
	if h := maxY - minY; h > 0 {
		m.scale = min(m.scale, inner(minimapH)/h)
	}
	m.offX = minimapW/2 - (minX+maxX)/2*m.scale //nolint:mnd
	m.offY = minimapH/2 - (minY+maxY)/2*m.scale //nolint:mnd
}

// cellBounds returns the world box cells cover.
func cellBounds(cells []ds.HexCoord) (minX, minY, maxX, maxY float64) {
	minX, minY = math.Inf(1), math.Inf(1)
	maxX, maxY = math.Inf(-1), math.Inf(-1)
	for _, c := range cells {
		x, y := world(float64(c.Q), float64(c.R))
		minX, minY = min(minX, x-hexW/2), min(minY, y-hexR) //nolint:mnd
		maxX, maxY = max(maxX, x+hexW/2), max(maxY, y+hexR) //nolint:mnd
	}

	return minX, minY, maxX, maxY
}

// toMap converts world pixels to pixels of the mini-map.
func (m *minimap) toMap(x, y float64) (mx, my float64) {
	return x*m.scale + m.offX, y*m.scale + m.offY
}

// update draws the mini-map again if the party is on another level, or a
// hero on another of its cells, heroes, than when it was drawn: it frames
// what of cells the party has seen anew.
func (m *minimap) update(run *dungeon.Run, heroes, cells []ds.HexCoord, rev *reveal) {
	if run.Level == m.level && slices.Equal(heroes, m.heroes) {
		return
	}
	m.level = run.Level
	m.heroes = heroes
	if m.img == nil {
		m.img = ebiten.NewImage(minimapW, minimapH)
	}

	seen := make([]ds.HexCoord, 0, len(cells))
	for _, c := range cells {
		if rev.alpha(c) > 0 || run.Seen(c) {
			seen = append(seen, c)
		}
	}
	if len(seen) > 0 {
		m.frame(cellBounds(seen))
	}

	m.img.Fill(minimapBg)
	var lit, dim, walls vector.Path
	r := hexR * m.scale * minimapCell
	for _, c := range seen {
		x, y := m.toMap(world(float64(c.Q), float64(c.R)))
		switch {
		case !run.Level.IsFloor(c):
			appendHexR(&walls, x, y, r)
		case run.Visible(c):
			appendHexR(&lit, x, y, r)
		default:
			appendHexR(&dim, x, y, r)
		}
	}
	fill(m.img, &walls, minimapWall, 1)
	fill(m.img, &dim, minimapFloorDim, 1)
	fill(m.img, &lit, minimapFloorLit, 1)

	if exit := run.Level.Exit; run.Seen(exit) {
		x, y := m.toMap(world(float64(exit.Q), float64(exit.R)))
		vector.FillCircle(m.img, float32(x), float32(y), minimapExitR, exitLit, true)
	}
	vector.StrokeRect(m.img, 0, 0, minimapW, minimapH, minimapBorder*2, minimapEdge, false) //nolint:mnd
}

// rect returns where on a screen w×h the mini-map is: at its right edge,
// half way down.
func (m *minimap) rect(w, h int) image.Rectangle {
	x, y := w-hudPadding-minimapW, (h-minimapH)/2 //nolint:mnd
	return image.Rect(x, y, x+minimapW, y+minimapH)
}

// draw draws the mini-map on screen, the heroes on it where heroes has them
// in world pixels, and the part of the level the screen shows: the screen's
// size in world pixels around (camX, camY).
func (m *minimap) draw(screen *ebiten.Image, heroes [][2]float64, camX, camY float64) {
	if m.img == nil {
		return
	}
	sw, sh := screen.Bounds().Dx(), screen.Bounds().Dy()
	r := m.rect(sw, sh)
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(float64(r.Min.X), float64(r.Min.Y))
	screen.DrawImage(m.img, op)

	// The view and the heroes are clipped to the map's frame.
	inner := screen.SubImage(r.Inset(minimapBorder)).(*ebiten.Image) //nolint:forcetypeassert // SubImage of an *ebiten.Image is one
	ox, oy := float64(r.Min.X), float64(r.Min.Y)

	x0, y0 := m.toMap(camX-float64(sw)/2, camY-float64(sh)/2) //nolint:mnd
	x1, y1 := m.toMap(camX+float64(sw)/2, camY+float64(sh)/2) //nolint:mnd
	vector.StrokeRect(inner, float32(ox+x0), float32(oy+y0), float32(x1-x0), float32(y1-y0), 1, minimapView, true)

	for _, h := range heroes {
		hx, hy := m.toMap(h[0], h[1])
		vector.FillCircle(inner, float32(ox+hx), float32(oy+hy), minimapHeroR, heroBg, true)
	}
}

// contains reports whether screen pixel (x, y), on a screen w×h, is on
// the mini-map.
func (m *minimap) contains(x, y, w, h int) bool {
	return m.img != nil && image.Pt(x, y).In(m.rect(w, h))
}
