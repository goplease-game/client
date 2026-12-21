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
	// The mini-map fits the whole level, seen or not, in at most
	// minimapMaxW×minimapMaxH pixels, minimapPad of them a margin inside.
	minimapMaxW = 260
	minimapMaxH = 190
	minimapPad  = 8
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

	// scale is mini-map pixels per world pixel; (minX, minY) is the
	// world point at the top left of the map, inside its margin.
	scale      float64
	minX, minY float64
	w, h       int
}

// fit sizes the mini-map to level, whose floor and walls are cells.
func (m *minimap) fit(level *dungeon.Level, cells []ds.HexCoord) {
	m.level = level
	minX, minY := math.Inf(1), math.Inf(1)
	maxX, maxY := math.Inf(-1), math.Inf(-1)
	for _, c := range cells {
		x, y := world(float64(c.Q), float64(c.R))
		minX, minY = min(minX, x-hexW/2), min(minY, y-hexR) //nolint:mnd
		maxX, maxY = max(maxX, x+hexW/2), max(maxY, y+hexR) //nolint:mnd
	}

	inner := func(n int) float64 { return float64(n - 2*minimapPad) } //nolint:mnd
	m.scale = min(inner(minimapMaxW)/(maxX-minX), inner(minimapMaxH)/(maxY-minY))
	m.minX, m.minY = minX, minY
	// Rounded, not ceiled: the side the map fills comes out a hair over its
	// whole size, and a ceiling would make it a pixel too large.
	m.w = int(math.Round((maxX-minX)*m.scale)) + 2*minimapPad //nolint:mnd
	m.h = int(math.Round((maxY-minY)*m.scale)) + 2*minimapPad //nolint:mnd
}

// allocate makes the mini-map's picture its size, blank.
func (m *minimap) allocate() {
	if m.img == nil || m.img.Bounds().Dx() != m.w || m.img.Bounds().Dy() != m.h {
		if m.img != nil {
			m.img.Deallocate()
		}
		m.img = ebiten.NewImage(m.w, m.h)
	}
	m.img.Clear()
}

// toMap converts world pixels to pixels of the mini-map.
func (m *minimap) toMap(x, y float64) (mx, my float64) {
	return (x-m.minX)*m.scale + minimapPad, (y-m.minY)*m.scale + minimapPad
}

// update draws the mini-map again if the party is on another level, or a
// hero on another of its cells, heroes, than when it was drawn.
func (m *minimap) update(run *dungeon.Run, heroes, cells []ds.HexCoord, rev *reveal) {
	if run.Level != m.level {
		m.fit(run.Level, cells)
		m.allocate()
	} else if slices.Equal(heroes, m.heroes) {
		return
	}
	m.heroes = heroes

	m.img.Fill(minimapBg)
	vector.StrokeRect(m.img, 0, 0, float32(m.w), float32(m.h), minimapBorder*2, minimapEdge, false) //nolint:mnd

	var lit, dim, walls vector.Path
	r := hexR * m.scale * minimapCell
	for _, c := range cells {
		if rev.alpha(c) == 0 && !run.Seen(c) {
			continue
		}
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
}

// rect returns where on a screen w×h the mini-map is: at its right edge,
// half way down.
func (m *minimap) rect(w, h int) image.Rectangle {
	x, y := w-hudPadding-m.w, (h-m.h)/2 //nolint:mnd
	return image.Rect(x, y, x+m.w, y+m.h)
}

// draw draws the mini-map on screen, the heroes on it where heroes has them
// in world pixels, and the part of the level the screen shows: viewW×viewH
// world pixels around (camX, camY).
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
