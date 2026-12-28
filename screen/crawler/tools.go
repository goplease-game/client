package crawler

import (
	"image/color"
	"slices"

	eimage "github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/input"
	"github.com/ebitenui/ebitenui/widget"
	dungeon "github.com/goplease-game/client/crawler"
	"github.com/goplease-game/client/sfx"
	"github.com/goplease-game/client/ui"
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
		if id == dungeon.ItemChalk && s.canUseChalk() {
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

// canUseChalk reports whether the party has chalk, and a map to draw with it.
func (s *Screen) canUseChalk() bool {
	return !s.run.HasMap() && !s.run.Level.Rest && slices.Contains(s.run.Bag(), dungeon.ItemChalk)
}

// useChalk draws the mini-map with the chalk in the bag, if it can.
func (s *Screen) useChalk() {
	if s.canUseChalk() && s.run.Use(slices.Index(s.run.Bag(), dungeon.ItemChalk)) {
		s.drawMap()
	}
}

// drawMap has the mini-map drawn, now that the party has used chalk.
func (s *Screen) drawMap() {
	s.mapHidden = false
	sfx.Play(chalkSound)
	s.mini.sketch()
}

// robbed tells the player that the chalk is gone: the mini-map stays as it is.
func (s *Screen) robbed() {
	s.lead.off = true // the party has stopped, though the button may be held
	s.showTheft()
	s.unsaved = true
	s.updateStairsBtn()
	s.addLoot(ItemImage(dungeon.ItemByID(dungeon.ItemChalk), lootIcon), "Chok stole your chalk!", func() { sfx.Play("swoosh.ogg") })
}

// tellHunter tells the player who has come for the party, once it sees him.
func (s *Screen) tellHunter() {
	_, _, _, noticed, ok := s.run.Hunter() //nolint:dogsled // only whether he is seen
	if !ok || !noticed || s.hunted {
		return
	}
	s.hunted = true
	f, _ := dungeon.FoeByID(dungeon.FoeChuk)
	s.addLoot(ui.PortraitImage(f.Portrait, lootIcon), "Chuk is here for his brother!", func() { sfx.Play("male_brave_scream.ogg") })
}

// toggleMap puts the mini-map away with all that is under it: what the party knows of the
// level and the button to the stairs. Or it shows them again, if there is any of it.
func (s *Screen) toggleMap() {
	if s.canToggleMap() {
		s.mapHidden = !s.mapHidden
	}
}

// canToggleMap reports whether there is anything toggleMap puts away or shows.
func (s *Screen) canToggleMap() bool { return s.hasMap() || len(s.knownSecrets()) > 0 }

// hasMap reports whether there is a mini-map to show, be it an old one.
func (s *Screen) hasMap() bool { return s.run.HasMap() || len(s.run.OldMap()) > 0 }

// mapShown reports whether the mini-map is on the screen.
func (s *Screen) mapShown() bool { return s.hasMap() && !s.mapHidden }
