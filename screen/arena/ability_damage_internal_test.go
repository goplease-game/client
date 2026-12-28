package arena

import (
	"slices"
	"testing"

	"github.com/goplease-game/client/ds"
	"github.com/goplease-game/game-server/ability"
	"github.com/goplease-game/game-server/ability/status"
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

// Steady Aim adds to the basic attack of one who has not moved, by its level.
func TestSteadyAimBonus(t *testing.T) {
	aim := ability.AtLevel(ability.AdventureSteadyAim, 7)
	u := &ds.Unit{Abilities: []ability.ID{ability.BasicRangeAttack, ability.Fireball, aim}}
	shot := ability.ByID(ability.BasicRangeAttack)
	if got := steadyAimBonus(u, shot); got != 3 {
		t.Errorf("standing still adds %d, want 3", got)
	}
	if got := steadyAimBonus(u, ability.ByID(ability.Fireball)); got != 0 {
		t.Errorf("a fireball has %d more", got)
	}
	u.MovedThisTurn = true
	if got := steadyAimBonus(u, shot); got != 0 {
		t.Errorf("after a walk it adds %d", got)
	}
	u = &ds.Unit{Abilities: []ability.ID{ability.BasicRangeAttack}}
	if got := steadyAimBonus(u, shot); got != 0 {
		t.Errorf("without the skill it adds %d", got)
	}
}

// What statuses add is a part of the ATK, and so of the damage that goes by it.
func TestStatusBonuses(t *testing.T) {
	u := &ds.Unit{CurrentAtk: 14}
	strike := ability.ByID(ability.AtLevel(ability.BasicMeleeAttack, 6))
	if got := statusBonuses(u, strike); len(got) != 0 {
		t.Errorf("without a status there is %v", got)
	}
	for st, sv := range map[status.Type]status.Value{
		status.Impatience: {Value: 1, Gained: 4}, status.Frenzied: {Value: 3}, status.Rallied: {Value: 2},
		status.Hasted: {Value: 1}, status.Marked: {Value: 1},
	} {
		sv.Status = status.ByType(st)
		u.AddStatus(sv)
	}
	want := []statusBonus{{status.Rallied, 2}, {status.Frenzied, 3}, {status.Impatience, 4}}
	if got := statusBonuses(u, strike); !slices.Equal(got, want) {
		t.Errorf("the statuses add %v, want %v", got, want)
	}
	u.AddStatus(status.Value{Status: status.ByType(status.Impatience), Value: 1})
	if got := statusBonuses(u, strike); !slices.Equal(got, want[:2]) {
		t.Errorf("with impatience just begun they add %v, want %v", got, want[:2])
	}
	if got := statusBonuses(u, ability.ByID(ability.HamstringShot)); len(got) != 0 {
		t.Errorf("a shot not by ATK has %v more", got)
	}
}
