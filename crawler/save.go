package crawler

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"

	"github.com/goplease-game/client/ds"
	"github.com/goplease-game/game-server/ability"
)

// errBadSave is the error of a save that no run can go on from.
var errBadSave = errors.New("not a whole adventure")

// savedRun is a Run as it is written out. What the heroes are on their way to and what
// they see is not in it: they stand where they were, and look round again.
//
// The level is written out whole, though it is made from its seed: one made anew
// by a later version of the game may be another.
type savedRun struct {
	Seed   int64
	Level  savedLevel
	Heroes []savedHero

	Bag           []ItemID
	Found         []Found
	Coins         int
	FoundCoins    int
	HasMap        bool
	ChalkMisses   int
	Thief         *savedThief `json:",omitempty"`
	ThiefCame     bool
	Revenge       int
	Cat           *savedCat `json:",omitempty"`
	Lore          catLore
	Farm          *farm `json:",omitempty"`
	FarmCame      bool
	Friend        FoeID
	Mate          ds.HexCoord // the cell the friend is on
	HideoutMisses int
	AfterRest     int

	Packs    []savedPack
	Facing   int
	Fighting bool
	Joined   map[int]bool
	Chests   []savedChest
	Foes     int
	KeyFound bool

	Goods     []Ware
	Taught    bool
	NoGambler bool
	Dismissed []Keeper
	Smithed   int
	Games     int
	Winnings  int

	Strangers    int
	Stranger     ds.HexCoord
	HasStranger  bool
	Whisperer    ds.HexCoord
	HasWhisperer bool
	Secrets      map[Secret]bool

	Seen      cellSet
	OldMap    cellSet
	SeenFloor int
	Won, Lost bool

	Tally  Tally
	Legs   []Leg
	Before Tally
}

// savedHero is all a Run or a Companion holds of a hero.
type savedHero struct {
	Cell   ds.HexCoord
	Gear   [slotCount]ItemID
	Stats  Stats
	Skills []savedSkill
	Hidden int
	Order  []ability.ID `json:",omitempty"`
	// Depth is the level a Companion stayed on.
	Depth int `json:",omitempty"`
}

// savedCat is a cat, but for the step it is taking.
type savedCat struct {
	Cell ds.HexCoord
	Room int
}

func (c *cat) saved() *savedCat {
	if c == nil {
		return nil
	}

	return &savedCat{Cell: c.cell, Room: c.room}
}

func (sv *savedCat) cat() *cat {
	if sv == nil {
		return nil
	}

	return &cat{cell: sv.Cell, room: sv.Room}
}

// savedThief is a thief, but for the step he is taking: he stands where he was.
type savedThief struct {
	Cell, Goal ds.HexCoord
	Fled       bool
}

func (t *thief) saved() *savedThief {
	if t == nil {
		return nil
	}

	return &savedThief{Cell: t.cell, Goal: t.goal, Fled: t.fled}
}

func (sv *savedThief) thief() *thief {
	if sv == nil {
		return nil
	}

	return &thief{cell: sv.Cell, goal: sv.Goal, fled: sv.Fled} // wake does the rest
}

type savedSkill struct {
	ID          SkillID
	Level, Uses int
	Innate      bool
}

type savedLevel struct {
	Depth        int
	Seed         int64
	Floor, Rocks cellSet
	Rooms        []Room
	Vaults       []savedVault
	Hideout      *savedHideout
	Rest         bool
	Posts        []KeeperPost
	Start, Exit  ds.HexCoord
}

// savedVault is a Vault: the fields of its own it has are written out by it.
type savedVault struct {
	Vault

	Middle ds.HexCoord
}

type savedHideout struct {
	Hideout

	HasChests, HasFoes, HasKeeper, HasStairs bool

	Weight int
	Keeper Keeper
	Foes   []Enemy
	Chests int
	Middle ds.HexCoord
	Side   int
}

type savedPack struct {
	Pack

	Noticed bool
	Fallen  int
	Hidden  bool
	Prize   ItemID
	Hunting bool
}

type savedChest struct {
	Chest

	Item  ItemID
	Vault bool
}

// cellSet is a set of cells. It is written out as a list of numbers, two for each
// cell, which is several times shorter than by names.
type cellSet map[ds.HexCoord]bool

// MarshalJSON writes the set out.
func (s cellSet) MarshalJSON() ([]byte, error) {
	cells := slices.SortedFunc(maps.Keys(s), func(a, b ds.HexCoord) int {
		return cmp.Or(a.R-b.R, a.Q-b.Q)
	})
	nums := make([]int, 0, 2*len(cells)) //nolint:mnd
	for _, c := range cells {
		if s[c] {
			nums = append(nums, c.Q, c.R)
		}
	}

	return json.Marshal(nums)
}

// UnmarshalJSON reads the set MarshalJSON has written.
func (s *cellSet) UnmarshalJSON(data []byte) error {
	var nums []int
	err := json.Unmarshal(data, &nums)
	if err != nil {
		return err
	}
	*s = make(cellSet, len(nums)/2) //nolint:mnd
	for pair := range slices.Chunk(nums, 2) {
		if len(pair) < 2 { //nolint:mnd
			return errBadSave
		}
		(*s)[ds.HexCoord{Q: pair[0], R: pair[1]}] = true
	}

	return nil
}

// MarshalJSON writes the run out, to go on from by UnmarshalJSON.
func (r *Run) MarshalJSON() ([]byte, error) { return json.Marshal(r.saved()) } //nolint:musttag // by the names of the fields

// UnmarshalJSON makes r the run MarshalJSON has written out. A party that was in a
// battle is before it again: Fighting tells.
func (r *Run) UnmarshalJSON(data []byte) error {
	var sv savedRun
	err := json.Unmarshal(data, &sv) //nolint:musttag // as in MarshalJSON
	if err != nil {
		return err
	}
	err = sv.check()
	if err != nil {
		return err
	}
	*r = *sv.run()
	r.wake()

	return nil
}

func (r *Run) saved() *savedRun {
	sv := &savedRun{
		Seed: r.Seed, Level: r.Level.saved(),
		Bag: r.bag, Found: r.found, Coins: r.coins, FoundCoins: r.foundCoins,
		HasMap: r.hasMap, ChalkMisses: r.chalkMisses, Thief: r.thief.saved(), ThiefCame: r.thiefCame, Revenge: r.revenge, Cat: r.cat.saved(), Lore: r.lore, Farm: r.farm, FarmCame: r.farmCame, Friend: r.friend, Mate: r.mate.cell, HideoutMisses: r.hideoutMisses, AfterRest: r.afterRest,
		Facing: r.facing, Fighting: r.fighting, Joined: r.joined, Foes: r.foes, KeyFound: r.keyFound,
		Goods: r.goods, Taught: r.taught, NoGambler: r.noGambler, Dismissed: r.dismissed,
		Smithed: r.smithed, Games: r.games, Winnings: r.winnings,
		Strangers: r.Strangers, Stranger: r.stranger, HasStranger: r.hasStranger,
		Whisperer: r.whisperer, HasWhisperer: r.hasWhisperer, Secrets: r.secrets,
		Seen: r.seen, OldMap: r.oldMap, SeenFloor: r.seenFloor, Won: r.won, Lost: r.lost,
		Tally: r.tally, Legs: r.legs, Before: r.before,
	}
	for i, w := range r.heroes {
		sv.Heroes = append(sv.Heroes, savedHero{
			Cell: w.cell, Gear: r.gear[i].slots, Stats: r.stats[i], Skills: r.skills[i].saved(), Hidden: r.hidden[i], Order: r.order[i],
		})
	}
	for _, p := range r.packs {
		sv.Packs = append(sv.Packs, savedPack{Pack: p, Noticed: p.noticed, Fallen: p.fallen, Hidden: p.hidden, Prize: p.prize, Hunting: p.hunting})
	}
	for _, c := range r.chests {
		sv.Chests = append(sv.Chests, savedChest{Chest: c, Item: c.item, Vault: c.vault})
	}

	return sv
}

func (sv *savedRun) run() *Run {
	r := &Run{
		Seed: sv.Seed, Level: sv.Level.level(), size: len(sv.Heroes),
		bag: sv.Bag, found: sv.Found, coins: sv.Coins, foundCoins: sv.FoundCoins,
		hasMap: sv.HasMap, chalkMisses: sv.ChalkMisses, thief: sv.Thief.thief(), thiefCame: sv.ThiefCame, revenge: sv.Revenge, cat: sv.Cat.cat(), lore: sv.Lore, farm: sv.Farm, farmCame: sv.FarmCame, friend: sv.Friend, mate: mate{cell: sv.Mate}, hideoutMisses: sv.HideoutMisses, afterRest: sv.AfterRest,
		facing: sv.Facing, fighting: sv.Fighting, joined: sv.Joined, foes: sv.Foes, keyFound: sv.KeyFound,
		goods: sv.Goods, taught: sv.Taught, noGambler: sv.NoGambler, dismissed: sv.Dismissed,
		smithed: sv.Smithed, games: sv.Games, winnings: sv.Winnings,
		Strangers: sv.Strangers, stranger: sv.Stranger, hasStranger: sv.HasStranger,
		whisperer: sv.Whisperer, hasWhisperer: sv.HasWhisperer, secrets: sv.Secrets,
		seen: sv.Seen, oldMap: sv.OldMap, seenFloor: sv.SeenFloor, won: sv.Won, lost: sv.Lost,
		tally: sv.Tally, legs: sv.Legs, before: sv.Before,
	}
	for _, h := range sv.Heroes {
		r.heroes = append(r.heroes, walker{cell: h.Cell})
		r.gear = append(r.gear, Equipment{slots: h.Gear})
		r.stats = append(r.stats, h.Stats)
		r.skills = append(r.skills, bookOf(h.Skills))
		r.hidden = append(r.hidden, h.Hidden)
		r.order = append(r.order, h.Order)
	}
	for _, s := range sv.Packs {
		p := s.Pack
		p.noticed, p.fallen, p.hidden, p.prize, p.hunting = s.Noticed, s.Fallen, s.Hidden, s.Prize, s.Hunting
		r.packs = append(r.packs, p)
	}
	for _, s := range sv.Chests {
		c := s.Chest
		c.item, c.vault = s.Item, s.Vault
		r.chests = append(r.chests, c)
	}

	return r
}

func (l *Level) saved() savedLevel {
	sv := savedLevel{
		Depth: l.Depth, Seed: l.Seed, Floor: l.Floor, Rocks: l.Rocks, Rooms: l.Rooms,
		Rest: l.Rest, Posts: l.Posts, Start: l.Start, Exit: l.Exit,
	}
	for _, v := range l.Vaults {
		sv.Vaults = append(sv.Vaults, savedVault{Vault: v, Middle: v.center})
	}
	if h := l.Hideout; h != nil {
		sv.Hideout = &savedHideout{
			Hideout: *h, Weight: h.has.weight,
			HasChests: h.has.chests, HasFoes: h.has.foes, HasKeeper: h.has.keeper, HasStairs: h.has.stairs,
			Keeper: h.keeper, Foes: h.foes, Chests: h.chests, Middle: h.center, Side: h.side,
		}
	}

	return sv
}

func (sv *savedLevel) level() *Level {
	l := &Level{
		Depth: sv.Depth, Seed: sv.Seed, Floor: sv.Floor, Rocks: sv.Rocks, Rooms: sv.Rooms,
		Rest: sv.Rest, Posts: sv.Posts, Start: sv.Start, Exit: sv.Exit,
	}
	for _, s := range sv.Vaults {
		v := s.Vault
		v.center = s.Middle
		l.Vaults = append(l.Vaults, v)
	}
	if s := sv.Hideout; s != nil {
		h := s.Hideout
		h.has = contents{weight: s.Weight, chests: s.HasChests, foes: s.HasFoes, keeper: s.HasKeeper, stairs: s.HasStairs}
		h.keeper, h.foes, h.chests, h.center, h.side = s.Keeper, s.Foes, s.Chests, s.Middle, s.Side
		l.Hideout = &h
	}

	return l
}

func (b *skillBook) saved() []savedSkill {
	if len(*b) == 0 {
		return nil
	}
	out := make([]savedSkill, 0, len(*b))
	for _, k := range *b {
		out = append(out, savedSkill{ID: k.ID, Level: k.Level, Uses: k.uses, Innate: k.innate})
	}

	return out
}

func bookOf(skills []savedSkill) skillBook {
	var b skillBook
	for _, s := range skills {
		b = append(b, KnownSkill{ID: s.ID, Level: s.Level, uses: s.Uses, innate: s.Innate})
	}

	return b
}

// MarshalJSON writes out the hero who has stayed behind.
func (c *Companion) MarshalJSON() ([]byte, error) {
	return json.Marshal(savedHero{ //nolint:musttag // by the names of the fields
		Gear: c.gear.slots, Stats: c.stats, Skills: c.skills.saved(), Hidden: c.hidden, Order: c.order, Depth: c.depth,
	})
}

// UnmarshalJSON makes c the hero MarshalJSON has written out.
func (c *Companion) UnmarshalJSON(data []byte) error {
	var h savedHero
	err := json.Unmarshal(data, &h) //nolint:musttag // as in MarshalJSON
	if err != nil {
		return err
	}
	err = h.check()
	if err != nil {
		return err
	}
	*c = Companion{
		gear: Equipment{slots: h.Gear}, stats: h.Stats, skills: bookOf(h.Skills), hidden: h.Hidden, order: h.Order, depth: h.Depth,
	}

	return nil
}

// check tells what keeps the run from going on: a file cut short or changed, or
// things this version of the game does not know.
func (sv *savedRun) check() error {
	l := &sv.Level
	if l.Depth < 1 || !l.Floor[l.Start] || !l.Floor[l.Exit] {
		return fmt.Errorf("level %d: %w", l.Depth, errBadSave)
	}
	if len(sv.Heroes) < 1 || len(sv.Heroes) > PartySize || sv.Seen == nil {
		return fmt.Errorf("%d heroes: %w", len(sv.Heroes), errBadSave)
	}
	if sv.Facing < -1 || sv.Facing >= len(sv.Packs) || sv.Fighting && sv.Facing < 0 {
		return fmt.Errorf("facing pack %d of %d: %w", sv.Facing, len(sv.Packs), errBadSave)
	}
	for i := range sv.Heroes {
		if !l.Floor[sv.Heroes[i].Cell] {
			return fmt.Errorf("hero %d is in a wall: %w", i, errBadSave)
		}
		err := sv.Heroes[i].check()
		if err != nil {
			return err
		}
	}
	if c := sv.Cat; c != nil && (!l.Floor[c.Cell] || c.Room < 0 || c.Room >= len(l.Rooms)) {
		return fmt.Errorf("the cat is nowhere: %w", errBadSave)
	}
	if t := sv.Thief; t != nil && (!l.Floor[t.Cell] || t.Fled && !l.Floor[t.Goal]) {
		return fmt.Errorf("the thief is in a wall: %w", errBadSave)
	}
	if h := l.Hideout; h != nil && len(h.Passage) == 0 {
		return fmt.Errorf("the secret room has no way in: %w", errBadSave)
	}

	return errors.Join(sv.checkFoes(), checkItems(sv.items()...))
}

func (sv *savedRun) checkFoes() error {
	if f := sv.Farm; f != nil {
		if len(f.Cells) != len(Farm) || f.Case < 0 || f.Case >= farmCases ||
			slices.ContainsFunc(f.Cells, func(c ds.HexCoord) bool { return !sv.Level.Floor[c] }) {
			return fmt.Errorf("the farm is nowhere: %w", errBadSave)
		}
	}
	if _, ok := farmFoe(sv.Friend); !ok && sv.Friend != "" {
		return fmt.Errorf("friend %q: %w", sv.Friend, errBadSave)
	}
	var foes []Enemy
	for _, p := range sv.Packs {
		if p.Hunting && len(p.Enemies) == 0 {
			return fmt.Errorf("nobody hunts the party: %w", errBadSave)
		}
		foes = append(foes, p.Enemies...)
	}
	if h := sv.Level.Hideout; h != nil {
		foes = append(foes, h.Foes...)
	}
	for _, e := range foes {
		if _, ok := FoeByID(e.Foe); !ok {
			return fmt.Errorf("foe %q: %w", e.Foe, errBadSave)
		}
		if _, ok := minibosses[e.Foe]; e.Boss && !ok {
			return fmt.Errorf("miniboss %q: %w", e.Foe, errBadSave)
		}
		for _, id := range e.Skills {
			if ability.ByID(id).ID == ability.Unknown {
				return fmt.Errorf("skill %q of a foe: %w", id, errBadSave)
			}
		}
	}

	return nil
}

// items returns the things of the run, but for those worn.
func (sv *savedRun) items() []ItemID {
	ids := slices.Clone(sv.Bag)
	for _, f := range sv.Found {
		ids = append(ids, f.ID)
	}
	for _, c := range sv.Chests {
		ids = append(ids, c.Item)
	}
	for _, p := range sv.Packs {
		ids = append(ids, p.Prize)
	}
	for _, w := range sv.Goods {
		ids = append(ids, w.ID)
	}

	return ids
}

func (h *savedHero) check() error {
	for _, s := range h.Skills {
		if SkillByID(s.ID) == nil || s.Level < 1 || s.Level > MaxSkillLevel {
			return fmt.Errorf("skill %q of level %d: %w", s.ID, s.Level, errBadSave)
		}
	}

	return checkItems(h.Gear[:]...)
}

// checkItems reports the first of ids that is no thing; "" is for none.
func checkItems(ids ...ItemID) error {
	for _, id := range ids {
		if id != "" && ItemByID(id) == nil {
			return fmt.Errorf("item %q: %w", id, errBadSave)
		}
	}

	return nil
}
