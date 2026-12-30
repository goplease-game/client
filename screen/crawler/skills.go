package crawler

import (
	"github.com/ebitenui/ebitenui/widget"
	dungeon "github.com/goplease-game/client/crawler"
	"github.com/goplease-game/client/screen/arena"
	"github.com/goplease-game/game-server/ability"
)

// renderSkills shows the hero's abilities as the arena does in a battle,
// with the damage they deal in what the hero wears: what they do on the left, and
// what works by itself, their personality, at the right edge. The skills they remember
// without the things that give them are not told of. A card can be dragged to another
// place in its row, see skillDrag.
func (g *gearView) renderSkills() {
	g.skills.RemoveChildren()
	abilities, atk := g.s.run.Abilities(g.hero), g.s.run.Stats(g.hero).ATK
	var active, passive []ability.ID
	for _, id := range abilities {
		if ability.ByID(id).IsPassive {
			passive = append(passive, id)
		} else {
			active = append(active, id)
		}
	}

	bars := widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewGridLayout(
			widget.GridLayoutOpts.Columns(2), //nolint:mnd
			widget.GridLayoutOpts.Stretch([]bool{true, false}, nil),
			widget.GridLayoutOpts.Spacing(gearGap, 0),
		)),
		widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.RowLayoutData{Stretch: true})),
	)
	bar := arena.AbilityBar(active, atk, g.skillCard)
	g.bars = []skillBar{{cards: bar}}
	bars.AddChild(row(0, bar))
	if len(passive) > 0 {
		bar := arena.AbilityBar(passive, atk, g.skillCard)
		g.bars = append(g.bars, skillBar{cards: bar, first: len(active)})
		bars.AddChild(bar)
	}
	g.skills.AddChild(
		label("Skills", 16, gearLabelColor), //nolint:mnd
		bars,
	)
}

// skillCard tells at the bottom of ability id's tooltip which of the hero's things gives it,
// and has a right click take that off. There is nothing of it if no thing does.
func (g *gearView) skillCard(id ability.ID) arena.BarCard {
	it, in := g.s.run.GivenBy(g.hero, id)
	if it == nil {
		return arena.BarCard{}
	}
	const icon, size, gap = 22, 14, 5
	rivals := g.s.run.Rivals(g.hero, dungeon.SkillID(id.Plain()))
	below := g.s.tellClash(rivals)
	below = append(below, tipLine(), row(gap,
		center(widget.NewGraphic(widget.GraphicOpts.Image(ItemImage(it, icon)))),
		center(label("Given by", size, tipMutedColor)),
		center(label(plainName(it), size, tipTitleColor)),
	))

	return arena.BarCard{
		Below: below, ExtraCooldown: len(rivals),
		OnRightClick: func() { g.takeOff(in) },
	}
}
