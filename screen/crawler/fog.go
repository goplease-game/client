package crawler

import (
	"image/color"
	"sync"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/goplease-game/client/ds"
)

// fogShader draws the ground out of two pictures of it, all lit and all
// dim. A vertex's color says how: red is how lit it is, green how opaque.
// The ground is opaque from half way up, so that a cell by the fog fades
// out over its outer half only.
const fogShader = `//kage:unit pixels

package main

func Fragment(_ vec4, src vec2, color vec4) vec4 {
	ground := mix(imageSrc1At(src), imageSrc0At(src), smoothstep(0, 1, color.r))
	return ground * smoothstep(0, 0.5, color.g)
}
`

var loadFogShader = sync.OnceValue(func() *ebiten.Shader {
	sh, err := ebiten.NewShader([]byte(fogShader))
	if err != nil {
		panic("crawler: fog shader: " + err.Error())
	}

	return sh
})

// look is how a point of the ground is drawn: how lit and how opaque, each
// 0 to 1.
type look struct {
	light, alpha float64
}

// drawGround draws the walls, the floor and the stairs the party has seen.
// They are drawn all lit and all dim, and the two are put together cell by
// cell, the light and the fog changing smoothly across each.
func (s *Screen) drawGround(screen *ebiten.Image) {
	if s.lit == nil || s.lit.Bounds().Dx() != s.w || s.lit.Bounds().Dy() != s.h {
		if s.lit != nil {
			s.lit.Deallocate()
			s.dim.Deallocate()
		}
		s.lit, s.dim = ebiten.NewImage(s.w, s.h), ebiten.NewImage(s.w, s.h)
	}
	s.lit.Clear()
	s.dim.Clear()

	l := s.run.Level
	var bands, rocks, rims vector.Path
	var floor cellPaths
	var vs []ebiten.Vertex
	var is []uint16
	for _, c := range s.cells {
		cx, cy := s.cellScreen(c)
		if s.reveal.alpha(c) == 0 ||
			cx < -hexW || cy < -hexR*2 || cx > float64(s.w)+hexW || cy > float64(s.h)+hexR*2 {
			continue
		}
		switch {
		case l.IsFloor(c), s.doorAt(c):
			floor.add(cx, cy, s.cornersOf(c))
		case isRock(l, c):
			// Floor shows where the rock's corners are rounded off.
			appendFill(&floor.fill, cx, cy, corners{})
			round := rockCornersOf(l, c)
			appendFill(&rocks, cx, cy, round)
			appendRim(&rims, l, c, cx, cy, round)
		default:
			s.appendBands(&bands, c)
		}
		vs, is = s.appendLooks(vs, is, c)
	}

	// The walls go first, the floor over them, and the rocks on it.
	for _, d := range [2]struct {
		dst                    *ebiten.Image
		wall, floor, grid, rim color.Color
	}{
		{s.lit, wallLit, floorLit, gridLit, rimLit},
		{s.dim, wallDim, floorDim, gridDim, rimDim},
	} {
		// A band is stroked twice wallBand wide along its edge, so that
		// wallBand of it lies in the wall; the floor covers the rest. Its ends
		// are round, to close the corners where bands meet.
		var opts vector.DrawPathOptions
		opts.AntiAlias = true
		opts.ColorScale.ScaleWithColor(d.wall)
		vector.StrokePath(d.dst, &bands, &vector.StrokeOptions{
			Width:   2 * wallBand, //nolint:mnd
			LineCap: vector.LineCapRound,
		}, &opts)
		fill(d.dst, &floor.fill, d.floor)
		stroke(d.dst, &floor.edge, gridWidth, d.grid)
		fill(d.dst, &rocks, d.wall)
		stroke(d.dst, &rims, rimWidth, d.rim)
	}
	if !s.underArena {
		s.drawWays()
	}

	op := &ebiten.DrawTrianglesShaderOptions{}
	op.Images[0], op.Images[1] = s.lit, s.dim
	s.drawPockets(screen)
	screen.DrawTrianglesShader(vs, is, loadFogShader(), op)
}

// drawWays draws the stairs and the locked doors the party has seen on the ground.
func (s *Screen) drawWays() {
	l := s.run.Level
	for _, c := range l.Stairs() {
		if s.reveal.alpha(c) > 0 {
			pic, lit, dim := exitLook(l, s.run.Sealed())
			if c != l.Exit {
				pic, lit, dim = stairsPic, exitLit, exitDim
			}
			s.drawPictured(s.lit, c, pic, lit)
			s.drawPictured(s.dim, c, pic, dim)
		}
	}
	for _, v := range l.Vaults {
		if !v.Open && s.reveal.alpha(v.Door) > 0 {
			s.drawPictured(s.lit, v.Door, doorPic, doorLit)
			s.drawPictured(s.dim, v.Door, doorPic, doorDim)
		}
	}
}

// hexCorners are where the corners of a cell are from its middle, from the top one on.
var hexCorners = [6][2]float64{
	{0, -hexR}, {hexW / 2, -hexR / 2}, {hexW / 2, hexR / 2}, //nolint:mnd
	{0, hexR}, {-hexW / 2, hexR / 2}, {-hexW / 2, -hexR / 2}, //nolint:mnd
}

// appendLooks appends cell c, six triangles round its middle, to the mesh
// the ground is drawn by. The corners are not put on whole pixels as the
// cell is: neighbors share them, and the mesh has no gaps.
func (s *Screen) appendLooks(vs []ebiten.Vertex, is []uint16, c ds.HexCoord) ([]ebiten.Vertex, []uint16) {
	x, y := world(float64(c.Q), float64(c.R))
	x, y = s.toScreen(x, y)
	middle, round := s.looks(c)

	first := uint16(len(vs)) //nolint:gosec // a screen has a few thousand cells at most
	vs = append(vs, lookVertex(x, y, middle))
	for i, at := range hexCorners {
		vs = append(vs, lookVertex(x+at[0], y+at[1], round[i]))
		is = append(is, first, first+1+uint16(i), first+1+uint16((i+1)%6)) //nolint:gosec,mnd // 0 to 5
	}

	return vs, is
}

func lookVertex(x, y float64, k look) ebiten.Vertex {
	return ebiten.Vertex{
		DstX: float32(x), DstY: float32(y), SrcX: float32(x), SrcY: float32(y),
		ColorR: float32(k.light), ColorG: float32(k.alpha), ColorA: 1,
	}
}

// looks returns how cell c is drawn at its middle and at its corners. Only
// the ground, floor, rocks and doors, has a look of its own: walls take that of
// the ground by them, so the map stays sharp at its edges, and fades only
// toward ground not seen yet.
func (s *Screen) looks(c ds.HexCoord) (middle look, round [6]look) {
	var nbs [6]ds.HexCoord
	for i, d := range edgeDirs {
		nbs[i] = ds.HexCoord{Q: c.Q + d.Q, R: c.R + d.R}
	}

	if s.isGround(c) {
		middle = look{light: s.reveal.lightness(c), alpha: s.reveal.alpha(c)}
	} else {
		n := 0.0
		for _, nb := range nbs {
			if a := s.reveal.alpha(nb); a > 0 && s.isGround(nb) {
				middle.light += s.reveal.lightness(nb)
				middle.alpha = max(middle.alpha, a)
				n++
			}
		}
		middle.light /= max(1, n)
	}

	for i := range round {
		// The cells that meet at the corner. It is as opaque as the least
		// of them: one still in the fog fades the others out toward it.
		n := 0.0
		alpha := 1.0
		for _, m := range [3]ds.HexCoord{c, nbs[(i+5)%6], nbs[i]} { //nolint:mnd
			if s.isGround(m) {
				round[i].light += s.reveal.lightness(m)
				alpha = min(alpha, s.reveal.alpha(m))
				n++
			}
		}
		if n > 0 {
			round[i].light /= n
			round[i].alpha = alpha
		}
	}

	return middle, round
}

// isGround reports whether c is floor, a rock standing in it or a locked door.
func (s *Screen) isGround(c ds.HexCoord) bool {
	l := s.run.Level
	return l.IsFloor(c) || isRock(l, c) || s.doorAt(c)
}
