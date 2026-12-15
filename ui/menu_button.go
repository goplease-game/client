package ui

import (
	"math"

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
	// menuIconSlide is how far left of its place the icon starts.
	menuIconSlide = 24
	// menuIconGap is the space between a sliding button's icon and its
	// text.
	menuIconGap = 10
)

// MenuButton is the main menu's button: text of the given size that grows
// a little and shifts down under the cursor, with the hover sound. It
// fills the width of a vertical RowLayout. onEnter and onExit, if set, run
// when the cursor enters and leaves it. The text may hold InlineIcon icons.
func MenuButton(text string, size float64, onEnter, onExit func(), clickHandler widget.ButtonClickedHandlerFunc) *widget.Button {
	b, _ := menuButton(text, size, ButtonImage(), &widget.ButtonTextColor{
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

	label *menuLabel
	icon  asset.IconName // drawn in the room the text leaves; "" for none
	reach float64        // how far the text goes right when hovered
}

// NewSlidingMenuButton creates a SlidingMenuButton; the arguments are
// MenuButton's.
func NewSlidingMenuButton(text string, size float64, onEnter, onExit func(), clickHandler widget.ButtonClickedHandlerFunc) *SlidingMenuButton {
	b, l := menuButton(text, size, ButtonImage(), &widget.ButtonTextColor{
		Idle:    MenuButtonTextColor,
		Hover:   MenuButtonHoverTextColor,
		Pressed: MenuButtonTextColor,
	}, onEnter, onExit, clickHandler)

	return &SlidingMenuButton{Button: b, label: l}
}

// WithIcon gives the button an icon, nearly as tall as the button, which
// slides in from the left and fades in just left of the text, following it
// as it slides right. Draw draws it.
func (b *SlidingMenuButton) WithIcon(name asset.IconName) *SlidingMenuButton {
	b.icon = name

	return b
}

// Draw draws the button's icon, if it has one, as far in as the text has
// moved: none while the text is centred, all of it just left of the text
// once the text has made room.
func (b *SlidingMenuButton) Draw(screen *ebiten.Image) {
	r := b.GetWidget().Rect
	s := r.Dy() - 2*menuIconMargin //nolint:mnd // above and below
	if b.icon == "" || b.label.shift <= 0 || b.reach <= 0 || s <= 0 {
		return
	}

	// Drawn at the button's height: Icon draws each size once and keeps it.
	icon := asset.Icon(b.icon, s, MenuButtonHoverTextColor)
	p := min(1, b.label.shift/b.reach)
	// Just left of the text, wherever the text is now.
	w, _ := b.Text().PreferredSize()
	textX := float64(r.Min.X) + float64(r.Dx()-w)/2 + b.label.shift //nolint:mnd // centred
	x := textX - float64(menuIconGap+s) - (1-p)*menuIconSlide
	y := float64(r.Min.Y + (r.Dy()-s)/2 + b.label.lift) //nolint:mnd // centred

	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(x, y)
	op.ColorScale.ScaleAlpha(float32(p))
	screen.DrawImage(icon, op)
}

// Update eases the text toward the right edge while the button is hovered,
// and back to the middle once it is not.
func (b *SlidingMenuButton) Update() {
	l := b.label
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

// hoverShift is how far right the text goes while the button is hovered:
// over to the right edge.
func (b *SlidingMenuButton) hoverShift() float64 {
	// The text is centred: half the room it leaves is how far it can go.
	// Its padding nets to zero, so this is the text's own width.
	w, _ := b.Text().PreferredSize()

	return max(0, float64(b.GetWidget().Rect.Dx()-w)/2-menuSlideInset)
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
	b, _ := menuButton(text, size, primaryButtonImage(), &widget.ButtonTextColor{
		Idle:    PrimaryButtonTextColor,
		Hover:   PrimaryButtonTextColor,
		Pressed: PrimaryButtonTextColor,
	}, nil, nil, clickHandler)

	return b
}

func menuButton(
	text string, size float64, img *widget.ButtonImage, textColor *widget.ButtonTextColor,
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
		widget.ButtonOpts.TextPadding(&widget.Insets{Left: 45, Right: 45, Top: 15, Bottom: 15}), //nolint:mnd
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
