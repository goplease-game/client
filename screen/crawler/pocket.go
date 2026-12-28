package crawler

import (
	"math"
	"sync"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/goplease-game/client/ds"
)

const (
	// pocketTime is how many seconds the fog takes to come into a pocket.
	pocketTime = 0.6
	// pocketLimit is how many cells a pocket has at most: more than a room.
	pocketLimit = 400
)

// pocketShader draws the fog of the pockets: gray, much paler than the rocks, not to be taken
// for one, with wisps still paler drifting in it. The
// source position is that on the level, for the fog to stay with it as the camera moves; a
// vertex's green is how opaque it is.
const pocketShader = `//kage:unit pixels

package main

var Time float

func hash(p vec2) float {
	q := fract(p * vec2(0.1031, 0.1030))
	q += dot(q, q.yx+33.33)
	return fract((q.x + q.y) * q.x * 7.13)
}

func noise(p vec2) float {
	i, f := floor(p), fract(p)
	f = f * f * (3 - 2*f)
	return mix(
		mix(hash(i), hash(i+vec2(1, 0)), f.x),
		mix(hash(i+vec2(0, 1)), hash(i+vec2(1, 1)), f.x), f.y)
}

func Fragment(_ vec4, src vec2, color vec4) vec4 {
	p := src/70 + 500
	drift := vec2(Time*0.10, Time*0.04)
	n := 0.6*noise(p+drift) + 0.3*noise(p*2.1-drift*1.3) + 0.1*noise(p*4.3+drift*2)
	fog := mix(vec3(0.30, 0.34, 0.38), vec3(0.50, 0.55, 0.59), smoothstep(0.25, 0.8, n))
	return vec4(fog, 1) * smoothstep(0, 1, color.g)
}
`

var loadPocketShader = sync.OnceValue(func() *ebiten.Shader {
	sh, err := ebiten.NewShader([]byte(pocketShader))
	if err != nil {
		panic("crawler: pocket shader: " + err.Error())
	}

	return sh
})

// pockets are the places not seen yet with ground seen all round them, such as the heart of
// a large rock. The backdrop there would look like a hole in the level, so there is fog in
// them. What is not seen by the level's edge is left to the backdrop.
type pockets struct {
	shown int                     // how many cells were shown when the pockets were looked for
	cells map[ds.HexCoord]bool    // those of all the pockets
	fog   map[ds.HexCoord]float64 // how thick it is in a cell, 0 to 1
	time  float64
}

// update looks for the pockets anew if the party has seen more, and moves the fog on by dt
// seconds. ground tells whether a cell is drawn as a part of the ground.
func (p *pockets) update(v *reveal, newLevel bool, ground func(c ds.HexCoord) bool, dt float64) {
	if newLevel || p.fog == nil {
		p.shown, p.fog = 0, make(map[ds.HexCoord]float64)
	}
	p.time += dt
	if len(v.shown) != p.shown {
		p.shown = len(v.shown)
		p.cells = findPockets(v.shown, ground)
	}
	for c := range p.cells {
		p.fog[c] = min(1, p.fog[c]+dt/pocketTime)
	}
	for c := range p.fog {
		// Under a cell coming out of the fog it stays until that is all there.
		if !p.cells[c] && v.alpha(c) == 1 {
			delete(p.fog, c)
		}
	}
}

// findPockets returns the cells not shown that have only ground shown round them, or round
// the others not shown they are together with.
func findPockets(shown map[ds.HexCoord]bool, ground func(c ds.HexCoord) bool) map[ds.HexCoord]bool {
	found := make(map[ds.HexCoord]bool)
	open := make(map[ds.HexCoord]bool) // those looked at that are in no pocket
	for c := range shown {
		for _, start := range c.Neighbors() {
			if shown[start] || found[start] || open[start] {
				continue
			}
			cells, closed := pocketOf(start, shown, open, ground)
			in := open
			if closed {
				in = found
			}
			for c := range cells {
				in[c] = true
			}
		}
	}

	return found
}

// pocketOf returns the cells not shown together with start, and whether they are a pocket:
// if not, it stops at the first sign of it.
func pocketOf(
	start ds.HexCoord, shown, open map[ds.HexCoord]bool, ground func(c ds.HexCoord) bool,
) (cells map[ds.HexCoord]bool, closed bool) {
	cells = map[ds.HexCoord]bool{start: true}
	next := []ds.HexCoord{start}
	for len(next) > 0 {
		c := next[len(next)-1]
		next = next[:len(next)-1]
		for _, nb := range c.Neighbors() {
			switch {
			case cells[nb]:
			case shown[nb]:
				if !ground(nb) {
					return cells, false
				}
			case open[nb] || len(cells) >= pocketLimit:
				return cells, false
			default:
				cells[nb] = true
				next = append(next, nb)
			}
		}
	}

	return cells, true
}

// drawPockets draws the fog in the pockets, and under the ground round them, which fades
// out toward it. The ground is to be drawn over it.
func (s *Screen) drawPockets(screen *ebiten.Image) {
	p := &s.pockets
	if len(p.fog) == 0 {
		return
	}
	around := make(map[ds.HexCoord]bool, len(p.fog)*2) //nolint:mnd
	for c := range p.fog {
		around[c] = true
		for _, nb := range c.Neighbors() {
			around[nb] = true
		}
	}

	var vs []ebiten.Vertex
	var is []uint16
	for c := range around {
		wx, wy := world(float64(c.Q), float64(c.R))
		x, y := s.toScreen(wx, wy)
		if x < -hexW || y < -hexR*2 || x > float64(s.w)+hexW || y > float64(s.h)+hexR*2 {
			continue
		}
		vertex := func(dx, dy, thick float64) {
			vs = append(vs, ebiten.Vertex{
				DstX: float32(x + dx), DstY: float32(y + dy), SrcX: float32(wx + dx), SrcY: float32(wy + dy),
				ColorG: float32(thick), ColorA: 1,
			})
		}
		first := uint16(len(vs)) //nolint:gosec // a screen has a few thousand cells at most
		round := p.thickness(c)
		middle := 0.0
		for _, a := range round {
			middle += a / float64(len(round))
		}
		vertex(0, 0, max(p.fog[c], middle))
		for i, at := range hexCorners {
			vertex(at[0], at[1], round[i])
			is = append(is, first, first+1+uint16(i), first+1+uint16((i+1)%6)) //nolint:gosec,mnd // 0 to 5
		}
	}

	op := &ebiten.DrawTrianglesShaderOptions{}
	// The noise repeats itself no sooner than anyone would look at it.
	op.Uniforms = map[string]any{"Time": float32(math.Mod(p.time, 3600))} //nolint:mnd
	screen.DrawTrianglesShader(vs, is, loadPocketShader(), op)
}

// thickness returns how thick the fog is at the corners of c: as in the thickest of the
// cells that meet there.
func (p *pockets) thickness(c ds.HexCoord) (round [6]float64) {
	for i := range round {
		a, b := edgeDirs[(i+5)%6], edgeDirs[i] //nolint:mnd // as in looks
		round[i] = max(p.fog[c], p.fog[ds.HexCoord{Q: c.Q + a.Q, R: c.R + a.R}], p.fog[ds.HexCoord{Q: c.Q + b.Q, R: c.R + b.R}])
	}

	return round
}

// updateFog moves on by dt seconds what the party sees come out of the fog, and the fog.
func (s *Screen) updateFog(dt float64) {
	was := s.reveal.level
	s.reveal.update(s.run, dt)
	s.pockets.update(&s.reveal, s.reveal.level != was, s.isGround, dt)
}
