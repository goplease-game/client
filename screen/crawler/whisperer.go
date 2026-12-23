package crawler

import (
	"fmt"
	"image/color"
	"math/rand/v2"
	"strconv"

	"github.com/ebitenui/ebitenui"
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
	whispererName     = "Varies - Waster of Mhisperers"
	whispererPortrait = "hood.png"

	talkPortrait = 72
	talkWidth    = 400 // the options of a talk
	talkLine     = 24
	talkText     = 16
	talkPad      = 10
	talkIcon     = 20 // the icon of a primaryOption

	// The secrets known show in a box under the mini-map, as wide as it is,
	// each on a line of its own.
	secretsGap  = 6
	secretsLine = 24
	secretsPad  = 6
	secretsText = 16
	secretsTick = 18 // the tick before a line with nothing left to do
)

var (
	whispererBg = ui.RGBFromHex("b39ad6")
	tickColor   = ui.RGBFromHex("6fcf5f")
)

// greetings are what the whisperer may open a talk with.
var greetings = []string{
	"What do you need?",
	"I knew you would come.",
	"It is hard to get lost in here.",
	"Not so loud. The walls listen, and I pay them to.",
	"You were three steps later than I was told.",
	"My little rats told me about you.",
	"Everyone is looking for something. I look for everyone.",
	"I know what is in your bag. Do not worry, I keep secrets. For a while.",
	"Knowledge is power. Power costs coins.",
	"I was never here. Neither were you.",
	"Ask. But first, show me the coins.",
	"The goblins are talking about you. Nothing flattering.",
	"Yes, the hood is necessary.",
	"I whisper because the echo in here is dreadful.",
	"You have a trustworthy face. A pity, that never ends well down here.",
	"I heard your boots two rooms ago.",
	"A secret shared is a secret sold.",
	"I would shake your hand, but I know where it has been.",
}

// secretOffer is a secret as the whisperer sells it: what the party asks
// for, and what it is told, as it is now: done is set once nothing is left to
// do about it.
type secretOffer struct {
	secret dungeon.Secret
	ask    string
	told   func(r *dungeon.Run) (str string, done bool)
}

// offers are the whisperer's secrets, in the order they are offered and
// shown.
var offers = []secretOffer{
	{dungeon.SecretLand, "I want to know about this place", func(r *dungeon.Run) (string, bool) {
		return fmt.Sprintf("Explored: %d%%", r.Explored()), r.Explored() == 100
	}},
	{dungeon.SecretFoes, "I want to know about the enemies", func(r *dungeon.Run) (string, bool) {
		left, all := r.FoesLeft()
		return fmt.Sprintf("Enemies left: %d of %d", left, all), left == 0
	}},
	{dungeon.SecretChests, "I want to know about the treasures", func(r *dungeon.Run) (string, bool) {
		left, all := r.ChestsLeft()
		return fmt.Sprintf("Chests left: %d of %d", left, all), left == 0
	}},
}

// doubts are what the party may say to the whisperer who has not told of the
// secret room, and confession is the answer, once paid for.
var doubts = []string{
	"You were not quite honest with us",
	"You left something out, didn't you?",
	"There is one more secret, isn't there?",
	"We have been everywhere. Almost",
	"Your numbers do not add up",
	"What are you not telling us?",
}

const confession = "Fine, fine. It is on your map now"

// whisper opens the talk with the whisperer.
func (s *Screen) whisper() {
	// Not what they said the last time.
	n := rand.IntN(len(greetings) - 1) //nolint:gosec // a greeting, not a secret
	if n >= s.greeting {
		n++
	}
	s.greeting = n

	coins := row(gearGap)
	options := column(gearGap)
	end := s.newParting(whispererFarewell)
	// Only those who come back with all the other secrets have doubts.
	doubt := ""
	if s.run.HoldsBack() {
		doubt = s.inPerson(oneOf(doubts))
	}
	var render func()
	sell := func(secret dungeon.Secret, ask string) {
		var buy func()
		price := s.run.SecretPrice(secret)
		if s.run.Coins() >= price {
			buy = func() {
				if s.run.Buy(secret) {
					playCoins()
					end.show(true)
					render()
				}
			}
		}
		options.AddChild(talkOption(coinsImage(gearCoins), fmt.Sprintf("%d - %s", price, ask), buy))
	}
	render = func() {
		s.showCoins(coins)

		options.RemoveChildren()
		for _, o := range offers {
			if s.run.Knows(o.secret) {
				str, _ := o.told(s.run)
				options.AddChild(talkOption(nil, str, nil))
				continue
			}
			sell(o.secret, o.ask)
		}
		switch {
		case s.run.ToldHideout() != nil:
			options.AddChild(talkOption(nil, confession, nil))
		case doubt != "":
			sell(dungeon.SecretHideout, doubt)
		}
	}
	render()

	s.openTalk(whispererName, whispererPortrait, greetings[n], coins, options, end.box)
}

// openTalk stops the party and opens a talk with name, who says line, content
// under it.
func (s *Screen) openTalk(name, portrait, line string, content ...widget.PreferredSizeLocateableWidget) {
	s.paused = true
	s.hoverPath = nil

	panel := ui.NewDialog(name, s.resume)
	panel.AddContent(row(gearGap*2, //nolint:mnd
		center(widget.NewGraphic(widget.GraphicOpts.Image(asset.Image(portrait, talkPortrait)))),
		center(label(line, talkText, gearLabelColor,
			widget.TextOpts.MaxWidth(talkWidth-talkPortrait-gearGap*2))), //nolint:mnd
	))
	panel.AddContent(content...)
	s.menu = &ebitenui.UI{Container: panel.Build()}
}

// showCoins shows in box how many coins the party has.
func (s *Screen) showCoins(box *widget.Container) {
	box.RemoveChildren()
	box.AddChild(center(widget.NewGraphic(widget.GraphicOpts.Image(coinsImage(gearCoins)))),
		center(label(strconv.Itoa(s.run.Coins()), talkText, gearLabelColor)))
}

// talkOption is a line of a talk to choose, icon before it unless it is nil.
// With no onClick it cannot be chosen.
func talkOption(icon *ebiten.Image, str string, onClick func()) *widget.Button {
	return talkButton(func(color.Color) *ebiten.Image { return icon }, str, talkStyle{
		bg: ui.ButtonImage(), text: ui.MenuButtonTextColor, hover: ui.MenuButtonHoverTextColor,
	}, onClick)
}

// primaryOption is a talkOption on a green button, the first to come to mind,
// with icon in the color of its text.
func primaryOption(icon asset.IconName, str string, onClick func()) *widget.Button {
	return talkButton(func(clr color.Color) *ebiten.Image { return asset.Icon(icon, talkIcon, clr) }, str, talkStyle{
		bg: ui.PrimaryButtonImage(), text: ui.PrimaryButtonTextColor, hover: ui.PrimaryButtonTextColor,
	}, onClick)
}

// talkStyle is how a line of a talk to choose looks.
type talkStyle struct {
	bg          *widget.ButtonImage
	text, hover color.Color
}

// talkButton is a line of a talk to choose in style, with what iconIn returns
// for the color of the text before it.
func talkButton(iconIn func(color.Color) *ebiten.Image, str string, style talkStyle, onClick func()) *widget.Button {
	line := func(clr color.Color) *ebiten.Image {
		icon := iconIn(clr)
		img := ebiten.NewImage(talkWidth-2*talkPad, talkLine) //nolint:mnd
		x := 0.0
		if icon != nil {
			op := &ebiten.DrawImageOptions{}
			op.GeoM.Translate(0, float64(talkLine-icon.Bounds().Dy())/2) //nolint:mnd
			img.DrawImage(icon, op)
			x = float64(icon.Bounds().Dx() + gearGap)
		}
		face := ui.TextFace(talkText)
		_, h := text.Measure(str, face, 0)
		drawText(img, str, face, x, (talkLine-h)/2, clr, 1, text.AlignStart) //nolint:mnd

		return img
	}

	btn := widget.NewButton(
		widget.ButtonOpts.Image(style.bg),
		widget.ButtonOpts.Graphic(&widget.GraphicImage{
			Idle:     line(style.text),
			Hover:    line(style.hover),
			Disabled: line(ui.DisabledButtonTextColor),
		}),
		widget.ButtonOpts.GraphicPadding(*widget.NewInsetsSimple(talkPad)),
		widget.ButtonOpts.ClickedHandler(func(_ *widget.ButtonClickedEventArgs) {
			if onClick != nil {
				onClick()
			}
		}),
		widget.ButtonOpts.CursorEnteredHandler(func(_ *widget.ButtonHoverEventArgs) {
			if onClick != nil {
				sfx.Play("button_hover.ogg")
			}
		}),
	)
	btn.GetWidget().Disabled = onClick == nil

	return btn
}

// drawWhisperer draws the one who sells secrets once the party has seen
// them, with a speech bubble over them while the cursor is.
func (s *Screen) drawWhisperer(screen *ebiten.Image) {
	if c, ok := s.run.Whisperer(); ok {
		s.drawSomeone(screen, c, asset.Image(whispererPortrait, portraitSize), whispererBg)
	}
}

// secretLine is a line under the mini-map, ticked if done.
type secretLine struct {
	text string
	done bool
}

// knownSecrets returns what the party knows of the level by the secrets it
// has bought, a line for each. Once nothing is left to do here one line says
// so in their place, with only those that say otherwise: there is a secret room.
func (s *Screen) knownSecrets() []secretLine {
	var lines []secretLine
	cleared := s.run.Cleared()
	if cleared && !s.run.Level.Rest {
		lines = append(lines, secretLine{"Level cleared!", true})
	}
	for _, o := range offers {
		if s.run.Knows(o.secret) {
			str, done := o.told(s.run)
			if !cleared || !done {
				lines = append(lines, secretLine{str, done})
			}
		}
	}

	return lines
}

// secretsHeight returns how much room n secrets take under the mini-map, the
// gap over them included.
func secretsHeight(n int) int {
	if n == 0 {
		return 0
	}

	return secretsGap + n*secretsLine + 2*secretsPad //nolint:mnd
}

// drawSecrets draws what the party knows of the level where the mini-map
// ends, whether the map shows or not.
func (s *Screen) drawSecrets(screen *ebiten.Image) {
	lines := s.knownSecrets()
	if len(lines) == 0 {
		return
	}
	var bg, edge, clr, tick color.Color = minimapBg, minimapEdge, textColor, tickColor
	if s.run.Cleared() {
		bg, edge = ui.SubtleGreenColor, ui.DarkenRGB(ui.SubtleGreenColor, 20) //nolint:mnd // as a primary button
		clr, tick = color.Black, color.Black
	}
	r := s.mini.rect(s.w, s.h)
	x, y := float32(r.Min.X), float32(r.Max.Y+secretsGap)
	h := float32(secretsHeight(len(lines)) - secretsGap)
	vector.FillRect(screen, x, y, minimapW, h, bg, false)
	vector.StrokeRect(screen, x+minimapBorder/2., y+minimapBorder/2., minimapW-minimapBorder, h-minimapBorder,
		minimapBorder, edge, false)
	face := ui.TextFace(secretsText)
	for i, l := range lines {
		left, top := float64(x)+minimapPad, float64(y)+secretsPad+float64(i*secretsLine)
		if l.done {
			op := &ebiten.DrawImageOptions{}
			op.GeoM.Translate(left, top+(secretsLine-secretsTick)/2)
			screen.DrawImage(asset.Icon(asset.IconCheck, secretsTick, tick), op)
		}
		_, th := text.Measure(l.text, face, 0)
		drawText(screen, l.text, face, left+secretsTick+secretsPad, top+(secretsLine-th)/2, clr, 1, text.AlignStart) //nolint:mnd
	}
}
