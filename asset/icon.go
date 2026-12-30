package asset

import (
	"bytes"
	"embed"
	"fmt"
	"image"
	"image/color"
	"log"
	"sync"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/srwiley/oksvg"
	"github.com/srwiley/rasterx"
)

// IconName names an SVG file in asset/icons, without the extension.
// The icons come from Tabler (https://tabler.io/icons): to add one,
// download its SVG into asset/icons and add a constant here and to Icons.
// Filled variants are saved with a "-filled" suffix, as Tabler names them.
type IconName string

// The icons the game uses.
const (
	IconArrowLeft   IconName = "arrow-left"
	IconArrowRight  IconName = "arrow-right"
	IconBook        IconName = "book"
	IconCheck       IconName = "check"
	IconChessRook   IconName = "chess-rook"
	IconDoorExit    IconName = "door-exit"
	IconDownload    IconName = "download"
	IconLinkOut     IconName = "link-out" // sharp at size 16
	IconFlag        IconName = "flag"
	IconFlame       IconName = "flame"
	IconInfinity    IconName = "infinity"
	IconInfo        IconName = "info-circle"
	IconPlus        IconName = "plus"
	IconSettings    IconName = "settings"
	IconDiscord     IconName = "brand-discord-filled"
	IconMessage     IconName = "message-filled"
	IconSpider      IconName = "spider"
	IconSwords      IconName = "swords"
	IconTarget      IconName = "target"
	IconTrophy      IconName = "trophy"
	IconSquare      IconName = "square"
	IconSquareCheck IconName = "square-check"
	IconSquareX     IconName = "square-x"
	IconUser        IconName = "user-filled"
	IconUserPlus    IconName = "user-plus"
	IconUsers       IconName = "users"
	IconUsersGroup  IconName = "users-group"
	IconX           IconName = "x"
)

// Icons lists every icon, one for each file in asset/icons.
var Icons = []IconName{
	IconArrowLeft, IconArrowRight, IconBook, IconCheck, IconChessRook, IconDiscord, IconDoorExit, IconDownload, IconLinkOut, IconFlag, IconFlame, IconInfinity, IconInfo,
	IconMessage, IconPlus, IconSettings, IconSpider, IconSquare, IconSquareCheck, IconSquareX, IconSwords,
	IconTarget, IconTrophy, IconUser, IconUserPlus, IconUsers, IconUsersGroup, IconX,
}

//go:embed icons/*.svg
var iconFS embed.FS

type iconCacheKey struct {
	name       IconName
	size       int
	r, g, b, a uint32
}

var iconCache sync.Map

// Icon returns the named icon as a size×size image in clr. Icons are
// drawn from their SVG at the exact size, so they stay sharp at any size,
// and each name, size and colour is drawn only once. A missing or broken
// icon is logged and shown as the asset error placeholder.
func Icon(name IconName, size int, clr color.Color) *ebiten.Image {
	r, g, b, a := clr.RGBA()
	key := iconCacheKey{name: name, size: size, r: r, g: g, b: b, a: a}
	if img, ok := iconCache.Load(key); ok {
		return img.(*ebiten.Image) //nolint:forcetypeassert
	}

	var img *ebiten.Image
	src, err := rasterizeIcon(name, size, clr)
	if err != nil {
		log.Printf("failed to draw icon %q: %s", name, err)
		img = lostImagePlaceHolder()
	} else {
		img = ebiten.NewImageFromImage(src)
	}

	iconCache.Store(key, img)

	return img
}

// IconMask returns the named icon as a size×size coverage mask, to be
// drawn later in any colour, as font glyphs are.
func IconMask(name IconName, size int) (*image.Alpha, error) {
	img, err := rasterizeIcon(name, size, color.White)
	if err != nil {
		return nil, err
	}

	mask := image.NewAlpha(img.Bounds())
	for i := range mask.Pix {
		mask.Pix[i] = img.Pix[i*4+3]
	}

	return mask, nil
}

// rasterizeIcon draws the named icon's SVG into a size×size image in clr.
// Tabler icons are drawn in currentColor: they are drawn white here, then
// every pixel's coverage is used as the alpha of clr.
func rasterizeIcon(name IconName, size int, clr color.Color) (*image.RGBA, error) {
	data, err := iconFS.ReadFile("icons/" + string(name) + ".svg")
	if err != nil {
		return nil, err
	}
	data = bytes.ReplaceAll(data, []byte("currentColor"), []byte("#fff"))

	icon, err := oksvg.ReadIconStream(bytes.NewReader(data), oksvg.StrictErrorMode)
	if err != nil {
		return nil, fmt.Errorf("parse svg: %w", err)
	}
	icon.SetTarget(0, 0, float64(size), float64(size))

	img := image.NewRGBA(image.Rect(0, 0, size, size))
	scanner := rasterx.NewScannerGV(size, size, img, img.Bounds())
	icon.Draw(rasterx.NewDasher(size, size, scanner), 1)

	const full = 0xffff
	r, g, b, a := clr.RGBA()
	for i := 0; i < len(img.Pix); i += 4 {
		cover := uint32(img.Pix[i+3]) * 0x101 // the white mask's alpha, as 16 bits
		img.Pix[i+0] = uint8(r * cover / full >> 8)
		img.Pix[i+1] = uint8(g * cover / full >> 8)
		img.Pix[i+2] = uint8(b * cover / full >> 8)
		img.Pix[i+3] = uint8(a * cover / full >> 8)
	}

	return img, nil
}
