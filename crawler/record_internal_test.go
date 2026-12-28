package crawler

import "testing"

// ticks calls Tick n times, or until something happens, and returns what did.
func ticks(r *Run, n int) Event {
	for range n {
		if e := r.Tick(); e != EventNone {
			return e
		}
	}

	return EventNone
}

func TestOnlyWhatThePlayerDoesIsWrittenDown(t *testing.T) {
	r := NewRun(1, 2)
	r.JumpToStairs() // the level is not cleared, but they tried
	ticks(r, 3)
	r.WalkToStairs() // not found yet
	r.Stop()
	ticks(r, 4)

	j := r.Journal()
	want := []Command{{Do: DoJumpToStairs}, {Tick: 3, Do: DoWalkToStairs}, {Tick: 3, Do: DoStop}}
	if len(j.Commands) != len(want) || j.Ticks != 7 || !j.Whole {
		t.Fatalf("%+v", j)
	}
	for i, c := range j.Commands {
		if c.Tick != want[i].Tick || c.Do != want[i].Do {
			t.Errorf("command %d is %+v, want %+v", i, c, want[i])
		}
	}
}

func TestAJournalOfAnOldSaveIsNotWhole(t *testing.T) {
	r := NewRun(1, 1)
	r.Resume(nil)
	if j := r.Journal(); j.Whole || len(j.Commands) != 1 || j.Commands[0].Do != DoLoad {
		t.Errorf("%+v", j)
	}
}
