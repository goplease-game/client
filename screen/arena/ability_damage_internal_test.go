package arena

import (
	"testing"

	"github.com/goplease-game/game-server/ability"
)

func TestAbilityDamage(t *testing.T) {
	const atk = 4

	tests := map[ability.ID]string{
		ability.BasicMeleeAttack: "4",
		ability.Fireball:         "4",
		ability.HamstringShot:    "2",
		ability.GangUp:           "4/7",
		ability.Heal:             "",
		ability.Haste:            "",
	}
	for id, want := range tests {
		if got := abilityDamage(ability.ByID(id), atk); got != want {
			t.Errorf("abilityDamage(%s) = %q, want %q", id, got, want)
		}
	}
}

func TestAbilityDamageOfUnknownForm(t *testing.T) {
	ab := ability.Ability{DamageHint: "ATK per target"}
	if got, want := abilityDamage(ab, 4), "4 per target"; got != want {
		t.Errorf("abilityDamage() = %q, want %q", got, want)
	}
}
