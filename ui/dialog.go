package ui

import (
	"github.com/ebitenui/ebitenui/widget"
	"github.com/goplease-game/client/asset"
	"github.com/goplease-game/client/sfx"
)

const (
	dialogTitleSize      = 20
	dialogContentPadding = 20
	dialogControlPadding = 12
	dialogCloseIcon      = 12
	dialogClosePadding   = 6
)

// NewDialog creates a secondary window: a Panel with a slim title bar and
// an × button at its right end that runs onClose. It is for windows over
// a screen, such as a picker or a confirmation; the screen itself is a
// Panel. The controls bar shows only when the dialog has controls.
func NewDialog(title string, onClose func()) *Panel {
	p := &Panel{dialog: true}

	titleOuter, titleInner := NoiseContainer(
		panelTitleBgColor,
		widget.ContainerOpts.Layout(widget.NewAnchorLayout(
			widget.AnchorLayoutOpts.Padding(&widget.Insets{Left: 15, Right: 8, Top: 8, Bottom: 8}), //nolint:mnd
		)),
	)

	titleTF := TextFace(dialogTitleSize)
	p.titleText = widget.NewText(
		widget.TextOpts.Text(title, &titleTF, RGBFromHex(panelTitleTextColor)),
		widget.TextOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.AnchorLayoutData{
			HorizontalPosition: widget.AnchorLayoutPositionStart,
			VerticalPosition:   widget.AnchorLayoutPositionCenter,
		})),
	)
	titleInner.AddChild(p.titleText)
	p.title, p.titleInner = titleOuter, titleInner

	p.TitleAside(CloseButton(onClose))

	p.content, p.contentInner = newPanelContent(*widget.NewInsetsSimple(dialogContentPadding))
	p.controls, p.controlsInner = newPanelControls(dialogControlPadding)

	return p
}

// CloseButton is a small square button with an ×, for closing a window.
func CloseButton(onClick func()) *widget.Button {
	icon := asset.Icon(asset.IconX, dialogCloseIcon, MenuButtonTextColor)

	return widget.NewButton(
		widget.ButtonOpts.Image(ButtonImage()),
		widget.ButtonOpts.GraphicPadding(*widget.NewInsetsSimple(dialogClosePadding)),
		widget.ButtonOpts.Graphic(&widget.GraphicImage{
			Idle:  icon,
			Hover: asset.Icon(asset.IconX, dialogCloseIcon, MenuButtonHoverTextColor),
		}),
		widget.ButtonOpts.CursorEnteredHandler(func(_ *widget.ButtonHoverEventArgs) {
			sfx.Play("button_hover.ogg")
		}),
		widget.ButtonOpts.ClickedHandler(func(_ *widget.ButtonClickedEventArgs) {
			if onClick != nil {
				onClick()
			}
		}),
	)
}
