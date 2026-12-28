package ui

import (
	"github.com/ebitenui/ebitenui/widget"
	"github.com/goplease-game/client/sfx"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/colorm"
	"golang.org/x/image/colornames"
)

// A round button with a picture is pale: a colored picture stands out on it.
// Off, it is a duller blue.
var (
	iconButtonColor      = RGBFromHex("dfeaf3")
	iconButtonHoverColor = RGBFromHex("ffffff")
	iconButtonOffColor   = RGBFromHex("a9c4db")
)

// RoundIconButton is RoundButton with a picture in its middle in place of
// the text, and tip shown while the cursor rests on it; tip may be nil.
// An off button takes no clicks and its picture is grey.
func RoundIconButton(icon *ebiten.Image, diameter int, off bool, tip *widget.ToolTip, clickHandler widget.ButtonClickedHandlerFunc) *widget.Button {
	// A button without a text never shows its GraphicImage.Disabled, so the grey
	// picture is its only one.
	if off {
		icon = greyImage(icon)
	}

	widgetOpts := []widget.WidgetOpt{widget.WidgetOpts.MinSize(diameter, diameter)}
	if tip != nil {
		widgetOpts = append(widgetOpts, widget.WidgetOpts.ToolTip(tip))
	}

	btn := widget.NewButton(
		widget.ButtonOpts.WidgetOpts(widgetOpts...),
		widget.ButtonOpts.Image(&widget.ButtonImage{
			Idle:     circleSlice(diameter, iconButtonColor, MenuButtonBgColor),
			Hover:    circleSlice(diameter, iconButtonHoverColor, MenuButtonHoverBgColor),
			Pressed:  circleSlice(diameter, colornames.Gold, colornames.Gold),
			Disabled: circleSlice(diameter, iconButtonOffColor, iconButtonOffColor),
		}),
		widget.ButtonOpts.Graphic(&widget.GraphicImage{Idle: icon}),
		widget.ButtonOpts.ClickedHandler(clickHandler),
		widget.ButtonOpts.CursorEnteredHandler(func(_ *widget.ButtonHoverEventArgs) {
			sfx.Play("button_hover.ogg")
		}),
	)
	btn.DisableDefaultKeys = true
	btn.GetWidget().Disabled = off

	return btn
}

// greyImage returns a copy of img without its colors.
func greyImage(img *ebiten.Image) *ebiten.Image {
	size := img.Bounds().Size()
	grey := ebiten.NewImage(size.X, size.Y)
	var noColor colorm.ColorM
	noColor.ChangeHSV(0, 0, 1)
	colorm.DrawImage(grey, img, noColor, nil)

	return grey
}
