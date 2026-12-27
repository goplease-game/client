package crawler

import (
	"cmp"
	"image"
	"image/color"
	"math"
	"slices"

	"github.com/goplease-game/client/asset"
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
	minimapBossR  = 4
	minimapTalkR  = 3
	// Where the party has not gone on there is a star, not a dot. The stars are for one who
	// looks for what is left: they show once more than openExplored percent of the level is
	// explored and nothing new has been seen for openAfter seconds. They flash openFlashes
	// times, openFlash seconds each, and again every openAfter seconds, turning round once in
	// openTurn. Each is a mote, openMote pixels large, drawn twice over: once it is too faint.
	openMote     = 20
	openTurn     = 5.0
	openExplored = 80
	openAfter    = 20.0
	openFlash    = 1.2
	openFlashes  = 2
	// Chalk draws the map sketchSpeed cells a second, or faster for it to take no more than
	// sketchTime seconds.
	sketchSpeed = 80.0
	sketchTime  = 5.0
)

var (
	minimapBg       = color.NRGBA{R: 0x0b, G: 0x0f, B: 0x14, A: 230}
	minimapFloorLit = ui.RGBFromHex("7d97a6")
	minimapFloorDim = ui.RGBFromHex("3c4c58")
	minimapWall     = ui.RGBFromHex("20252c")
	minimapChest    = ui.RGBFromHex("f3ead2")
	minimapFoe      = ui.RGBFromHex("e5533d")
	minimapOpen     = color.NRGBA{R: 0xff, G: 0xf0, B: 0xa8, A: 255}
	// minimapSecret is the secret room the party has been told of.
	minimapSecret = whispererBg
	minimapView   = color.NRGBA{R: 255, G: 255, B: 255, A: 90}
)

// minimap is the level as far as the party has seen it, small, at the
// right edge of the screen: where the heroes are, where they have been, and
// the stairs, the foes, those to talk to and the closed chests
// once found, in sight or not. Late on it shows where the party has not gone on, too. It shows once
// the party has used chalk on the level, see dungeon.Run.HasMap, and stays as it is if the
// chalk is stolen. Its picture is drawn again only when a hero steps
// to another cell or a mark goes; the heroes and the view over it move every frame.
type minimap struct {
	img    *ebiten.Image
	level  *dungeon.Level
	heroes []ds.HexCoord // where the heroes stood when img was drawn
	marks  []minimapMark // what img marks
	told   bool          // whether img shows the secret room the party was told of
	// old is all there is on it once the chalk is stolen, see dungeon.Run.OldMap.
	old map[ds.HexCoord]bool

	// found is when the party has seen each cell: they are numbered from 0 on.
	found map[ds.HexCoord]int
	// While the map is being drawn with chalk, sketched is how many of the cells, as found,
	// are on it, sketchRate, how many more are each second, and sketchEnd, how many there
	// were when it was begun. sketchRate is 0 once all of it is there.
	sketched, sketchRate, sketchEnd float64

	// idle is for how many seconds the party has seen no new floor, of which it knows
	// seenFloor cells; open is where it has not gone on, while that shows, see lookForOpen.
	idle      float64
	seenFloor int
	open      []ds.HexCoord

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
		if p.Hiding() || p.Hunting() && !run.Visible(p.Enemies[0].Cell) {
			continue
		}
		for _, e := range p.Enemies {
			size := float32(minimapFoeR)
			if e.Boss || e.Last() {
				size = minimapBossR
			}
			add(e.Cell, size, minimapFoe)
		}
	}
	if c, ok := run.Stranger(); ok {
		add(c, minimapTalkR, strangerBg)
	}
	if c, ok := run.Whisperer(); ok {
		add(c, minimapTalkR, whispererBg)
	}
	farm, _, _ := run.Farm()
	for _, c := range farm {
		add(c, minimapTalkR, farmBg)
	}
	if c, _, _, ok := run.Cat(); ok && run.Visible(c) {
		add(c, minimapTalkR, catBg)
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
		var clr color.Color = exitLit
		if c == run.Level.Exit {
			_, clr, _ = exitLook(run.Level, run.Sealed())
		}
		add(c, minimapExitR, clr)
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

// sketch has the map drawn, in the order the party has found its way: from nothing, or from
// what is left of it since the chalk was stolen.
func (m *minimap) sketch() {
	m.sketched, m.sketchEnd = float64(len(m.old)), float64(len(m.found))
	m.sketchRate = max(sketchSpeed, m.sketchEnd/sketchTime)
	if m.img != nil && len(m.old) == 0 { // it is clean until the next update, a window may be open
		m.img.Fill(minimapBg)
	}
}

// onMap reports whether c is drawn by now.
func (m *minimap) onMap(c ds.HexCoord) bool {
	return (len(m.old) == 0 || m.old[c]) && (m.sketchRate == 0 || float64(m.found[c]) < m.sketched)
}

// find numbers the cells of seen that are new. Of those seen at once the nearest come
// first: to the heroes, or, on a level just come to or loaded, to the way in.
func (m *minimap) find(seen, heroes []ds.HexCoord) {
	var fresh []ds.HexCoord
	for _, c := range seen {
		if _, ok := m.found[c]; !ok {
			fresh = append(fresh, c)
		}
	}
	if len(fresh) == 0 {
		return
	}
	if len(m.found) == 0 {
		heroes = []ds.HexCoord{m.level.Start}
	}
	steps := m.stepsFrom(heroes, seen)
	slices.SortFunc(fresh, func(a, b ds.HexCoord) int {
		return cmp.Or(cmp.Compare(steps(a), steps(b)), a.R-b.R, a.Q-b.Q)
	})
	for _, c := range fresh {
		m.found[c] = len(m.found)
	}
}

// stepsFrom tells how many steps over the floor seen a cell is from the nearest of from; a
// wall is a step from the floor by it.
func (m *minimap) stepsFrom(from, seen []ds.HexCoord) func(ds.HexCoord) int {
	known := make(map[ds.HexCoord]bool, len(seen))
	for _, c := range seen {
		known[c] = true
	}
	steps := make(map[ds.HexCoord]int, len(seen))
	for _, c := range from {
		steps[c] = 0
	}
	for queue := slices.Clone(from); len(queue) > 0; queue = queue[1:] {
		if !m.level.IsFloor(queue[0]) {
			continue
		}
		for _, n := range queue[0].Neighbors() {
			if _, ok := steps[n]; !ok && known[n] {
				steps[n] = steps[queue[0]] + 1
				queue = append(queue, n)
			}
		}
	}

	return func(c ds.HexCoord) int {
		if n, ok := steps[c]; ok {
			return n
		}

		return math.MaxInt
	}
}

// update draws the mini-map again if the party is on another level, or a
// hero on another of its cells, heroes, than when it was drawn, or its marks
// are others, as after a battle won: it frames
// what of cells the party has seen anew. A map being drawn with chalk goes on by dt seconds.
func (m *minimap) update(run *dungeon.Run, heroes, cells []ds.HexCoord, rev *reveal, dt float64) {
	if run.Level != m.level {
		m.found, m.sketchRate = make(map[ds.HexCoord]int), 0
		m.seenFloor = 0
	}
	m.lookForOpen(run, dt)
	sketching := m.sketchRate > 0
	if m.sketched += m.sketchRate * dt; m.sketched >= m.sketchEnd {
		m.sketchRate = 0
	}
	secret := run.ToldHideout()
	marks := marksOf(run)
	if !sketching && run.Level == m.level && slices.Equal(heroes, m.heroes) && slices.Equal(marks, m.marks) &&
		m.told == (secret != nil) && len(m.old) == len(run.OldMap()) {
		return
	}
	m.level = run.Level
	m.heroes = heroes
	m.marks = marks
	m.told = secret != nil
	m.old = run.OldMap()
	if m.img == nil {
		m.img = ebiten.NewImage(minimapW, minimapH)
	}

	seen := make([]ds.HexCoord, 0, len(cells))
	for _, c := range cells {
		if rev.alpha(c) > 0 || run.Seen(c) {
			seen = append(seen, c)
		}
	}
	m.find(seen, heroes)
	if len(m.old) > 0 {
		seen = slices.DeleteFunc(seen, func(c ds.HexCoord) bool { return !m.old[c] })
	}
	if len(seen) > 0 {
		m.frame(cellBounds(slices.Concat(seen, secret)))
	}

	m.img.Fill(minimapBg)
	var lit, dim, walls vector.Path
	r := hexR * m.scale * minimapCell
	for _, c := range seen {
		if !m.onMap(c) {
			continue
		}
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
	if m.sketchRate > 0 {
		secret = nil // the party has not been there: it comes last
	}
	for _, c := range secret {
		x, y := m.toMap(world(float64(c.Q), float64(c.R)))
		appendHexR(&told, x, y, r, corners{})
	}
	fill(m.img, &told, minimapSecret)

	for _, k := range marks {
		if !m.onMap(k.at) {
			continue
		}
		x, y := m.toMap(world(float64(k.at.Q), float64(k.at.R)))
		vector.FillCircle(m.img, float32(x), float32(y), k.r, k.color, true)
	}
}

// explorer is what of a dungeon.Run lookForOpen needs.
type explorer interface {
	SeenFloor() int
	Explored() int
	Unexplored() []ds.HexCoord
}

// lookForOpen finds the places where the party has not gone on when it is time to show
// them, and forgets them once it sees something new. dt is how many seconds have gone by.
func (m *minimap) lookForOpen(run explorer, dt float64) {
	if n := run.SeenFloor(); n != m.seenFloor {
		m.seenFloor, m.idle, m.open = n, 0, nil
		return
	}
	was := m.idle
	m.idle += dt
	if was < openAfter && m.idle >= openAfter && run.Explored() > openExplored {
		m.open = run.Unexplored()
	}
}

// openAlpha is how bright the stars are now: they flash a few times, each time from nothing
// to nothing, and are gone until openAfter seconds after they began.
func (m *minimap) openAlpha() float32 {
	t := math.Mod(m.idle-openAfter, openAfter)
	if t >= openFlashes*openFlash {
		return 0
	}

	return float32((1 - math.Cos(2*math.Pi*t/openFlash)) / 2) //nolint:mnd
}

// drawOpen draws a star at (x, y): the party has not gone on from there.
func (m *minimap) drawOpen(dst *ebiten.Image, x, y float64) {
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	op.GeoM.Translate(-openMote/2, -openMote/2) //nolint:mnd
	op.GeoM.Rotate(2 * math.Pi * (m.idle - openAfter) / openTurn)
	op.GeoM.Translate(x, y)
	op.ColorScale.ScaleWithColor(minimapOpen)
	op.ColorScale.ScaleAlpha(m.openAlpha())
	img := asset.Image("board-mote.png", openMote)
	dst.DrawImage(img, op)
	dst.DrawImage(img, op)
}

// rect returns where on a screen w×h the mini-map is: at its right edge,
// half way down.
func (m *minimap) rect(w, h int) image.Rectangle {
	x, y := w-hudPadding-minimapW, (h-minimapH)/2 //nolint:mnd
	return image.Rect(x, y, x+minimapW, y+minimapH)
}

// draw draws the mini-map on screen, the heroes on it where heroes has them
// in world pixels, and the part of the level the screen shows: the screen's
// size in world pixels around (camX, camY). Its frame is drawSecrets's to draw.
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
	inner := screen.SubImage(r).(*ebiten.Image) //nolint:forcetypeassert // SubImage of an *ebiten.Image is one
	ox, oy := float64(r.Min.X), float64(r.Min.Y)

	x0, y0 := m.toMap(camX-float64(sw)/2, camY-float64(sh)/2) //nolint:mnd
	x1, y1 := m.toMap(camX+float64(sw)/2, camY+float64(sh)/2) //nolint:mnd
	vector.StrokeRect(inner, float32(ox+x0), float32(oy+y0), float32(x1-x0), float32(y1-y0), 1, minimapView, true)

	if m.sketchRate == 0 {
		for _, c := range m.open {
			if !m.onMap(c) {
				continue
			}
			x, y := m.toMap(world(float64(c.Q), float64(c.R)))
			m.drawOpen(inner, ox+x, oy+y)
		}
	}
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
