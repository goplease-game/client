package crawler

import (
	"fmt"
	"image/color"
	"slices"
	"strconv"

	"github.com/ebitenui/ebitenui/widget"
	"github.com/goplease-game/client/asset"
	dungeon "github.com/goplease-game/client/crawler"
	"github.com/goplease-game/client/sfx"
	"github.com/goplease-game/client/ui"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	// The heroes' cards stand in a column under the level's name, each cardW
	// by cardH.
	cardsTop     = 58
	cardW        = 200
	cardH        = 64
	cardGap      = 6
	cardPad      = 8
	cardPortrait = 48
	cardName     = 16
	cardStat     = 14
	cardStatIcon = 14
	// gearX is where the gear window's content begins: the cards touch its
	// frame, and the card of the hero shown reaches over the frame into it.
	gearX = hudPadding + cardW + ui.PanelBorder

	cardBg = "3f5a75" // of a card that is not a part of the gear window
)

// heroCardState is what a hero's card shows.
type heroCardState struct {
	name, portrait     string
	hp, maxHP, atk, mp int
	bg                 color.Color // of the disc under the portrait, nil for a hero's
}

// friendCard returns what the card of the one of the farm who goes with the party shows, empty
// if nobody does. They have no gear, so there is nothing to click on it for.
func friendCard(run *dungeon.Run) heroCardState {
	f, ok := run.Friend()
	if !ok {
		return heroCardState{}
	}
	hp, atk := f.StatsOn(run.Depth())

	return heroCardState{name: f.Name, portrait: f.Portrait, hp: hp, maxHP: hp, atk: atk, mp: f.MP, bg: farmBg}
}

// heroCards returns what the cards of the heroes of run show now, by hero.
func heroCards(run *dungeon.Run, heroes []Hero) []heroCardState {
	cards := make([]heroCardState, run.Heroes())
	for i := range cards {
		st := run.Stats(i)
		cards[i] = heroCardState{hp: st.HP, maxHP: st.MaxHP, atk: st.ATK, mp: st.MP}
		if i < len(heroes) {
			cards[i].name, cards[i].portrait = heroes[i].Name, heroes[i].Portrait
		}
	}

	return cards
}

// updateCards shows the heroes as they are now, and the things of use in the
// dungeon under them, if anything has changed since the cards were made.
func (s *Screen) updateCards() {
	cards, friend, tools := heroCards(s.run, s.heroes), friendCard(s.run), s.tools()
	if slices.Equal(cards, s.cardsShown) && friend == s.friendShown && slices.Equal(tools, s.toolsShown) {
		return
	}
	s.cardsShown, s.friendShown, s.toolsShown = cards, friend, tools
	s.fillCards(s.cardsBox, -1, func(hero int) {
		if !s.drag.moved {
			s.openGear(hero)
		}
	})
	if friend.name != "" {
		s.cardsBox.AddChild(heroCard(friend, false, nil))
	}
	if len(tools) > 0 {
		s.cardsBox.AddChild(s.toolsRow(tools))
	}
}

// fillCards puts the heroes' cards in box anew; that of hero open is a tab
// of the window to the right of them. A click on another calls onClick.
func (s *Screen) fillCards(box *widget.Container, open int, onClick func(hero int)) {
	box.RemoveChildren()
	for i, c := range heroCards(s.run, s.heroes) {
		box.AddChild(heroCard(c, i == open, func() { onClick(i) }))
	}
	box.RequestRelayout()
}

// cardsColumn is an empty column for the heroes' cards. top and left are how
// far it is from the edges of what it is in.
func cardsColumn(left, top int) *widget.Container {
	box := column(cardGap)
	box.GetWidget().LayoutData = widget.AnchorLayoutData{
		HorizontalPosition: widget.AnchorLayoutPositionStart,
		VerticalPosition:   widget.AnchorLayoutPositionStart,
		Padding:            &widget.Insets{Left: left, Top: top},
	}

	return box
}

// heroCard is the card of a hero: their portrait, name, HP, ATK and MP. An
// open one is wider, to reach the window it is a tab of, and looks as that
// does. onClick is nil if there is nothing to click on it for.
func heroCard(c heroCardState, open bool, onClick func()) *widget.Container {
	w, bg := cardW, cardBg
	if open {
		w, bg = cardW+ui.PanelBorder, ui.PanelContentBg
	}
	card, inner := ui.NoiseContainer(bg, widget.ContainerOpts.Layout(widget.NewRowLayout(
		widget.RowLayoutOpts.Padding(widget.NewInsetsSimple(cardPad)),
		widget.RowLayoutOpts.Spacing(cardPad),
	)))
	card.GetWidget().MinWidth, card.GetWidget().MinHeight = w, cardH

	inner.AddChild(heroLook(c)...)
	if open || onClick == nil {
		return card
	}

	// The clicks are the card's own: nothing in it takes any.
	widget.WidgetOpts.MouseButtonClickedHandler(func(_ *widget.WidgetMouseButtonClickedEventArgs) {
		onClick()
	})(card.GetWidget())
	widget.WidgetOpts.CursorEnterHandler(func(_ *widget.WidgetCursorEnterEventArgs) {
		sfx.Play("button_hover.ogg")
	})(card.GetWidget())

	return card
}

// heroLook is what a hero's card tells: their portrait, and their name over HP, ATK
// and MP.
func heroLook(c heroCardState) []widget.PreferredSizeLocateableWidget {
	return []widget.PreferredSizeLocateableWidget{
		center(widget.NewGraphic(widget.GraphicOpts.Image(cardPicture(c)))),
		center(column(4, //nolint:mnd
			label(shortened(c.name, cardName, cardW-cardPortrait-3*cardPad), cardName, tipTitleColor), //nolint:mnd
			row(cardPad,
				cardStatLine("heart.png", fmt.Sprintf("%d/%d", c.hp, c.maxHP)),
				cardStatLine("hit.png", strconv.Itoa(c.atk)),
				cardStatLine("walk.png", strconv.Itoa(c.mp))),
		)),
	}
}

// cardStatLine is a stat on a card: its icon and how much it is.
func cardStatLine(icon, str string) widget.PreferredSizeLocateableWidget {
	return center(row(3, //nolint:mnd
		center(widget.NewGraphic(widget.GraphicOpts.Image(asset.Image(icon, cardStatIcon)))),
		center(label(str, cardStat, gearLabelColor))))
}

// cardPicture is a hero's portrait on a disc, as they are on the level.
func cardPicture(c heroCardState) *ebiten.Image {
	img := ebiten.NewImage(cardPortrait, cardPortrait)
	const r = cardPortrait / 2
	bg := c.bg
	if bg == nil {
		bg = heroBg
	}
	vector.FillCircle(img, r, r, r, bg, true)

	const inset = 4
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(inset, inset)
	img.DrawImage(ui.PortraitImage(c.portrait, cardPortrait-2*inset), op)

	return img
}

// shortened returns str, cut to fit width pixels at size.
func shortened(str string, size float64, width int) string {
	face := ui.TextFace(size)
	fits := func(str string) bool {
		w, _ := text.Measure(str, face, 0)
		return w <= float64(width)
	}
	if fits(str) {
		return str
	}
	runes := []rune(str)
	for len(runes) > 0 && !fits(string(runes)+"…") {
		runes = runes[:len(runes)-1]
	}

	return string(runes) + "…"
}
