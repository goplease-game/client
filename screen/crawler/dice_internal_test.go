package crawler

import (
	"testing"

	dungeon "github.com/goplease-game/client/crawler"
)

// The dice tumble for a couple of seconds, then show what was thrown, and
// only then how it ended. The table stays as tall, so the window does not jump.
func TestDiceTumbleThenRest(t *testing.T) {
	table := column(gearGap)
	ended := 0
	th := newThrow(table, dungeon.Throw{Ours: [2]int{6, 5}, Theirs: [2]int{1, 2}}, 100, func() { ended++ })
	faces := map[int]bool{}
	ticks := 0
	for ; !th.update(tick); ticks++ {
		faces[th.dice[0].shown] = true
		if ended != 0 || len(table.Children()) != 1 {
			t.Fatal("the outcome is given away while the dice tumble")
		}
		if ticks > 60*10 {
			t.Fatal("the dice never rest")
		}
	}
	if secs := float64(ticks) * tick; secs < 1.5 || secs > 2.5 {
		t.Errorf("the dice tumble for %.1f s", secs)
	}
	if len(faces) < 4 {
		t.Errorf("the first die shows only %d faces on its way", len(faces))
	}
	for i, want := range []int{6, 5, 1, 2} {
		if th.dice[i].shown != want {
			t.Errorf("die %d shows %d, want %d", i, th.dice[i].shown, want)
		}
	}
	if ended != 1 || len(table.Children()) != 2 {
		t.Error("the outcome is not shown")
	}
	if w, h := table.PreferredSize(); w > talkWidth || h > throwHeight {
		t.Errorf("the dice take %d by %d", w, h)
	}
}
