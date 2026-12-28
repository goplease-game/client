package crawler

import (
	"math/rand/v2"
	"slices"

	"github.com/goplease-game/client/ds"
	"github.com/goplease-game/client/grid"
	"github.com/goplease-game/game-server/ability"
)

const (
	// lastStream picks the random numbers the one at the end of the dungeon is chosen by.
	lastStream = 0x1A57
	// rareBoss is the chance in a hundred that it is the last of Bosses, who tells the most.
	rareBoss = 10
	// lastHall is how many cells it is from the middle of their hall to its edge.
	lastHall = 6
	// lastSkillUp is how many levels better the skills of the boss are than others' there.
	lastSkillUp = 2
	// lastHPGrowth is how many percent of its HP a boss has more on each level below the last.
	lastHPGrowth = 13
)

// Those who may wait at the end of the dungeon, one in each adventure, and on every MaxDepth-th
// level below it. Whoever it is holds the
// king's note of debt: it changes hands, for nobody keeps such a debt for long. The adventurers
// are what the king pays with. With the boss beaten the note is gone, and the way out opens.
const (
	BossCinder FoeID = "old-cinder"
	BossCount  FoeID = "count-twice"
	BossMorsel FoeID = "auntie-morsel"
	BossNobody FoeID = "nobody-important"
	BossKing   FoeID = "the-late-king"
)

// Bosses are all of them, the rare one last. They are not among Foes: nobody meets them by
// chance.
var Bosses = []Foe{
	{ID: BossCinder, Name: "Old Cinder", Description: "Bought it for the shiny seal. Never read it.", Portrait: "adventure/boss/dragon-head", HP: 95, ATK: 10, MP: 3, Ranged: true, From: MaxDepth},
	{ID: BossCount, Name: "Count Twice", Description: "Counts everything. Then counts it again.", Portrait: "vampire-dracula", HP: 115, ATK: 12, MP: 4, From: MaxDepth},
	{ID: BossMorsel, Name: "Auntie Morsel", Description: "You look thin, dear. Come closer.", Portrait: "gluttony", HP: 120, ATK: 10, MP: 3, From: MaxDepth},
	{ID: BossNobody, Name: "Nobody Important", Description: "Please do not read the small print.", Portrait: "adventure/boss/daemon-skull", HP: 140, ATK: 15, MP: 3, Ranged: true, From: MaxDepth},
	{ID: BossKing, Name: "The Late King", Description: "Late in every sense. Still collecting.", Portrait: "crowned-skull", HP: 125, ATK: 12, MP: 3, From: MaxDepth},
}

// court is what a boss can do besides the basic attack, and who stands by them, with what they
// can do.
type court struct {
	skills []ability.ID
	guards []Enemy
}

var courts = map[FoeID]court{
	BossCinder: {
		[]ability.ID{ability.AdventureFireball, ability.AdventureCoverFire},
		guards(FoeDragon, 2, ability.AdventureCoverFire),
	},
	BossCount: {
		[]ability.ID{ability.AdventureBloodthirst, ability.AdventureShadowStep},
		guards(FoeBat, 3, ability.AdventureOpportunity),
	},
	BossMorsel: {
		[]ability.ID{ability.AdventureDevour, ability.AdventureGrapplingHook},
		guards(FoeGooey, 3, ability.AdventureProvoke),
	},
	BossNobody: {
		[]ability.ID{ability.AdventureDisrupt, ability.AdventurePurge, ability.AdventureHuntersMark},
		guards(FoeImp, 4, ability.AdventureHeal),
	},
	BossKing: {
		[]ability.ID{ability.AdventureRaiseDead, ability.AdventureBattleCry},
		guards(FoeSpectre, 3, ability.AdventureDisrupt),
	},
}

// guards returns n foes of a kind, the first of whom can do skill too.
func guards(id FoeID, n int, skill ability.ID) []Enemy {
	all := make([]Enemy, n)
	for i := range all {
		all[i].Foe = id
	}
	all[0].Skills = []ability.ID{skill}

	return all
}

func bossByID(id FoeID) (Foe, bool) {
	i := slices.IndexFunc(Bosses, func(f Foe) bool { return f.ID == id })
	if i < 0 {
		return Foe{}, false
	}

	return Bosses[i], true
}

// BossOf returns who waits on level depth, one with a boss, of the dungeon made from seed:
// never the same one twice in a row.
func BossOf(seed int64, depth int) FoeID {
	id := FoeID("")
	for d := MaxDepth; d <= depth; d += MaxDepth {
		rng := rand.New(rand.NewPCG(uint64(seed), uint64(d-MaxDepth)<<32|lastStream)) //nolint:gosec // a game's foes, not a secret
		next := rollBoss(rng)
		for next == id {
			next = rollBoss(rng)
		}
		id = next
	}

	return id
}

func rollBoss(rng *rand.Rand) FoeID {
	last := len(Bosses) - 1
	if rng.IntN(100) < rareBoss { //nolint:mnd // percent
		return Bosses[last].ID
	}

	return Bosses[rng.IntN(last)].ID
}

// Last reports whether e is one of Bosses.
func (e *Enemy) Last() bool {
	_, ok := bossByID(e.Foe)
	return ok
}

// Boss returns the one of Bosses among p, if any.
func (p *Pack) Boss() (e Enemy, ok bool) {
	i := slices.IndexFunc(p.Enemies, func(e Enemy) bool { return e.Last() })
	if i < 0 {
		return Enemy{}, false
	}

	return p.Enemies[i], true
}

// Sealed reports whether the exit of the level is shut: it is until the boss there is beaten.
func (r *Run) Sealed() bool {
	return r.Level.HasBoss() && slices.ContainsFunc(r.packs, func(p Pack) bool {
		_, ok := p.Boss()
		return ok
	})
}

// sealedAt reports whether c is the exit, still shut.
func (r *Run) sealedAt(c ds.HexCoord) bool { return c == r.Level.Exit && r.Sealed() }

// enthrone puts the boss, with those who stand by them, in the hall with the exit of l, a
// level with a boss, in place of the pack there, if any.
func enthrone(l *Level, packs []Pack) []Pack {
	hall := slices.IndexFunc(l.Rooms, func(room Room) bool { return room.Center == l.Exit })
	if hall < 0 {
		return packs
	}
	packs = slices.DeleteFunc(packs, func(p Pack) bool { return p.Room == hall })

	id := BossOf(l.Seed, l.Depth)
	who := courts[id]
	all := append([]Enemy{{Foe: id, Skills: slices.Clone(who.skills)}}, who.guards...)
	cells := nearest(l.Exit, len(all), l.IsFloor, func(c ds.HexCoord) bool {
		return c != l.Exit && grid.Distance(c, l.Start) > quietRadius
	})
	for i, c := range cells {
		all[i].Cell, all[i].Aggro = c, maxAggro
		all[i].Skills = slices.Clone(all[i].Skills)
	}

	return append(packs, Pack{Room: hall, Enemies: all[:len(cells)]})
}

// hallOf returns the round hall of a level with a boss, somewhere on a cols×rows map, and its
// bounding box.
func hallOf(rng *rand.Rand, cols, rows int) (Room, rect) {
	const edge = lastHall + 2 // with rock for the walls
	cx, cy := edge+rng.IntN(cols-2*edge), edge+rng.IntN(rows-2*edge)
	center := toAxial(cx, cy)

	return Room{Cells: disc(center, lastHall), Center: center},
		rect{cx - lastHall, cy - lastHall, cx + lastHall, cy + lastHall}
}
