package crawler

import (
	"image"

	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// skillLift is how far above the others the card of a skill dragged is.
const skillLift = 6

// skillBar is a row of skills' cards in the gear window; first is which of the hero's
// abilities the first of them is.
type skillBar struct {
	cards *widget.Container
	first int
}

// skillDrag is a skill's card the player holds, to put it in another place in its row: in
// a battle the skills are in the order they have here.
type skillDrag struct {
	held  bool // the button went down on a card and is down still
	moved bool // it is dragged, and no click
	bar   int  // which of the bars it is in
	n     int  // its place there now
	press image.Point
	grip  int // how far from the left of the card it is held
	x     int // where the left of the card is
	// first is where the first card of the bar is, and pitch how far the next one is from it.
	first image.Rectangle
	pitch int
	img   *ebiten.Image
}

// handleDrag has the player drag the skills' cards.
func (g *gearView) handleDrag() {
	g.dragSkill(image.Pt(ebiten.CursorPosition()),
		inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft), ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft))
}

// dragSkill takes, drags or lets go of a card: the cursor is at p, and the button is
// down, or has just gone down. The others make way as the card passes them.
func (g *gearView) dragSkill(p image.Point, just, down bool) {
	d := &g.drag
	if !down {
		d.held, d.moved = false, false
		return
	}
	if just {
		g.takeSkill(p)
	}
	if !d.held {
		return
	}
	if by := p.Sub(d.press); by.X*by.X+by.Y*by.Y >= dragStart*dragStart {
		d.moved = true
	}
	if !d.moved {
		return
	}

	bar := g.bars[d.bar]
	left := d.first.Min.X
	d.x = min(max(p.X-d.grip, left), left+(len(bar.cards.Children())-1)*d.pitch)
	to := (d.x - left + d.pitch/2) / d.pitch
	if g.s.run.MoveAbility(g.hero, bar.first+d.n, bar.first+to) {
		d.n = to
		g.renderSkills()
	}
}

// takeSkill has the player hold the card at p, if there is one and another to change
// places with.
func (g *gearView) takeSkill(p image.Point) {
	d := &g.drag
	d.held, d.moved = false, false
	for b, bar := range g.bars {
		cards := bar.cards.Children()
		if len(cards) < 2 { //nolint:mnd
			continue
		}
		for n, c := range cards {
			if r := c.GetWidget().Rect; p.In(r) {
				d.held, d.bar, d.n, d.press, d.grip = true, b, n, p, p.X-r.Min.X
				d.first = cards[0].GetWidget().Rect
				d.pitch = cards[1].GetWidget().Rect.Min.X - d.first.Min.X
			}
		}
	}
}

// drawDrag draws the card dragged where it is held, and its place dark. The window is on
// screen already.
func (g *gearView) drawDrag(screen *ebiten.Image) {
	d := &g.drag
	if !d.moved {
		return
	}
	r := d.first.Add(image.Pt(d.n*d.pitch, 0))
	if d.img == nil {
		d.img = ebiten.NewImage(r.Dx(), r.Dy())
	}
	card, _ := screen.SubImage(r).(*ebiten.Image)
	d.img.Clear()
	d.img.DrawImage(card, nil)
	vector.FillRect(screen, float32(r.Min.X), float32(r.Min.Y), float32(r.Dx()), float32(r.Dy()), dragHole, false)
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(float64(d.x), float64(r.Min.Y-skillLift))
	screen.DrawImage(d.img, op)
}
