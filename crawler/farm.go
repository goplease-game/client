package crawler

import (
	"math/rand/v2"
	"slices"

	"github.com/goplease-game/client/ds"
)

const (
	// farmChance is the chance in a hundred that the farmer is on a level, from farmFrom on,
	// once in an adventure.
	farmChance = 5
	farmFrom   = 2
	// The farmer pays farmPay coins, and farmPayStep more for each level: some five chests' worth.
	// He gives a thing made for the level, too.
	farmPay     = 50
	farmPayStep = 50
	// farmStream sets the random numbers of the farmer apart from others of a level.
	farmStream = 0xFA43
	// farmGiftStream sets those of the thing he gives apart.
	farmGiftStream = 0x61F7
	// farmPack is the room those of the farm who fight are said to be in, see hideoutPack.
	farmPack = -4
)

// Those of the farm. They are not among Foes: nobody meets them by chance.
const (
	FoeFarmer FoeID = "farmer"
	FoeHorse  FoeID = "horse"
	FoeDonkey FoeID = "donkey"
	FoeGoat   FoeID = "goat"
	FoeDuck   FoeID = "duck"
)

// Farm holds all of the farm, as they stand: the farmer first.
var Farm = []Foe{
	{ID: FoeFarmer, Name: "Walter the Farmer", Description: "Has had enough of this.", Portrait: "event/farmer", HP: 8, ATK: 2, MP: 3, From: 1},
	{ID: FoeHorse, Name: "Neighthan", Description: "Sleeps standing up. Fights the same way.", Portrait: "event/horse", HP: 10, ATK: 2, MP: 5, From: 1},
	{ID: FoeDonkey, Name: "Don Key", Description: "Was against it from the start.", Portrait: "event/donkey", HP: 9, ATK: 2, MP: 3, From: 1},
	{ID: FoeGoat, Name: "Billy Gruff", Description: "Will eat the evidence.", Portrait: "event/goat", HP: 6, ATK: 2, MP: 4, From: 1},
	{ID: FoeDuck, Name: "Quackeline", Description: "Knows more than she says.", Portrait: "event/duck", HP: 4, ATK: 1, MP: 4, From: 1},
}

func farmFoe(id FoeID) (Foe, bool) {
	i := slices.IndexFunc(Farm, func(f Foe) bool { return f.ID == id })
	if i < 0 {
		return Foe{}, false
	}

	return Farm[i], true
}

// FarmCase is what has happened on the farm, for the party to judge.
type FarmCase int

// All that may have happened.
const (
	CaseHat FarmCase = iota
	CaseEgg
	CaseElection
	CaseCards
	CaseGhost
	farmCases
)

// Judgement is what comes of a verdict: Fight are those who fight the party over it, or Joins
// the one who goes along with it; with neither the farmer pays.
type Judgement struct {
	Fight []FoeID
	Joins FoeID
}

// judgements are what comes of each verdict in a case, in the order they are offered.
var judgements = [farmCases][]Judgement{
	CaseHat:      {{}, {Fight: []FoeID{FoeHorse, FoeDonkey}}, {Joins: FoeGoat}},
	CaseEgg:      {{Joins: FoeHorse}, {Fight: []FoeID{FoeHorse}}, {Fight: []FoeID{FoeHorse, FoeDuck}}, {}},
	CaseElection: {{Fight: []FoeID{FoeFarmer, FoeHorse}}, {}, {Joins: FoeFarmer}},
	CaseCards:    {{Joins: FoeDuck}, {Fight: []FoeID{FoeHorse, FoeDonkey}}, {}},
	CaseGhost:    {{Fight: []FoeID{FoeFarmer, FoeGoat}}, {Joins: FoeDonkey}, {}},
}

// Judgements returns what comes of each verdict in the case.
func (c FarmCase) Judgements() []Judgement { return judgements[c] }

// farm is the farmer and his animals on the level, waiting for someone to judge them.
type farm struct {
	Cells []ds.HexCoord // where they stand, by Farm
	Case  FarmCase
}

// placeFarm may put the farm on the level, in a room in place of the foes there. There have to be
// others: the last of them leave the key.
func (r *Run) placeFarm() {
	r.farm = nil
	rng := rand.New(rand.NewPCG(uint64(r.Seed), r.Level.stream(farmStream)))                  //nolint:gosec // a game, not a secret
	if roll := rng.IntN(100); roll < farmChance && !r.farmCame && r.Level.Depth >= farmFrom { //nolint:mnd // percent
		r.bringFarm(rng)
	}
}

func (r *Run) bringFarm(rng *rand.Rand) {
	var in []int
	for i, p := range r.packs {
		if _, boss := p.Boss(); p.Room >= 0 && !p.hidden && p.prize == "" && !boss {
			in = append(in, i)
		}
	}
	if len(in) < 2 { //nolint:mnd // they and others
		return
	}
	which := FarmCase(rng.IntN(int(farmCases)))
	rng.Shuffle(len(in), func(i, j int) { in[i], in[j] = in[j], in[i] })
	for _, i := range in {
		p, room := r.packs[i], r.Level.Rooms[r.packs[i].Room]
		r.packs = slices.Delete(r.packs, i, i+1)
		cells := nearest(room.Center, len(Farm), r.Level.IsFloor, func(c ds.HexCoord) bool {
			return r.vacant(c) && slices.Contains(room.Cells, c)
		})
		if len(cells) == len(Farm) {
			r.farm, r.farmCame = &farm{Cells: cells, Case: which}, true
			return
		}
		r.packs = slices.Insert(r.packs, i, p)
	}
}

// farmAt reports whether one of the farm stands on c.
func (r *Run) farmAt(c ds.HexCoord) bool { return r.farm != nil && slices.Contains(r.farm.Cells, c) }

// Farm returns where those of the farm stand, by Farm, and what has happened to them; ok is
// false if they are not on the level.
func (r *Run) Farm() (cells []ds.HexCoord, what FarmCase, ok bool) {
	if r.farm == nil {
		return nil, 0, false
	}

	return r.farm.Cells, r.farm.Case, true
}

// JudgeFarm settles what has happened on the farm with verdict n of the case's Judgements. The
// farm leaves, but for those who fight: the battle with them begins with the next Tick. It
// returns false, and changes nothing, if there is no hero by them or no such verdict.
func (r *Run) JudgeFarm(n int) (j Judgement, ok bool) {
	defer r.act(DoJudge, n)()
	if r.farm == nil || r.fighting || r.facing >= 0 || !slices.ContainsFunc(r.farm.Cells, r.near) {
		return Judgement{}, false
	}
	all := r.farm.Case.Judgements()
	if n < 0 || n >= len(all) {
		return Judgement{}, false
	}
	j = all[n]
	cells := r.farm.Cells
	r.farm = nil
	switch {
	case len(j.Fight) > 0:
		// The key of the level is not kept for them.
		p := Pack{Room: farmPack, hidden: true, noticed: true}
		for i, f := range Farm {
			if slices.Contains(j.Fight, f.ID) {
				p.Enemies = append(p.Enemies, Enemy{Foe: f.ID, Cell: cells[i], Aggro: minAggro})
			}
		}
		p.giveSkills(r.Seed, r.Level)
		r.packs = append(r.packs, p)
		r.foes += len(p.Enemies)
		r.facing = len(r.packs) - 1
		r.Stop()
	case j.Joins != "":
		r.friend = j.Joins
		c := cells[slices.IndexFunc(Farm, func(f Foe) bool { return f.ID == j.Joins })]
		r.mate = mate{cell: c, next: c}
	default:
		coins := farmPay + farmPayStep*r.Level.Depth
		r.coins += coins
		r.foundCoins += coins
		r.tally.CoinsFound += coins
		rng := rand.New(rand.NewPCG(uint64(r.Seed), r.Level.stream(farmGiftStream))) //nolint:gosec // a game's loot, not a secret
		r.find(r.fresh(rollLoot(rng, r.Level.Depth)))
	}

	return j, true
}
