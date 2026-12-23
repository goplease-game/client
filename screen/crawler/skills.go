package crawler

import "github.com/goplease-game/client/screen/arena"

// renderSkills shows the hero's abilities as the arena does in a battle,
// with the damage they deal in what the hero wears. The skills they remember
// without the things that give them are not told of.
func (g *gearView) renderSkills() {
	g.skills.RemoveChildren()
	u, abilities := g.s.heroUnit(g.hero)
	g.skills.AddChild(
		label("Skills", 16, gearLabelColor), //nolint:mnd
		arena.AbilityBar(abilities, u.ATK),
	)
}
