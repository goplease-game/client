package arena

import (
	"fmt"
	"image/color"

	"github.com/goplease-game/client/sfx"
	"github.com/goplease-game/client/ui"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"golang.org/x/image/colornames"
)

type newRoundBannerState struct {
	round    int
	tick     int
	duration int // total duration in frames
}

// showNewRoundBanner displays an animated "ROUND X" overlay centered on screen.
// The banner fades in and zooms in, holds, then fades out.
func (s *Screen) showNewRoundBanner(round int) {
	// A scenario's briefing comes first: the round is announced once the
	// player has read it.
	if s.briefingVisible() {
		s.pendingRoundBanner = round
		return
	}
	s.pendingRoundBanner = 0
	sfx.Play("new_round.ogg")
	if s.snapshot.HideRoundBanner {
		return // the scenario does without it: the sound alone marks the round
	}
	s.roundBanner = &newRoundBannerState{
		round:    round,
		tick:     0,
		duration: 2 * 60, // 1 seconds
	}
}

// briefingVisible reports whether a scenario's briefing is on screen.
func (s *Screen) briefingVisible() bool {
	return s.snapshot.Tutorial.Briefing && s.tutorialOverlay != nil && s.tutorialOverlay.IsVisible()
}

// updateNewRoundBanner advances the round banner animation, and shows the
// banner held back by the briefing once the briefing is gone.
func (s *Screen) updateNewRoundBanner() {
	if s.pendingRoundBanner > 0 && !s.briefingVisible() {
		s.showNewRoundBanner(s.pendingRoundBanner)
	}
	if s.roundBanner == nil {
		return
	}
	s.roundBanner.tick++
	if s.roundBanner.tick >= s.roundBanner.duration {
		s.roundBanner = nil
	}
}

// drawRoundBanner renders the round announcement overlay onto screen.
// Uses zoomIn + fadeIn for the first 0.5s, holds, then fadeOut for the last 0.5s.
func (s *Screen) drawRoundBanner(screen *ebiten.Image) {
	b := s.roundBanner
	if b == nil {
		return
	}

	t := float64(b.tick) / float64(b.duration)
	fadeInEnd := 0.2
	fadeOutStart := 0.8

	var alpha, scale float64
	switch {
	case t < fadeInEnd:
		p := t / fadeInEnd
		alpha = p
		scale = 0.5 + 0.5*p
	case t > fadeOutStart:
		p := (t - fadeOutStart) / (1 - fadeOutStart)
		alpha = 1 - p
		scale = 1.0
	default:
		alpha = 1.0
		scale = 1.0
	}

	tf := ui.TextFaceBold(120)
	label := fmt.Sprintf("ROUND %d", b.round)

	// Measure text bounds.
	w, h := text.Measure(label, tf, 0)

	sw, sh := float64(screen.Bounds().Dx()), float64(screen.Bounds().Dy())

	drawBannerText(screen, label, tf, -w/2, -h/2, scale, alpha, sw/2, sh/2, 5)

	// A scenario to hold out in: how many rounds are left, under the round.
	sub := roundsLeftText(s.snapshot.SurviveRounds, b.round)
	if sub == "" {
		return
	}
	sf := ui.TextFaceBold(40)
	subW, subH := text.Measure(sub, sf, 0)
	drawBannerText(screen, sub, sf, -subW/2, h/2+subH/2, scale, alpha, sw/2, sh/2, 3)
}

// bannerShadowRing is where the soft dark edge around the banner text is
// drawn, in units of the shadow's reach.
var bannerShadowRing = [][2]float64{
	{-1, -1}, {0, -1}, {1, -1},
	{-1, 0}, {1, 0},
	{-1, 1}, {0, 1}, {1, 1},
}

// drawBannerText draws gold banner text over a dark shadow, so it stands out
// on any board and background. The text's top-left is at (x, y) before it is
// scaled about the origin and moved to (cx, cy); reach is the shadow's size
// in screen pixels.
func drawBannerText(screen *ebiten.Image, str string, face text.Face, x, y, scale, alpha, cx, cy, reach float64) {
	draw := func(dx, dy float64, c color.Color, a float64) {
		op := &text.DrawOptions{}
		op.GeoM.Translate(x, y)
		op.GeoM.Scale(scale, scale)
		op.GeoM.Translate(cx+dx, cy+dy)
		op.ColorScale.ScaleWithColor(c)
		op.ColorScale.ScaleAlpha(float32(a))
		text.Draw(screen, str, face, op)
	}

	// A dark edge all round, then a drop shadow below and to the right.
	edge := reach / 2
	for _, o := range bannerShadowRing {
		draw(o[0]*edge, o[1]*edge, color.Black, alpha*0.08)
	}
	draw(reach*0.6, reach, color.Black, alpha*0.3)
	draw(0, 0, colornames.Gold, alpha)
}

// roundsLeftText tells, at the start of round, how many rounds are left to
// hold out for when the scenario is won after survive rounds; "" when it
// is not such a scenario.
func roundsLeftText(survive, round int) string {
	switch left := survive - round; {
	case survive <= 0 || left < 0:
		return ""
	case left == 0:
		return "LAST ROUND"
	case left == 1:
		return "1 MORE TO GO"
	default:
		return fmt.Sprintf("%d MORE TO GO", left)
	}
}
