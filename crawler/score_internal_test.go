package crawler

import "testing"

func TestScore(t *testing.T) {
	a := Tally{
		Passed: 10, Cleared: 7, Survivors: 3, HideoutsFound: 3, DoorsOpened: 6, ChestsOpened: 28,
		Slain: map[FoeID]int{FoeRat: 200, FoeWerewolf: 50}, CoinsFound: 9245,
	}
	const want = 5000 + 2100 + 1500 + 750 + 600 + 1400 + 2500 + 924
	if got := a.Score(); got != want {
		t.Errorf("scores %d, want %d", got, want)
	}
	// What can be had without end scores nothing, nor does spending cost any.
	a.Dealt, a.Healed, a.Blocked, a.Battles, a.Escapes, a.CoinsEarned, a.CoinsSpent = 9999, 9999, 9999, 99, 99, 9999, 9999
	if got := a.Score(); got != want {
		t.Errorf("scores %d after a grind, want %d", got, want)
	}
	if (&Tally{}).Score() != 0 {
		t.Error("nothing done scores")
	}

	r := NewRun(1, 3)
	if r.Tally().Survivors != 0 {
		t.Error("the heroes are out before they are")
	}
	r.won = true
	if n := r.Tally().Survivors; n != 3 {
		t.Errorf("%d heroes made it out", n)
	}
}
