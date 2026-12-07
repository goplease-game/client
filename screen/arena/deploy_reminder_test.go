package arena

import (
	"image"
	"math"
	"testing"
)

func TestDeployReminderLevel(t *testing.T) {
	const eps = 1e-9

	for _, ticks := range []int{0, 1, deployReminderDelay - 1} {
		if level := deployReminderLevel(ticks); level != 0 {
			t.Errorf("deployReminderLevel(%d) = %v before the first delay, want 0", ticks, level)
		}
	}

	// Several rounds: each one blinks deployReminderBlinks times, every blink
	// starting from the normal background and peaking halfway, then rests
	// for deployReminderRepeat.
	for round := range 3 {
		start := deployReminderDelay + round*deployReminderCycle
		for blink := range deployReminderBlinks {
			b := start + blink*deployReminderBlinkTicks
			if level := deployReminderLevel(b); math.Abs(level) > eps {
				t.Errorf("round %d blink %d: level at start = %v, want 0", round, blink, level)
			}
			if level := deployReminderLevel(b + deployReminderBlinkTicks/2); math.Abs(level-1) > eps {
				t.Errorf("round %d blink %d: level at peak = %v, want 1", round, blink, level)
			}
		}
		for ticks := start + deployReminderBlinkDuration; ticks < start+deployReminderCycle; ticks++ {
			if level := deployReminderLevel(ticks); level != 0 {
				t.Fatalf("round %d: deployReminderLevel(%d) = %v during the pause, want 0", round, ticks, level)
			}
		}
	}

	for ticks := range deployReminderDelay + 5*deployReminderCycle {
		if level := deployReminderLevel(ticks); level < 0 || level > 1 {
			t.Fatalf("deployReminderLevel(%d) = %v, outside [0, 1]", ticks, level)
		}
	}
}

func TestInputActivity(t *testing.T) {
	var a inputActivity

	if a.seen(image.Pt(10, 10), false) {
		t.Error("first tick: the starting cursor position counted as input")
	}
	if a.seen(image.Pt(10, 10), false) {
		t.Error("cursor still: counted as input")
	}
	if !a.seen(image.Pt(11, 10), false) {
		t.Error("cursor moved: not counted as input")
	}
	if a.seen(image.Pt(11, 10), false) {
		t.Error("cursor still after a move: counted as input")
	}
	if !a.seen(image.Pt(11, 10), true) {
		t.Error("key or button pressed: not counted as input")
	}
}
