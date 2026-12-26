package crawler

import (
	"testing"

	"github.com/goplease-game/client/ds"
)

// The wind blows into a way near the party it has not gone, while the party stands.
func TestWindBlowsWhereThePartyHasNotBeen(t *testing.T) {
	s, end := leadScreen()
	open := s.run.Unexplored()
	if len(open) != 1 {
		t.Fatalf("%v are open", open)
	}
	idle := 0.0
	blow := func(secs float64) {
		for range int(secs * 10) {
			s.wind.update(s.run, s.partyCells(), idle, 0.1)
		}
	}
	blow(windDelay * 3)
	if s.wind.force != 0 {
		t.Fatal("it blows though the party has just seen something new")
	}
	idle = openAfter
	s.wind.still = 0
	blow(windDelay / 2)
	if s.wind.force != 0 {
		t.Fatal("it blows at once")
	}
	blow(windDelay + windRise)
	if s.wind.force != 1 || len(s.wind.ways) != 1 {
		t.Fatalf("it blows %d ways with force %.1f", len(s.wind.ways), s.wind.force)
	}
	line := s.wind.ways[0]
	x, y := world(float64(open[0].Q), float64(open[0].R))
	if line[len(line)-1] != [2]float64{x, y} {
		t.Fatalf("it blows to %v, not to %v", line[len(line)-1], open[0])
	}

	s.run.WalkTo(open[0])
	blow(windRise + 0.2)
	if s.wind.force != 0 || s.wind.ways != nil {
		t.Fatal("it blows on as the party walks")
	}

	for c := range s.run.Level.Floor { // nothing is left to find
		if !s.run.Seen(c) {
			delete(s.run.Level.Floor, c)
		}
	}
	s.run.Stop()
	for s.run.Walking() {
		s.run.Tick()
	}
	blow(windDelay + windRise)
	if len(s.wind.ways) != 0 {
		t.Fatalf("it blows to nowhere, %v", ds.HexCoord(end))
	}
}
