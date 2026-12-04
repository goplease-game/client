package screen

import (
	"context"
	"errors"
	"image/color"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/widget"
	contentclient "github.com/goplease-game/client/content-client"
	"github.com/goplease-game/client/sfx"
	"github.com/goplease-game/client/ui"
	"github.com/goplease-game/game-server/party"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"golang.org/x/image/colornames"
)

const contentRequestTimeout = 10 * time.Second

var (
	rosterErrorColor    = ui.RGBFromHex(badColor)
	rosterSlotColor     = ui.RGBFromHex("4a6785") // empty slots, panes
	rosterSlotHover     = ui.RGBFromHex("587592")
	rosterSelectedColor = colornames.Gold
	rosterTitleColor    = ui.RGBFromHex("244463") // the panel title's color
)

// jobs runs content-server requests off the UI goroutine and hands their
// results back to it: each request returns a callback that Update runs
// through apply, so widgets are only ever touched from the UI goroutine.
type jobs struct {
	done chan func()
}

func newJobs() *jobs {
	return &jobs{done: make(chan func(), 16)} //nolint:mnd // more than a screen ever has in flight
}

// run performs work in the background with a timeout.
func (j *jobs) run(work func(ctx context.Context) func()) {
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), contentRequestTimeout)
		defer cancel()

		j.done <- work(ctx)
	}()
}

// apply runs the callbacks of finished requests. Call it from Update.
func (j *jobs) apply() {
	for {
		select {
		case f := <-j.done:
			if f != nil {
				f()
			}
		default:
			return
		}
	}
}

// requestErrorText turns a failed request into a line for the player.
func requestErrorText(action string, err error) string {
	var inputErr *contentclient.InputError
	switch {
	case errors.As(err, &inputErr):
		msgs := make([]string, 0, len(inputErr.Fields))
		for field, msg := range inputErr.Fields {
			msgs = append(msgs, fieldMessage(field, msg))
		}
		return strings.Join(msgs, "\n")
	case errors.Is(err, contentclient.ErrUnauthorized):
		return "Your session has expired. Sign in again to " + action + "."
	case errors.Is(err, contentclient.ErrNotFound):
		return "This party no longer exists."
	case errors.Is(err, contentclient.ErrPartyLimit):
		return "You already have as many parties as allowed."
	default:
		return "Could not " + action + ". Check your connection and try again."
	}
}

// fieldMessage joins a field of an input error or a rule problem with its
// message into a sentence for the player.
func fieldMessage(field, msg string) string {
	switch {
	case field == "" || field == "unit":
		return capitalize(msg)
	case strings.HasPrefix(field, "abilities."):
		label := slotLabel(strings.TrimPrefix(field, "abilities."))
		if strings.HasPrefix(msg, "is ") || strings.HasPrefix(msg, "takes ") {
			return label + " slot " + msg
		}
		return label + ": " + msg
	case field == "hp" || field == "atk" || field == "mp":
		return strings.ToUpper(field) + " " + msg
	default:
		return capitalize(strings.ReplaceAll(field, "_", " ")) + " " + msg
	}
}

// problemText describes a rule problem of party p for the player, naming
// the hero it is about.
func problemText(pr party.Problem, p contentclient.Party) string {
	msg := fieldMessage(pr.Field, pr.Message)
	if pr.Slot == 0 {
		return msg
	}

	who := "Slot " + strconv.Itoa(pr.Slot)
	if u := unitInSlot(p, pr.Slot); u != nil && u.Name != "" {
		who += " (" + u.Name + ")"
	}

	return who + ": " + msg
}

func capitalize(s string) string {
	if s == "" {
		return s
	}

	return strings.ToUpper(s[:1]) + s[1:]
}

// slotLabel names an ability slot for the player.
func slotLabel(slot string) string {
	switch slot {
	case "active_1":
		return "Active 1"
	case "active_2":
		return "Active 2"
	case "active_3":
		return "Active 3"
	case "passive":
		return "Passive"
	default:
		return slot
	}
}

// rosterText is a plain text widget.
func rosterText(label string, size float64, clr color.Color, opts ...widget.TextOpt) *widget.Text {
	tf := ui.TextFace(size)
	return widget.NewText(append([]widget.TextOpt{widget.TextOpts.Text(label, &tf, clr)}, opts...)...)
}

// textWidth is how many pixels s takes at the given font size.
func textWidth(s string, size float64) int {
	return int(math.Ceil(text.AdvanceAt(s, len(s), ui.TextFace(size))))
}

// lineHeight is the height of one line of text at the given font size.
func lineHeight(size float64) float64 {
	m := ui.TextFace(size).Metrics()
	return m.HAscent + m.HDescent
}

// inputButtonPadding is the padding that makes a button with a label of
// the given size as tall as a rosterInput beside it.
func inputButtonPadding(size float64) widget.Insets {
	pad := int(math.Round((lineHeight(rosterInputFont) + rosterInputPadding*2 - lineHeight(size)) / 2)) //nolint:mnd

	return widget.Insets{Left: 25, Right: 25, Top: pad, Bottom: pad} //nolint:mnd
}

// ellipsize cuts s to fit in width pixels at the given font size, ending
// it with "…" when it had to be cut.
func ellipsize(s string, size float64, width int) string {
	fits := func(s string) bool { return textWidth(s, size) <= width }

	if fits(s) {
		return s
	}

	r := []rune(s)
	for len(r) > 0 && !fits(string(r)+"…") {
		r = r[:len(r)-1]
	}

	return strings.TrimRight(string(r), " ") + "…"
}

// Font size and padding of rosterInput, which inputButtonPadding matches.
const (
	rosterInputFont    = 16
	rosterInputPadding = 8
)

// rosterInput is a single-line text input that accepts at most maxLen
// characters.
func rosterInput(placeholder string, maxLen, width int, onChange func(string)) *widget.TextInput {
	tf := ui.TextFace(rosterInputFont)
	bg := ui.RGBFromHex("3c5064")

	return widget.NewTextInput(
		widget.TextInputOpts.WidgetOpts(
			widget.WidgetOpts.MinSize(width, 0),
			widget.WidgetOpts.LayoutData(widget.RowLayoutData{Stretch: true}),
		),
		widget.TextInputOpts.Image(&widget.TextInputImage{
			Idle:     image.NewNineSliceColor(bg),
			Disabled: image.NewNineSliceColor(bg),
		}),
		widget.TextInputOpts.Face(&tf),
		widget.TextInputOpts.Color(&widget.TextInputColor{
			Idle:          colornames.White,
			Disabled:      colornames.Gray,
			Caret:         colornames.Lightgray,
			DisabledCaret: colornames.Gray,
		}),
		widget.TextInputOpts.Padding(widget.NewInsetsSimple(rosterInputPadding)),
		widget.TextInputOpts.Placeholder(placeholder),
		widget.TextInputOpts.Validation(func(s string) (bool, *string) {
			return len([]rune(s)) <= maxLen, nil
		}),
		widget.TextInputOpts.ChangedHandler(func(args *widget.TextInputChangedEventArgs) {
			if onChange != nil {
				onChange(args.InputText)
			}
		}),
	)
}

// choiceButton is one option of a group: the chosen one is marked, the
// others are clickable.
func choiceButton(label string, chosen bool, onClick func()) widget.PreferredSizeLocateableWidget {
	if chosen {
		return activeTab(label, leaderboardTabSize, leaderboardTabPadding)
	}

	return inactiveTab(label, leaderboardTabSize, leaderboardTabPadding, onClick)
}

// iconButton is a clickable icon. A selected one gets a gold frame; a
// disabled one is dimmed.
func iconButton(icon *ebiten.Image, selected, disabled bool, onClick func(), onHover func()) *widget.Button {
	return coloredIconButton(icon, rosterSlotColor, rosterSlotHover, selected, disabled, onClick, onHover, nil)
}

// coloredIconButton is an iconButton on the given background, lighter
// under the cursor. onLeave runs when the cursor leaves it.
func coloredIconButton(
	icon *ebiten.Image, bg, hover color.Color, selected, disabled bool, onClick, onHover, onLeave func(),
	extra ...widget.ButtonOpt,
) *widget.Button {
	idle := image.NewNineSliceColor(bg)
	if selected {
		idle = image.NewBorderedNineSliceColor(bg, rosterSelectedColor, 3) //nolint:mnd
	}

	opts := []widget.ButtonOpt{
		widget.ButtonOpts.Image(&widget.ButtonImage{
			Idle:     idle,
			Hover:    image.NewBorderedNineSliceColor(hover, rosterSelectedColor, 2), //nolint:mnd
			Pressed:  image.NewNineSliceColor(rosterSelectedColor),
			Disabled: image.NewNineSliceColor(color.NRGBA{R: 40, G: 50, B: 60, A: 255}),
		}),
		widget.ButtonOpts.Graphic(&widget.GraphicImage{
			Idle:     icon,
			Disabled: dim(icon),
		}),
		widget.ButtonOpts.GraphicPadding(*widget.NewInsetsSimple(4)), //nolint:mnd
		widget.ButtonOpts.CursorEnteredHandler(func(_ *widget.ButtonHoverEventArgs) {
			if onHover != nil {
				onHover()
			}
		}),
		widget.ButtonOpts.CursorExitedHandler(func(_ *widget.ButtonHoverEventArgs) {
			if onLeave != nil {
				onLeave()
			}
		}),
		widget.ButtonOpts.ClickedHandler(func(_ *widget.ButtonClickedEventArgs) {
			sfx.Play("button_hover.ogg")
			if onClick != nil {
				onClick()
			}
		}),
	}
	b := widget.NewButton(append(opts, extra...)...)
	b.GetWidget().Disabled = disabled

	return b
}

// dim returns a darkened copy of img for disabled icons.
func dim(img *ebiten.Image) *ebiten.Image {
	if img == nil {
		return nil
	}

	out := ebiten.NewImage(img.Bounds().Dx(), img.Bounds().Dy())
	op := &ebiten.DrawImageOptions{}
	op.ColorScale.Scale(0.35, 0.35, 0.35, 1) //nolint:mnd
	out.DrawImage(img, op)

	return out
}

// row lays children out horizontally.
func row(spacing int, children ...widget.PreferredSizeLocateableWidget) *widget.Container {
	c := widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewRowLayout(
			widget.RowLayoutOpts.Direction(widget.DirectionHorizontal),
			widget.RowLayoutOpts.Spacing(spacing),
		)),
	)
	for _, ch := range children {
		c.AddChild(ch)
	}

	return c
}

// column lays children out vertically.
func column(spacing int, children ...widget.PreferredSizeLocateableWidget) *widget.Container {
	c := widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewRowLayout(
			widget.RowLayoutOpts.Direction(widget.DirectionVertical),
			widget.RowLayoutOpts.Spacing(spacing),
		)),
	)
	for _, ch := range children {
		c.AddChild(ch)
	}

	return c
}

// centered wraps w so it is vertically centered in its row.
func centered(w widget.PreferredSizeLocateableWidget) widget.PreferredSizeLocateableWidget {
	w.GetWidget().LayoutData = widget.RowLayoutData{Position: widget.RowLayoutPositionCenter}
	return w
}

// fixedWidth gives a text a fixed width, so the next widgets do not move
// when it changes.
func fixedWidth(t *widget.Text, width int) *widget.Text {
	t.GetWidget().MinWidth = width
	return t
}
