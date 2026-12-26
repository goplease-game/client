package crawler

import (
	"math/rand/v2"
	"slices"
	"strconv"

	"github.com/goplease-game/client/ds"
	"github.com/goplease-game/client/grid"
	"github.com/goplease-game/game-server/party"
)

const (
	// maxPack is how many foes at most stand together.
	maxPack = 4
	// packChance is the chance in a hundred that a room on the first level
	// holds a pack; each level down adds packChanceStep.
	packChance     = 70
	packChanceStep = 4
	// quietRadius is how many cells round the way in no pack stands: the
	// party does not meet foes the moment it arrives.
	quietRadius = SightRadius + 2
	// minAggro and maxAggro bound the foes' aggression radii; every aggroStep
	// levels down some foes have one more, see aggroFor.
	minAggro  = 3
	maxAggro  = 5
	aggroStep = 3
	// tiers is how many tiers of foes there are, and tierStep how many levels down
	// one is the most met after another: the first on level 1, the last on MaxDepth.
	tiers    = 4
	tierStep = (MaxDepth - 1) / (tiers - 1)
	// A foe on the first level has levelHP HP and levelATK ATK, in tenths, and
	// levelHPStep and levelATKStep more on each next one; its kind is some percent
	// tougher or weaker than that.
	levelHP      = 65
	levelHPStep  = 18
	levelATK     = 7
	levelATKStep = 7
	// One not among Foes is tougher the deeper it is met: each level below Foe.From
	// adds foeHPGrowth percent of its HP, and every foeATKStep of them foeATKGrowth
	// to its ATK, evenly.
	foeHPGrowth  = 20
	foeATKGrowth = 2
	foeATKStep   = 3
	// enemyStream picks the random numbers enemies are placed with, apart
	// from the level's own: adding foes does not change the levels.
	enemyStream = 0xE7E7
)

// FoeID names a kind of foe.
type FoeID string

// The kinds of foe.
const (
	FoeBee          FoeID = "bee"
	FoeMaskedSpider FoeID = "masked-spider"
	FoeMite         FoeID = "mite"
	FoeRat          FoeID = "rat"
	FoeSnake        FoeID = "snake"
	FoeSpider       FoeID = "spider"
	FoeWasp         FoeID = "wasp"

	FoeBully    FoeID = "bully"
	FoeGooey    FoeID = "gooey-daemon"
	FoeHaunting FoeID = "haunting"
	FoeWerewolf FoeID = "werewolf"

	FoeBat       FoeID = "bat"
	FoeSasquatch FoeID = "sasquatch"

	FoeDragon    FoeID = "double-dragon"
	FoeGargoyle  FoeID = "gargoyle"
	FoeHydra     FoeID = "hydra"
	FoeIceGolem  FoeID = "ice-golem"
	FoeImp       FoeID = "imp"
	FoeRockGolem FoeID = "rock-golem"
	FoeSpectre   FoeID = "spectre"
)

// Foe is a kind of foe: what it is called and looks like, and how tough it is.
type Foe struct {
	ID          FoeID
	Name        string
	Description string
	Portrait    string
	// HP and ATK are those on level From; of one with a Tier, percent of what a
	// foe has on the level it is met on. See StatsOn.
	HP, ATK, MP int
	// Ranged foes shoot, as the arena's ranged units; the others strike
	// those next to them.
	Ranged bool
	// From is the level HP and ATK are for; 0 for one with a Tier.
	From int
	// Tier says how deep the foe is met, 1 to tiers, see tierFor: not how tough it
	// is. It is 0 for one nobody meets by chance.
	Tier int
}

// Foes holds every kind of foe met by chance, by tier.
var Foes = []Foe{
	foe(1, FoeBee, "Bee", "Works hard. Today it works on you.", "bee", 80, 100, 4, false),
	foe(1, FoeMaskedSpider, "Masked Spider", "Nobody knows who is under the mask.", "masked-spider", 100, 110, 3, false),
	foe(1, FoeMite, "Mite", "Those eyes have fooled better people than you.", "mite-alt", 130, 80, 3, false),
	foe(1, FoeRat, "Rat", "You are standing in its kitchen.", "rat", 100, 90, 4, false),
	foe(1, FoeSnake, "Snake", "All neck, and in a bad mood.", "snake", 110, 120, 2, false),
	foe(1, FoeSpider, "Cave Spider", "Eight legs, and all of them are coming your way.", "spider-alt", 110, 100, 3, false),
	foe(1, FoeWasp, "Wasp", "Stings from across the room, for no reason at all.", "wasp-sting", 75, 90, 3, true),

	foe(2, FoeBully, "Bully", "Was told to guard a door. Forgot which one.", "bully-minion", 110, 110, 3, false),
	foe(2, FoeGooey, "Gooey Daemon", "Drips on everything it owns, and now on you.", "gooey-daemon", 130, 80, 2, false),
	foe(2, FoeHaunting, "Haunting", "Died here once, and did not care for it.", "haunting", 75, 100, 3, true),
	foe(2, FoeWerewolf, "Werewolf", "There is no moon down here. It manages without.", "werewolf", 90, 120, 4, false),

	foe(3, FoeBat, "Bat", "Sleeps upside down. Wakes up angry.", "bat", 80, 95, 4, false),
	foe(3, FoeSasquatch, "Sasquatch", "Nobody will believe you met it.", "sasquatch", 130, 110, 2, false),

	foe(4, FoeDragon, "Two-Headed Dragon", "The heads agree on one thing: you.", "double-dragon", 100, 115, 2, true),
	foe(4, FoeGargoyle, "Gargoyle", "Sat still for ages. Glad of something to do.", "gargoyle", 120, 95, 3, false),
	foe(4, FoeHydra, "Hydra", "Three heads, and none of them had lunch.", "hydra", 130, 110, 2, false),
	foe(4, FoeIceGolem, "Ice Golem", "Gives everyone a cold welcome.", "ice-golem", 125, 100, 2, false),
	foe(4, FoeImp, "Imp", "Small, winged, and laughing at you.", "imp", 65, 95, 4, true),
	foe(4, FoeRockGolem, "Rock Golem", "Stone that walks, and does not tire.", "rock-golem", 145, 90, 2, false),
	foe(4, FoeSpectre, "Spectre", "You can see right through it. It sees through you, too.", "spectre", 70, 115, 3, true),
}

// foe returns a foe of a tier, its picture being the file of that name in
// units/adventure/<tier>; hp and atk are percents, see Foe.
func foe(tier int, id FoeID, name, about, picture string, hp, atk, mp int, ranged bool) Foe {
	return Foe{
		ID: id, Name: name, Description: about, Portrait: "adventure/" + strconv.Itoa(tier) + "/" + picture,
		HP: hp, ATK: atk, MP: mp, Ranged: ranged, Tier: tier,
	}
}

// FoeByID returns the foe called id; ok is false if there is none.
func FoeByID(id FoeID) (Foe, bool) {
	switch id {
	case FoeChok:
		return chok, true
	case FoeChuk:
		return chuk, true
	}
	if f, ok := farmFoe(id); ok {
		return f, true
	}
	i := slices.IndexFunc(Foes, func(f Foe) bool { return f.ID == id })
	if i < 0 {
		return Foe{}, false
	}

	return Foes[i], true
}

// Enemy is one foe on the level, where it stands.
type Enemy struct {
	Foe  FoeID
	Cell ds.HexCoord
	// Aggro is the foe's aggression radius: a hero it sees this many cells
	// away or nearer, it attacks, and its pack with it.
	Aggro int
	// Depth is the level the foe is as tough as one from, see Foe.StatsOn; 0 for
	// the one it is on.
	Depth int
	// HP is what the foe has left, of a battle the party got away from; 0 for
	// one not hurt.
	HP int
}

// Pack is foes standing together in one room. They stand still until a
// hero comes within the aggression radius of one, and then the party has to
// face them all.
type Pack struct {
	Enemies []Enemy
	Room    int  // the room the pack stands in
	noticed bool // the party has seen it, see Run.notice
	// fallen is how many of the pack fell in battles the party got away from:
	// what they leave is found once the rest are beaten.
	fallen int
	// hidden is whether it was in the secret room: the level's key is not kept for
	// it. prize is a thing it leaves for sure; empty for none.
	hidden bool
	prize  ItemID
	// hunting is whether it goes after the party, until they fight, see moveHunter.
	hunting bool
}

// size returns how many foes there were in the pack at first.
func (p Pack) size() int { return len(p.Enemies) + p.fallen }

// Packs returns the foes of level l: a pack or none in each room, but for
// the rooms round the way in. The same level always has the same foes.
func Packs(l *Level) []Pack {
	rng := rand.New(rand.NewPCG(uint64(l.Seed), uint64(l.Depth)<<32|enemyStream)) //nolint:gosec // a game's foes, not a secret
	chance := packChance + packChanceStep*(l.Depth-1)

	var packs []Pack
	for i, room := range l.Rooms {
		if grid.Distance(room.Center, l.Start) <= quietRadius || rng.IntN(100) >= chance { //nolint:mnd
			continue
		}
		cells := nearest(room.Center, packSize(rng, l.Depth), l.IsFloor, func(c ds.HexCoord) bool {
			return c != l.Exit && grid.Distance(c, l.Start) > quietRadius
		})
		if len(cells) == 0 {
			continue
		}
		p := Pack{Room: i, Enemies: make([]Enemy, len(cells))}
		for j, c := range cells {
			p.Enemies[j] = Enemy{Foe: foeFor(rng, l.Depth), Cell: c}
		}
		packs = append(packs, p)
	}
	// Drawn last, so that the radii do not change which foes there are.
	for i := range packs {
		for j := range packs[i].Enemies {
			packs[i].Enemies[j].Aggro = aggroFor(rng, l.Depth)
		}
	}

	return packs
}

// aggroFor picks the aggression radius of a foe on level depth: minAggro on
// the first aggroStep levels, up to one more on the next ones, and so on to
// maxAggro.
func aggroFor(rng *rand.Rand, depth int) int {
	most := min(maxAggro, minAggro+(depth-1)/aggroStep)

	return minAggro + rng.IntN(most-minAggro+1)
}

// packSize returns how many foes a pack on level depth has: one or two on
// the first level, up to maxPack deeper down.
func packSize(rng *rand.Rand, depth int) int {
	most := min(maxPack, 2+depth/3) //nolint:mnd

	return 1 + rng.IntN(most)
}

// tierWeights are how likely a tier is met, by how many levels away the one is where it
// is met the most.
var tierWeights = [...]int{75, 57, 40, 22, 16, 9, 3, 2, 1}

// tierFor picks the tier of a foe met on level depth. On the first level it is the first,
// sometimes the second, and very rarely the third; the choice shifts level by level, and on
// the last one it is the fourth, sometimes the third, and very rarely the second.
func tierFor(rng *rand.Rand, depth int) int {
	var weights [tiers]int
	all := 0
	for i := range weights {
		away := min(depth, MaxDepth) - 1 - i*tierStep
		if away = max(away, -away); away < len(tierWeights) {
			weights[i] = tierWeights[away]
		}
		all += weights[i]
	}
	n := rng.IntN(all)
	i := 0
	for ; n >= weights[i]; i++ {
		n -= weights[i]
	}

	return i + 1
}

// foeFor picks a foe met on level depth: any of its tier, see tierFor.
func foeFor(rng *rand.Rand, depth int) FoeID {
	tier := tierFor(rng, depth)
	var met []FoeID
	for i := range Foes {
		if Foes[i].Tier == tier {
			met = append(met, Foes[i].ID)
		}
	}

	return met[rng.IntN(len(met))]
}

// StatsOn returns how tough the foe is on level depth.
func (f *Foe) StatsOn(depth int) (hp, atk int) {
	if f.Tier > 0 {
		hp, atk = levelHP+levelHPStep*(depth-1), levelATK+levelATKStep*(depth-1)

		return (hp*f.HP + 500) / 1000, max(1, (atk*f.ATK+500)/1000) //nolint:mnd // percent of tenths, rounded
	}
	below := max(0, depth-f.From)

	return f.HP + (f.HP*foeHPGrowth*below+50)/100, f.ATK + below*foeATKGrowth/foeATKStep //nolint:mnd // rounded
}

// Unit returns the foe, met on level depth, as a unit of the arena in slot.
func (f *Foe) Unit(slot, depth int) party.Unit {
	hp, atk := f.StatsOn(depth)
	u := party.Unit{
		Slot: slot, Name: f.Name, Description: f.Description, Portrait: f.Portrait,
		AttackType: party.Melee, AttackStyle: party.Physical,
		HP: hp, ATK: atk, MP: f.MP,
	}
	if f.Ranged {
		u.AttackType = party.Ranged
	}

	return u
}
