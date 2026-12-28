package crawler

import (
	"slices"
	"testing"

	"github.com/goplease-game/game-server/party"
)

func TestKeepersDiffer(t *testing.T) {
	t.Parallel()

	first := map[Keeper]bool{}
	for seed := int64(1); seed <= 30; seed++ {
		met := map[Keeper]bool{}
		for i, v := range Generate(seed, 1).Vaults {
			met[v.Keeper] = true
			if i == 0 {
				first[v.Keeper] = true
			}
		}
		if len(met) != vaultCount {
			t.Errorf("seed %d: two vaults have the same keeper", seed)
		}
	}
	if len(first) != keeperCount {
		t.Errorf("the first vault has only %d of the keepers", len(first))
	}
}

func TestMerchantSellsAndBuys(t *testing.T) {
	r := NewRun(1, 1)
	goods := slices.Clone(r.Goods())
	if len(goods) != merchantGoods+len(alwaysSold) {
		t.Fatalf("%d goods", len(goods))
	}
	if r.BuyWare(0) || len(r.Bag()) != 0 {
		t.Fatal("sold for no coins")
	}
	r.AddCoins(goods[0].Price)
	if !r.BuyWare(0) || r.Coins() != 0 || !slices.Equal(r.Bag(), []ItemID{goods[0].ID}) || len(r.Goods()) != len(goods)-1 {
		t.Fatalf("bought: %d coins, bag %v", r.Coins(), r.Bag())
	}

	price := SellPrice(goods[0].ID)
	if price <= 0 || price >= goods[0].Price {
		t.Fatalf("sells for %d and buys for %d", goods[0].Price, price)
	}
	if !r.SellThing(0) || r.Coins() != price || len(r.Bag()) != 0 {
		t.Fatalf("sold: %d coins, bag %v", r.Coins(), r.Bag())
	}
	// A thing sold by mistake is bought back at no loss.
	if !r.BuyWare(len(r.Goods())-1) || r.Coins() != 0 || len(r.Bag()) != 1 {
		t.Fatal("the thing sold is not given back")
	}
	if r.SellThing(1) || r.BuyWare(-1) {
		t.Fatal("a thing that is not there changes hands")
	}
}

func TestSmithImproves(t *testing.T) {
	r := NewRun(1, 1)
	r.Give(0, ItemGladius)
	if r.ImproveWorn(0, SlotMainHand) {
		t.Fatal("improved for no coins")
	}
	atk := r.Stats(0).ATK
	for n := 1; n <= maxImproved; n++ {
		r.AddCoins(n * improveCost)
		if !r.ImproveWorn(0, SlotMainHand) || r.Coins() != 0 || r.Stats(0).ATK != atk+n {
			t.Fatalf("improved %d times: %d coins, ATK %d", n, r.Coins(), r.Stats(0).ATK)
		}
	}
	if it := ItemByID(r.Gear(0).In(SlotMainHand)); it.Name != "Gladius +3" || !it.Fits(SlotMainHand) || len(it.Skills) != 1 {
		t.Fatalf("the sword is now %+v", it)
	}
	r.AddCoins(1000)
	r.Stash(ItemStiletto)
	if r.ImprovementsLeft() != 0 || r.ImproveInBag(0) || r.Coins() != 1000 {
		t.Fatal("the smith makes a fourth improvement")
	}
	r.bag = nil
	r.enter(2)
	if r.ImprovementsLeft() != smithWork {
		t.Fatal("the next smith does not work")
	}
	if r.ImproveWorn(0, SlotMainHand) || r.ImproveWorn(0, SlotHead) {
		t.Fatal("improved past the most, or an empty slot")
	}

	// A thing found in the dungeon; armor gives HP, to the wounded too.
	armor := loot{kind: KindArmor, level: 3, seed: 7}.id()
	r.Stash(armor)
	r.Stash(ItemHealingPotion)
	if !r.ImproveInBag(0) || r.ImproveInBag(1) || r.ImproveInBag(2) {
		t.Fatal("the bag's things are not improved as they should be")
	}
	if got, want := ItemByID(r.Bag()[0]).HP, ItemByID(armor).HP+improveHP; got != want {
		t.Fatalf("the armor gives %d HP, want %d", got, want)
	}
	r.Wear(0, 0, SlotBody)
	r.stats[0].HP -= 4
	was := r.Stats(0)
	if !r.ImproveWorn(0, SlotBody) {
		t.Fatal("the armor worn is not improved")
	}
	if st := r.Stats(0); st.MaxHP != was.MaxHP+improveHP || st.HP != was.HP+improveHP {
		t.Fatalf("HP %d/%d, was %d/%d", st.HP, st.MaxHP, was.HP, was.MaxHP)
	}
}

func TestTeacherGivesOnePoint(t *testing.T) {
	r := NewRun(1, 2)
	r.SetStats(0, 20, 2, party.MaxMP)
	if r.CanTeach(0, StatMP) || !r.CanTeach(1, StatMP) || r.Teach(0, StatMP) {
		t.Fatal("a hero is taught to walk too far")
	}
	if !r.Teach(0, StatHP) || r.Stats(0).HP != 20+party.HPStep || r.Stats(0).MaxHP != 20+party.HPStep {
		t.Fatalf("taught HP: %+v", r.Stats(0))
	}
	if !r.Taught() || r.Teach(1, StatATK) {
		t.Fatal("the teacher gives more than one point")
	}
	r.enter(2)
	if !r.Teach(1, StatATK) || r.Stats(1).ATK != defaultATK+1 {
		t.Fatal("the next teacher gives nothing")
	}
}

// A key bought opens a door as one found does, and the merchant has just one.
func TestMerchantSellsAKey(t *testing.T) {
	r, v := atDoor(t, 1)
	isKey := func(w Ware) bool { return w.ID == ItemKey }
	n := slices.IndexFunc(r.Goods(), isKey)
	if n < 0 {
		t.Fatal("no key for sale")
	}
	r.AddCoins(keyWorth)
	if !r.BuyWare(n) || r.Coins() != 0 || !r.HasKey() || slices.ContainsFunc(r.Goods(), isKey) {
		t.Fatalf("bought: %d coins left, a key: %v", r.Coins(), r.HasKey())
	}
	if ev := goTo(t, r, v.Door); ev != EventUnlocked || !v.Open || r.HasKey() {
		t.Fatalf("with the key bought: event %v, open %v", ev, v.Open)
	}
}

func TestKeysCostMoreDeeperDown(t *testing.T) {
	r := NewRun(1, 1)
	for depth, want := range map[int]int{1: 60, 2: 120, 7: 420, MaxDepth: 600} {
		r.enter(depth)
		n := slices.IndexFunc(r.Goods(), func(w Ware) bool { return w.ID == ItemKey })
		if got := r.Goods()[n].Price; got != want {
			t.Errorf("on level %d a key costs %d, want %d", depth, got, want)
		}
	}
}

// The deeper the smith is, the more an improvement costs.
func TestImprovementsCostMoreFurtherDown(t *testing.T) {
	r := NewRun(1, 1)
	for _, tc := range []struct {
		depth, want int
		id          ItemID
	}{
		{1, improveCost, ItemGladius},
		{1, 3 * improveCost, ItemGladius + "+2"},
		{8, 8 * improveCost, ItemGladius},
		{8, 24 * improveCost, ItemGladius + "+2"},
	} {
		r.Level.Depth = tc.depth
		if _, cost, ok := r.Improved(tc.id); !ok || cost != tc.want {
			t.Errorf("%s on level %d costs %d, want %d", tc.id, tc.depth, cost, tc.want)
		}
	}
}
