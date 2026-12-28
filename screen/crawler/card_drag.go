package crawler

import (
	"image"
	"image/color"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	// dragStart is how many pixels the cursor goes with the button down before
	// it drags a hero's card: less is a click.
	dragStart = 6
	// dragLift is how far to the right of the others a card dragged is.
	dragLift = 8
)

// dragHole is laid over the place a card dragged would go to.
var dragHole = color.NRGBA{A: 150}

// cardDrag is a hero's card the player holds, to put it in another place: the
// heroes take their turns in a battle in the order of their cards.
type cardDrag struct {
	held  bool // the button went down on a card and is down still
	moved bool // it is dragged, and no click
	hero  int  // whose card it is, as the heroes are now
	press image.Point
	grip  int // how far down the card it is held
	y     int // where the top of the card is
	img   *ebiten.Image
}

// cardRect returns where on the screen the card of hero i is.
func cardRect(i int) image.Rectangle {
	y := cardsTop + i*(cardH+cardGap)
	return image.Rect(hudPadding, y, hudPadding+cardW, y+cardH)
}

// handleDrag has the player drag the heroes' cards.
func (s *Screen) handleDrag() {
	s.dragCard(image.Pt(ebiten.CursorPosition()),
		inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft), ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft))
}

// dragCard takes, drags or lets go of a card: the cursor is at p, and the button
// is down, or has just gone down. The others make way as the card passes them.
func (s *Screen) dragCard(p image.Point, just, down bool) {
	d := &s.drag
	if !down {
		d.held, d.moved = false, false
		return
	}
	if just {
		d.held, d.moved = false, false
		for i := range s.run.Heroes() {
			if r := cardRect(i); p.In(r) {
				d.held, d.hero, d.press, d.grip = true, i, p, p.Y-r.Min.Y
			}
		}
	}
	n := s.run.Heroes()
	if !d.held || n < 2 || d.hero >= n {
		return
	}
	if by := p.Sub(d.press); by.X*by.X+by.Y*by.Y >= dragStart*dragStart {
		d.moved = true
	}
	if !d.moved {
		return
	}

	d.y = min(max(p.Y-d.grip, cardRect(0).Min.Y), cardRect(n-1).Min.Y)
	const pitch = cardH + cardGap
	to := (d.y - cardsTop + pitch/2) / pitch
	if s.run.MoveHero(d.hero, to) {
		h := s.heroes[d.hero]
		s.heroes = slices.Insert(slices.Delete(s.heroes, d.hero, d.hero+1), to, h)
		d.hero = to
	}
}

// drawDrag draws the card dragged where it is held, and its place dark. The
// cards are on screen already.
func (s *Screen) drawDrag(screen *ebiten.Image) {
	d := &s.drag
	if !d.moved || s.menu != nil || s.pending != nil {
		return
	}
	if d.img == nil {
		d.img = ebiten.NewImage(cardW, cardH)
	}
	r := cardRect(d.hero)
	card, _ := screen.SubImage(r).(*ebiten.Image)
	d.img.Clear()
	d.img.DrawImage(card, nil)
	vector.FillRect(screen, float32(r.Min.X), float32(r.Min.Y), cardW, cardH, dragHole, false)
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(float64(r.Min.X+dragLift), float64(d.y))
	screen.DrawImage(d.img, op)
}
