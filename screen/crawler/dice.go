package crawler

import (
	"fmt"
	"math"
	"math/rand/v2"

	"github.com/ebitenui/ebitenui/widget"
	dungeon "github.com/goplease-game/client/crawler"
	"github.com/goplease-game/client/ui"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	dieSize  = 40
	pipR     = 3.6
	pipApart = 11 // from the middle of a die to the pips round it
	// dieRoom is the side of the square a die tumbles in.
	dieRoom = 58
	// throwHeight keeps the window as tall before the first game as after it.
	throwHeight = 96

	// The first die lies still firstRest seconds after the throw, and each
	// next one restGap later.
	firstRest = 1.1
	restGap   = 0.3
	// A tumbling die shows a new face every fastFace seconds, and slower and
	// slower, by slowFace for each second gone.
	fastFace = 0.05
	slowFace = 0.09
	// dieSpin is how far a die turns, in radians, by the square of the
	// seconds it has left to tumble; dieHop how high it hops for each.
	dieSpin = 5.0
	dieHop  = 5.0
	hopPace = 14.0
)

var (
	dieColor = ui.RGBFromHex("f8f8ff")
	pipColor = ui.RGBFromHex("2d3b4a")
)

// die is one of the dice of a throw, tumbling until it shows face.
type die struct {
	face  int
	rest  float64 // seconds after the throw it lies still
	shown int     // the face it shows now
	next  float64 // when it shows another
	img   *ebiten.Image
}

// throw is a game of dice being shown: the dice tumble, then done is called.
type throw struct {
	dice    []*die
	elapsed float64
	done    func()
}

// newThrow shows game t for stake coins in table, its outcome only once the
// dice lie still; then done is called.
func newThrow(table *widget.Container, t dungeon.Throw, stake int, done func()) *throw {
	th := &throw{}
	hand := func(who string, faces [2]int) widget.PreferredSizeLocateableWidget {
		line := row(gearGap, center(label(who, talkText, gearLabelColor)))
		for _, f := range faces {
			d := &die{face: f, rest: firstRest + restGap*float64(len(th.dice)), img: ebiten.NewImage(dieRoom, dieRoom)}
			d.update(0)
			th.dice = append(th.dice, d)
			line.AddChild(center(widget.NewGraphic(widget.GraphicOpts.Image(d.img))))
		}

		return center(line)
	}

	table.RemoveChildren()
	table.AddChild(row(gearGap*3, hand("You", t.Ours), hand("Vega", t.Theirs))) //nolint:mnd
	th.done = func() {
		outcome := label(fmt.Sprintf("You win %d!", stake), talkText, tickColor)
		if !t.Won() {
			outcome = label(fmt.Sprintf("You lose %d.", stake), talkText, minimapFoe)
		}
		table.AddChild(outcome)
		done()
	}

	return th
}

// update tumbles the dice for dt more seconds. It reports whether they all
// lie still, and calls done when they first do.
func (th *throw) update(dt float64) bool {
	th.elapsed += dt
	still := true
	for _, d := range th.dice {
		d.update(th.elapsed)
		still = still && th.elapsed >= d.rest
	}
	if still {
		th.done()
	}

	return still
}

// update draws the die as it is t seconds after the throw.
func (d *die) update(t float64) {
	left := max(0, d.rest-t)
	switch {
	case left == 0:
		d.shown = d.face
	case t >= d.next:
		// Another face than the one shown, so that every turn is seen.
		d.shown = (d.shown+rand.IntN(5))%6 + 1 //nolint:gosec,mnd // for the eye only: the game is played
		d.next = t + fastFace + slowFace*t
	}

	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	op.GeoM.Translate(-dieSize/2, -dieSize/2)
	op.GeoM.Rotate(dieSpin * left * left)
	op.GeoM.Translate(dieRoom/2, dieRoom/2-dieHop*left*math.Abs(math.Sin(hopPace*t)))
	d.img.Clear()
	d.img.DrawImage(dieImage(d.shown), op)
}

// dieImages are the faces of a die, drawn once each.
var dieImages = map[int]*ebiten.Image{}

// dieImage is the face of a die with n pips.
func dieImage(n int) *ebiten.Image {
	if img := dieImages[n]; img != nil {
		return img
	}
	img := ebiten.NewImage(dieSize, dieSize)
	img.Fill(dieColor)
	for _, p := range pips(n) {
		vector.FillCircle(img, float32(dieSize/2+p[0]*pipApart), float32(dieSize/2+p[1]*pipApart), pipR, pipColor, true)
	}
	dieImages[n] = img

	return img
}

// pips returns where the n pips of a die's face are: columns and rows from
// its middle, -1 to 1.
func pips(n int) [][2]int {
	var at [][2]int
	if n%2 == 1 {
		at = append(at, [2]int{0, 0})
	}
	// Opposite pairs: a diagonal, the other, and the sides' middles.
	for i, p := range [][2]int{{-1, -1}, {1, -1}, {-1, 0}} {
		if n/2 > i {
			at = append(at, p, [2]int{-p[0], -p[1]})
		}
	}

	return at
}
