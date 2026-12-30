package screen

import (
	"image"

	game "github.com/goplease-game/client"
	"github.com/goplease-game/client/asset"
	"github.com/goplease-game/client/ui"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	linkTipText   = 16
	linkTipIcon   = 16
	linkTipGap    = 6 // between the icon and the address
	linkTipPad    = 8
	linkTipBorder = 2
	// linkTipOff is how far the tooltip is from the cursor.
	linkTipOff = 18
)

// The colors of the tooltip are those of the arena's.
var (
	linkTipBg         = ui.RGBFromHex("42668d")
	linkTipBorderLine = ui.LightenRGB(linkTipBg, 50) //nolint:mnd
	linkTipColor      = ui.RGBFromHex("f8f8ff")
)

// linkTip tells by the cursor where the link under it leads, and that it opens out of the
// game. A link is a part of a text, so a widget's tooltip will not do.
type linkTip struct {
	id  string // the link's key, see game.LinkURL; "" while there is none
	img *ebiten.Image
}

// show has the tooltip tell of link id.
func (t *linkTip) show(id string) {
	url := game.LinkURL(id)
	if url == "" {
		return
	}
	label := ui.IconLabel(asset.Icon(asset.IconLinkOut, linkTipIcon, linkTipColor), url,
		ui.TextFace(linkTipText), linkTipColor, linkTipGap)
	size := label.Bounds().Size().Add(image.Pt(2*linkTipPad, 2*linkTipPad))

	t.id, t.img = id, ebiten.NewImage(size.X, size.Y)
	t.img.Fill(linkTipBorderLine)
	vector.FillRect(t.img, linkTipBorder, linkTipBorder,
		float32(size.X-2*linkTipBorder), float32(size.Y-2*linkTipBorder), linkTipBg, false)
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(linkTipPad, linkTipPad)
	t.img.DrawImage(label, op)
}

// hide takes the tooltip of link id away; not that of another, which the cursor may be on
// already.
func (t *linkTip) hide(id string) {
	if t.id == id {
		*t = linkTip{}
	}
}

// draw draws the tooltip under the cursor.
func (t *linkTip) draw(screen *ebiten.Image) {
	if t.img == nil {
		return
	}
	at := linkTipAt(image.Pt(ebiten.CursorPosition()), t.img.Bounds().Size(), screen.Bounds().Size())
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(float64(at.X), float64(at.Y))
	screen.DrawImage(t.img, op)
}

// linkTipAt returns where a tooltip of size goes for the cursor to be by it: under it, or
// over it at the bottom of the screen, and never past the sides.
func linkTipAt(cursor, size, screen image.Point) image.Point {
	at := image.Pt(max(0, min(cursor.X, screen.X-size.X)), cursor.Y+linkTipOff)
	if at.Y+size.Y > screen.Y {
		at.Y = max(0, cursor.Y-linkTipOff-size.Y)
	}

	return at
}
