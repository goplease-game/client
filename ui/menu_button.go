package ui

import (
	"github.com/ebitenui/ebitenui/widget"
	"github.com/goplease-game/client/sfx"
)

// MenuButton is the main menu's button: text of the given size that grows
// a little and shifts down under the cursor, with the hover sound. It
// fills the width of a vertical RowLayout. onEnter and onExit, if set, run
// when the cursor enters and leaves it. The text may hold InlineIcon icons.
func MenuButton(text string, size float64, onEnter, onExit func(), clickHandler widget.ButtonClickedHandlerFunc) *widget.Button {
	return menuButton(text, size, ButtonImage(), &widget.ButtonTextColor{
		Idle:    MenuButtonTextColor,
		Hover:   MenuButtonHoverTextColor,
		Pressed: MenuButtonTextColor,
	}, onEnter, onExit, clickHandler)
}

// AccentMenuButton is a MenuButton in the primary button's colours, for an
// entry the player should notice among the others.
func AccentMenuButton(text string, size float64, clickHandler widget.ButtonClickedHandlerFunc) *widget.Button {
	return menuButton(text, size, primaryButtonImage(), &widget.ButtonTextColor{
		Idle:    PrimaryButtonTextColor,
		Hover:   PrimaryButtonTextColor,
		Pressed: PrimaryButtonTextColor,
	}, nil, nil, clickHandler)
}

func menuButton(
	text string, size float64, img *widget.ButtonImage, textColor *widget.ButtonTextColor,
	onEnter, onExit func(), clickHandler widget.ButtonClickedHandlerFunc,
) *widget.Button {
	tf := WithInlineIcons(TextFace(size))
	tfHover := WithInlineIcons(TextFace(size + 2)) //nolint:mnd
	var button *widget.Button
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
			button.Text().SetPadding(&widget.Insets{Top: 1, Bottom: -1})
			button.GetWidget().CustomData = true
		}),
		widget.ButtonOpts.ReleasedHandler(func(_ *widget.ButtonReleasedEventArgs) {
			button.Text().SetPadding(&widget.Insets{})
			button.GetWidget().CustomData = false
		}),
		widget.ButtonOpts.ClickedHandler(clickHandler),
		widget.ButtonOpts.CursorEnteredHandler(func(_ *widget.ButtonHoverEventArgs) {
			sfx.Play("button_hover.ogg")
			button.Text().SetPadding(&widget.Insets{Top: 1, Bottom: -1})
			button.Text().SetFace(&tfHover)
			if onEnter != nil {
				onEnter()
			}
			button.GetWidget().Render(nil)
		}),
		widget.ButtonOpts.CursorExitedHandler(func(_ *widget.ButtonHoverEventArgs) {
			button.Text().SetPadding(&widget.Insets{})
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

	return button
}
