package crawler

import (
	"fmt"
	"io/fs"
	"math/rand/v2"
	"os"
	"reflect"
	"slices"
	"testing"

	"github.com/goplease-game/client/ds"
	"github.com/goplease-game/game-server/ability"
)

// thing returns a thing of kind k for level that has what ok asks for.
func thing(t *testing.T, k Kind, level int, ok func(*Item) bool) *Item {
	t.Helper()
	for seed := range uint32(2000) {
		if it := ItemByID(loot{kind: k, level: level, seed: seed}.id()); ok(it) {
			return it
		}
	}
	t.Fatalf("no such thing of kind %d on level %d", k, level)

	return nil
}

func TestFoundThingsAreWhole(t *testing.T) {
	t.Parallel()

	data := os.DirFS("../asset/data")
	rng := rand.New(rand.NewPCG(1, 2)) //nolint:gosec // a test
	kinds, given := map[Kind]bool{}, map[SkillID]bool{}
	for n := range 6000 {
		depth := 1 + n%MaxDepth
		id := rollLoot(rng, depth)
		it := ItemByID(id)
		if it == nil || it.ID != id || it.Name == "" || it.Tint == "" || it.Level != depth || len(it.slots()) == 0 {
			t.Fatalf("%s is not a whole thing: %+v", id, it)
		}
		if n%100 == 0 {
			made.Clear()
			if again := ItemByID(id); again == it || !reflect.DeepEqual(again, it) {
				t.Fatalf("%s is made differently each time", id)
			}
		}
		kinds[it.Kind] = true
		_, err := fs.Stat(data, it.Icon)
		if err != nil {
			t.Fatalf("%s has no picture: %v", it.Name, err)
		}

		checkStats(t, it)
		for _, sk := range it.Skills {
			s := SkillByID(sk)
			if it.Kind == KindWeapon {
				base := slices.IndexFunc(BaseWeapons, func(id ItemID) bool { return ItemByID(id).Icon == it.Icon })
				if sk != it.Skills[0] && !slices.Contains(weaponSkills[BaseWeapons[base]], sk) {
					t.Fatalf("%s gives %s", it.Name, sk)
				}
			} else if !slices.Contains(s.Items, it.Kind) {
				t.Fatalf("%s gives %s", it.Name, sk)
			}
			given[sk] = true
		}
	}
	for _, k := range lootKinds {
		if !kinds[k] {
			t.Errorf("nothing of kind %d is found", k)
		}
	}
	for _, sk := range allSkills {
		onWeapon := false
		for _, sks := range weaponSkills {
			onWeapon = onWeapon || slices.Contains(sks, sk.ID)
		}
		if (onWeapon || len(sk.Items) > 0) && !given[sk.ID] {
			t.Errorf("no thing gives %s", sk.ID)
		}
		_, err := fs.Stat(data, sk.Icon)
		if err != nil {
			t.Errorf("%s has no picture: %v", sk.ID, err)
		}
		if ab := ability.ByID(sk.Ability); ab.ID == ability.Unknown || !ab.IsBasicAttack() && ability.Exists(ab.ID) {
			t.Errorf("%s is not an ability of the adventure", sk.ID)
		}
	}
}

// checkStats checks that it adds what things of its kind do.
func checkStats(t *testing.T, it *Item) {
	t.Helper()
	switch it.Kind {
	case KindWeapon:
		if it.HP != 0 || it.ATK < 1 || len(it.Skills) < 1 || len(it.Skills) > 2 {
			t.Fatalf("%s adds %d HP, %d ATK and gives %v", it.Name, it.HP, it.ATK, it.Skills)
		}
	case KindHelmet, KindArmor, KindPants, KindBoots:
		if it.HP < 1 || it.ATK != 0 {
			t.Fatalf("%s adds %d HP, %d ATK", it.Name, it.HP, it.ATK)
		}
	case KindGloves:
		if it.HP != 0 || it.ATK < 1 {
			t.Fatalf("%s adds %d HP, %d ATK", it.Name, it.HP, it.ATK)
		}
	case KindRing, KindNecklace:
		if it.HP+it.ATK < 1 {
			t.Fatalf("%s adds nothing", it.Name)
		}
	default:
		if len(it.Skills) != 1 {
			t.Fatalf("%s gives %v, want one skill", it.Name, it.Skills)
		}
	}
}

func TestOneItemKindGivesTheSkillsListedForIt(t *testing.T) {
	names := func(k Kind) (out []ability.ID) {
		for _, sk := range skillsFor(k) {
			out = append(out, sk.Ability)
		}
		return out
	}
	if got := names(KindGloves); !slices.Equal(got, []ability.ID{ability.AdventureHeal, ability.AdventureHuntersMark}) {
		t.Errorf("gloves may give %v", got)
	}
	if len(names(KindRing)) != 0 || len(names(KindPants)) != 0 || len(names(KindNecklace)) != 0 {
		t.Error("rings, pants or necklaces give skills")
	}
}

func TestDeeperThingsAreStronger(t *testing.T) {
	sum := func(depth int) (n int) {
		rng := rand.New(rand.NewPCG(3, 4)) //nolint:gosec // a test
		for range 500 {
			it := ItemByID(rollLoot(rng, depth))
			n += it.HP + it.ATK
		}
		return n
	}
	if a, b, c := sum(1), sum(5), sum(MaxDepth); a >= b || b >= c {
		t.Errorf("things add %d, %d, %d on levels 1, 5 and the last", a, b, c)
	}
}

func TestGearHPNeitherHealsNorKills(t *testing.T) {
	r := NewRun(1, 1)
	r.SetStats(0, 20, 2, 3)
	armor := thing(t, KindArmor, 10, func(it *Item) bool { return it.HP >= 8 })
	ring := thing(t, KindRing, 1, func(it *Item) bool { return it.ATK == 1 && it.HP == 0 })

	r.stats[0].HP = 3 // 17 wounds
	r.Give(0, armor.ID)
	r.Give(0, ring.ID)
	if st := r.Stats(0); st.HP != 3+armor.HP || st.MaxHP != 20+armor.HP || st.ATK != 3 {
		t.Fatalf("in armor and a ring the hero is %+v", st)
	}
	r.stats[0].HP = 2
	for range 3 {
		r.TakeOff(0, SlotBody)
		if st := r.Stats(0); st.HP != 1 || st.MaxHP != 20 {
			t.Fatalf("without the armor the hero is %+v", st)
		}
		r.WearAny(0, len(r.Bag())-1)
		if st := r.Stats(0); st.HP != 2 {
			t.Fatalf("changing back and forth left %d HP, want 2", st.HP)
		}
	}
}

func TestGearAbilitiesReachTheArena(t *testing.T) {
	var e Equipment
	e.Equip(ItemGladius)
	for _, k := range []Kind{KindHelmet, KindArmor, KindGloves, KindBoots, KindShield} {
		e.Equip(thing(t, k, 1, func(it *Item) bool { return len(it.Skills) > 0 }).ID)
	}
	if _, _, abilities := e.Fighting(); len(abilities) != 5 {
		t.Fatalf("five skills give %v", abilities)
	}
}

func TestChestsStandWhereTheyCanBeOpened(t *testing.T) {
	t.Parallel()

	for seed := range int64(60) {
		for _, depth := range []int{1, 5, MaxDepth, MaxDepth + 5} {
			l := Generate(seed, depth)
			packs := Packs(l)
			chests := chestsOf(l, packs)
			ends, roles := 0, rolesOf(l)
			for i, room := range l.Rooms {
				if room.Center == l.Start || room.Center == l.Exit || !l.deadEnd(i) && roles[i] != roleLair {
					continue
				}
				ends++
				if !slices.ContainsFunc(chests, func(c Chest) bool { return l.RoomAt(c.Cell) == i }) {
					t.Errorf("seed %d depth %d: there is nothing in the dead end or lair at %v", seed, depth, room.Center)
				}
			}
			if want := max(baseChests+(depth-1)/chestStep, ends); len(chests) != want {
				t.Fatalf("seed %d depth %d: %d chests, want %d", seed, depth, len(chests), want)
			}
			foe := map[ds.HexCoord]bool{}
			for _, p := range packs {
				for _, e := range p.Enemies {
					foe[e.Cell] = true
				}
			}
			for _, c := range chests {
				if foe[c.Cell] || c.Cell == l.Exit || FindPath(l.Start, c.Cell, l.IsFloor) == nil {
					t.Fatalf("seed %d depth %d: a chest at %v", seed, depth, c.Cell)
				}
			}
		}
	}
}

// A room with one way in is a dead end, and stays one with a locked door in it.
func TestDeadEnds(t *testing.T) {
	disk := func(center ds.HexCoord) Room { return Room{Cells: disc(center, 2), Center: center} }
	l := &Level{Floor: map[ds.HexCoord]bool{}, Rooms: []Room{disk(ds.HexCoord{}), disk(ds.HexCoord{Q: 8}), disk(ds.HexCoord{Q: 16})}}
	dig := func(cells ...ds.HexCoord) {
		for _, c := range cells {
			l.Floor[c] = true
		}
	}
	for _, r := range l.Rooms {
		dig(r.Cells...)
	}
	for q := range 16 { // a corridor through all three, two cells wide
		dig(ds.HexCoord{Q: q}, ds.HexCoord{Q: q, R: 1})
	}
	door := []ds.HexCoord{{Q: -3}, {Q: -4}}
	dig(door...)
	l.Vaults = []Vault{{Passage: door}}
	for i, want := range []bool{true, false, true} {
		if l.deadEnd(i) != want {
			t.Errorf("room %d is a dead end: %t", i, !want)
		}
	}
	l.Vaults = nil // now it leads on
	if l.deadEnd(0) {
		t.Error("a room with two ways out is a dead end")
	}
}

func TestChestIsOpenedOnce(t *testing.T) {
	r := NewRun(1, 1)
	r.packs = nil
	c := r.Chests()[0]
	r.heroes[0] = walker{cell: c.Cell}
	r.look()
	r.Tick()
	if r.Chests()[0].Open {
		t.Fatal("a chest nobody was sent to is open")
	}
	if !r.OpenChest(c.Cell) {
		t.Fatal("the chest under the hero cannot be opened")
	}
	r.Tick()
	taken, coins := r.TakeFound()
	found := idsOf(taken)
	if !r.Chests()[0].Open || !slices.Contains(found, c.item) || !has(r, found) {
		t.Fatalf("the chest gave %v, the bag has %v", found, r.Bag())
	}
	if coins < minCoins || coins > maxCoins || r.Coins() != coins {
		t.Fatalf("the chest gave %d coins, the party has %d", coins, r.Coins())
	}
	had := len(r.Bag())
	r.Tick()
	if found, more := r.TakeFound(); len(r.Bag()) != had || len(found) != 0 || more != 0 {
		t.Fatal("the chest was opened twice")
	}
}

// Only the chest the party is sent to open opens, and only if nothing changes on the way.
func TestChestOpensOnlyWhenSentTo(t *testing.T) {
	r := NewRun(1, 1)
	r.packs = nil
	r.chests = r.chests[:1]
	c := &r.chests[0]
	near := r.Hero(0).Neighbors()
	i := slices.IndexFunc(near[:], r.CanWalkTo)
	c.Cell = near[i]
	start := r.Hero(0)

	r.WalkTo(c.Cell)
	ticks(r, 3*StepTicks)
	if r.Hero(0) != c.Cell || c.Open {
		t.Fatalf("passed by, it is open: %t", c.Open)
	}
	r.WalkTo(start)
	ticks(r, 3*StepTicks)
	r.OpenChest(c.Cell)
	r.WalkTo(start) // changed their mind
	ticks(r, 3*StepTicks)
	r.WalkTo(c.Cell)
	ticks(r, 3*StepTicks)
	if c.Open {
		t.Fatal("it opens though the party was sent elsewhere since")
	}
	r.WalkTo(start)
	ticks(r, 3*StepTicks)
	if !r.OpenChest(c.Cell) {
		t.Fatal("there is no way to it")
	}
	ticks(r, 3*StepTicks)
	if !c.Open || r.OpenChest(c.Cell) {
		t.Fatalf("sent to open it, it is open: %t", c.Open)
	}
}

func TestSomeFoesLeaveThings(t *testing.T) {
	foes, drops := 0, 0
	for seed := range int64(200) {
		l := Generate(seed, 1)
		for _, p := range Packs(l) {
			foes += len(p.Enemies)
			drops += len(dropsOf(l, p))
		}
	}
	if share := 100 * drops / foes; share < dropChance-3 || share > dropChance+3 {
		t.Errorf("%d%% of foes leave a thing, want about %d%%", share, dropChance)
	}
}

// A weapon found is a base one made stronger; the base one stays as it was.
func TestFoundWeaponsGrow(t *testing.T) {
	for _, id := range BaseWeapons {
		base := *ItemByID(id)
		same := func(it *Item) bool { return it.Icon == base.Icon }
		first, last := thing(t, KindWeapon, 1, same), thing(t, KindWeapon, MaxDepth, same)
		if first.ATK < base.ATK || last.ATK <= base.ATK+1 {
			t.Errorf("%s adds %d ATK, found on the first level %d, on the last %d", base.Name, base.ATK, first.ATK, last.ATK)
		}
		if last.TwoHanded != base.TwoHanded || last.Ranged != base.Ranged || last.Magic != base.Magic ||
			last.Skills[0] != base.Skills[0] || len(base.Skills) != 1 {
			t.Errorf("%s is not used as a %s", last.Name, base.Name)
		}
		if !reflect.DeepEqual(*ItemByID(id), base) {
			t.Errorf("finding a %s changed the base one", base.Name)
		}
	}
}

func TestAxeIsWorthBothHands(t *testing.T) {
	best := func(id ItemID, level int) (atk int) {
		for seed := range uint32(500) {
			if it := ItemByID((loot{kind: KindWeapon, level: level, seed: seed}).id()); it.Icon == ItemByID(id).Icon {
				atk = max(atk, it.ATK)
			}
		}
		return atk
	}
	for _, level := range []int{1, MaxDepth} {
		axe, sword := best(ItemBattleAxe, level), best(ItemGladius, level)
		if axe <= sword || axe >= 2*sword {
			t.Errorf("on level %d an axe adds up to %d ATK, a sword %d", level, axe, sword)
		}
	}
	if got := best(ItemBattleAxe, MaxDepth); got != 11 {
		t.Errorf("the best axe adds %d ATK, want 11", got)
	}
}

// A bigger party finds potions until it has more of them.
func TestPotionsAreFoundByTheSizeOfTheParty(t *testing.T) {
	for heroes, want := range map[int][]int{
		1: {30, 20, 10, 0, 0},
		2: {30, 22, 15, 7, 0, 0},
		4: {30, 25, 20, 15, 10, 5, 0, 0},
	} {
		for have, chance := range want {
			if got := potionChance(have, heroes); got != chance {
				t.Errorf("%d heroes with %d potions find one %d%% of the time, want %d%%", heroes, have, got, chance)
			}
		}
	}
}

func TestFewerPotionsAreFoundTheMoreThereAre(t *testing.T) {
	const tries = 2000
	for have, want := range []int{30, 20, 10, 0, 0} {
		got := 0
		for n := range uint64(tries) {
			r := &Run{Seed: 1, Level: &Level{Depth: 1}, gear: make([]Equipment, 1), stats: make([]Stats, 1), bag: []ItemID{ItemChalk}}
			for i := range have {
				if i == 0 {
					r.gear[0].Equip(ItemHealingPotion) // one worn counts too
				} else {
					r.Stash(ItemHealingPotion)
				}
			}
			r.treasure(n)
			found, _ := r.TakeFound()
			got += len(found)
		}
		if share := 100 * got / tries; share < want-3 || share > want+3 || want == 0 && got > 0 {
			t.Errorf("with %d potions one is found %d%% of the time, want %d%%", have, share, want)
		}
	}
}

func TestCoinsGrowWithDepth(t *testing.T) {
	rng := rand.New(rand.NewPCG(5, 6)) //nolint:gosec // a test
	for depth := 1; depth <= MaxDepth; depth++ {
		least, most := 1<<30, 0
		for range 2000 {
			n := coinsOn(rng, depth)
			least, most = min(least, n), max(most, n)
		}
		if least != 10*depth || most != 10*depth+20 {
			t.Errorf("level %d has %d to %d coins", depth, least, most)
		}
	}
}

func TestABeatenPackHasCoins(t *testing.T) {
	r := NewRun(1, 1)
	r.facing, r.fighting = 0, true
	r.EndBattle(true, []HeroOutcome{{HP: 5, Cell: r.Hero(0)}})
	if r.Coins() < minCoins {
		t.Errorf("the pack left %d coins", r.Coins())
	}
}

// has reports whether r's party has just ids, worn or in the bag.
func has(r *Run, ids []ItemID) bool {
	all := slices.Clone(r.Bag())
	for i := range r.Heroes() {
		for _, s := range Slots {
			if id := r.Gear(i).In(s); id != "" {
				all = append(all, id)
			}
		}
	}
	ids = slices.Clone(ids)
	slices.Sort(ids)
	slices.Sort(all)

	return slices.Equal(all, ids)
}

func TestChalkComesSoonerOrLater(t *testing.T) {
	const tries = 2000
	first, latest := 0, 0
	for seed := range int64(tries) {
		r := &Run{Seed: seed, Level: &Level{Depth: 1}, gear: make([]Equipment, 1), stats: make([]Stats, 1)}
		at := 0
		for n := range uint64(30) {
			r.treasure(n)
			found, _ := r.TakeFound()
			if !slices.Contains(idsOf(found), ItemChalk) {
				continue
			}
			if at > 0 {
				t.Fatalf("seed %d: chalk was found twice", seed)
			}
			at = int(n) + 1
		}
		// Once it is used up there may be more, at the first chance again.
		if r.chalkMisses != 0 {
			t.Fatalf("seed %d: the chance did not start over", seed)
		}
		r.bag = nil
		for n := range uint64(7) { //nolint:mnd
			r.treasure(100 + n) //nolint:mnd
		}
		if !slices.Contains(r.bag, ItemChalk) {
			t.Fatalf("seed %d: no chalk after the first", seed)
		}
		if at == 1 {
			first++
		}
		if at == 0 {
			t.Fatalf("seed %d: no chalk", seed)
		}
		latest = max(latest, at)
	}
	if share := 100 * first / tries; share < 12 || share > 18 {
		t.Errorf("chalk is found right away %d%% of the time, want 15%%", share)
	}
	// 15% more each time is over 100% on the seventh.
	if latest > 7 {
		t.Errorf("chalk took %d finds", latest)
	}
}

func TestChalkIsUsedFromTheBag(t *testing.T) {
	r := NewRun(1, 1)
	r.bag = []ItemID{ItemGladius, ItemChalk}
	if r.HasMap() || r.Use(0) || r.Use(2) || r.WearAny(0, 1) {
		t.Fatal("something but the chalk was used, or the chalk was worn")
	}
	if !r.Use(1) || !r.HasMap() || !slices.Equal(r.Bag(), []ItemID{ItemGladius}) {
		t.Fatalf("the chalk drew no map or was not used up: %v", r.Bag())
	}
	r.enter(2)
	r.Stash(ItemChalk)
	if n := len(r.bag) - 1; r.HasMap() || !r.Use(n) || !r.HasMap() {
		t.Error("the next level does not take chalk of its own")
	}
	r.Stash(ItemChalk)
	if r.Use(len(r.bag) - 1) {
		t.Error("chalk was wasted on a level with a map")
	}
}

func TestFoundThingsAreWornWhereThereIsRoom(t *testing.T) {
	helmet := func(seed uint32) ItemID { return loot{kind: KindHelmet, level: 1, seed: seed}.id() }
	shield := loot{kind: KindShield, level: 1, seed: 1}.id()

	r := NewRun(1, 3)
	r.Give(0, ItemLongbow)
	r.Give(1, ItemGladius)
	r.Give(2, ItemGladius)
	hp := r.Stats(0).HP
	r.find(helmet(1))
	if r.Gear(0).In(SlotHead) != helmet(1) || len(r.Bag()) != 0 {
		t.Fatalf("the helmet is not on the first hero; bag %v", r.Bag())
	}
	if got := r.Stats(0).HP; got != hp+ItemByID(helmet(1)).HP {
		t.Errorf("the helmet took HP from %d to %d", hp, got)
	}

	// The next goes to the next hero, but not to one who has fallen.
	r.stats[1].HP = 0
	r.find(helmet(2), helmet(3))
	if r.Gear(1).In(SlotHead) != "" || r.Gear(2).In(SlotHead) != helmet(2) || !slices.Equal(r.Bag(), []ItemID{helmet(3)}) {
		t.Fatalf("the helmets went to %q, %q and the bag %v", r.Gear(1).In(SlotHead), r.Gear(2).In(SlotHead), r.Bag())
	}

	// A bow holds the first hero's off hand; a weapon more is not put on.
	r.find(shield, ItemGladius)
	if r.Gear(0).In(SlotOffHand) != "" || r.Gear(2).In(SlotOffHand) != shield || r.Gear(0).In(SlotMainHand) != ItemLongbow {
		t.Error("the shield is not on the hero with a free hand")
	}
	if !slices.Contains(r.Bag(), ItemGladius) {
		t.Errorf("the second sword is not in the bag: %v", r.Bag())
	}

	// A two-handed weapon does not take a shield off.
	r.Gear(2).Unequip(SlotMainHand)
	r.find(ItemBattleAxe)
	if r.Gear(2).In(SlotOffHand) != shield || !slices.Contains(r.Bag(), ItemBattleAxe) {
		t.Error("the axe took the shield's place")
	}
}

func TestNoChalkOnALevelWithAMap(t *testing.T) {
	r := NewRun(1, 1)
	r.Stash(ItemChalk)
	r.Use(len(r.Bag()) - 1)
	for n := range uint64(50) {
		r.treasure(n)
	}
	if slices.Contains(r.Bag(), ItemChalk) || r.chalkMisses != 0 {
		t.Fatalf("chalk in the bag %v, %d misses counted", r.Bag(), r.chalkMisses)
	}

	r.enter(2)
	for n := range uint64(7) { //nolint:mnd // by then the chance is 100%
		r.treasure(n)
	}
	if !slices.Contains(r.Bag(), ItemChalk) {
		t.Error("no chalk on the next level")
	}
}

// idsOf returns the things found, wherever they went.
func idsOf(found []Found) []ItemID {
	ids := make([]ItemID, len(found))
	for i, f := range found {
		ids[i] = f.ID
	}

	return ids
}

// The first hero with nothing in its slot puts a thing on, and the rest goes in
// the bag: it is known which.
func TestFoundThingsTellWhereTheyWent(t *testing.T) {
	r := NewRun(1, 2)
	hood := loot{kind: KindHelmet, level: 1, seed: 1}.id()
	r.find(hood, hood, hood)
	found, _ := r.TakeFound()
	if len(found) != 3 || found[0].Wearer != 0 || found[1].Wearer != 1 || found[2].Wearer != -1 ||
		!slices.Equal(r.Bag(), []ItemID{hood}) {
		t.Fatalf("found %+v, the bag has %v", found, r.Bag())
	}
}

func TestChalkIsRarerDeeperDown(t *testing.T) {
	for _, tc := range []struct{ depth, misses, want int }{
		{1, 0, 15}, {1, 2, 45}, {2, 0, 14}, {5, 0, 11}, {6, 0, 10}, {6, 3, 40}, {7, 0, 9}, {10, 1, 12}, {11, 0, 5}, {20, 2, 15},
	} {
		if got := chalkChance(tc.depth, tc.misses); got != tc.want {
			t.Errorf("on level %d after %d misses the chance is %d%%, want %d%%", tc.depth, tc.misses, got, tc.want)
		}
	}
}

// A shield adds HP or ATK to its skill, and now and then both.
func TestShieldsAddHPOrATK(t *testing.T) {
	const n = 1000
	for _, level := range []int{1, 8} {
		hp, atk, both := 0, 0, 0
		for seed := range uint32(n) {
			it := loot{kind: KindShield, level: level, seed: seed}.make()
			if len(it.Skills) != 1 {
				t.Fatalf("%s has skills %v", it.Name, it.Skills)
			}
			switch {
			case it.HP > 0 && it.ATK > 0:
				both++
			case it.HP > 0:
				hp++
			case it.ATK > 0:
				atk++
			default:
				t.Fatalf("%s adds nothing", it.Name)
			}
		}
		if hp < n*3/10 || atk < n*3/10 || both < n/10 || both > n*3/10 {
			t.Errorf("level %d: %d add HP, %d ATK, %d both", level, hp, atk, both)
		}
	}
}

// A two-handed weapon is nearly as good as two one-handed ones of its sort, made for the same
// level and improved as many times, and never better on the average.
func TestTwoHandedWeaponsAreWorthBothHands(t *testing.T) {
	const n = 4000
	for _, level := range []int{1, 4, 7, 10} {
		for improved := range maxImproved + 1 {
			sum, count := map[[2]bool]int{}, map[[2]bool]int{}
			for seed := range uint32(n) {
				it := loot{kind: KindWeapon, level: level, seed: seed}.make()
				if improved > 0 {
					it = ItemByID(ItemID(fmt.Sprintf("%s+%d", it.ID, improved)))
				}
				sort := [2]bool{it.TwoHanded, it.Ranged}
				sum[sort] += it.ATK
				count[sort]++
			}
			for _, ranged := range []bool{false, true} {
				mean := func(two bool) float64 {
					sort := [2]bool{two, ranged}
					return float64(sum[sort]) / float64(count[sort])
				}
				if short := 2*mean(false) - mean(true); short < 0.7 || short > 1.3 {
					t.Errorf("level %d +%d, ranged %v: %.1f ATK, two one-handed %.1f",
						level, improved, ranged, mean(true), 2*mean(false))
				}
			}
		}
	}
}
