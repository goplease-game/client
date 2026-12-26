package screen

import (
	"testing"

	dungeon "github.com/goplease-game/client/crawler"
	"github.com/goplease-game/game-server/ability"
)

func TestBetterKnowsTheLevel(t *testing.T) {
	for _, level := range []int{2, dungeon.MaxSkillLevel} {
		b := better(string(dungeon.SkillStab), ability.AtLevel(ability.BasicMeleeAttack, level))
		if b.Skill != dungeon.SkillStab || b.Level != level {
			t.Errorf("at level %d it is %+v", level, b)
		}
	}
}
