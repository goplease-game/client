package crawler

import (
	"math/rand/v2"
	"strings"
)

const (
	// nameStream picks the random numbers levels are named with, apart from
	// the level's own.
	nameStream = 0x4A3E
	// jokeStream picks the levels with a joke in their names.
	jokeStream = 0x70CE
	// Of nameParts names, one has no prefix and one no suffix; the others
	// have both.
	nameParts = 4
	// jokeChance is the chance in a hundred that one part of a level's name is a
	// joke; right after such a level there is none.
	jokeChance = 15
)

// The parts of a level's name, as "Forgotten cave of no danger": a prefix, a
// place and a suffix.
var (
	namePrefixes = []string{
		"Abandoned", "Ancient", "Bitter", "Bottomless", "Broken", "Burning", "Crooked", "Crumbling",
		"Cursed", "Damp", "Dreaming", "Drowned", "Echoing", "Endless", "Flooded", "Forbidden",
		"Forgotten", "Frozen", "Gilded", "Gloomy", "Greedy", "Grim", "Haunted", "Hidden",
		"Hollow", "Hungry", "Mossy", "Nameless", "Shattered", "Pale", "Quiet", "Restless",
		"Rusty", "Sleepless", "Silent", "Stolen", "Sunken", "Sundered", "Unfinished", "Whispering",
	}
	namePlaces = []string{
		"archive", "barracks", "burrow", "catacombs", "cave", "cellar", "chapel", "cistern",
		"corridors", "crypt", "den", "forge", "gallery", "grotto", "halls", "kitchens",
		"labyrinth", "lair", "library", "mine", "ossuary", "pit", "prison", "quarry",
		"sanctuary", "sewers", "shrine", "tomb", "treasury", "tunnels", "vault", "warren",
	}
	nameSuffixes = []string{
		"of a thousand steps", "of ashen kings", "of bones", "of broken oaths", "of cold ashes", "of doubt", "of empty chests", "of falling stones",
		"of last words", "of lost souls", "of many teeth", "of no danger", "of no return", "of old grudges", "of patient spiders", "of pale lights",
		"of quiet blades", "of shifting shadows", "of silent bells", "of small mercies", "of sorrow", "of the blind king", "of the first fire", "of the last lantern",
		"of the late cartographer", "of the missing guide", "of the red moon", "of the seven locks", "of the sleeping giant", "of the wrong turn", "of unmarked graves", "of withered crowns",
		"beneath the roots", "beyond the light", "missing from the map", "under the old well", "where nobody waits", "where the wind stops", "without an echo", "without a door",
	}
)

// The parts that are jokes and nods: they stay funny as long as they are rare,
// see jokeChance.
var (
	jokePrefixes = []string{
		"Allegedly safe", "Almost finished", "Deprecated", "Dishonored", "Early access", "Eldritch", "Family-friendly", "Freshly looted",
		"Gluten-free", "Legacy", "Moderately cursed", "Mostly harmless", "Non-Euclidean", "Not so secret", "One-star", "Pay-to-win",
		"Perfectly normal", "Procedurally generated", "Recently evicted", "Refactored", "Schrödinger's", "Self-proclaimed", "Totally legal", "Undocumented",
		"Overpriced",
		"Slightly haunted",
		"Poorly lit",
		"Suspicious",
		"Grumbling",
	}
	jokePlaces = []string{
		"backrooms", "basement", "broom closet", "dungeon", "escape room", "gift shop", "server room", "waiting room",
	}
	jokeSuffixes = []string{
		"at the end of the universe", "in another castle", "of 42 answers", "of arrows to the knee", "of friendly fire", "of infinite loops", "of inconvenient stairs", "of merge conflicts",
		"of off-by-one errors", "one does not simply walk into", "of sun praisers", "of snakes, it had to be snakes", "of the chosen one's cousin", "of the dark lord's laundry", "of the forgotten password", "of the holy hand grenade",
		"of the killer rabbit", "of the last save point", "of the lost sock", "of the mimic, probably", "of the obvious trap", "of the second breakfast", "of the tutorial boss", "of undefined behavior",
		"of unskippable cutscenes", "where winter is coming", "where it is dangerous to go alone", "where nobody can hear you scream", "where the cake is a lie", "where you shall not pass", "with free Wi-Fi", "with no refunds",
		"of bad advice",
		"of lost boots",
		"of questionable smells",
		"of wet socks",
		"of second thoughts",
		"of unpaid debts",
		"with a view",
	}
)

// Name returns what level l is called. The same level is always called the
// same, and no two levels of a dungeon share a part of their names.
func (l *Level) Name() string {
	if l.Rest {
		return restName
	}
	rng := rand.New(rand.NewPCG(uint64(l.Seed), nameStream)) //nolint:gosec // a name, not a secret
	n := l.Depth - 1
	part := func(of []string) string { return of[rng.Perm(len(of))[n%len(of)]] }
	prefix, place, suffix := part(namePrefixes), part(namePlaces), part(nameSuffixes)

	rng = nameRand(l.Seed, l.Depth)
	hasPrefix, hasSuffix := true, true
	switch rng.IntN(nameParts) {
	case 0:
		hasSuffix = false
	case 1:
		hasPrefix = false
	}
	if hasJoke(l.Seed, l.Depth) {
		switch pick := rng.IntN(3); { //nolint:mnd // one of the three parts
		case pick == 0 && hasPrefix:
			prefix = part(jokePrefixes)
		case pick == 1 && hasSuffix:
			suffix = part(jokeSuffixes)
		default:
			place = part(jokePlaces)
		}
	}

	if !hasPrefix {
		return strings.ToUpper(place[:1]) + place[1:] + " " + suffix
	}
	if !hasSuffix {
		return prefix + " " + place
	}

	return prefix + " " + place + " " + suffix
}

// nameRand returns the random numbers for the name of level depth.
func nameRand(seed int64, depth int) *rand.Rand {
	return rand.New(rand.NewPCG(uint64(seed), uint64(depth)<<32|nameStream)) //nolint:gosec // a name, not a secret
}

// hasJoke reports whether the name of level depth has a joke in it.
func hasJoke(seed int64, depth int) bool {
	joke := false
	for d := 1; d <= depth; d++ {
		rng := rand.New(rand.NewPCG(uint64(seed), uint64(d)<<32|jokeStream)) //nolint:gosec // a name, not a secret
		joke = !joke && rng.IntN(100) < jokeChance                           //nolint:mnd
	}

	return joke
}
