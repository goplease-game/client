package crawler

import (
	"slices"
	"strings"
	"testing"
)

func TestLevelNames(t *testing.T) {
	t.Parallel()

	names, short, jokes := map[string]bool{}, 0, 0
	prefixes, suffixes := slices.Concat(namePrefixes, jokePrefixes), slices.Concat(nameSuffixes, jokeSuffixes)
	const dungeons = 500
	for seed := range int64(dungeons) {
		places, joked := map[string]bool{}, false
		for depth := 1; depth <= MaxDepth; depth++ {
			l := &Level{Seed: seed, Depth: depth}
			name := l.Name()
			if name != l.Name() {
				t.Fatalf("a level is called %q, then something else", name)
			}
			if name[:1] != strings.ToUpper(name[:1]) {
				t.Errorf("%q begins with a small letter", name)
			}
			names[name] = true

			hasPrefix := slices.ContainsFunc(prefixes, func(p string) bool { return strings.HasPrefix(name, p+" ") })
			hasSuffix := slices.ContainsFunc(suffixes, func(s string) bool { return strings.HasSuffix(name, " "+s) })
			if !hasPrefix && !hasSuffix {
				t.Errorf("%q is a bare place", name)
			}
			if !hasPrefix || !hasSuffix {
				short++
			}
			joke := hasJoke(seed, depth)
			if joke != isJoke(name) {
				t.Errorf("%q is a joke: %v", name, joke)
			}
			if joke && joked {
				t.Errorf("seed %d: two jokes in a row", seed)
			}
			if joked = joke; joke {
				jokes++
			}
			for _, p := range namePlaces {
				if slices.Contains(strings.Fields(strings.ToLower(name)), p) {
					if places[p] {
						t.Errorf("seed %d: two levels are a %s", seed, p)
					}
					places[p] = true
				}
			}
		}
	}
	const all = dungeons * MaxDepth
	// Half the names lack a part, and of those there are but a few thousand:
	// some come twice.
	if len(names) < all*3/4 {
		t.Errorf("%d levels have only %d names", all, len(names))
	}
	if share := 100 * jokes / all; share < 10 || share > 16 {
		t.Errorf("%d%% of the names are jokes", share)
	}
	if short < all/3 || short > all*2/3 {
		t.Errorf("%d of %d names lack a part", short, all)
	}
}

// isJoke reports whether a part of name is a joke.
func isJoke(name string) bool {
	low := " " + strings.ToLower(name) + " "

	return slices.ContainsFunc(slices.Concat(jokePrefixes, jokePlaces, jokeSuffixes), func(p string) bool {
		return strings.Contains(low, " "+strings.ToLower(p)+" ")
	})
}

func TestNamePartsAreDistinct(t *testing.T) {
	for _, parts := range [][]string{
		slices.Concat(namePrefixes, jokePrefixes), slices.Concat(namePlaces, jokePlaces), slices.Concat(nameSuffixes, jokeSuffixes),
	} {
		sorted := slices.Sorted(slices.Values(parts))
		if len(slices.Compact(sorted)) != len(parts) || len(parts) < MaxDepth {
			t.Errorf("a part comes twice, or there are too few: %v", parts)
		}
	}
}
