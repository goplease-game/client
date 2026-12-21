package crawler

import (
	"math"
	"testing"

	dungeon "github.com/goplease-game/client/crawler"
	"github.com/goplease-game/client/ds"
	"github.com/goplease-game/client/grid"
)

const tick = 1.0 / 60

func levelCells(l *dungeon.Level) []ds.HexCoord {
	cells := l.Walls()
	for c := range l.Floor {
		cells = append(cells, c)
	}

	return cells
}

// furthestInSight returns the floor cell in sight of the hero furthest
// from them that they can walk to over what they have seen: one seen
// through a gap may only be reached round a wall, through the fog.
func furthestInSight(run *dungeon.Run, cells []ds.HexCoord) ds.HexCoord {
	start := run.Hero(0)
	dest := start
	for _, c := range cells {
		if run.CanWalkTo(c) && grid.Distance(c, start) > grid.Distance(dest, start) &&
			len(run.PlanPath(c)) > 0 {
			dest = c
		}
	}

	return dest
}

// settle runs v until everything has eased to where it goes.
func settle(v *reveal, run *dungeon.Run) {
	for range 300 {
		v.update(run, tick)
	}
}

func TestRevealFadesIn(t *testing.T) {
	run := dungeon.NewRun(3, dungeon.PartySize)
	cells := levelCells(run.Level)
	var v reveal

	v.update(run, 0)
	start := run.Hero(0)
	if a := v.alpha(start); a != 0 {
		t.Fatalf("the hero's cell starts at %v, want 0", a)
	}

	// A cell further away waits its turn in the wave.
	var far ds.HexCoord
	for _, c := range cells {
		if run.Seen(c) && grid.Distance(c, start) > grid.Distance(far, start) {
			far = c
		}
	}
	v.update(run, revealTime/2)
	if near, f := v.alpha(start), v.alpha(far); near <= 0 || near >= 1 || f >= near {
		t.Fatalf("half way: hero's cell %v, far cell %v", near, f)
	}

	settle(&v, run)
	for _, c := range cells {
		want := 0.0
		if run.Seen(c) {
			want = 1
		}
		if a := v.alpha(c); a != want {
			t.Fatalf("%v at %v, want %v", c, a, want)
		}
	}
}

func TestRevealDimsSmoothly(t *testing.T) {
	run := dungeon.NewRun(1, dungeon.PartySize)
	cells := levelCells(run.Level)
	var v reveal
	settle(&v, run)

	before := map[ds.HexCoord]bool{}
	for _, c := range cells {
		before[c] = run.Visible(c)
	}
	if !run.WalkTo(furthestInSight(run, cells)) {
		t.Fatal("cannot walk")
	}

	// The light changes a little each tick of the walk, never in a jump.
	prev := map[ds.HexCoord]float64{}
	for _, c := range cells {
		prev[c] = v.lightness(c)
	}
	maxJump := tick / lightSmooth // as far as easing goes in a tick, at most
	for run.Walking() {
		run.Update(tick)
		v.update(run, tick)
		for _, c := range cells {
			l := v.lightness(c)
			if v.alpha(c) == 1 && math.Abs(l-prev[c]) > maxJump+lightSettle {
				t.Fatalf("%v jumped from %v to %v in a tick", c, prev[c], l)
			}
			prev[c] = l
		}
	}

	var lost []ds.HexCoord
	for _, c := range cells {
		if before[c] && !run.Visible(c) {
			lost = append(lost, c)
		}
	}
	if len(lost) == 0 {
		t.Fatal("the hero lost sight of nothing: pick another walk")
	}

	settle(&v, run)
	for _, c := range cells {
		want := lit(run.Visible(c))
		if l := v.lightness(c); l != want {
			t.Fatalf("%v settled at %v, want %v", c, l, want)
		}
	}
}

func TestRevealAheadOfStep(t *testing.T) {
	run := dungeon.NewRun(3, dungeon.PartySize)
	cells := levelCells(run.Level)
	var v reveal
	settle(&v, run)

	run.WalkTo(furthestInSight(run, cells))
	run.Update(tick)
	v.update(run, tick)

	// Everything the hero will see from the cell they step to is fading in
	// already, before they get there.
	next, _, ok := run.NextStep(0)
	if !ok {
		t.Fatal("the hero is not walking")
	}
	for c := range dungeon.Visible(run.Level, next, dungeon.SightRadius) {
		if !v.shown[c] {
			t.Fatalf("%v, in sight of the next cell, is still in the fog", c)
		}
	}
}
