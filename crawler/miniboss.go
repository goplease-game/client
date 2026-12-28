package crawler

import (
	"cmp"
	"math/rand/v2"
	"slices"

	"github.com/goplease-game/game-server/party"
)

const (
	// bossStream picks the random numbers the minibosses are chosen by, apart from all else.
	bossStream = 0xB055
	// bossChanceStep is how many minibosses there are more, in hundredths, on each level down
	// from the first, which has none: 100 is one for sure, and what is over, the chance of
	// another.
	bossChanceStep = 15
	// bossHP and bossATK are the percent of what others of its kind have that a miniboss has
	// on the first level; each one down adds bossHPStep and bossATKStep.
	bossHP      = 150
	bossHPStep  = 20
	bossATK     = 120
	bossATKStep = 5
	// bossSkillUp is how many levels better its skills are.
	bossSkillUp = 2
)

// crowned ends the portrait of a miniboss: the picture of its kind with a crown on, see
// asset.Crowned.
const crowned = "-crowned"

// miniboss is who the strongest of a kind of foe is.
type miniboss struct {
	name, about string
}

// minibosses are those of each kind met by chance.
var minibosses = map[FoeID]miniboss{
	FoeBee:          {"Queen Bee", "Never worked a day. Stings as if she had."},
	FoeMaskedSpider: {"Unmasked Spider", "Now everybody knows. It is not happy about it."},
	FoeMite:         {"Mighty Mite", "The mites have sent for their strongest."},
	FoeRat:          {"Rat King", "It is his kitchen. He is also the cook."},
	FoeSnake:        {"Boss Constrictor", "Nobody has seen the end of it. Nor of its hugs."},
	FoeSpider:       {"Mother of Spiders", "Eight legs, and a few hundred children."},
	FoeWasp:         {"Wasp Baron", "Holds a grudge longer than wasps live."},

	FoeBully:    {"Head Bully", "The one the others learned it from."},
	FoeGooey:    {"Gooey Archdaemon", "Most of the puddle is him."},
	FoeHaunting: {"Grand Haunting", "Has been dead the longest, and tells everyone."},
	FoeWerewolf: {"Alpha Werewolf", "Howls, and the others mind their manners."},

	FoeBat:       {"Bat Count", "Counts bats. Not a vampire, he says."},
	FoeSasquatch: {"Elder Sasquatch", "That blurry picture was of him."},

	FoeDragon:    {"Ancient Two-Headed Dragon", "One head sleeps while the other burns you."},
	FoeGargoyle:  {"Cathedral Gargoyle", "Fell off a better building than this."},
	FoeHydra:     {"Crowned Hydra", "Three heads, one crown. They take turns."},
	FoeIceGolem:  {"Glacier Golem", "Older than the dungeon, and colder."},
	FoeImp:       {"Imp Overlord", "Small, winged, and in charge."},
	FoeRockGolem: {"Mountain Golem", "They dug the dungeon round it."},
	FoeSpectre:   {"Spectre Regent", "Ruled here once. Has not been told it is over."},
}

// crownSome makes the first foe of some of packs, those of level l, a miniboss: the deeper,
// the more often. The same level always has the same ones.
func crownSome(l *Level, packs []Pack) {
	rng := rand.New(rand.NewPCG(uint64(l.Seed), l.stream(bossStream))) //nolint:gosec // a game's foes, not a secret
	chance := bossChanceStep * (l.Depth - 1)
	n := chance / 100               //nolint:mnd // percent
	if rng.IntN(100) < chance%100 { //nolint:mnd // percent
		n++
	}
	order := rng.Perm(len(packs))
	for _, i := range order[:min(n, len(order))] {
		packs[i].crown(rng, l.Depth)
	}
}

// crown makes the first foe of p a miniboss, on level depth. It has all the skills of its
// kind, and leaves a thing better than those found there.
func (p *Pack) crown(rng *rand.Rand, depth int) {
	e := &p.Enemies[0]
	e.Boss = true
	e.Skills = slices.Clone(foeSkills[e.Foe])

	for p.prize == "" {
		if better, ok := betterOf(rollLoot(rng, depth)); ok {
			p.prize = better
		}
	}
}

// StatsOn returns how tough e is, met on level depth.
func (e *Enemy) StatsOn(depth int) (hp, atk int) {
	f, _ := FoeByID(e.Foe)
	depth = cmp.Or(e.Depth, depth)
	hp, atk = f.StatsOn(depth)
	if e.Boss {
		hp = hp * (bossHP + bossHPStep*(depth-1)) / 100        //nolint:mnd // percent
		atk = (atk*(bossATK+bossATKStep*(depth-1)) + 99) / 100 //nolint:mnd // percent, rounded up
	}

	return hp, atk
}

// Name returns what e is called.
func (e *Enemy) Name() string {
	if e.Boss {
		return minibosses[e.Foe].name
	}
	f, _ := FoeByID(e.Foe)

	return f.Name
}

// Portrait returns the portrait of e: a miniboss wears a crown.
func (e *Enemy) Portrait() string {
	f, _ := FoeByID(e.Foe)
	if e.Boss {
		return f.Portrait + crowned
	}

	return f.Portrait
}

// Unit returns e, met on level depth, as a unit of the arena in slot.
func (e *Enemy) Unit(slot, depth int) party.Unit {
	f, _ := FoeByID(e.Foe)
	u := f.Unit(slot, depth)
	u.HP, u.ATK = e.StatsOn(depth)
	u.Name, u.Portrait = e.Name(), e.Portrait()
	if e.Boss {
		u.Description = minibosses[e.Foe].about
	}

	return u
}
