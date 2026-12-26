package crawler

import "slices"

// spent reports whether keeper k has nothing more for the party on this level.
// The merchant and the healer always may.
func (r *Run) spent(k Keeper) bool {
	switch k {
	case KeeperTeacher:
		return r.taught
	case KeeperSmith:
		return r.ImprovementsLeft() <= 0
	case KeeperGambler:
		return r.GamesLeft() <= 0
	case KeeperMerchant, KeeperHealer:
	}

	return false
}

// DismissKeepers has the keepers who have nothing more for the party leave the
// level, and returns those who do.
// The whisperer never leaves: whether they do would tell if there is a secret room.
func (r *Run) DismissKeepers() []KeeperPost {
	var left []KeeperPost
	for _, p := range r.Keepers() {
		if r.spent(p.Keeper) {
			left = append(left, p)
		}
	}
	if len(left) == 0 {
		return nil
	}
	defer r.act(DoDismissKeepers)()
	for _, p := range left {
		if !slices.Contains(r.dismissed, p.Keeper) {
			r.dismissed = append(r.dismissed, p.Keeper)
		}
	}

	return left
}
