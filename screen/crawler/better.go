package crawler

import (
	"fmt"

	"github.com/goplease-game/client/asset"
	dungeon "github.com/goplease-game/client/crawler"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// Better is a skill a hero has got better at, and its level now.
type Better struct {
	Skill dungeon.SkillID
	Level int
}

// betterLine returns what to tell of hero name, who has got better at skill and is at level
// now: always in the same words, to be read at a glance.
func betterLine(name, skill string, level int) string {
	if level >= dungeon.MaxSkillLevel {
		return fmt.Sprintf("%s has mastered %s", name, skill)
	}

	return fmt.Sprintf("%s is now better at %s", name, skill)
}

// TellBetter tells the player that a hero has got better at a skill; that they
// have mastered it, in gold.
func (s *Screen) TellBetter(hero int, b Better) {
	sk := dungeon.SkillByID(b.Skill)
	if sk == nil || hero < 0 || hero >= len(s.heroes) {
		return
	}
	mastered := b.Level >= dungeon.MaxSkillLevel
	s.addNote(lootNote{
		img:  betterImage(asset.Image(sk.Icon, lootIcon), mastered),
		text: betterLine(s.heroes[hero].Name, sk.Name, b.Level),
		gold: mastered,
	})
}

// betterImage is the picture of a skill, gold if it is mastered, with a green
// arrow up at its corner.
func betterImage(icon *ebiten.Image, mastered bool) *ebiten.Image {
	img := ebiten.NewImage(lootIcon, lootIcon)
	op := &ebiten.DrawImageOptions{}
	if mastered {
		op.ColorScale.ScaleWithColor(coinsColor)
	}
	img.DrawImage(icon, op)

	// The arrow has a dark edge, to stand out from the picture.
	arrow := func(grow float32) *vector.Path {
		const (
			mid, top, bottom = lootIcon - 8, lootIcon - 15, lootIcon - 2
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
