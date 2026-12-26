package crawler

// MoveHero puts hero i in place to among the heroes, those between moving up or
// down by one: they take their turns in a battle in this order. Each stays where
// they stand on the level, or on their way. It reports false, and changes
// nothing, if there is no such place or a battle is on.
func (r *Run) MoveHero(i, to int) bool {
	defer r.act(DoMoveHero, i, to)()
	n := len(r.heroes)
	if i == to || i < 0 || to < 0 || i >= n || to >= n || r.fighting {
		return false
	}
	move(r.heroes, i, to)
	move(r.gear, i, to)
	move(r.stats, i, to)
	move(r.skills, i, to)
	move(r.hidden, i, to)
	move(r.order, i, to)

	return true
}

// move puts item i of list in place to.
func move[T any](list []T, i, to int) {
	step := 1
	if to < i {
		step = -1
	}
	for ; i != to; i += step {
		list[i], list[i+step] = list[i+step], list[i]
	}
}
