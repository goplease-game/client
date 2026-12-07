package arena_test

import (
	"image"
	"math"
	"testing"

	"github.com/goplease-game/client/screen/arena"
)

func TestDeployReminderLevel(t *testing.T) {
	const eps = 1e-9

	for _, ticks := range []int{0, 1, arena.DeployReminderDelay - 1} {
		if level := arena.DeployReminderLevel(ticks); level != 0 {
			t.Errorf("arena.DeployReminderLevel(%d) = %v before the first delay, want 0", ticks, level)
		}
	}

	// Several rounds: each one blinks arena.DeployReminderBlinks times, every blink
	// starting from the normal background and peaking halfway, then rests
	// for arena.DeployReminderRepeat.
	for round := range 3 {
		start := arena.DeployReminderDelay + round*arena.DeployReminderCycle
		for blink := range arena.DeployReminderBlinks {
			b := start + blink*arena.DeployReminderBlinkTicks
			if level := arena.DeployReminderLevel(b); math.Abs(level) > eps {
				t.Errorf("round %d blink %d: level at start = %v, want 0", round, blink, level)
			}
			if level := arena.DeployReminderLevel(b + arena.DeployReminderBlinkTicks/2); math.Abs(level-1) > eps {
				t.Errorf("round %d blink %d: level at peak = %v, want 1", round, blink, level)
			}
		}
		for ticks := start + arena.DeployReminderBlinkDuration; ticks < start+arena.DeployReminderCycle; ticks++ {
			if level := arena.DeployReminderLevel(ticks); level != 0 {
				t.Fatalf("round %d: arena.DeployReminderLevel(%d) = %v during the pause, want 0", round, ticks, level)
			}
		}
	}

	for ticks := range arena.DeployReminderDelay + 5*arena.DeployReminderCycle {
		if level := arena.DeployReminderLevel(ticks); level < 0 || level > 1 {
			t.Fatalf("arena.DeployReminderLevel(%d) = %v, outside [0, 1]", ticks, level)
		}
	}
}

func TestInputActivity(t *testing.T) {
	seen := arena.NewInputActivity()

	if seen(image.Pt(10, 10), false) {
		t.Error("first tick: the starting cursor position counted as input")
	}
	if seen(image.Pt(10, 10), false) {
		t.Error("cursor still: counted as input")
	}
	if !seen(image.Pt(11, 10), false) {
		t.Error("cursor moved: not counted as input")
	}
	if seen(image.Pt(11, 10), false) {
		t.Error("cursor still after a move: counted as input")
	}
	if !seen(image.Pt(11, 10), true) {
		t.Error("key or button pressed: not counted as input")
	}
}
