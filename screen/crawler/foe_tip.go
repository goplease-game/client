package crawler

import (
	"cmp"
	"image"
	"strconv"

	"github.com/ebitenui/ebitenui/widget"
	dungeon "github.com/goplease-game/client/crawler"
	"github.com/goplease-game/client/ui"
	"github.com/hajimehoshi/ebiten/v2"
)

// foeCard is what the card of a foe tells.
type foeCard struct {
	name           string
	hp, maxHP, atk int
}

// foeTip is the picture of the card of the foe last under the cursor.
type foeTip struct {
	of  foeCard
	img *ebiten.Image
}

// foeUnderCursor returns what the card of the foe under the cursor tells, and where on the
// screen the foe is; ok is false if the party knows of none there.
func (s *Screen) foeUnderCursor() (c foeCard, x, y float64, ok bool) {
	if !s.hoverOK {
		return foeCard{}, 0, 0, false
	}
	for _, p := range s.run.Packs() {
		if p.Hiding() {
			continue
		}
		for _, e := range p.Enemies {
			if p.Hunting() {
				at, next, t, _, _ := s.run.Hunter()
				if s.hover != at && s.hover != next || s.sightAlpha(at, next, t) == 0 {
					continue
				}
				x, y = s.toScreen(between(at, next, t))
			} else {
				if s.hover != e.Cell || s.tokenAlpha(e.Cell) == 0 {
					continue
				}
				x, y = s.cellScreen(e.Cell)
			}

			return s.foeCard(e), x, y, true
		}
	}

	return foeCard{}, 0, 0, false
}

// foeCard returns what the card of e tells: how tough it is in a battle.
func (s *Screen) foeCard(e dungeon.Enemy) foeCard {
	hp, atk := e.StatsOn(s.run.Depth())

	return foeCard{name: e.Name(), hp: cmp.Or(e.HP, hp), maxHP: hp, atk: atk}
}

// drawFoeTip draws the card of the foe under the cursor over it, or under it at the top of
// the screen, for the player to see whether the fight is worth it.
func (s *Screen) drawFoeTip(screen *ebiten.Image) {
	if s.menu != nil || s.run.Fighting() {
		return
	}
	c, x, y, ok := s.foeUnderCursor()
	if !ok {
		return
	}
	if s.foeTip.img == nil || s.foeTip.of != c {
		s.foeTip = foeTip{of: c, img: c.picture()}
	}

	const gap = 4 // between the foe and the shadow of the card
	size := s.foeTip.img.Bounds().Size()
	w, h := float64(size.X), float64(size.Y)
	top := y - portraitSize/2 - gap - h
	if top < 0 {
		top = y + portraitSize/2 + gap
	}
	left := max(0, min(x-w/2, float64(s.w)-w)) //nolint:mnd
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(float64(int(left)), float64(int(top)))
	screen.DrawImage(s.foeTip.img, op)
}

// picture returns the card drawn, with its shadow.
func (c foeCard) picture() *ebiten.Image {
	const size, gap = 16, 12
	hp := strconv.Itoa(c.hp)
	if c.hp < c.maxHP {
		hp += "/" + strconv.Itoa(c.maxHP)
	}
	inner := cardBox()
	inner.AddChild(label(c.name, size, tipTitleColor),
		row(gap, cardStatLine("hit.png", strconv.Itoa(c.atk)), cardStatLine("heart.png", hp)))

	return drawnCard(ui.Shadowed(inner))
}

// drawnCard returns a picture of card.
func drawnCard(card *widget.Container) *ebiten.Image {
	card.Validate()
	w, h := card.PreferredSize()
	card.SetLocation(image.Rect(0, 0, w, h))
	img := ebiten.NewImage(w, h)
	card.Render(img)

	return img
}
