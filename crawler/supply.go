package crawler

import (
	"slices"
	"sync"
)

// Supply is the party's bag as a battle draws on it: a hero who uses up the
// consumable they wear puts on another like it, if there is one. The bag itself
// changes once the battle is over, see HeroOutcome. The battle asks for things
// on another goroutine than the game's.
type Supply struct {
	mu    sync.Mutex
	left  []ItemID
	taken map[int]int // how many each hero has put on
}

// Supply returns what the party has in the bag for the battle it is in.
func (r *Run) Supply() *Supply {
	return &Supply{left: slices.Clone(r.bag), taken: map[int]int{}}
}

// Take has hero i put on another id in place of the one just used up. It
// reports false if there are no more.
func (s *Supply) Take(i int, id ItemID) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	n := slices.Index(s.left, id)
	if n < 0 {
		return false
	}
	s.left = slices.Delete(s.left, n, n+1)
	s.taken[i]++

	return true
}

// Taken returns how many things hero i has put on in the battle.
func (s *Supply) Taken(i int) int {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.taken[i]
}

// restock takes out of the bag what hero i put on in a battle, n things like the
// one they wore, and has them wear none if they used up the last, too.
func (r *Run) restock(i, n int, usedUp bool) {
	id := r.gear[i].In(SlotConsumable)
	for range n {
		if at := slices.Index(r.bag, id); at >= 0 {
			r.bag = slices.Delete(r.bag, at, at+1)
		}
	}
	if usedUp {
		r.gear[i].Unequip(SlotConsumable)
	}
}
