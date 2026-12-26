package crawler

import (
	"image"
	"testing"

	"github.com/goplease-game/client/ds"
	"github.com/goplease-game/client/grid"
)

func TestTheMinimapSendsTheParty(t *testing.T) {
	s, end := leadScreen()
	s.Resize(1000, 750)
	s.enterLevel()
	s.updateFog(1)
	s.mini.update(s.run, s.partyCells(), s.cells, &s.reveal, 0)
	on := func(c ds.HexCoord) image.Point {
		x, y := s.mini.toMap(world(float64(c.Q), float64(c.R)))
		return s.mini.rect(s.w, s.h).Min.Add(image.Pt(int(x), int(y)))
	}

	start := s.run.Hero(0)
	far := start
	for c := range s.run.Level.Floor {
		if s.run.CanWalkTo(c) && grid.Distance(c, start) > grid.Distance(far, start) {
			far = c
		}
	}
	goal, ok := s.goalOnMap(on(far))
	if !ok || goal != far {
		t.Fatalf("a click on %v is for %v, %v", far, goal, ok)
	}
	// By a miss of a few pixels it is still a cell close by.
	if goal, ok := s.goalOnMap(on(far).Add(image.Pt(0, minimapReach-3))); !ok || grid.Distance(goal, far) > 2 {
		t.Errorf("a miss of %v is for %v, %v", far, goal, ok)
	}
	// What is in the dark is not told of.
	if goal, ok := s.goalOnMap(on(end)); ok && !s.run.Seen(goal) {
		t.Errorf("a click in the dark is for %v", goal)
	}
	if goal, ok := s.goalOnMap(on(far).Add(image.Pt(0, 60))); ok {
		t.Errorf("a click on nothing is for %v", goal)
	}

	s.clickMap(goal, true)
	if !s.run.Walking() {
		t.Fatal("the party does not set out")
	}
	// Dragged off the mini-map, the cursor does not turn it back.
	s.leadOn(start, image.Point{}, leadDelay)
	for s.run.Walking() {
		s.run.Tick()
	}
	if got := s.run.Hero(0); got != far {
		t.Errorf("the hero is on %v, want %v", got, far)
	}

	// The stairs are only gone up to.
	s, _ = leadScreen()
	s.Resize(1000, 750)
	s.enterLevel()
	s.run.Level.Exit = far
	s.updateFog(1)
	s.mini.update(s.run, s.partyCells(), s.cells, &s.reveal, 0)
	if goal, ok := s.goalOnMap(on(far)); !ok || goal == far || grid.Distance(goal, far) > 1 {
		t.Errorf("a click on the stairs is for %v, %v", goal, ok)
	}
}
