package crawler

import (
	"math"
	"slices"

	"github.com/goplease-game/client/asset"
	dungeon "github.com/goplease-game/client/crawler"
	"github.com/goplease-game/client/ds"
	"github.com/hajimehoshi/ebiten/v2"
)

const (
	// The wind blows from the party to where it has not gone on, if that is windReach steps
	// away at most, once the party has seen nothing new for openAfter seconds, as the stars on
	// the mini-map, and stood still for windDelay. It rises for
	// windRise seconds, and falls as fast.
	windReach = 12
	windDelay = 1.0
	windRise  = 0.8
	// It carries motes windSize pixels large, one in windGap pixels, windSpeed pixels a
	// second and up to windSpread pixels to the sides. They come and go over windFade pixels.
	windSize   = 16
	windGap    = 55.0
	windSpeed  = 95.0
	windSpread = 13.0
	windFade   = 60.0
	windAlpha  = 0.7
)

// wind is the draft that shows the party the ways near it where it has not been.
type wind struct {
	level *dungeon.Level
	party []ds.HexCoord  // where the party stands
	still float64        // for how many seconds it has
	ways  [][][2]float64 // the lines it blows along, in world pixels
	blows bool           // whether it is time for it
	force float64        // from 0 to 1
}

// update has the wind rise, or fall once the party, on the cells party, walks. The party
// has seen nothing new for idle seconds; dt is how many have gone by.
func (w *wind) update(run *dungeon.Run, party []ds.HexCoord, idle, dt float64) {
	if run.Level != w.level {
		*w = wind{level: run.Level}
	}
	if run.Walking() || run.Fighting() || !slices.Equal(party, w.party) {
		w.party, w.still, w.blows = party, 0, false
		if w.force = max(0, w.force-dt/windRise); w.force == 0 {
			w.ways = nil
		}
		return
	}
	w.still += dt
	if !w.blows && w.still >= windDelay && idle >= openAfter {
		w.blows, w.ways, w.force = true, windWays(run), 0
	}
	if w.blows {
		w.force = min(1, w.force+dt/windRise)
	}
}

// windWays returns the lines from the party to each place near it where it has not gone on.
func windWays(run *dungeon.Run) [][][2]float64 {
	var ways [][][2]float64
	for _, c := range run.Unexplored() {
		path := run.PlanPath(c)
		if len(path) < 2 || len(path) > windReach { //nolint:mnd // a line has two ends
			continue
		}
		line := make([][2]float64, len(path))
		for i, at := range path {
			line[i][0], line[i][1] = world(float64(at.Q), float64(at.R))
		}
		ways = append(ways, smooth(smooth(line)))
	}

	return ways
}

// smooth cuts the corners of line, its ends staying where they are.
func smooth(line [][2]float64) [][2]float64 {
	const near, far = 0.75, 0.25
	out := make([][2]float64, 0, 2*len(line))
	out = append(out, line[0])
	for i := range len(line) - 1 {
		a, b := line[i], line[i+1]
		out = append(out,
			[2]float64{a[0]*near + b[0]*far, a[1]*near + b[1]*far},
			[2]float64{a[0]*far + b[0]*near, a[1]*far + b[1]*near})
	}

	return append(out, line[len(line)-1])
}

// lengthOf returns how long line is.
func lengthOf(line [][2]float64) float64 {
	sum := 0.0
	for i := range len(line) - 1 {
		sum += math.Hypot(line[i+1][0]-line[i][0], line[i+1][1]-line[i][1])
	}

	return sum
}

// alongLine returns the point far pixels along line and side pixels to the side of it.
func alongLine(line [][2]float64, far, side float64) (x, y float64) {
	for i := range len(line) - 1 {
		a, b := line[i], line[i+1]
		dx, dy := b[0]-a[0], b[1]-a[1]
		d := math.Hypot(dx, dy)
		if far > d && i < len(line)-2 {
			far -= d
			continue
		}
		dx, dy = dx/d, dy/d

		return a[0] + dx*far - dy*side, a[1] + dy*far + dx*side
	}

	return line[0][0], line[0][1]
}

// drawWind draws the motes the wind carries.
func (s *Screen) drawWind(screen *ebiten.Image) {
	if s.wind.force == 0 {
		return
	}
	img := asset.Image("board-mote.png", windSize)
	ox, oy := float64(s.w)/2-s.camX, float64(s.h)/2-s.camY //nolint:mnd
	now := float64(ebiten.Tick()) / float64(ebiten.TPS())
	for _, line := range s.wind.ways {
		length := lengthOf(line)
		count := max(1, int(length/windGap))
		for i := range count {
			round, t := math.Modf(now*windSpeed/length + float64(i)/float64(count))
			far := t * length
			// Each time round a mote flies elsewhere, and sways a little.
			side := windSpread * (0.7*math.Sin(12.9*float64(i)+7.3*round) + 0.3*math.Sin(far/25+float64(i))) //nolint:mnd // looks random
			x, y := alongLine(line, far, side)
			fade := min(1, far/windFade, (length-far)/windFade)

			op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
			op.GeoM.Translate(-windSize/2.0, -windSize/2.0) //nolint:mnd
			op.GeoM.Rotate(far / windGap)
			op.GeoM.Translate(ox+x, oy+y)
			op.ColorScale.ScaleAlpha(float32(windAlpha * fade * s.wind.force))
			screen.DrawImage(img, op)
		}
	}
}
