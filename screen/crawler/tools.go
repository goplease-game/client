package crawler

import (
	"image/color"
	"slices"

	eimage "github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/input"
	"github.com/ebitenui/ebitenui/widget"
	dungeon "github.com/goplease-game/client/crawler"
	"github.com/goplease-game/client/sfx"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	toolIcon = gearIconSize / 2
	toolCell = 36 // across the disc under a thing
	// toolColumns is how many things fit side by side under the heroes' cards.
	toolColumns = (cardW + gearGap) / (toolCell + gearGap)
)

// The discs under the things: the level shows through them.
var (
	toolBg    = color.NRGBA{R: 0x3f, G: 0x5a, B: 0x75, A: 110}
	toolHover = color.NRGBA{R: 0x7f, G: 0x9a, B: 0xb5, A: 170}
)

// tools returns the things in the bag that are of use in the dungeon itself,
// not to a hero: chalk and keys, chalk first.
func (s *Screen) tools() []dungeon.ItemID {
	var tools []dungeon.ItemID
	for _, want := range []dungeon.ItemID{dungeon.ItemChalk, dungeon.ItemKey} {
		for _, id := range s.run.Bag() {
			if id == want {
				tools = append(tools, id)
			}
		}
	}

	return tools
}

// toolsRow shows tools under the heroes' cards, each on a disc of its own. A click on chalk uses it;
// a key is used by walking up to a locked door.
func (s *Screen) toolsRow(tools []dungeon.ItemID) *widget.Container {
	box := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewGridLayout(
		widget.GridLayoutOpts.Columns(toolColumns),
		widget.GridLayoutOpts.Spacing(gearGap, gearGap),
	)))

	for _, id := range tools {
		it := dungeon.ItemByID(id)
		var use func()
		if id == dungeon.ItemChalk && !s.run.HasMap() && !s.run.Level.Rest {
			use = s.useChalk
		}
		cell := thingButton(ItemImage(it, toolIcon), toolCell, disc(toolBg), disc(toolHover), use, ItemToolTip(it))
		if use != nil {
			cell.GetWidget().CursorHovered = input.CURSOR_POINTER
		}
		box.AddChild(cell)
	}

	return box
}

// disc is a circle of color c, toolCell across.
func disc(c color.Color) *eimage.NineSlice {
	img := ebiten.NewImage(toolCell, toolCell)
	vector.FillCircle(img, toolCell/2, toolCell/2, toolCell/2, c, true)

	return eimage.NewFixedNineSlice(img)
}

// useChalk draws the mini-map with the chalk in the bag.
func (s *Screen) useChalk() {
	if s.run.Use(slices.Index(s.run.Bag(), dungeon.ItemChalk)) {
		sfx.Play(chalkSound)
	}
}
