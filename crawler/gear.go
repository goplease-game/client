package crawler

import (
	"slices"

	"github.com/goplease-game/game-server/ability"
	"github.com/goplease-game/game-server/party"
)

// A hero starts with no skills: the things they wear give them. A sword
// gives a sword's strike, a shield a bash; artifacts and books will give
// more.

// Slot is a place on a hero to wear a thing.
type Slot int

// The slots of a hero.
const (
	SlotHead Slot = iota
	SlotBody
	SlotLegs
	SlotHands
	SlotFeet
	SlotNeck
	SlotRing
	SlotConsumable
	SlotMainHand
	SlotOffHand

	slotCount = iota
)

// Slots lists every slot, in the order a hero's skills are listed by.
var Slots = [slotCount]Slot{
	SlotMainHand, SlotOffHand,
	SlotHead, SlotBody, SlotLegs, SlotHands, SlotFeet,
	SlotNeck, SlotRing, SlotConsumable,
}

// Name names the slot for the player.
func (s Slot) Name() string {
	return [slotCount]string{
		SlotHead:       "Head",
		SlotBody:       "Torso",
		SlotLegs:       "Pants",
		SlotHands:      "Gloves",
		SlotFeet:       "Boots",
		SlotNeck:       "Necklace",
		SlotRing:       "Ring",
		SlotConsumable: "Consumable",
		SlotMainHand:   "Main Hand",
		SlotOffHand:    "Offhand",
	}[s]
}

// Kind is what sort of thing an item is, which says where it is worn.
type Kind int

// The kinds of items.
const (
	KindWeapon Kind = iota // in a hand, or both if it is two-handed
	KindShield             // in the off hand
	KindPoison             // a bottle to dip a blade in, in the off hand
	KindHelmet
	KindArmor
	KindPants
	KindGloves
	KindBoots
	KindNecklace
	KindRing
	KindConsumable // used up in a battle, as a potion is
	KindTool       // not worn: used up right from the bag
	KindKey        // not worn: used up on a locked door
)

// ItemID names an item of the catalog.
type ItemID string

// The items there are.
const (
	ItemGladius     ItemID = "gladius"
	ItemStiletto    ItemID = "stiletto"
	ItemBattleAxe   ItemID = "battle-axe"
	ItemLongbow     ItemID = "high-shot"
	ItemCrossbow    ItemID = "crossbow"
	ItemCrystalWand ItemID = "crystal-wand"

	ItemHealingPotion ItemID = "healing-potion"
	// ItemChalk draws the mini-map, see Run.Use.
	ItemChalk ItemID = "chalk"
	// ItemKey opens one locked door.
	ItemKey ItemID = "skeleton-key"
)

// Item is a thing a hero can wear or use.
type Item struct {
	ID          ItemID
	Name        string
	Description string
	Kind        Kind
	// TwoHanded is a weapon that takes both hands.
	TwoHanded bool
	// Ranged is a weapon that strikes from afar; Magic, one whose strike is
	// magic.
	Ranged, Magic bool
	// ATK is how much the item adds to the ATK of the hero who wears it.
	ATK int
	// HP is how much it adds to their full HP.
	HP int
	// Level is the level of the dungeon a thing found there is made for; 0
	// for a thing of the catalog.
	Level int
	// Improved is how many times the smith has improved it.
	Improved int
	// Skills are what the item gives the hero who wears it.
	Skills []SkillID
	// Heal is how much HP a consumable gives back when used in a battle, in
	// percent of the hero's full HP.
	Heal int
	// Icon is the item's picture, a path under the game's data.
	Icon string
	// Tint is the color the picture is drawn in, as "d43a3a"; "" leaves it
	// as it is.
	Tint string
}

// Describe says what sort of thing the item is, as "Two-handed weapon".
func (it *Item) Describe() string {
	switch it.Kind {
	case KindWeapon:
		if it.TwoHanded {
			return "Two-handed weapon"
		}

		return "One-handed weapon"
	case KindShield:
		return "Shield"
	case KindPoison:
		return "Offhand"
	case KindHelmet:
		return "Helmet"
	case KindArmor:
		return "Armor"
	case KindPants:
		return "Pants"
	case KindGloves:
		return "Gloves"
	case KindBoots:
		return "Boots"
	case KindNecklace:
		return "Necklace"
	case KindRing:
		return "Ring"
	case KindConsumable:
		return "Consumable"
	case KindTool:
		return "Used from the bag"
	case KindKey:
		return "Used on a locked door"
	}

	return ""
}

// Fits reports whether the item may be worn in slot s.
func (it *Item) Fits(s Slot) bool {
	return slices.Contains(it.slots(), s)
}

// slots returns the slots the item may be worn in. A weapon is held in
// either hand; a two-handed one is put in the main hand and takes the off
// hand with it.
func (it *Item) slots() []Slot {
	switch it.Kind {
	case KindWeapon:
		if it.TwoHanded {
			return []Slot{SlotMainHand}
		}

		return []Slot{SlotMainHand, SlotOffHand}
	case KindShield, KindPoison:
		return []Slot{SlotOffHand}
	case KindHelmet:
		return []Slot{SlotHead}
	case KindArmor:
		return []Slot{SlotBody}
	case KindPants:
		return []Slot{SlotLegs}
	case KindGloves:
		return []Slot{SlotHands}
	case KindBoots:
		return []Slot{SlotFeet}
	case KindNecklace:
		return []Slot{SlotNeck}
	case KindRing:
		return []Slot{SlotRing}
	case KindConsumable:
		return []Slot{SlotConsumable}
	case KindTool, KindKey: // nowhere
	}

	return nil
}

var items = map[ItemID]*Item{
	ItemGladius: {ID: ItemGladius, Name: "Gladius", Kind: KindWeapon, ATK: 2,
		Description: "A short, trusty sword.",
		Skills:      []SkillID{SkillSwordStrike}, Icon: "gear/weapons/gladius.png"},
	ItemStiletto: {ID: ItemStiletto, Name: "Stiletto", Kind: KindWeapon, ATK: 2,
		Description: "A thin blade for the gaps in armor.",
		Skills:      []SkillID{SkillStab}, Icon: "gear/weapons/stiletto.png"},
	ItemBattleAxe: {ID: ItemBattleAxe, Name: "Battle Axe", Kind: KindWeapon, TwoHanded: true, ATK: 3,
		Description: "Takes both hands, and an enemy's breath away.",
		Skills:      []SkillID{SkillCleave}, Icon: "gear/weapons/battle-axe.png"},
	ItemLongbow: {ID: ItemLongbow, Name: "Longbow", Kind: KindWeapon, TwoHanded: true, Ranged: true, ATK: 1,
		Description: "Reaches far, if the archer has room to draw.",
		Skills:      []SkillID{SkillArrowShot}, Icon: "gear/weapons/high-shot.png"},
	ItemCrossbow: {ID: ItemCrossbow, Name: "Crossbow", Kind: KindWeapon, TwoHanded: true, Ranged: true, ATK: 1,
		Description: "Slow to load, hard to argue with.",
		Skills:      []SkillID{SkillBoltShot}, Icon: "gear/weapons/crossbow.png"},
	ItemCrystalWand: {ID: ItemCrystalWand, Name: "Crystal Wand", Kind: KindWeapon, Ranged: true, Magic: true, ATK: 1,
		Description: "Hums with a little stored magic.",
		Skills:      []SkillID{SkillMagicBolt}, Icon: "gear/weapons/crystal-wand.png"},
	ItemHealingPotion: {ID: ItemHealingPotion, Name: "Healing Potion", Kind: KindConsumable, Heal: 25,
		Description: "Restores 25% of full HP. Drunk in battle, for free, on the hero's turn.",
		Icon:        "flask.png", Tint: "d43a3a"},
	ItemChalk: {ID: ItemChalk, Name: "Chalk", Kind: KindTool,
		Description: "Click to draw a map of this level as you go. Lasts until the next stairs down.",
		Icon:        "chalk.png"},
	ItemKey: {ID: ItemKey, Name: "Skeleton Key", Kind: KindKey,
		Description: "Opens one locked door, and stays in the lock.",
		Icon:        "skeleton-key.png", Tint: "f2cd50"},
}

// BaseWeapons lists the plain weapons, the ones heroes start out with.
var BaseWeapons = []ItemID{ItemGladius, ItemStiletto, ItemBattleAxe, ItemLongbow, ItemCrossbow, ItemCrystalWand}

// ItemByID returns the item id names, of the catalog or found in the
// dungeon; nil if there is none.
func ItemByID(id ItemID) *Item {
	if it := items[id]; it != nil || id == "" {
		return it
	}
	if _, n := splitImproved(id); n > 0 {
		return improvedByID(id)
	}

	return lootByID(id)
}

// Equipment is what a hero wears, by slot. A two-handed weapon is kept in
// the main hand; the off hand stays empty, held by it.
type Equipment struct {
	slots [slotCount]ItemID
}

// In returns the item worn in slot s, "" if none.
func (e *Equipment) In(s Slot) ItemID { return e.slots[s] }

// HeldBy returns what keeps slot s from taking anything: the two-handed
// weapon that holds the off hand; "" if nothing does.
func (e *Equipment) HeldBy(s Slot) ItemID {
	if s != SlotOffHand {
		return ""
	}
	if it := ItemByID(e.slots[SlotMainHand]); it != nil && it.TwoHanded {
		return it.ID
	}

	return ""
}

// SlotFor returns the slot item id goes in when put on: one it fits that
// is free, or the first it fits if none is. ok is false for an item that
// is worn nowhere.
func (e *Equipment) SlotFor(id ItemID) (s Slot, ok bool) {
	it := ItemByID(id)
	if it == nil || len(it.slots()) == 0 {
		return 0, false
	}
	for _, s := range it.slots() {
		if e.slots[s] == "" && e.HeldBy(s) == "" {
			return s, true
		}
	}

	return it.slots()[0], true
}

// Equip puts item id on, in the slot SlotFor chooses. It returns the
// items taken off to make room: a two-handed weapon takes off whatever is
// in the off hand, and an off-hand thing takes off a two-handed weapon. It
// reports false, and changes nothing, for an item that is worn nowhere.
func (e *Equipment) Equip(id ItemID) (off []ItemID, ok bool) {
	s, ok := e.SlotFor(id)
	if !ok {
		return nil, false
	}

	return e.EquipIn(id, s)
}

// EquipIn puts item id on in slot s, taking off what is there and what the
// item cannot be worn with; it returns what it took off. It reports false,
// and changes nothing, if the item does not fit s.
func (e *Equipment) EquipIn(id ItemID, s Slot) (off []ItemID, ok bool) {
	it := ItemByID(id)
	if it == nil || !it.Fits(s) {
		return nil, false
	}

	take := func(t Slot) {
		if e.slots[t] != "" {
			off = append(off, e.slots[t])
			e.slots[t] = ""
		}
	}
	take(s)
	if it.TwoHanded {
		take(SlotOffHand)
	}
	if held := e.HeldBy(s); held != "" {
		take(SlotMainHand)
	}
	e.slots[s] = id

	return off, true
}

// Unequip takes off what is worn in slot s and returns it; "" if nothing
// was.
func (e *Equipment) Unequip(s Slot) ItemID {
	id := e.slots[s]
	e.slots[s] = ""

	return id
}

// Skills returns the skills the hero's things give them, each once, in
// the order of Slots.
func (e *Equipment) Skills() []SkillID {
	var out []SkillID
	seen := make(map[SkillID]bool)
	for _, s := range Slots {
		it := ItemByID(e.slots[s])
		if it == nil {
			continue
		}
		for _, sk := range it.Skills {
			if !seen[sk] {
				seen[sk] = true
				out = append(out, sk)
			}
		}
	}

	return out
}

// Fighting returns how the hero wearing e fights in the arena: their
// basic attack is that of the first skill that is one, a fist's if none
// is; abilities are what their other skills are.
func (e *Equipment) Fighting() (at party.AttackType, style party.AttackStyle, abilities []ability.ID) {
	at, style = party.Melee, party.Physical
	basic := false
	for _, id := range e.Skills() {
		ab := ability.ByID(SkillByID(id).Ability)
		switch {
		case !ab.IsBasicAttack():
			abilities = append(abilities, ab.ID)
		case !basic:
			basic = true
			at, style = attackOf(ab.ID)
		}
	}

	return at, style, abilities
}

// attackOf returns the attack a unit needs for basic attack id.
func attackOf(id ability.ID) (party.AttackType, party.AttackStyle) {
	switch id {
	case ability.BasicRangeAttack:
		return party.Ranged, party.Physical
	case ability.BasicMagicAttack:
		return party.Ranged, party.Magic
	default:
		return party.Melee, party.Physical
	}
}

// ATK returns how much what e holds adds to the wearer's ATK: each thing
// worn once, a two-handed weapon too.
func (e *Equipment) ATK() int {
	atk := 0
	for _, s := range Slots {
		if it := ItemByID(e.In(s)); it != nil {
			atk += it.ATK
		}
	}

	return atk
}

// HP returns how much what e holds adds to the wearer's full HP.
func (e *Equipment) HP() int {
	hp := 0
	for _, s := range Slots {
		if it := ItemByID(e.In(s)); it != nil {
			hp += it.HP
		}
	}

	return hp
}

// freeSlot returns the slot item id is for, if it can be put on there with
// nothing taken off: a weapon's is the main hand, the off hand being left for
// a shield or the player's own choice.
func (e *Equipment) freeSlot(id ItemID) (s Slot, ok bool) {
	it := ItemByID(id)
	if it == nil || len(it.slots()) == 0 {
		return 0, false
	}
	s = it.slots()[0]
	free := e.slots[s] == "" && e.HeldBy(s) == "" && (!it.TwoHanded || e.slots[SlotOffHand] == "")

	return s, free
}
