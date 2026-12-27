// Package ui ...
package ui

import (
	"bytes"
	"image/color"
	"log"
	"math"

	"github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/goplease-game/client/asset"
	"github.com/goplease-game/client/sfx"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"golang.org/x/image/colornames"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/goregular"
)

// Shared color palette for the main menu UI.
var (
	MenuButtonBgColor        = RGBFromHex("#73A5CA")
	MenuButtonHoverBgColor   = LightenRGB(MenuButtonBgColor, 35)
	MenuButtonTextColor      = RGBFromHex("FFF8DE")
	MenuButtonHoverTextColor = DarkenRGB(MenuButtonBgColor, 45)
	DisabledButtonBgColor    = RGBFromHex("4f6475")
	DisabledButtonTextColor  = RGBFromHex("8b9aa6")
)

// regularSource and boldSource are the parsed font faces used to render
// UI text in regular and bold weights.
var (
	regularSource *text.GoTextFaceSource
	boldSource    *text.GoTextFaceSource
)

// init loads the embedded regular and bold font faces used by TextFace
// and TextFaceBold.
func init() {
	var err error
	regularSource, err = text.NewGoTextFaceSource(bytes.NewReader(goregular.TTF))
	if err != nil {
		log.Fatal(err)
	}
	boldSource, err = text.NewGoTextFaceSource(bytes.NewReader(gobold.TTF))
	if err != nil {
		log.Fatal(err)
	}
}

// SecondaryButton creates a smaller menu button styled like
// mainMenuButton, used for secondary actions like Back.
func SecondaryButton(text string, size float64, clickHandler widget.ButtonClickedHandlerFunc) *widget.Button {
	return secondaryButton(text, size, &widget.Insets{Left: 25, Right: 25, Top: 10, Bottom: 10}, clickHandler)
}

// SecondaryIconButton is a SecondaryButton with an icon before its text.
func SecondaryIconButton(icon asset.IconName, label string, size float64, clickHandler widget.ButtonClickedHandlerFunc) *widget.Button {
	return SecondaryButton(InlineIcon(icon)+" "+label, size, clickHandler)
}

// FlatButton is a SecondaryButton with less padding around the label,
// for rows where a full-size button takes too much room.
func FlatButton(text string, size float64, clickHandler widget.ButtonClickedHandlerFunc) *widget.Button {
	return secondaryButton(text, size, &widget.Insets{Left: 16, Right: 16, Top: 4, Bottom: 4}, clickHandler)
}

// TightButton is a SecondaryButton with almost no padding, for small
// buttons like a stat's minus and plus.
func TightButton(text string, size float64, clickHandler widget.ButtonClickedHandlerFunc) *widget.Button {
	return secondaryButton(text, size, &widget.Insets{Left: 8, Right: 8, Top: 2, Bottom: 2}, clickHandler)
}

// PaddedButton is a SecondaryButton with the given padding around the
// label, for a button that has to match the size of something beside it.
func PaddedButton(text string, size float64, padding widget.Insets, clickHandler widget.ButtonClickedHandlerFunc) *widget.Button {
	return secondaryButton(text, size, &padding, clickHandler)
}

func secondaryButton(
	text string, size float64, padding *widget.Insets, clickHandler widget.ButtonClickedHandlerFunc,
) *widget.Button {
	return styledButton(text, WithInlineIcons(TextFace(size)), padding, ButtonImage(), &widget.ButtonTextColor{
		Idle:     MenuButtonTextColor,
		Hover:    MenuButtonHoverTextColor,
		Pressed:  MenuButtonTextColor,
		Disabled: DisabledButtonTextColor,
	}, clickHandler)
}

// styledButton builds a menu button with the given look.
func styledButton(
	text string, tf text.Face, padding *widget.Insets, img *widget.ButtonImage, textColor *widget.ButtonTextColor,
	clickHandler widget.ButtonClickedHandlerFunc,
) *widget.Button {
	var button *widget.Button
	button = widget.NewButton(
		widget.ButtonOpts.WidgetOpts(
			widget.WidgetOpts.LayoutData(widget.AnchorLayoutData{
				HorizontalPosition: widget.AnchorLayoutPositionCenter,
				VerticalPosition:   widget.AnchorLayoutPositionCenter,
			}),
		),
		widget.ButtonOpts.Image(img),
		widget.ButtonOpts.Text(text, &tf, textColor),
		widget.ButtonOpts.TextPadding(padding),
		widget.ButtonOpts.PressedHandler(func(_ *widget.ButtonPressedEventArgs) {
			button.Text().SetPadding(&widget.Insets{Top: 1, Bottom: -1})
			button.GetWidget().CustomData = true
		}),
		widget.ButtonOpts.ReleasedHandler(func(_ *widget.ButtonReleasedEventArgs) {
			button.Text().SetPadding(&widget.Insets{})
			button.GetWidget().CustomData = false
		}),
		widget.ButtonOpts.ClickedHandler(clickHandler),
		// Hover only recolours the button: a bigger or shifted label would
		// resize it and move everything around it.
		widget.ButtonOpts.CursorEnteredHandler(func(_ *widget.ButtonHoverEventArgs) {
			sfx.Play("button_hover.ogg")
		}),
	)

	return button
}

// ImageButton creates a smaller menu button styled like
// mainMenuButton, showing an icon instead of text. Used for secondary
// actions like Back where an icon fits better than a label.
func ImageButton(icon *ebiten.Image, clickHandler widget.ButtonClickedHandlerFunc) *widget.Button {
	iconHover := asset.TintImage(icon, MenuButtonHoverTextColor)

	var button *widget.Button
	button = widget.NewButton(
		widget.ButtonOpts.WidgetOpts(
			widget.WidgetOpts.LayoutData(widget.AnchorLayoutData{
				HorizontalPosition: widget.AnchorLayoutPositionCenter,
				VerticalPosition:   widget.AnchorLayoutPositionCenter,
			}),
		),
		widget.ButtonOpts.Image(ButtonImage()),
		widget.ButtonOpts.GraphicPadding(*widget.NewInsetsSimple(10)),

		widget.ButtonOpts.Graphic(&widget.GraphicImage{
			Idle:  icon,
			Hover: iconHover,
		}),
		widget.ButtonOpts.PressedHandler(func(_ *widget.ButtonPressedEventArgs) {
			button.GetWidget().CustomData = true
		}),
		widget.ButtonOpts.ReleasedHandler(func(_ *widget.ButtonReleasedEventArgs) {
			button.GetWidget().CustomData = false
		}),
		widget.ButtonOpts.ClickedHandler(clickHandler),
		widget.ButtonOpts.CursorEnteredHandler(func(_ *widget.ButtonHoverEventArgs) {
			sfx.Play("button_hover.ogg")
		}),
		widget.ButtonOpts.CursorExitedHandler(func(_ *widget.ButtonHoverEventArgs) {
		}),
	)

	return button
}

// ButtonImage returns the nine-slice background images for menu buttons.
func ButtonImage() *widget.ButtonImage {
	idle := image.NewBorderedNineSliceColor(MenuButtonBgColor, DarkenRGB(MenuButtonBgColor, 20), 2)
	hover := image.NewNineSliceColor(MenuButtonHoverBgColor)
	pressed := image.NewNineSliceColor(colornames.Gold)

	return &widget.ButtonImage{
		Idle:     idle,
		Hover:    hover,
		Pressed:  pressed,
		Disabled: image.NewNineSliceColor(DisabledButtonBgColor),
	}
}

// TextFace returns a regular-weight text face at the given size.
func TextFace(size float64) text.Face {
	return &text.GoTextFace{Source: regularSource, Size: size}
}

// TextFaceBold returns a bold-weight text face at the given size.
func TextFaceBold(size float64) text.Face {
	return &text.GoTextFace{Source: boldSource, Size: size}
}

// SubtleGreenColor is the soft green friendly units stand on in a match,
// also the highlight colour of buttons.
var SubtleGreenColor = RGBFromHex("B0DB9C")

// Colours of the primary button, the one action a screen suggests first.
var (
	PrimaryButtonBgColor   = SubtleGreenColor
	PrimaryButtonTextColor = RGBFromHex("2b3a4a")
)

// PrimaryButtonImage is the background of buttons in the highlight colour.
func PrimaryButtonImage() *widget.ButtonImage {
	return &widget.ButtonImage{
		Idle:     image.NewBorderedNineSliceColor(PrimaryButtonBgColor, DarkenRGB(PrimaryButtonBgColor, 20), 2), //nolint:mnd
		Hover:    image.NewNineSliceColor(LightenRGB(PrimaryButtonBgColor, 15)),                                 //nolint:mnd
		Pressed:  image.NewNineSliceColor(DarkenRGB(PrimaryButtonBgColor, 10)),                                  //nolint:mnd
		Disabled: image.NewNineSliceColor(DisabledButtonBgColor),
	}
}

// PrimaryButton is a SecondaryButton in the highlight colour, for the
// action a screen suggests first, like Play Again.
func PrimaryButton(text string, size float64, clickHandler widget.ButtonClickedHandlerFunc) *widget.Button {
	return styledButton(text, TextFace(size), &widget.Insets{Left: 25, Right: 25, Top: 10, Bottom: 10}, //nolint:mnd // as a SecondaryButton
		PrimaryButtonImage(),
		&widget.ButtonTextColor{
			Idle:     PrimaryButtonTextColor,
			Hover:    PrimaryButtonTextColor,
			Pressed:  PrimaryButtonTextColor,
			Disabled: DisabledButtonTextColor,
		},
		clickHandler)
}

// PrimaryPictureButton is a PrimaryButton with a picture before its text: a white one
// of the game's own, drawn in the color of the text. It is as tall as one without.
func PrimaryPictureButton(label string, size float64, picture string, clickHandler widget.ButtonClickedHandlerFunc) *widget.Button {
	var button *widget.Button
	button = widget.NewButton(
		widget.ButtonOpts.WidgetOpts(
			widget.WidgetOpts.LayoutData(widget.AnchorLayoutData{
				HorizontalPosition: widget.AnchorLayoutPositionCenter,
				VerticalPosition:   widget.AnchorLayoutPositionCenter,
			}),
		),
		widget.ButtonOpts.Image(PrimaryButtonImage()),
		widget.ButtonOpts.Graphic(&widget.GraphicImage{
			Idle:     labelWithPicture(label, size, picture, PrimaryButtonTextColor),
			Disabled: labelWithPicture(label, size, picture, DisabledButtonTextColor),
		}),
		widget.ButtonOpts.GraphicPadding(widget.Insets{Left: 20, Right: 25, Top: 7, Bottom: 7}), //nolint:mnd
		widget.ButtonOpts.PressedHandler(func(_ *widget.ButtonPressedEventArgs) {
			button.GetWidget().CustomData = true
		}),
		widget.ButtonOpts.ReleasedHandler(func(_ *widget.ButtonReleasedEventArgs) {
			button.GetWidget().CustomData = false
		}),
		widget.ButtonOpts.ClickedHandler(clickHandler),
		widget.ButtonOpts.CursorEnteredHandler(func(_ *widget.ButtonHoverEventArgs) {
			sfx.Play("button_hover.ogg")
		}),
	)

	return button
}

// labelWithPicture draws picture, somewhat taller than the text, then label at size, in
// clr.
func labelWithPicture(label string, size float64, picture string, clr color.Color) *ebiten.Image {
	const gap = 8
	face := TextFace(size)
	tw, th := text.Measure(label, face, 0)
	pic := int(size * 1.6) //nolint:mnd // finer than an icon: smaller, it is a blot
	w, h := pic+gap+int(math.Ceil(tw)), max(int(math.Ceil(th)), pic)

	img := ebiten.NewImage(w, h)
	iop := &ebiten.DrawImageOptions{}
	iop.GeoM.Translate(0, float64(h-pic)/2) //nolint:mnd
	iop.ColorScale.ScaleWithColor(clr)
	img.DrawImage(asset.Image(picture, pic), iop)

	op := &text.DrawOptions{}
	op.GeoM.Translate(float64(pic+gap), (float64(h)-th)/2) //nolint:mnd
	op.ColorScale.ScaleWithColor(clr)
	text.Draw(img, label, face, op)

	return img
}

// CompactPrimaryButton is a PrimaryButton with less room around its text,
// for a window too small for a full-size one.
func CompactPrimaryButton(text string, size float64, clickHandler widget.ButtonClickedHandlerFunc) *widget.Button {
	return styledButton(text, TextFace(size), &widget.Insets{Left: 14, Right: 14, Top: 7, Bottom: 7}, //nolint:mnd
		PrimaryButtonImage(),
		&widget.ButtonTextColor{
			Idle:     PrimaryButtonTextColor,
			Hover:    PrimaryButtonTextColor,
			Pressed:  PrimaryButtonTextColor,
			Disabled: DisabledButtonTextColor,
		},
		clickHandler)
}
