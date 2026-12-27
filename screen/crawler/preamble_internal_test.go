package crawler

import (
	"regexp"
	"strings"
	"testing"
)

// Every adventure begins with the preamble, shown once; one gone on with has none.
func TestAdventureBeginsWithThePreamble(t *testing.T) {
	var k saver
	s := NewScreen([]Hero{adventurer("Bas", 0)}, nil, fixedSeed)
	k.on(s)
	for range 2 {
		_, err := s.Update(nil)
		if err != nil || s.menu == nil || !s.paused {
			t.Fatalf("there is no preamble: %v", err)
		}
		s.resume()
		_, err = s.Update(nil)
		if err != nil || s.menu != nil {
			t.Fatalf("it is there again: %v", err)
		}
		s.NewAdventure()
	}

	s.save()
	got, err := LoadScreen(k.data, fixedSeed)
	if err != nil {
		t.Fatal(err)
	}
	_, err = got.Update(nil)
	if err != nil || got.menu != nil {
		t.Errorf("an adventure loaded begins anew: %v", err)
	}
}

func TestPreambleGivesNothingAway(t *testing.T) {
	if word := regexp.MustCompile(`(?i)king|debt|pa(y|id)|gold|note|boss|list`).FindString(strings.Join(preamble, " ")); word != "" {
		t.Errorf("it tells of %q", word)
	}
}
