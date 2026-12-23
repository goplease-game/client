package arena

import (
	"image/color"
	"math/rand/v2"
	"strconv"

	"github.com/goplease-game/client/ds"
	"github.com/goplease-game/client/ui"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

// floatingText holds the state of a floating text animation above a unit.
type floatingText struct {
	text     string
	color    color.Color
	rise     int // how far above the middle of its cell it starts, in pixels
	tick     int
	duration int         // total duration in frames
	delay    int         // frames to wait before animation starts
	coord    ds.HexCoord // the cell it rises from; texts of one cell are staggered
}

// showFloatingText displays an animated floating text above the unit at coord.
func (s *Screen) showFloatingText(coord ds.HexCoord, txt string, col color.Color) {
	if s.boardCellWidgets[coord] == nil {
		return
	}

	n := rand.IntN(20) + 10 //nolint:gosec

	// Stagger texts on the same unit — each one waits for the previous to finish.
	delay := 0
	for _, ft := range s.floatingTexts {
		if ft.coord == coord {
			delay += 20 // 20 frames between each text on same unit
		}
	}

	s.floatingTexts = append(s.floatingTexts, &floatingText{
		text:     txt,
		color:    col,
		rise:     ui.HexRadius + n,
		tick:     0,
		duration: int(1.2 * 60),
		delay:    delay,
		coord:    coord,
	})
}

func (s *Screen) showFloatingStat(coord ds.HexCoord, val int, labelOpt ...string) {
	col := decreasedStatValueColor
	txt := strconv.Itoa(val)
	if val > 0 {
		col = increasedStatValueColor
		txt = "+" + txt
	}

	if len(labelOpt) > 0 {
		txt += " " + labelOpt[0]
	}

	s.showFloatingText(coord, txt, col)
}

// updateFloatingTexts advances all floating text animations.
func (s *Screen) updateFloatingTexts() {
	alive := s.floatingTexts[:0]
	for _, ft := range s.floatingTexts {
		if ft.delay > 0 {
			ft.delay--
			alive = append(alive, ft)
			continue
		}
		ft.tick++
		if ft.tick < ft.duration {
			alive = append(alive, ft)
		}
	}
	s.floatingTexts = alive
}

// drawFloatingTexts renders all active floating text animations onto screen.
func (s *Screen) drawFloatingTexts(screen *ebiten.Image) {
	if len(s.floatingTexts) == 0 {
		return
	}

	tf := ui.TextFace(24)
	for _, ft := range s.floatingTexts {
		if ft.delay > 0 {
			continue // still waiting
		}

		t := float64(ft.tick) / float64(ft.duration)

		alpha := float32(1.0)
		if t > 0.7 {
			alpha = float32(1.0 - (t-0.7)/0.3)
		}

		offsetY := -40.0 * t

		// The camera over an open board may move while the text rises.
		centre := s.cellCentrePx(ft.coord)
		op := &text.DrawOptions{}
		op.GeoM.Translate(float64(centre.X), float64(centre.Y-ft.rise)+offsetY)
		op.ColorScale.ScaleWithColor(ft.color)
		op.ColorScale.ScaleAlpha(alpha)

		w, _ := text.Measure(ft.text, tf, 0)
		op.GeoM.Translate(-w/2, 0)

		text.Draw(screen, ft.text, tf, op)
	}
}
