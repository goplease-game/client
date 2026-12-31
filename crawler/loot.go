package crawler

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"sync"

	"github.com/goplease-game/client/ds"
)

// Everything about the things found in the dungeon is made up here: what
// they look like, how strong they are on which level, and where they lie.

const (
	// skillChance is the chance in a hundred that a thing that need not come
	// with a skill has one.
	skillChance = 35
	// bothChance is the same for a shield to add both HP and ATK.
	bothChance = 20
	// atkStep is how many levels down a thing's ATK takes to grow by one.
	atkStep = 4
	// weaponStep is the same for a weapon: it is most of a hero's ATK.
	weaponStep = 3

	// dropChance is the chance in a hundred that a beaten foe leaves a thing.
	dropChance = 10
	// baseChests is how many chests the first level has; every chestStep
	// levels down there is one more. A level with more dead ends than that has a
	// chest in each.
	baseChests = 2
	chestStep  = 4

	// chestStream and dropStream pick the random numbers of the chests and of
	// what foes leave, apart from the level's own and from its foes'.
	chestStream = 0xC4E5
	dropStream  = 0xD409
	// treasureStream picks those of the coins and potions, see treasure.
	treasureStream = 0x7EA5
	// packSource is what the sources of treasure begin from that are packs, by
	// their room; those below are chests.
	packSource = 1000

	// basePotionChance is the chance in a hundred that a chest or a beaten pack
	// has a healing potion, for a party with none. It falls evenly with each the
	// party has, to nothing at sparePotions more than there are heroes.
	basePotionChance = 30
	sparePotions     = 2

	// baseChalkChance is the chance in a hundred that a chest or a beaten pack on
	// the first level has the chalk: one less on each level down, but no less than
	// minChalkChance. It grows by as much each time there is none, and
	// starts over once there is. A party with chalk in the bag, or
	// with a map of the level already, finds none.
	baseChalkChance = 15
	minChalkChance  = 5

	// A chest or a beaten pack has minCoins to maxCoins coins on the first
	// level, and coinsStep more on each one down.
	minCoins  = 10
	maxCoins  = 30
	coinsStep = 10
)

// look is what a thing looks like: its name, without a color, and picture.
type look struct {
	name, icon string
}

// looks are the looks of every kind of thing found in the dungeon.
var looks = map[Kind][]look{
	KindHelmet: {
		{"Crown", "head/crenel-crown"},
		{"Pointy Hat", "head/pointy-hat"},
		{"Top Hat", "head/top-hat"},
		{"Warlock Hood", "head/warlock-hood"},
		{"Wooden Helmet", "head/wooden-helmet"},
	},
	KindArmor: {
		{"Breastplate", "torso/breastplate"},
		{"Chest Armor", "torso/chest-armor"},
		{"Lamellar", "torso/lamellar"},
		{"Leather Armor", "torso/leather-armor"},
		{"Plastron", "torso/plastron"},
		{"Shirt", "torso/shirt"},
	},
	KindPants: {
		{"Cuisses", "pants/armor-cuisses"},
		{"Armored Pants", "pants/armored-pants"},
		{"Greaves", "pants/greaves"},
		{"Trousers", "pants/trousers"},
	},
	KindGloves: {
		{"Gauntlets", "hands/gauntlet"},
		{"Gloves", "hands/gloves"},
		{"Mailed Gloves", "hands/mailed-fist"},
	},
	KindBoots: {
		{"Boots", "boots/boots"},
		{"Cowboy Boots", "boots/cowboy-boot"},
		{"Fur Boots", "boots/fur-boot"},
		{"Leather Boots", "boots/leather-boot"},
		{"Plated Boots", "boots/leg-armor"},
	},
	KindNecklace: {
		{"Gem Necklace", "neck/emerald-necklace"},
		{"Feather Necklace", "neck/feather-necklace"},
		{"Heart Necklace", "neck/heart-necklace"},
		{"Necklace", "neck/necklace"},
		{"Key Pendant", "neck/pendant-key"},
		{"Tribal Pendant", "neck/tribal-pendant"},
	},
	KindRing: {
		{"Great Diamond Ring", "ring/big-diamond-ring"},
		{"Diamond Ring", "ring/diamond-ring"},
		{"Globe Ring", "ring/globe-ring"},
		{"Power Ring", "ring/power-ring"},
		{"Ring", "ring/ring"},
		{"Skull Ring", "ring/skull-ring"},
	},
	KindShield: {
		{"Checked Shield", "offhand/checked-shield"},
		{"Griffin Shield", "offhand/griffin-shield"},
		{"Heart Shield", "offhand/heart-shield"},
		{"Layered Shield", "offhand/layered-armor"},
		{"Round Shield", "offhand/round-shield"},
		{"Templar Shield", "offhand/templar-shield"},
		{"Viking Shield", "offhand/viking-shield"},
	},
}

// tint is a color things come in, and what it adds to their name.
type tint struct {
	name, hex string
}

// tints are the colors of the things found. They stand out on the blue of
// the cells and cards, and say nothing of how good a thing is.
var tints = []tint{
	{"Crimson", "e0605a"},
	{"Amber", "f09a3e"},
	{"Golden", "f2cd50"},
	{"Lime", "b5e05a"},
	{"Emerald", "5fd890"},
	{"Turquoise", "62e2d4"},
	{"Azure", "9ad4ff"},
	{"Violet", "c79bf5"},
	{"Rose", "f79abf"},
	{"Ivory", "fff1d0"},
}

// poisonTints are the colors of poison.
var poisonTints = []string{"7fd04a", "b4d334", "56c79a", "b07be0"}

// lootKinds are the kinds of things found, each as often as it is listed.
var lootKinds = []Kind{
	KindWeapon, KindWeapon, KindWeapon,
	KindHelmet, KindHelmet, KindHelmet,
	KindArmor, KindArmor, KindArmor,
	KindPants, KindPants, KindPants,
	KindGloves, KindGloves, KindGloves,
	KindBoots, KindBoots, KindBoots,
	KindNecklace, KindNecklace,
	KindRing, KindRing,
	KindShield, KindShield,
	KindPoison,
}

// loot is the recipe of a thing found in the dungeon: the same recipe
// always makes the same thing. The thing's ItemID is the recipe written
// out, so an ItemID is all there is to keep of a thing.
type loot struct {
	kind Kind
	// level is the level of the dungeon it is made for: the deeper, the
	// stronger.
	level int
	seed  uint32
}

// lootID is how the recipe is written out.
const lootID = "loot:%d:%d:%d"

func (l loot) id() ItemID {
	return ItemID(fmt.Sprintf(lootID, l.kind, l.level, l.seed))
}

// made holds the things made so far, *Item by ItemID.
var made sync.Map

// lootByID makes the thing whose recipe id is; nil if it is none.
func lootByID(id ItemID) *Item {
	if it, ok := made.Load(id); ok {
		return it.(*Item) //nolint:forcetypeassert // only Items are stored
	}
	var l loot
	_, err := fmt.Sscanf(string(id), lootID, &l.kind, &l.level, &l.seed)
	if err != nil || !slices.Contains(lootKinds, l.kind) {
		return nil
	}
	it := l.make()
	made.Store(id, it)

	return it
}

// seedOf returns the seed of the recipe id is; 0 if it is none.
func seedOf(id ItemID) uint64 {
	var l loot
	_, err := fmt.Sscanf(string(id), lootID, &l.kind, &l.level, &l.seed)
	if err != nil {
		return 0
	}

	return uint64(l.seed)
}

// rollLoot returns a random thing for level depth.
func rollLoot(rng *rand.Rand, depth int) ItemID {
	return loot{kind: lootKinds[rng.IntN(len(lootKinds))], level: depth, seed: rng.Uint32()}.id()
}

// make makes the thing: its looks, its stats and its skill.
func (l loot) make() *Item {
	rng := rand.New(rand.NewPCG(uint64(l.seed), uint64(l.level)<<32|uint64(l.kind))) //nolint:gosec // a game's items, not a secret
	it := &Item{ID: l.id(), Kind: l.kind, Level: l.level}

	switch l.kind {
	case KindWeapon:
		return l.weapon(rng)
	case KindPoison:
		it.Name, it.Icon = "Poison Bottle", "gear/offhand/poison-bottle.png"
		it.Tint = poisonTints[rng.IntN(len(poisonTints))]
	default:
		lk, t := looks[l.kind][rng.IntN(len(looks[l.kind]))], tints[rng.IntN(len(tints))]
		it.Name, it.Icon, it.Tint = t.name+" "+lk.name, "gear/"+lk.icon+".png", t.hex
	}
	it.HP, it.ATK = l.stats(rng)

	always := l.kind == KindShield || l.kind == KindPoison
	if sks := skillsFor(l.kind); len(sks) > 0 && (always || rng.IntN(100) < skillChance) { //nolint:mnd
		it.Skills = []SkillID{sks[rng.IntN(len(sks))].ID}
	}
	if l.kind == KindShield { // last, so that the shields of adventures saved before keep their skills
		it.HP, it.ATK = l.shieldStats(rng)
	}

	return it
}

// weapon makes a weapon: one of the base ones, in a color and with an ATK
// of its own. It is held and strikes as the base one does, and may have a skill more.
func (l loot) weapon(rng *rand.Rand) *Item {
	base := BaseWeapons[rng.IntN(len(BaseWeapons))]
	it, t := *ItemByID(base), tints[rng.IntN(len(tints))]
	it.ID, it.Level = l.id(), l.level
	it.Name, it.Tint = t.name+" "+it.Name, t.hex
	grown := rng.IntN(2) + (l.level-1)/weaponStep //nolint:mnd
	if it.TwoHanded {
		// As much as two one-handed ones: it leaves no hand for a second weapon or a
		// shield.
		grown += rng.IntN(2) + (l.level-1)/weaponStep //nolint:mnd
	}
	it.ATK += grown
	// Last, so that the weapons of adventures saved before stay as strong.
	if sks := weaponSkills[base]; rng.IntN(100) < skillChance { //nolint:mnd // percent
		it.Skills = append(slices.Clone(it.Skills), sks[rng.IntN(len(sks))])
	}

	return &it
}

// stats rolls how much the thing adds to its wearer's HP and ATK.
func (l loot) stats(rng *rand.Rand) (hp, atk int) {
	down := l.level - 1 // levels below the first
	atk = 1 + down/atkStep

	switch l.kind {
	case KindHelmet, KindPants, KindBoots:
		return 1 + rng.IntN(2) + down/2, 0 //nolint:mnd
	case KindArmor:
		return 2 + rng.IntN(2) + down*2/3, 0 //nolint:mnd
	case KindGloves:
		return 0, atk
	case KindRing, KindNecklace:
		hp = 2 + rng.IntN(2) + down/2 //nolint:mnd
		switch rng.IntN(3) {          //nolint:mnd // HP, ATK or some of both
		case 0:
			return hp, 0
		case 1:
			return 0, atk
		default:
			return hp / 2, atk //nolint:mnd
		}
	default: // a bottle gives its skill; for a shield see shieldStats
		return 0, 0
	}
}

// shieldStats is stats for a shield: it adds HP or ATK, and bothChance times in a hundred
// some of both.
func (l loot) shieldStats(rng *rand.Rand) (hp, atk int) {
	down := l.level - 1                            // levels below the first
	hp, atk = 2+rng.IntN(2)+down/2, 1+down/atkStep //nolint:mnd
	switch n := rng.IntN(100); {                   //nolint:mnd
	case n < bothChance:
		return hp / 2, atk //nolint:mnd
	case n%2 == 0:
		return hp, 0
	default:
		return 0, atk
	}
}

// Chest is a chest on the level: a hero sent to open it does, see OpenChest.
type Chest struct {
	Cell ds.HexCoord
	Open bool
	item ItemID // what is in it
	// vault is whether it stands in a vault.
	vault bool
}

// chestsOf returns the chests of level l, whose foes are packs: each in a
// room of its own, but for the one the party comes in by, at a wall. They are in the dead ends
// and in the lair first, so that nobody goes there for nothing; the stairs are worth the way
// themselves. The same level always has the same chests.
func chestsOf(l *Level, packs []Pack) []Chest {
	rng := rand.New(rand.NewPCG(uint64(l.Seed), uint64(l.Depth)<<32|chestStream)) //nolint:gosec // a game's chests, not a secret

	foes := map[ds.HexCoord]bool{}
	for _, p := range packs {
		for _, e := range p.Enemies {
			foes[e.Cell] = true
		}
	}

	var ends, others []int
	roles := rolesOf(l)
	for _, i := range rng.Perm(len(l.Rooms)) {
		switch center := l.Rooms[i].Center; {
		case center == l.Start:
		case center != l.Exit && (l.deadEnd(i) || roles[i] == roleLair):
			ends = append(ends, i)
		default:
			others = append(others, i)
		}
	}

	var chests []Chest
	want := max(baseChests+(l.Depth-1)/chestStep, len(ends))
	for _, i := range append(ends, others...) {
		if len(chests) == want {
			break
		}
		var spots []ds.HexCoord
		for _, c := range l.Rooms[i].Cells {
			if l.IsFloor(c) && !l.surrounded(c) && c != l.Exit && c != l.Start && !foes[c] {
				spots = append(spots, c)
			}
		}
		if len(spots) == 0 {
			continue
		}
		chests = append(chests, Chest{Cell: spots[rng.IntN(len(spots))], item: rollLoot(rng, l.Depth)})
	}

	return chests
}

// dropsOf returns what the foes of pack p, beaten on level l, leave.
func dropsOf(l *Level, p Pack) []ItemID {
	rng := rand.New(rand.NewPCG(uint64(l.Seed)+uint64(p.source()), uint64(l.Depth)<<32|dropStream)) //nolint:gosec // a game's loot, not a secret
	var drops []ItemID
	for range p.size() {
		if rng.IntN(100) < dropChance { //nolint:mnd
			drops = append(drops, rollLoot(rng, l.Depth))
		}
	}

	return drops
}

// potionChance returns the chance in a hundred that a healing potion is found
// while a party of so many heroes has some: the more it has, the less.
func potionChance(have, heroes int) int {
	enough := heroes + sparePotions
	return max(0, basePotionChance*(enough-have)/enough)
}

// chalkChance returns the chance in a hundred that chalk is found on level depth
// after misses times in a row without.
func chalkChance(depth, misses int) int {
	return max(minChalkChance, baseChalkChance-(depth-1)) * (1 + misses)
}

// coinsOn returns how many coins are found at once on level depth.
func coinsOn(rng *rand.Rand, depth int) int {
	return minCoins + rng.IntN(maxCoins-minCoins+1) + coinsStep*(depth-1)
}

// Chests returns the chests on this level, the open ones too.
func (r *Run) Chests() []Chest { return r.chests }

// AddCoins gives the party n more coins.
func (r *Run) AddCoins(n int) { r.coins += n }

// Coins returns how many coins the party has.
func (r *Run) Coins() int { return r.coins }

// Found is a thing the party has found, and where it went.
type Found struct {
	ID ItemID
	// Wearer is the hero who has put it on, or -1 if it is in the bag.
	Wearer int
}

// TakeFound returns the things and the coins found since it was last called:
// the party has them already, this is to tell the player.
func (r *Run) TakeFound() (items []Found, coins int) {
	items, coins = r.found, r.foundCoins
	r.found, r.foundCoins = nil, 0

	return items, coins
}

// find gives the party what it has found: the first hero standing with
// nothing in the slot a thing is for puts it on, unless another has the skill it gives,
// and the rest goes in the bag.
func (r *Run) find(ids ...ItemID) {
	for _, id := range ids {
		f := Found{ID: id, Wearer: r.wearFound(id)}
		r.found = append(r.found, f)
		if ItemByID(id).Level > 0 {
			r.tally.Things++
		}
		if f.Wearer < 0 {
			r.bag = append(r.bag, id)
		}
	}
}

// wearFound has a hero put id on if one has room for it, and returns
// who did, or -1.
func (r *Run) wearFound(id ItemID) int {
	for i := range r.gear {
		s, ok := r.gear[i].freeSlot(id)
		if !ok || r.stats[i].HP <= 0 || r.sharesSkill(i, id) {
			continue
		}
		was := r.maxHP(i)
		r.gear[i].EquipIn(id, s)
		r.rewear(i, was)

		return i
	}

	return -1
}

// treasure gives the party the coins, and with luck the healing potion and
// the chalk, that every chest and every beaten pack has. source tells them
// apart on a level.
func (r *Run) treasure(source uint64) {
	rng := rand.New(rand.NewPCG(uint64(r.Seed)+source, r.Level.stream(treasureStream))) //nolint:gosec // a game's loot, not a secret
	coins := coinsOn(rng, r.Level.Depth)
	r.coins += coins
	r.foundCoins += coins
	r.tally.CoinsFound += coins
	if rng.IntN(100) < potionChance(r.potions(), len(r.gear)) { //nolint:mnd
		r.find(ItemHealingPotion)
	}
	if r.hasMap || slices.Contains(r.bag, ItemChalk) {
		return
	}
	if rng.IntN(100) < chalkChance(r.Level.Depth, r.chalkMisses) { //nolint:mnd
		r.chalkMisses = 0
		r.find(ItemChalk)
	} else {
		r.chalkMisses++
	}
}

// potions returns how many healing potions the party has, in the bag and on
// the heroes.
func (r *Run) potions() int {
	n := 0
	for _, id := range r.bag {
		if ItemByID(id).Heal > 0 {
			n++
		}
	}
	for i := range r.gear {
		if it := ItemByID(r.gear[i].In(SlotConsumable)); it != nil && it.Heal > 0 {
			n++
		}
	}

	return n
}

// ShutChestAt reports whether a chest not opened yet is on c.
func (r *Run) ShutChestAt(c ds.HexCoord) bool {
	return slices.ContainsFunc(r.chests, func(ch Chest) bool { return ch.Cell == c && !ch.Open })
}

// OpenChest sends the party to the chest on c to open it: those who only pass by one, or
// stop on it, leave it shut. It reports whether they set out.
func (r *Run) OpenChest(c ds.HexCoord) bool {
	defer r.act(DoOpenChest, c.Q, c.R)()
	if !r.ShutChestAt(c) || !r.WalkTo(c) {
		return false
	}
	r.opening, r.toOpen = true, c

	return true
}

// openChest opens the chest the party is sent to, once a hero still standing is on it.
func (r *Run) openChest() {
	if !r.opening {
		return
	}
	for h := range r.heroes {
		if r.stats[h].HP <= 0 || r.heroes[h].cell != r.toOpen {
			continue
		}
		r.opening = false
		for i := range r.chests {
			if c := &r.chests[i]; c.Cell == r.toOpen && !c.Open {
				c.Open = true
				r.find(c.item)
				r.treasure(uint64(i)) //nolint:gosec // an index
			}
		}

		return
	}
}
