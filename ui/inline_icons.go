package ui

import (
	"image"
	"log"
	"math"
	"slices"
	"sync"

	"github.com/goplease-game/client/asset"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"golang.org/x/image/font"
	"golang.org/x/image/math/fixed"
)

// iconRuneBase is the first rune of the Supplementary Private Use Area-A:
// no font the game uses has glyphs there, so icons can take those runes.
const iconRuneBase = 0xF0000

// InlineIcon returns the text that shows the named icon inside text drawn
// with a face from WithInlineIcons. The icon takes the colour of the text
// around it, BBCode colour tags included.
func InlineIcon(name asset.IconName) string {
	i := slices.Index(asset.Icons, name)
	if i < 0 {
		log.Printf("no inline icon %q", name)
		return ""
	}

	return string(rune(iconRuneBase + i))
}

// WithInlineIcons returns face, able to draw the icons put into text with
// InlineIcon too. The icons are sized to the text and sit centred on its
// capital letters. Line height and spacing stay those of face.
func WithInlineIcons(face text.Face) text.Face {
	m := face.Metrics()
	capH := m.CapHeight
	if capH <= 0 {
		capH = m.HAscent * 0.7 //nolint:mnd // about where capitals end
	}

	size := int(math.Round(capH * 1.3)) //nolint:mnd // a bit taller than capitals, as icons are drawn with a margin
	icons := &iconFont{
		size: size,
		top:  int(math.Round(capH/2 + float64(size)/2)), //nolint:mnd
	}

	mf, err := text.NewMultiFace(face, text.NewGoXFace(icons))
	if err != nil {
		log.Printf("inline icons: %s", err)
		return face
	}

	return mf
}

// iconFont is a font.Face whose glyphs are the icons of asset.Icons, at
// iconRuneBase onward. Its metrics are all zero, so mixed with a text face
// it leaves the text's lines as they are.
type iconFont struct {
	size int // icons are size×size pixels
	top  int // how far the top of an icon is above the baseline

	mu    sync.Mutex
	masks map[rune]*image.Alpha
}

// Close implements font.Face.
func (*iconFont) Close() error { return nil }

// Glyph implements font.Face.
func (f *iconFont) Glyph(dot fixed.Point26_6, r rune) (
	dr image.Rectangle, mask image.Image, maskp image.Point, advance fixed.Int26_6, ok bool,
) {
	m := f.mask(r)
	if m == nil {
		return image.Rectangle{}, nil, image.Point{}, 0, false
	}

	x, y := dot.X.Round(), dot.Y.Round()-f.top
	dr = image.Rect(x, y, x+f.size, y+f.size)

	return dr, m, image.Point{}, fixed.I(f.size), true
}

// GlyphBounds implements font.Face.
func (f *iconFont) GlyphBounds(r rune) (bounds fixed.Rectangle26_6, advance fixed.Int26_6, ok bool) {
	if !f.isIcon(r) {
		return fixed.Rectangle26_6{}, 0, false
	}

	return fixed.R(0, -f.top, f.size, f.size-f.top), fixed.I(f.size), true
}

// GlyphAdvance implements font.Face.
func (f *iconFont) GlyphAdvance(r rune) (advance fixed.Int26_6, ok bool) {
	if !f.isIcon(r) {
		return 0, false
	}

	return fixed.I(f.size), true
}

// Kern implements font.Face.
func (*iconFont) Kern(_, _ rune) fixed.Int26_6 { return 0 }

// Metrics implements font.Face.
func (*iconFont) Metrics() font.Metrics { return font.Metrics{} }

// mask returns the icon for r, drawn on first use; nil if r is not an icon.
func (f *iconFont) mask(r rune) *image.Alpha {
	i := int(r - iconRuneBase)
	if i < 0 || i >= len(asset.Icons) {
		return nil
	}

	f.mu.Lock()
	defer f.mu.Unlock()

	if m, ok := f.masks[r]; ok {
		return m
	}

	m, err := asset.IconMask(asset.Icons[i], f.size)
	if err != nil {
		log.Printf("inline icon %q: %s", asset.Icons[i], err)
		m = image.NewAlpha(image.Rect(0, 0, f.size, f.size))
	}
	if f.masks == nil {
		f.masks = map[rune]*image.Alpha{}
	}
	f.masks[r] = m

	return m
}

func (f *iconFont) isIcon(r rune) bool {
	i := int(r - iconRuneBase)
	return i >= 0 && i < len(asset.Icons)
}
