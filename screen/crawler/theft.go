package crawler

import (
	"image/color"
	"math"

	dungeon "github.com/goplease-game/client/crawler"
	"github.com/goplease-game/client/grid"
	"github.com/goplease-game/client/sfx"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	// The thief bumps into the hero he robs, theftLunge pixels towards them and back in
	// theftBump seconds; the hero shakes for as long, up to theftShake pixels.
	theftBump  = 0.3
	theftLunge = 16.0
	theftShake = 5.0
	// The chalk is off the hero theftOut seconds after, half way through the bump, and flies to
	// the thief until theftCaught, theftArc pixels up at the top, turning round theftTurns times.
	theftOut    = theftBump / 2
	theftCaught = 0.8
	theftArc    = 56.0
	theftTurns  = 1.5
	theftChalk  = 34 // how large it is
	// Where he hits the hero and where he catches the chalk a ring spreads to theftRing pixels
	// in theftRingTime seconds.
	theftRing     = 46.0
	theftRingTime = 0.35
	// Then he carries it, carriedChalk pixels large, at his side.
	carriedChalk = 22
)

var theftRingColor = color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 255}

// theft is the chalk being stolen, as it is shown.
type theft struct {
	on   bool
	hero int
	t    float64 // seconds since the thief got to the hero
}

// showTheft begins to show the chalk stolen from the hero the thief has got to.
func (s *Screen) showTheft() {
	at, _, _, ok := s.run.Thief()
	if !ok {
		return
	}
	s.theft = theft{on: true, hero: -1}
	for i := range s.run.Heroes() {
		if s.run.Stats(i).HP > 0 && (s.theft.hero < 0 ||
			grid.Distance(s.run.Hero(i), at) < grid.Distance(s.run.Hero(s.theft.hero), at)) {
			s.theft.hero = i
		}
	}
	s.theft.on = s.theft.hero >= 0
}

// updateTheft goes on with it by dt seconds.
func (s *Screen) updateTheft(dt float64) {
	th := &s.theft
	if !th.on {
		return
	}
	was := th.t
	th.t += dt
	if was < theftCaught && th.t >= theftCaught {
		sfx.Play(chalkSound)
	}
	_, _, _, running := s.run.Thief() //nolint:dogsled // only whether he runs
	th.on = running && th.hero < s.run.Heroes() && th.t < theftCaught+theftRingTime
}

// bump returns how much of the way to the hero the thief is, bumping into them: 0 to 1.
func (th *theft) bump() float64 {
	if !th.on || th.t >= theftBump {
		return 0
	}

	return math.Sin(math.Pi * th.t / theftBump)
}

// shake returns how far to the side hero i is drawn, being robbed.
func (th *theft) shake(i int) float64 {
	t := th.t - theftOut
	if !th.on || i != th.hero || t < 0 || t >= theftBump {
		return 0
	}

	return theftShake * math.Sin(t*70) * (1 - t/theftBump) //nolint:mnd // how fast
}

// flight returns how much of its way the chalk has flown, 0 to 1; ok is false if it does not
// fly now.
func (th *theft) flight() (k float64, ok bool) {
	if !th.on || th.t < theftOut || th.t >= theftCaught {
		return 0, false
	}
	k = (th.t - theftOut) / (theftCaught - theftOut)

	return k * k * (3 - 2*k), true //nolint:mnd // slow to leave and to come
}

// carried reports whether the thief is drawn with the chalk on him.
func (s *Screen) carried() bool {
	return s.run.ThiefHasChalk() && (!s.theft.on || s.theft.t >= theftCaught)
}

// thiefScreen returns where on the screen the thief is drawn.
func (s *Screen) thiefScreen() (x, y float64) {
	at, next, t, _ := s.run.Thief()
	x, y = s.toScreen(between(at, next, t))
	if b := s.theft.bump(); b > 0 {
		hx, hy := s.toScreen(world(s.run.HeroPos(s.theft.hero)))
		if d := math.Hypot(hx-x, hy-y); d > 0 {
			x += (hx - x) / d * theftLunge * b
			y += (hy - y) / d * theftLunge * b
		}
	}

	return x, y
}

// drawTheft draws the chalk on its way from the hero to the thief, over them both.
func (s *Screen) drawTheft(screen *ebiten.Image) {
	th := &s.theft
	if _, _, _, ok := s.run.Thief(); !ok || !th.on || th.hero >= s.run.Heroes() {
		return
	}
	hx, hy := s.toScreen(world(s.run.HeroPos(th.hero)))
	tx, ty := s.thiefScreen()
	drawRing(screen, (hx+tx)/2, (hy+ty)/2, th.t-theftOut) //nolint:mnd // between them
	drawRing(screen, tx, ty, th.t-theftCaught)
	if k, ok := th.flight(); ok {
		x, y := hx+(tx-hx)*k, hy+(ty-hy)*k-theftArc*math.Sin(math.Pi*k)
		drawChalk(screen, x, y, theftChalk, 2*math.Pi*theftTurns*k, 1)
	}
}

// drawRing draws a ring that began to spread from (x, y) t seconds ago.
func drawRing(screen *ebiten.Image, x, y, t float64) {
	if t < 0 || t >= theftRingTime {
		return
	}
	k := t / theftRingTime
	c := theftRingColor
	c.A = uint8(float64(c.A) * (1 - k))
	vector.StrokeCircle(screen, float32(x), float32(y), float32(theftRing*math.Sqrt(k)), float32(6*(1-k)+1), c, true) //nolint:mnd
}

// drawChalk draws a piece of chalk, size pixels large, in the middle of a dark disc at (x, y),
// turned by angle.
func drawChalk(screen *ebiten.Image, x, y float64, size int, angle, alpha float64) {
	bg := minimapBg
	bg.A = uint8(float64(bg.A) * alpha)
	vector.FillCircle(screen, float32(x), float32(y), float32(size)*0.62, bg, true) //nolint:mnd

	img := ItemImage(dungeon.ItemByID(dungeon.ItemChalk), size)
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	op.GeoM.Translate(-float64(img.Bounds().Dx())/2, -float64(img.Bounds().Dy())/2) //nolint:mnd
	op.GeoM.Rotate(angle)
	op.GeoM.Translate(x, y)
	op.ColorScale.ScaleAlpha(float32(alpha))
	screen.DrawImage(img, op)
}
