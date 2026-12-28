package crawler

import "testing"

// withKeeper is a run with k in its first vault, open.
func withKeeper(k Keeper) *Run {
	r := NewRun(1, 1)
	r.Level.Vaults = r.Level.Vaults[:1]
	r.Level.Vaults[0].Keeper, r.Level.Vaults[0].Open = k, true
	r.AddCoins(10000)

	return r
}

func TestKeepersLeaveOnceSpent(t *testing.T) {
	for k, spend := range map[Keeper]func(r *Run) bool{
		KeeperTeacher: func(r *Run) bool { return r.Teach(0, StatHP) },
		KeeperGambler: func(r *Run) bool {
			_, ok := r.Gamble(r.Stakes()[0])
			return ok && r.GamesLeft() == 0
		},
		KeeperSmith: func(r *Run) bool {
			r.bag = []ItemID{ItemGladius}
			return r.ImproveInBag(0) && r.ImprovementsLeft() == 0
		},
	} {
		r := withKeeper(k)
		for range 10 {
			if left := r.DismissKeepers(); len(left) != 0 || len(r.Keepers()) != 1 {
				t.Fatalf("keeper %d leaves too early", k)
			}
			if spend(r) {
				break
			}
		}
		at := r.Level.Vaults[0].center
		if left := r.DismissKeepers(); len(left) != 1 || left[0] != (KeeperPost{k, at}) {
			t.Fatalf("keeper %d: %v leave", k, left)
		}
		if len(r.Keepers()) != 0 || r.SomeoneAt(at) || len(r.DismissKeepers()) != 0 {
			t.Errorf("keeper %d is still there", k)
		}

		// They are met again further down.
		r.enter(2)
		r.Level.Posts = []KeeperPost{{k, r.Level.Exit}}
		if len(r.Keepers()) != 1 {
			t.Errorf("keeper %d has left for good", k)
		}
	}
}

func TestMerchantAndHealerStay(t *testing.T) {
	for _, k := range []Keeper{KeeperMerchant, KeeperHealer} {
		r := withKeeper(k)
		r.stats[0].HP = 1
		r.Heal()
		for len(r.goods) > 0 {
			if !r.BuyWare(0) {
				break
			}
		}
		if len(r.DismissKeepers()) != 0 {
			t.Errorf("keeper %d leaves", k)
		}
	}
}
