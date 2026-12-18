package ui

import (
	"image/color"

	"github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/goplease-game/client/sfx"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"golang.org/x/image/colornames"
)

// roundButtonBorder is the width of a round button's rim, as a menu button's.
const roundButtonBorder = 2

// RoundButton is a menu button in the shape of a circle of the diameter,
// with the text in its middle: for a short label such as an arrow.
func RoundButton(text string, size float64, diameter int, clickHandler widget.ButtonClickedHandlerFunc) *widget.Button {
	tf := TextFace(size)

	return widget.NewButton(
		widget.ButtonOpts.WidgetOpts(
			widget.WidgetOpts.MinSize(diameter, diameter),
			widget.WidgetOpts.LayoutData(widget.AnchorLayoutData{
				HorizontalPosition: widget.AnchorLayoutPositionCenter,
				VerticalPosition:   widget.AnchorLayoutPositionCenter,
			}),
		),
		widget.ButtonOpts.Image(&widget.ButtonImage{
			Idle:     circleSlice(diameter, MenuButtonBgColor, DarkenRGB(MenuButtonBgColor, 20)), //nolint:mnd // as a menu button
			Hover:    circleSlice(diameter, MenuButtonHoverBgColor, MenuButtonHoverBgColor),
			Pressed:  circleSlice(diameter, colornames.Gold, colornames.Gold),
			Disabled: circleSlice(diameter, DisabledButtonBgColor, DisabledButtonBgColor),
		}),
		widget.ButtonOpts.Text(text, &tf, &widget.ButtonTextColor{
			Idle:     MenuButtonTextColor,
			Hover:    MenuButtonHoverTextColor,
			Pressed:  MenuButtonTextColor,
			Disabled: DisabledButtonTextColor,
		}),
		widget.ButtonOpts.ClickedHandler(clickHandler),
		widget.ButtonOpts.CursorEnteredHandler(func(_ *widget.ButtonHoverEventArgs) {
			sfx.Play("button_hover.ogg")
		}),
	)
}

// circleSlice is a circle of the diameter filled with fill inside a rim of
// rim, drawn whole on a button of the same size.
func circleSlice(diameter int, fill, rim color.Color) *image.NineSlice {
	img := ebiten.NewImage(diameter, diameter)
	r := float32(diameter) / 2 //nolint:mnd // the radius
	vector.FillCircle(img, r, r, r, rim, true)
	vector.FillCircle(img, r, r, r-roundButtonBorder, fill, true)

	return image.NewNineSliceSimple(img, 0, diameter)
}
