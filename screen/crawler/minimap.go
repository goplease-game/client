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
	minimapChestR = 3
	minimapFoeR   = 2.5
	minimapTalkR  = 3
	minimapBorder = 1
)

var (
	minimapBg       = color.NRGBA{R: 0x0b, G: 0x0f, B: 0x14, A: 230}
	minimapEdge     = ui.RGBFromHex("464e5b")
	minimapFloorLit = ui.RGBFromHex("7d97a6")
	minimapFloorDim = ui.RGBFromHex("3c4c58")
	minimapWall     = ui.RGBFromHex("20252c")
	minimapChest    = ui.RGBFromHex("f3ead2")
	minimapFoe      = ui.RGBFromHex("e5533d")
	// minimapSecret is the secret room the party has been told of.
	minimapSecret = whispererBg
	minimapView   = color.NRGBA{R: 255, G: 255, B: 255, A: 90}
)

// minimap is the level as far as the party has seen it, small, at the
// right edge of the screen: where the heroes are, where they have been, and
// the stairs, the foes, those to talk to and the closed chests
// once found, in sight or not. It shows once the party has used chalk on the level, see
// dungeon.Run.HasMap. Its picture is drawn again only when a hero steps
// to another cell or a mark goes; the heroes and the view over it move every frame.
type minimap struct {
	img    *ebiten.Image
	level  *dungeon.Level
	heroes []ds.HexCoord // where the heroes stood when img was drawn
	marks  []minimapMark // what img marks
	told   bool          // whether img shows the secret room the party was told of

	// scale is mini-map pixels per world pixel; (offX, offY) is where on
	// the map the world's origin falls.
	scale      float64
	offX, offY float64
}

// minimapMark is a dot on the mini-map: something the party has found.
type minimapMark struct {
	at    ds.HexCoord
	r     float32
	color color.NRGBA
}

// marksOf returns the marks of what run's party has found on the level: the
// closed chests, the foes not beaten, those to talk to, the locked doors and the stairs, drawn in this order.
func marksOf(run *dungeon.Run) []minimapMark {
	var marks []minimapMark
	add := func(c ds.HexCoord, r float32, clr color.Color) {
		if run.Seen(c) {
			marks = append(marks, minimapMark{c, r, color.NRGBAModel.Convert(clr).(color.NRGBA)}) //nolint:forcetypeassert // NRGBAModel converts to NRGBA
		}
	}
	for _, c := range run.Chests() {
		if !c.Open {
			add(c.Cell, minimapChestR, minimapChest)
		}
	}
	for _, p := range run.Packs() {
		for _, e := range p.Enemies {
			add(e.Cell, minimapFoeR, minimapFoe)
		}
	}
	if c, ok := run.Stranger(); ok {
		add(c, minimapTalkR, strangerBg)
	}
	if c, ok := run.Whisperer(); ok {
		add(c, minimapTalkR, whispererBg)
	}
	for _, p := range run.Keepers() {
		add(p.Cell, minimapTalkR, keeperBg)
	}
	for _, v := range run.Level.Vaults {
		if !v.Open {
			add(v.Door, minimapExitR, doorLit)
		}
	}
	for _, c := range run.Level.Stairs() {
		add(c, minimapExitR, exitLit)
	}

	return marks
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
// hero on another of its cells, heroes, than when it was drawn, or its marks
// are others, as after a battle won: it frames
// what of cells the party has seen anew.
func (m *minimap) update(run *dungeon.Run, heroes, cells []ds.HexCoord, rev *reveal) {
	secret := run.ToldHideout()
	marks := marksOf(run)
	if run.Level == m.level && slices.Equal(heroes, m.heroes) && slices.Equal(marks, m.marks) &&
		m.told == (secret != nil) {
		return
	}
	m.level = run.Level
	m.heroes = heroes
	m.marks = marks
	m.told = secret != nil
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
		m.frame(cellBounds(slices.Concat(seen, secret)))
	}

	m.img.Fill(minimapBg)
	var lit, dim, walls vector.Path
	r := hexR * m.scale * minimapCell
	for _, c := range seen {
		x, y := m.toMap(world(float64(c.Q), float64(c.R)))
		switch {
		case !run.Level.IsFloor(c):
			appendHexR(&walls, x, y, r, corners{})
		case run.Visible(c):
			appendHexR(&lit, x, y, r, corners{})
		default:
			appendHexR(&dim, x, y, r, corners{})
		}
	}
	fill(m.img, &walls, minimapWall)
	fill(m.img, &dim, minimapFloorDim)
	fill(m.img, &lit, minimapFloorLit)
	var told vector.Path
	for _, c := range secret {
		x, y := m.toMap(world(float64(c.Q), float64(c.R)))
		appendHexR(&told, x, y, r, corners{})
	}
	fill(m.img, &told, minimapSecret)

	for _, k := range marks {
		x, y := m.toMap(world(float64(k.at.Q), float64(k.at.R)))
		vector.FillCircle(m.img, float32(x), float32(y), k.r, k.color, true)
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
