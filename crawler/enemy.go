package crawler

import (
	"math/rand/v2"
	"slices"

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
	// enemyStream picks the random numbers enemies are placed with, apart
	// from the level's own: adding foes does not change the levels.
	enemyStream = 0xE7E7
)

// FoeID names a kind of foe.
type FoeID string

// The kinds of foe.
const (
	FoeGoblin  FoeID = "goblin"
	FoeBandit  FoeID = "bandit"
	FoeKenku   FoeID = "kenku"
	FoeOrc     FoeID = "orc"
	FoeReptile FoeID = "reptile"
	FoeTriton  FoeID = "triton"
	FoeOgre    FoeID = "ogre"
	FoeGolem   FoeID = "golem"
	FoeVampire FoeID = "vampire"
	FoeLich    FoeID = "lich"
)

// Foe is a kind of foe: what it is called and looks like, how tough it is,
// and how deep it begins to be met.
type Foe struct {
	ID          FoeID
	Name        string
	Description string
	Portrait    string
	HP, ATK, MP int
	// Ranged foes shoot, as the arena's ranged units; the others strike
	// those next to them.
	Ranged bool
	// From is the first level the foe is met on.
	From int
}

// Foes holds every kind of foe, the weakest first.
var Foes = []Foe{
	{FoeGoblin, "Goblin", "Small, quick, and never alone.", "goblin-head", 5, 1, 4, false, 1},
	{FoeBandit, "Bandit", "Came down for the treasure, stayed for yours.", "bandit", 8, 1, 3, false, 1},
	{FoeKenku, "Kenku", "Mimics the voices of those it ate.", "kenku-head", 5, 1, 3, true, 2},
	{FoeOrc, "Orc", "Hits hard, thinks later.", "orc-head", 10, 2, 3, false, 3},
	{FoeReptile, "Horned Lizard", "Its scales turn a careless blade.", "horned-reptile", 14, 1, 2, false, 4},
	{FoeTriton, "Triton", "Crawled up from the flooded halls.", "triton-head", 8, 2, 3, true, 5},
	{FoeOgre, "Ogre", "Big enough to block a corridor.", "ogre", 18, 3, 2, false, 6},
	{FoeGolem, "Golem", "Stone that walks, and does not tire.", "golem-head", 22, 2, 2, false, 7},
	{FoeVampire, "Vampire", "Old, patient, and thirsty.", "vampire-dracula", 12, 3, 4, false, 8},
	{FoeLich, "Lich", "A king once. Now only the crown is left.", "crowned-skull", 14, 3, 2, true, 9},
}

// FoeByID returns the foe called id; ok is false if there is none.
func FoeByID(id FoeID) (Foe, bool) {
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
}

// Pack is foes standing together in one room. They stand still until the
// party sees them, and then the party has to face them all.
type Pack struct {
	Enemies []Enemy
	Room    int // the room the pack stands in
}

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

	return packs
}

// packSize returns how many foes a pack on level depth has: one or two on
// the first level, up to maxPack deeper down.
func packSize(rng *rand.Rand, depth int) int {
	most := min(maxPack, 2+depth/3) //nolint:mnd

	return 1 + rng.IntN(most)
}

// foeFor picks a foe met on level depth, most likely one of the toughest
// met there.
func foeFor(rng *rand.Rand, depth int) FoeID {
	var met []Foe
	for _, f := range Foes {
		if f.From <= depth {
			met = append(met, f)
		}
	}
	// Of two picks, the tougher: the newest foes are met the most.
	a, b := rng.IntN(len(met)), rng.IntN(len(met))

	return met[max(a, b)].ID
}

// Unit returns the foe as a unit of the arena, the slot-th of its pack.
func (f *Foe) Unit(slot int) party.Unit {
	u := party.Unit{
		Slot: slot, Name: f.Name, Description: f.Description, Portrait: f.Portrait,
		AttackType: party.Melee, AttackStyle: party.Physical,
		HP: f.HP, ATK: f.ATK, MP: f.MP,
	}
	if f.Ranged {
		u.AttackType = party.Ranged
	}

	return u
}
