package asset

import (
	"image"
	"image/color"
	"path"

	"golang.org/x/image/draw"
)

// Crowned at the end of a portrait's key is for the same portrait with a crown on:
// PortraitPath("adventure/1/rat" + Crowned). There is no such file, it is drawn when loaded.
// The crown stands out over the top: the picture is higher than it is asked for, by crownRise
// above and as much below, so that the portrait itself is still in the middle.
const Crowned = "-crowned"

const crownFile = "crown.png"

// crownColor is that of the crown; the portraits themselves are white.
var crownColor = color.NRGBA{R: 0xf2, G: 0xcd, B: 0x50, A: 0xff}

// crownRise returns how far over a portrait of height h there is room for its crown.
func crownRise(h int) int {
	const rise = 28       // percent
	return h * rise / 100 //nolint:mnd // percent
}

// crown returns the picture in file with a crown on.
func crown(file string) (image.Image, error) {
	pic, err := decodeAsset(file)
	if err != nil {
		return nil, err
	}
	top, err := decodeAsset(path.Join(dataDir, crownFile))
	if err != nil {
		return nil, err
	}

	// In percent of the side of the picture: how large the crown is, with the margin round
	// it, and how high over the picture that begins.
	const size, over = 52, 38
	side := pic.Bounds().Dx()
	rise := crownRise(side)
	img := image.NewRGBA(image.Rect(0, 0, side, side+2*rise)) //nolint:mnd // above and below
	draw.Draw(img, image.Rect(0, rise, side, rise+side), pic, pic.Bounds().Min, draw.Over)

	x, y := side*(100-size)/200, rise-side*over/100 //nolint:mnd // in the middle
	at := image.Rect(x, y, x+side*size/100, y+side*size/100)
	mask := image.NewRGBA(img.Bounds())
	draw.CatmullRom.Scale(mask, at, top, top.Bounds(), draw.Over, nil)
	draw.DrawMask(img, img.Bounds(), image.NewUniform(crownColor), image.Point{}, mask, image.Point{}, draw.Over)

	return img, nil
}
