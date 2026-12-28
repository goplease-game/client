package crawler

import (
	"slices"

	"github.com/goplease-game/game-server/ability"
)

// MoveAbility puts ability i of hero, as Abilities lists them, in place to among them: they
// have them in this order in a battle too. What they have no thing for now keeps its place
// for when they do. What works by itself comes after all the rest, and stays there. It reports
// false, and changes nothing, if there is no such place or a battle is on.
func (r *Run) MoveAbility(hero, i, to int) bool {
	defer r.act(DoMoveAbility, hero, i, to)()
	if hero < 0 || hero >= len(r.heroes) || r.fighting {
		return false
	}
	now := r.Abilities(hero)
	if i == to || i < 0 || to < 0 || i >= len(now) || to >= len(now) ||
		ability.ByID(now[i]).IsPassive != ability.ByID(now[to]).IsPassive {
		return false
	}
	for n, id := range now {
		now[n] = placeOf(id)
	}
	was := slices.Clone(r.order[hero])
	for _, id := range now {
		if !slices.Contains(was, id) {
			was = append(was, id)
		}
	}
	// Those they have now change places among themselves.
	has := slices.Clone(now)
	move(now, i, to)
	for n, id := range was {
		if slices.Contains(has, id) {
			was[n], now = now[0], now[1:]
		}
	}
	r.order[hero] = was

	return true
}

// placeOf is what stands for ability id in the order of a hero's: at any level it is the
// same, and so are all basic attacks, of which they have but one.
func placeOf(id ability.ID) ability.ID {
	if ability.ByID(id).IsBasicAttack() {
		return ability.BasicMeleeAttack
	}

	return id.Plain()
}

// inOrder sorts the abilities of hero i as the player has put them, those not put
// anywhere yet after them, and what works by itself last.
func (r *Run) inOrder(i int, abilities []ability.ID) {
	place := func(id ability.ID) int {
		n := slices.Index(r.order[i], placeOf(id))
		if n < 0 {
			n = len(r.order[i])
		}
		if ability.ByID(id).IsPassive {
			n += len(r.order[i]) + 1
		}

		return n
	}
	slices.SortStableFunc(abilities, func(a, b ability.ID) int { return place(a) - place(b) })
}
