package ui

import (
	"image/color"
	"math"
	"math/rand/v2"
	"slices"

	"github.com/ebitenui/ebitenui/widget"
	"github.com/goplease-game/client/asset"
	"github.com/goplease-game/client/sfx"
	"github.com/hajimehoshi/ebiten/v2"
)

const (
	// menuSlideInset is how far a sliding label stops short of the
	// button's right edge.
	menuSlideInset = 22
	// menuSlideTime is how quickly a sliding label eases to where it goes:
	// it covers about two thirds of the way in this many seconds.
	menuSlideTime = 0.035
	// menuIconMargin is the room a sliding button's icon leaves above and
	// below it: the icon takes the rest of the button's height.
	menuIconMargin = 7
	// menuIconMax caps the icon's size on a tall button; below menuIconMin
	// it is left out.
	menuIconMax = 32
	menuIconMin = 14
	// menuMinSlide is how far the text slides at least, when an icon has
	// to come in beside it: closer to the edge than menuSlideInset, for a
	// wide text.
	menuMinSlide = 10
	// menuIconSlide is how far from its place the icon starts.
	menuIconSlide = 24
	// menuIconGap is the space between a sliding button's icon and its
	// text.
	menuIconGap = 10
	// menuPadY is the space above and below a menu button's text;
	// menuThinPadY a thin button's.
	menuPadY     = 15
	menuThinPadY = 8
)

// MenuButton is the main menu's button: text of the given size that grows
// a little and shifts down under the cursor, with the hover sound. It
// fills the width of a vertical RowLayout. onEnter and onExit, if set, run
// when the cursor enters and leaves it. The text may hold InlineIcon icons.
func MenuButton(text string, size float64, onEnter, onExit func(), clickHandler widget.ButtonClickedHandlerFunc) *widget.Button {
	b, _ := menuButton(text, size, menuPadY, ButtonImage(), &widget.ButtonTextColor{
		Idle:    MenuButtonTextColor,
		Hover:   MenuButtonHoverTextColor,
		Pressed: MenuButtonTextColor,
	}, onEnter, onExit, clickHandler)

	return b
}

// SlidingMenuButton is a MenuButton whose text slides over to the button's
// right edge while the cursor is over it, toward what shows beside the
// button, and back once the cursor leaves. Update moves it: call it every
// tick.
type SlidingMenuButton struct {
	*widget.Button

	label     *menuLabel
	icon      asset.IconName // drawn in the room the text leaves; "" for none
	pic       string         // a picture drawn as the icon if there is none
	pics      []string       // those pic is one of: another each time the cursor comes
	noticed   bool           // whether the button was hovered at the last Update
	iconPx    int            // the icon's side, as hoverShift found room for it
	reach     float64        // how far the text goes when hovered: below 0 when left
	left      bool           // the text, and with it the icon, goes left
	iconColor color.Color
}

// NewSlidingMenuButton creates a SlidingMenuButton; the arguments are
// MenuButton's.
func NewSlidingMenuButton(text string, size float64, onEnter, onExit func(), clickHandler widget.ButtonClickedHandlerFunc) *SlidingMenuButton {
	return newSlidingMenuButton(text, size, menuPadY, ButtonImage(), MenuButtonTextColor, MenuButtonHoverTextColor, onEnter, onExit, clickHandler)
}

// NewThinSlidingMenuButton is NewSlidingMenuButton with less room above
// and below the text, for the menu's lesser buttons.
func NewThinSlidingMenuButton(text string, size float64, onEnter, onExit func(), clickHandler widget.ButtonClickedHandlerFunc) *SlidingMenuButton {
	return newSlidingMenuButton(text, size, menuThinPadY, ButtonImage(), MenuButtonTextColor, MenuButtonHoverTextColor, onEnter, onExit, clickHandler)
}

// NewPrimarySlidingMenuButton is NewSlidingMenuButton in the primary button's colours,
// for the entry the player most likely came for.
func NewPrimarySlidingMenuButton(text string, size float64, onEnter, onExit func(), clickHandler widget.ButtonClickedHandlerFunc) *SlidingMenuButton {
	return newSlidingMenuButton(text, size, menuPadY, PrimaryButtonImage(), PrimaryButtonTextColor, PrimaryButtonTextColor, onEnter, onExit, clickHandler)
}

func newSlidingMenuButton(
	text string, size float64, padY int, img *widget.ButtonImage, idle, hover color.Color,
	onEnter, onExit func(), clickHandler widget.ButtonClickedHandlerFunc,
) *SlidingMenuButton {
	// Disabled only while it is quiet (see SetQuiet), it looks idle then.
	img.Disabled = img.Idle
	b, l := menuButton(text, size, padY, img, &widget.ButtonTextColor{
		Idle:     idle,
		Hover:    hover,
		Pressed:  idle,
		Disabled: idle,
	}, onEnter, onExit, clickHandler)

	return &SlidingMenuButton{Button: b, label: l, iconColor: hover}
}

// SetQuiet makes the button, while quiet, take no notice of the cursor,
// with no hover look, sound or slide, nor of clicks, though it looks as
// ever: for a button on the move. One the cursor is over when it stops
// being quiet takes notice once the cursor comes back onto it.
func (b *SlidingMenuButton) SetQuiet(quiet bool) {
	b.GetWidget().Disabled = quiet
}

// WithIcon gives the button an icon, nearly as tall as the button, which
// fades in just right of the text as the text slides right, between it and
// the button's edge (left of it, if SlidingLeft). Draw draws it.
func (b *SlidingMenuButton) WithIcon(name asset.IconName) *SlidingMenuButton {
	b.icon = name

	return b
}

// WithPictures is WithIcon with pictures, white on clear, of the game's data: another of
// them each time the cursor comes over the button.
func (b *SlidingMenuButton) WithPictures(paths ...string) *SlidingMenuButton {
	b.icon, b.pics = "", paths
	b.nextPicture()

	return b
}

// nextPicture has any of the button's pictures but the one it shows be its icon.
func (b *SlidingMenuButton) nextPicture() {
	others := slices.DeleteFunc(slices.Clone(b.pics), func(p string) bool { return p == b.pic })
	if len(others) > 0 {
		b.pic = others[rand.IntN(len(others))] //nolint:gosec // a picture, not a secret
	}
}

// hasIcon reports whether an icon comes in beside the text.
func (b *SlidingMenuButton) hasIcon() bool { return b.icon != "" || b.pic != "" }

// SlidingLeft makes the text slide left instead, to just right of the icon
// at the left edge: for a button that goes back.
func (b *SlidingMenuButton) SlidingLeft() *SlidingMenuButton {
	b.left = true

	return b
}

// Draw draws the button's icon, if it has one, as far in as the text has
// moved: none while the text is centred, all of it just beside the text,
// on the side it moved to, once it has made room there.
func (b *SlidingMenuButton) Draw(screen *ebiten.Image) {
	r := b.GetWidget().Rect
	s := b.iconPx
	if !b.hasIcon() || b.reach == 0 || s <= 0 {
		return
	}
	p := min(1, b.label.shift/b.reach) // shift and reach share a sign
	if p <= 0 {
		return
	}

	// Just beside the text, wherever the text is now, coming in from the
	// middle of the button.
	w, _ := b.Text().PreferredSize()
	textX := float64(r.Min.X) + float64(r.Dx()-w)/2 + b.label.shift //nolint:mnd // centred
	x := textX + float64(w+menuIconGap) - (1-p)*menuIconSlide
	if b.left {
		x = textX - float64(menuIconGap+s) + (1-p)*menuIconSlide
	}
	y := float64(r.Min.Y + (r.Dy()-s)/2 + b.label.lift) //nolint:mnd // centred

	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(x, y)
	op.ColorScale.ScaleAlpha(float32(p))
	if b.icon == "" {
		op.ColorScale.ScaleWithColor(b.iconColor)
		screen.DrawImage(asset.Image(b.pic, s), op)

		return
	}
	// Drawn at the button's height: Icon draws each size once and keeps it.
	screen.DrawImage(asset.Icon(b.icon, s, b.iconColor), op)
}

// Update eases the text toward the right edge (the left, if SlidingLeft)
// while the button is hovered,
// and back to the middle once it is not.
func (b *SlidingMenuButton) Update() {
	l := b.label
	if l.hovered && !b.noticed {
		b.nextPicture()
	}
	b.noticed = l.hovered
	target := 0.0
	if l.hovered {
		target = b.hoverShift()
		b.reach = target
	}
	if l.shift == target {
		return
	}

	l.shift = SlideToward(l.shift, target)
	l.apply()
}

// Reset puts the text back in the middle at once, as if the cursor had
// left: for a button taken off screen while hovered, which hears no exit.
func (b *SlidingMenuButton) Reset() {
	b.label.hovered, b.label.lift, b.label.shift = false, 0, 0
	b.label.apply()
}

// hoverShift is how far right the text goes while the button is hovered:
// over toward the right edge, until just the icon fits between them, or,
// below 0, if SlidingLeft, toward the left edge.
func (b *SlidingMenuButton) hoverShift() float64 {
	// The text is centred: half the room it leaves is how far it can go.
	// Its padding nets to zero, so this is the text's own width.
	w, _ := b.Text().PreferredSize()
	r := b.GetWidget().Rect
	room := float64(r.Dx()-w) / 2 //nolint:mnd // either side of the text
	b.iconPx = 0
	if !b.hasIcon() {
		return b.toward(max(0, room-menuSlideInset))
	}

	// Room for the icon, and the inset, beside the text. With too little,
	// the text still slides menuMinSlide, and the icon goes nearer the edge
	// and, if it must, gets smaller; too small, and it is left out.
	s := min(menuIconMax, r.Dy()-2*menuIconMargin) //nolint:mnd // above and below
	shift := room - float64(menuSlideInset+s+menuIconGap)
	if shift < menuMinSlide {
		shift = menuMinSlide
		s = min(s, int(room)-menuMinSlide-menuIconMargin-menuIconGap)
	}
	if s < menuIconMin {
		return b.toward(max(0, room-menuSlideInset))
	}
	b.iconPx = s

	return b.toward(shift)
}

// toward is shift, toward the side the text goes: below 0 if SlidingLeft.
func (b *SlidingMenuButton) toward(shift float64) float64 {
	if b.left {
		return -shift
	}

	return shift
}

// SlideToward takes one tick's step of a quick slide from x to target, in
// pixels, as a sliding menu button's text moves: fast at first, slowing as
// it arrives, and there once it is under half a pixel away.
func SlideToward(x, target float64) float64 {
	x += (target - x) * (1 - math.Exp(-1/(menuSlideTime*float64(ebiten.TPS()))))
	if math.Abs(target-x) < 0.5 { //nolint:mnd // under half a pixel: there
		return target
	}

	return x
}

// menuLabel is where a menu button's text sits: a pixel lower while the
// button is hovered or pressed, and, on a SlidingMenuButton, shifted right.
type menuLabel struct {
	button  *widget.Button
	hovered bool
	lift    int
	shift   float64
}

// apply moves the text where the label says. Right takes back what Left
// gives, and Bottom what Top gives, so the text's size stays the same.
func (l *menuLabel) apply() {
	s := int(math.Round(l.shift))
	l.button.Text().SetPadding(&widget.Insets{Left: s, Right: -s, Top: l.lift, Bottom: -l.lift})
}

// AccentMenuButton is a MenuButton in the primary button's colours, for an
// entry the player should notice among the others.
func AccentMenuButton(text string, size float64, clickHandler widget.ButtonClickedHandlerFunc) *widget.Button {
	b, _ := menuButton(text, size, menuPadY, PrimaryButtonImage(), &widget.ButtonTextColor{
		Idle:    PrimaryButtonTextColor,
		Hover:   PrimaryButtonTextColor,
		Pressed: PrimaryButtonTextColor,
	}, nil, nil, clickHandler)

	return b
}

func menuButton(
	text string, size float64, padY int, img *widget.ButtonImage, textColor *widget.ButtonTextColor,
	onEnter, onExit func(), clickHandler widget.ButtonClickedHandlerFunc,
) (*widget.Button, *menuLabel) {
	tf := WithInlineIcons(TextFace(size))
	tfHover := WithInlineIcons(TextFace(size + 2)) //nolint:mnd
	var button *widget.Button
	label := &menuLabel{}
	button = widget.NewButton(
		widget.ButtonOpts.WidgetOpts(
			widget.WidgetOpts.LayoutData(widget.RowLayoutData{
				Position: widget.RowLayoutPositionCenter,
				Stretch:  true,
			}),
		),
		widget.ButtonOpts.Image(img),
		widget.ButtonOpts.Text(text, &tf, textColor),
		widget.ButtonOpts.TextPadding(&widget.Insets{Left: 45, Right: 45, Top: padY, Bottom: padY}), //nolint:mnd
		widget.ButtonOpts.PressedHandler(func(_ *widget.ButtonPressedEventArgs) {
			label.lift = 1
			label.apply()
			button.GetWidget().CustomData = true
		}),
		widget.ButtonOpts.ReleasedHandler(func(_ *widget.ButtonReleasedEventArgs) {
			label.lift = 0
			label.apply()
			button.GetWidget().CustomData = false
		}),
		widget.ButtonOpts.ClickedHandler(clickHandler),
		widget.ButtonOpts.CursorEnteredHandler(func(_ *widget.ButtonHoverEventArgs) {
			sfx.Play("button_hover.ogg")
			label.hovered, label.lift = true, 1
			label.apply()
			button.Text().SetFace(&tfHover)
			if onEnter != nil {
				onEnter()
			}
			button.GetWidget().Render(nil)
		}),
		widget.ButtonOpts.CursorExitedHandler(func(_ *widget.ButtonHoverEventArgs) {
			label.hovered, label.lift = false, 0
			label.apply()
			button.Text().SetFace(&tf)
			if onExit != nil {
				onExit()
			}
		}),
	)

	// Keep the button the size it has with the hover text, hovered or not:
	// a menu laid out again while the cursor is over a button must not grow
	// and shift. Validate builds the button's text to measure it with; the
	// screen validates the button again when it is added.
	button.Validate()
	button.Text().SetFace(&tfHover)
	w, h := button.PreferredSize()
	button.Text().SetFace(&tf)
	button.GetWidget().MinWidth, button.GetWidget().MinHeight = w, h
	label.button = button

	return button, label
}
