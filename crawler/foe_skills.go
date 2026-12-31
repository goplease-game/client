package crawler

import (
	"math/rand/v2"
	"slices"

	"github.com/goplease-game/game-server/ability"
)

const (
	// skillStream picks the random numbers the foes' skills are given by, apart from all else.
	skillStream = 0x5C11
	// moreSkill is the chance in a hundred that a foe with a skill has another too, for each
	// level down from the first.
	moreSkill = 6
	// foeSkillStep is how many levels down the foes' skills are one level better.
	foeSkillStep = 2
)

// beasts are the foes who bite; the others strike, and those who shoot do as ever.
var beasts = map[FoeID]bool{
	FoeBee: true, FoeMaskedSpider: true, FoeMite: true, FoeRat: true, FoeSnake: true, FoeSpider: true,
	FoeWerewolf: true, FoeBat: true, FoeHydra: true,
	FoeHorse: true, FoeDonkey: true, FoeGoat: true, FoeDuck: true,
}

// foeSkills are the skills each kind of foe may have, besides its basic attack.
var foeSkills = map[FoeID][]ability.ID{
	FoeBee:          {ability.AdventureVenomousBite, ability.AdventureOpportunity},
	FoeMaskedSpider: {ability.AdventureVenomousBite, ability.AdventureShadowStep},
	FoeMite:         {ability.AdventureFortify, ability.AdventureProvoke},
	FoeRat:          {ability.AdventureGangUp, ability.AdventureFrenzy, ability.AdventureOpportunity},
	FoeSnake:        {ability.AdventureVenomousBite, ability.AdventureDisrupt},
	FoeSpider:       {ability.AdventureVenomousBite, ability.AdventureGrapplingHook},
	FoeWasp:         {ability.AdventureHamstringShot, ability.AdventureSteadyAim, ability.AdventureHuntersMark},

	FoeBully:    {ability.AdventurePowerPush, ability.AdventureProvoke},
	FoeGooey:    {ability.AdventureProvoke, ability.AdventureBottomlessVial},
	FoeHaunting: {ability.AdventureCorpseExplosion, ability.AdventureDisrupt, ability.AdventurePurge},
	FoeWerewolf: {ability.AdventureFrenzy, ability.AdventureBattleCry},

	FoeBat:       {ability.AdventureShadowStep, ability.AdventureExecutioner},
	FoeSasquatch: {ability.AdventurePowerPush, ability.AdventureBattleCry},

	FoeDragon:    {ability.AdventureFireball, ability.AdventureCoverFire},
	FoeGargoyle:  {ability.AdventureFortify, ability.AdventureBodyguard},
	FoeHydra:     {ability.AdventureIdolihuSpin, ability.AdventureUndyingWill, ability.AdventureFrenzy},
	FoeIceGolem:  {ability.AdventureDisrupt, ability.AdventureFortify},
	FoeImp:       {ability.AdventureHeal, ability.AdventureHuntersMark},
	FoeRockGolem: {ability.AdventurePowerPush, ability.AdventureProvoke},
	FoeSpectre:   {ability.AdventureCorpseExplosion, ability.AdventurePurge, ability.AdventureDisrupt},

	FoeChok:   {ability.AdventureShadowStep},
	FoeChuk:   {ability.AdventureFrenzy, ability.AdventurePowerPush},
	FoeFarmer: {ability.AdventureBattleCry},
	FoeHorse:  {ability.AdventurePowerPush},
	FoeDonkey: {ability.AdventureProvoke},
	FoeGoat:   {ability.AdventurePowerPush},
	FoeDuck:   {ability.AdventureDisrupt},
}

// supportSkills are what those who may come to help a pack do for it, see foesTogether.
// There are two kinds of them in each tier at least.
var supportSkills = map[FoeID][]ability.ID{
	FoeBee:          {ability.AdventureBottomlessVial, ability.AdventureHaste},
	FoeMaskedSpider: {ability.AdventureHeal, ability.AdventurePurify},

	FoeGooey:    {ability.AdventureBottomlessVial, ability.AdventureFortify},
	FoeHaunting: {ability.AdventureHeal, ability.AdventureHuntersMark},

	FoeBat:       {ability.AdventureHaste, ability.AdventureBattleCry},
	FoeSasquatch: {ability.AdventureFortify, ability.AdventureHeal},

	FoeGargoyle: {ability.AdventureFortify, ability.AdventureBodyguard},
	FoeImp:      {ability.AdventureHeal, ability.AdventureHuntersMark},
	FoeSpectre:  {ability.AdventureHeal, ability.AdventurePurify},
}

// giveSkills gives the foes of p, on level l, their skills: to one of them on the first
// level, the one who helps the others if there is one, to more of them deeper down, and to all on MaxDepth, where many have two. The same
// pack of the same adventure always gets the same.
func (p *Pack) giveSkills(seed int64, l *Level) {
	const roomBits = 48
	rng := rand.New(rand.NewPCG(uint64(seed)^uint64(p.source()+1<<8)<<roomBits, l.stream(skillStream))) //nolint:gosec // a game's foes, not a secret
	depth := min(l.Depth, MaxDepth)
	// What is left of the division is the chance that one more has a skill.
	n, left := (len(p.Enemies)-1)*(depth-1)/(MaxDepth-1), (len(p.Enemies)-1)*(depth-1)%(MaxDepth-1)
	if n++; rng.IntN(MaxDepth-1) < left {
		n++
	}
	order := rng.Perm(len(p.Enemies))
	slices.SortStableFunc(order, func(a, b int) int { // who helps goes first
		switch {
		case p.Enemies[a].Support == p.Enemies[b].Support:
			return 0
		case p.Enemies[a].Support:
			return -1
		}

		return 1
	})
	for i, at := range order {
		e := &p.Enemies[at]
		e.Skills = nil
		if i >= n {
			continue
		}
		many := 1
		if rng.IntN(100) < moreSkill*(depth-1) { //nolint:mnd // percent
			many++
		}
		can := foeSkills[e.Foe]
		if e.Support {
			can = supportSkills[e.Foe]
		}
		for _, j := range rng.Perm(len(can))[:min(many, len(can))] {
			e.Skills = append(e.Skills, can[j])
		}
	}
}

// basicAttack returns what the foe hits with.
func (f *Foe) basicAttack() ability.ID {
	switch {
	case f.Ranged:
		return ability.BasicRangeAttack
	case beasts[f.ID]:
		return ability.AdventureBite
	}

	return ability.BasicMeleeAttack
}

// Abilities returns what the foe can do in a battle on level depth, its basic attack first:
// its skills are the better the deeper it is, or is as tough as one from.
func (e *Enemy) Abilities(depth int) []ability.ID {
	f, _ := FoeByID(e.Foe)
	if e.Depth > 0 {
		depth = e.Depth
	}
	level := 1 + (depth-1)/foeSkillStep
	switch {
	case e.Boss:
		level += bossSkillUp
	case e.Last():
		level += lastSkillUp
	}
	ids := make([]ability.ID, 1, 1+len(e.Skills))
	ids[0] = f.basicAttack()
	for _, id := range e.Skills {
		ids = append(ids, ability.AtLevel(id, level))
	}

	return ids
}
