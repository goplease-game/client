package crawler

import (
	"regexp"
	"slices"
	"testing"

	dungeon "github.com/goplease-game/client/crawler"
	"github.com/goplease-game/game-server/party"
)

// Every line the party says of itself as many has one for a hero alone, which
// does not, and none is left over from a line changed since.
func TestLinesForOneHero(t *testing.T) {
	many := regexp.MustCompile(`(?i)\b(we|us|our|ourselves)\b`)
	said := slices.Concat(inviteLines, waitLines, doubts, leaveHealthy, whispererFarewell.declined, whispererFarewell.served, answers, deepAnswers,
		[]string{healAll, nobodyHurt, teachWhom, stayBelow})
	for _, o := range offers {
		said = append(said, o.asks...)
	}
	for k, f := range farewells {
		said = slices.Concat(said, f.declined, f.served, keepers[k].lines)
	}
	for _, l := range slices.Concat(inviteLines, waitLines, doubts, answers, deepAnswers, offers[0].asks, offers[1].asks, offers[2].asks) {
		if l == "Grab your things, we are leaving" {
			continue // the two of them
		}
		if many.MatchString(l) && alone[l] == "" {
			t.Errorf("%q is said by one hero too", l)
		}
	}
	for _, f := range farewells {
		for _, l := range slices.Concat(f.declined, f.served) {
			if many.MatchString(l) && alone[l] == "" {
				t.Errorf("%q is said by one hero too", l)
			}
		}
	}
	for _, l := range slices.Concat(whispererFarewell.declined, whispererFarewell.served) {
		if many.MatchString(l) && alone[l] == "" {
			t.Errorf("%q is said by one hero too", l)
		}
	}
	for l, one := range alone {
		if !slices.Contains(said, l) {
			t.Errorf("%q is not said any more", l)
		}
		if many.MatchString(one) {
			t.Errorf("%q is not for one hero", one)
		}
	}
}

func TestInPerson(t *testing.T) {
	hero := Hero{Unit: party.Unit{Name: "Bas", HP: 20, ATK: 2, MP: 3}, Weapon: dungeon.ItemGladius}
	for heroes, want := range map[int]string{1: "Join me", 2: "Join us"} {
		s := NewScreen(slices.Repeat([]Hero{hero}, heroes), nil, func() int64 { return 1 })
		if got := s.inPerson("Join us"); got != want {
			t.Errorf("%d heroes say %q", heroes, got)
		}
		if got := s.inPerson("Wait here"); got != "Wait here" {
			t.Errorf("%d heroes say %q", heroes, got)
		}
	}
}
