package crawler

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"

	"github.com/goplease-game/client/ds"
	"github.com/goplease-game/game-server/party"
)

// Keeper is who waits in a vault: what they do for the party.
type Keeper int

// The keepers.
const (
	KeeperMerchant Keeper = iota // sells things, and buys the party's
	KeeperSmith                  // makes things better
	KeeperTeacher                // gives a hero a stat point
	KeeperHealer                 // heals the party
	KeeperGambler                // plays dice for coins

	keeperCount = iota
)

// keeperEvents are the events of a hero going up to a keeper, by keeper.
var keeperEvents = [keeperCount]Event{
	KeeperMerchant: EventMerchant,
	KeeperSmith:    EventSmith,
	KeeperTeacher:  EventTeacher,
	KeeperHealer:   EventHealer,
	KeeperGambler:  EventGambler,
}

const (
	// merchantGoods is how many things found in the dungeon the merchant has,
	// besides alwaysSold.
	merchantGoods = 5
	// What a thing is worth is baseWorth, and more for each HP and ATK it
	// adds and each skill it gives. The merchant buys at a sellShare-th of it.
	baseWorth   = 20
	hpWorth     = 10
	atkWorth    = 25
	skillWorth  = 20
	potionWorth = 40
	chalkWorth  = 30
	keyWorth    = 60
	sellShare   = 2

	// maxImproved is how many times a thing can be improved. The first time
	// costs improveCost coins on the first level, and each next one as much more; on
	// a deeper one it is as many times more as it is deep.
	maxImproved = 3
	// smithWork is how many improvements the smith makes on a level, of all
	// things together.
	smithWork   = 3
	improveCost = 50
	// An improvement adds improveATK to the ATK a thing gives, twice as much for a
	// two-handed weapon, or improveHP to its HP if it gives no ATK.
	improveATK = 1
	improveHP  = 2

	// HealPrice is how many coins the healer takes for the whole party.
	HealPrice = 50

	diceSides = 6

	// goodsStream picks the random numbers of the merchant's goods.
	goodsStream = 0x600D
	// diceStream picks those of the gambler's dice.
	diceStream = 0xD1CE
)

// alwaysSold are the things every merchant has one of, besides those that differ.
var alwaysSold = []ItemID{ItemHealingPotion, ItemKey}

// Ware is a thing the merchant sells.
type Ware struct {
	ID    ItemID
	Price int
}

// Stat is a stat the teacher raises.
type Stat int

// The stats.
const (
	StatHP Stat = iota
	StatATK
	StatMP
)

// KeeperPost is where a keeper stands.
type KeeperPost struct {
	Keeper Keeper
	Cell   ds.HexCoord
}

// Keepers returns the keepers the party can get to: those of the vaults it has
// opened, of the secret room, once found, and of a place to rest, but for
// those who have left, see DismissKeepers.
func (r *Run) Keepers() []KeeperPost {
	posts := slices.Clone(r.Level.Posts)
	for _, v := range r.Level.Vaults {
		if v.Open {
			posts = append(posts, KeeperPost{v.Keeper, v.center})
		}
	}
	if h := r.Level.Hideout; h != nil && h.Open && h.has.keeper {
		posts = append(posts, KeeperPost{h.keeper, h.center})
	}
	if r.noGambler {
		posts = slices.DeleteFunc(posts, func(p KeeperPost) bool { return p.Keeper == KeeperGambler })
	}

	return slices.DeleteFunc(posts, func(p KeeperPost) bool { return slices.Contains(r.dismissed, p.Keeper) })
}

// Worth returns how many coins the merchant sells thing id for.
func Worth(id ItemID) int {
	it := ItemByID(id)
	switch {
	case it == nil:
		return 0
	case it.Kind == KindConsumable:
		return potionWorth
	case it.Kind == KindTool:
		return chalkWorth
	case it.Kind == KindKey:
		return keyWorth
	}

	return baseWorth + hpWorth*it.HP + atkWorth*it.ATK + skillWorth*len(it.Skills)
}

// SellPrice returns how many coins the merchant gives for thing id.
func SellPrice(id ItemID) int { return Worth(id) / sellShare }

// Goods returns what the merchant on this level has to sell.
func (r *Run) Goods() []Ware { return r.goods }

// BuyWare buys the merchant's n-th thing, into the bag. It reports false,
// and changes nothing, if there is none or the party has too few coins.
func (r *Run) BuyWare(n int) bool {
	defer r.act(DoBuyWare, n)()
	if n < 0 || n >= len(r.goods) || r.coins < r.goods[n].Price {
		return false
	}
	r.pay(r.goods[n].Price)
	r.bag = append(r.bag, r.goods[n].ID)
	r.goods = slices.Delete(r.goods, n, n+1)

	return true
}

// SellThing sells the bag's n-th thing to the merchant, who gives it back for
// the same coins. It reports whether there is one.
func (r *Run) SellThing(n int) bool {
	defer r.act(DoSell, n)()
	if n < 0 || n >= len(r.bag) {
		return false
	}
	w := Ware{ID: r.bag[n], Price: SellPrice(r.bag[n])}
	r.bag = slices.Delete(r.bag, n, n+1)
	r.coins += w.Price
	r.tally.CoinsEarned += w.Price
	r.goods = append(r.goods, w)

	return true
}

// Improved returns what the smith on this level makes of thing id, and for how many
// coins: the deeper, the more, as the party gets richer on the way down;
// ok is false for a thing that cannot be made better, or not any more.
func (r *Run) Improved(id ItemID) (better ItemID, cost int, ok bool) {
	better, ok = betterOf(id)
	if !ok {
		return "", 0, false
	}
	_, n := splitImproved(better)

	return better, improveCost * n * r.Level.Depth, true
}

// betterOf returns thing id improved once more; ok is false if it cannot be.
func betterOf(id ItemID) (better ItemID, ok bool) {
	it := ItemByID(id)
	if it == nil || it.Improved >= maxImproved {
		return "", false
	}
	switch it.Kind {
	case KindPoison, KindConsumable, KindTool, KindKey:
		return "", false
	default:
	}
	base, n := splitImproved(id)

	return ItemID(fmt.Sprintf("%s+%d", base, n+1)), true
}

// splitImproved parts id into the thing it is and how many times that has
// been improved: an improved thing's ItemID ends in "+1", "+2" and so on.
func splitImproved(id ItemID) (base ItemID, n int) {
	i := strings.LastIndexByte(string(id), '+')
	if i < 0 {
		return id, 0
	}
	n, err := strconv.Atoi(string(id[i+1:]))
	if err != nil {
		return id, 0
	}

	return id[:i], n
}

// improvedByID makes the improved thing id names; nil if it names none.
func improvedByID(id ItemID) *Item {
	base, n := splitImproved(id)
	was := ItemByID(base)
	if was == nil || n < 1 || n > maxImproved {
		return nil
	}
	if it, ok := made.Load(id); ok {
		return it.(*Item) //nolint:forcetypeassert // only Items are stored
	}
	it := *was
	it.ID, it.Improved = id, n
	it.Name = fmt.Sprintf("%s +%d", was.Name, n)
	switch {
	case it.TwoHanded:
		it.ATK += n * 2 * improveATK //nolint:mnd // it is in place of two things
	case it.ATK > 0:
		it.ATK += n * improveATK
	default:
		it.HP += n * improveHP
	}
	made.Store(id, &it)

	return &it
}

// ImprovementsLeft returns how many more improvements the smith on this level
// makes.
func (r *Run) ImprovementsLeft() int { return smithWork - r.smithed }

// ImproveWorn has the smith improve what hero i wears in slot s. It reports
// false, and changes nothing, if it cannot be, the party has too few coins or
// the smith has done enough on this level.
func (r *Run) ImproveWorn(i int, s Slot) bool {
	defer r.act(DoImproveWorn, i, int(s))()
	better, cost, ok := r.Improved(r.gear[i].In(s))
	if !ok || r.coins < cost || r.ImprovementsLeft() <= 0 {
		return false
	}
	defer r.rewear(i, r.maxHP(i))
	r.pay(cost)
	r.smithed++
	r.gear[i].slots[s] = better

	return true
}

// ImproveInBag is ImproveWorn for the bag's n-th thing.
func (r *Run) ImproveInBag(n int) bool {
	defer r.act(DoImproveInBag, n)()
	if n < 0 || n >= len(r.bag) {
		return false
	}
	better, cost, ok := r.Improved(r.bag[n])
	if !ok || r.coins < cost || r.ImprovementsLeft() <= 0 {
		return false
	}
	r.pay(cost)
	r.smithed++
	r.bag[n] = better

	return true
}

// CanTeach reports whether the teacher on this level may raise stat st of
// hero i: they do it once, and no hero walks further than party.MaxMP.
func (r *Run) CanTeach(i int, st Stat) bool {
	return !r.taught && i >= 0 && i < len(r.stats) && (st != StatMP || r.stats[i].MP < party.MaxMP)
}

// Taught reports whether the teacher on this level has given their point.
func (r *Run) Taught() bool { return r.taught }

// Teach raises stat st of hero i by one point: party.HPStep HP, 1 ATK or 1
// MP. It reports whether the teacher could.
func (r *Run) Teach(i int, st Stat) bool {
	defer r.act(DoTeach, i, int(st))()
	if !r.CanTeach(i, st) {
		return false
	}
	r.taught = true
	switch s := &r.stats[i]; st {
	case StatHP:
		was := r.maxHP(i)
		s.MaxHP += party.HPStep
		r.rewear(i, was)
	case StatATK:
		s.ATK++
	case StatMP:
		s.MP++
	}

	return true
}

// keeperAt returns the keeper who stands on c, in a vault the party has
// opened; ok is false if none does.
func (r *Run) keeperAt(c ds.HexCoord) (k Keeper, ok bool) {
	for _, p := range r.Keepers() {
		if p.Cell == c {
			return p.Keeper, true
		}
	}

	return 0, false
}

// stockGoods gives the merchant new goods, made for this level.
func (r *Run) stockGoods() {
	rng := rand.New(rand.NewPCG(uint64(r.Seed), r.Level.stream(goodsStream))) //nolint:gosec // a game's loot, not a secret
	r.goods = make([]Ware, 0, merchantGoods+len(alwaysSold))
	for range merchantGoods {
		id := r.fresh(rollLoot(rng, r.Level.Depth))
		r.goods = append(r.goods, Ware{id, Worth(id)})
	}
	for _, id := range alwaysSold {
		price := Worth(id)
		if id == ItemKey {
			price *= r.Level.Depth // what is behind the doors gets better, too
		}
		r.goods = append(r.goods, Ware{id, price})
	}
}
