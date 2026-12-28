package crawler

import (
	"image/color"

	"github.com/goplease-game/client/asset"
	dungeon "github.com/goplease-game/client/crawler"
	"github.com/goplease-game/client/ui"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// Better is a skill a hero has got better at, and its level now.
type Better struct {
	Skill dungeon.SkillID
	Level int
}

// heroNameColor is the color of a hero told of, among other words.
var heroNameColor = ui.RGBFromHex("7cc4ff")

// betterParts returns what to tell of hero h, who has got better at sk and is at level now:
// always in the same words, to be read at a glance. The hero is in blue and the skill in gold,
// each by their picture.
func betterParts(h *Hero, sk *dungeon.Skill, level int) []lootPart {
	told, clr := " is now better at ", textColor
	if level >= dungeon.MaxSkillLevel {
		told, clr = " has mastered ", coinsColor
	}

	return []lootPart{
		{img: inColor(ui.PortraitImage(h.Portrait, lootIcon), heroNameColor)},
		{text: h.Name, clr: heroNameColor},
		{text: told, clr: clr},
		{text: sk.Name, clr: coinsColor},
		{img: betterImage(asset.Image(sk.Icon, lootIcon))},
	}
}

// TellBetter tells the player that a hero has got better at a skill; that they
// have mastered it, in a gold frame.
func (s *Screen) TellBetter(hero int, b Better) {
	sk := dungeon.SkillByID(b.Skill)
	if sk == nil || hero < 0 || hero >= len(s.heroes) {
		return
	}
	s.addNote(lootNote{parts: betterParts(&s.heroes[hero], sk, b.Level), gold: b.Level >= dungeon.MaxSkillLevel})
}

// inColor returns a white picture lootIcon pixels wide in color clr.
func inColor(icon *ebiten.Image, clr color.Color) *ebiten.Image {
	img := ebiten.NewImage(lootIcon, lootIcon)
	op := &ebiten.DrawImageOptions{}
	op.ColorScale.ScaleWithColor(clr)
	img.DrawImage(icon, op)

	return img
}

// betterImage is the picture of a skill, in gold, with a green arrow up at its top right corner:
// half of the arrow is past the edge, to hide less of the picture.
func betterImage(icon *ebiten.Image) *ebiten.Image {
	const past = 8 // half of the arrow with its dark edge
	img := ebiten.NewImage(lootIcon+past, lootIcon)
	img.DrawImage(inColor(icon, coinsColor), nil)

	// The arrow has a dark edge, to stand out from the picture.
	arrow := func(grow float32) *vector.Path {
		const (
			mid, top, bottom = lootIcon, 2, 15
			neck             = top + 7
			head, shaft      = 6, 2
		)
		p := &vector.Path{}
		p.MoveTo(mid, top-grow)
		p.LineTo(mid+head+grow, neck+grow)
		p.LineTo(mid+shaft+grow, neck+grow)
		p.LineTo(mid+shaft+grow, bottom+grow)
		p.LineTo(mid-shaft-grow, bottom+grow)
		p.LineTo(mid-shaft-grow, neck+grow)
		p.LineTo(mid-head-grow, neck+grow)
		p.Close()

		return p
	}
	fill(img, arrow(2), minimapBg) //nolint:mnd
	fill(img, arrow(0), tickColor)

	return img
}
