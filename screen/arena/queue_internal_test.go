package arena

import (
	"fmt"
	"strconv"
	"testing"

	"github.com/goplease-game/client/ds"
)

// queueOf returns n units u0..u(n-1).
func queueOf(n int) []*ds.Unit {
	q := make([]*ds.Unit, n)
	for i := range q {
		q[i] = &ds.Unit{ID: fmt.Sprintf("u%d", i)}
	}
	return q
}

// A long queue shows queueMaxCards cards, centred on the active unit where
// the ends of the queue allow.
func TestQueueWindowCentresActive(t *testing.T) {
	for _, tc := range []struct {
		active   int
		from, to int
	}{
		{active: 3, from: 0, to: 12},
		{active: 10, from: 4, to: 16},
		{active: 18, from: 8, to: 20},
	} {
		t.Run(strconv.Itoa(tc.active), func(t *testing.T) {
			q := queueOf(20)
			s := &Screen{unitsQueue: q, activeUnitID: q[tc.active].ID, screenW: 2000}

			from, to := s.queueWindow()
			if from != tc.from || to != tc.to {
				t.Errorf("window [%d, %d), want [%d, %d)", from, to, tc.from, tc.to)
			}
		})
	}
}

// The player's scrolling stays until the next unit's turn, which centres
// the window again.
func TestQueueWindowScroll(t *testing.T) {
	q := queueOf(20)
	s := &Screen{unitsQueue: q, activeUnitID: q[10].ID, screenW: 2000}
	s.queueWindow() // [4, 16)

	s.queueOffset += 3
	if from, _ := s.queueWindow(); from != 7 {
		t.Fatalf("scrolled to %d, want 7", from)
	}
	s.queueOffset += 5
	if from, to := s.queueWindow(); from != 8 || to != 20 {
		t.Fatalf("scrolled past the end: [%d, %d), want [8, 20)", from, to)
	}

	s.activeUnitID = q[2].ID
	if from, _ := s.queueWindow(); from != 0 {
		t.Errorf("the next turn left the window at %d, want 0", from)
	}
}

// A short queue shows whole, and a narrow screen shows fewer cards.
func TestQueueWindowSize(t *testing.T) {
	s := &Screen{unitsQueue: queueOf(12), screenW: 2000}
	if from, to := s.queueWindow(); from != 0 || to != 12 {
		t.Errorf("12 units: window [%d, %d), want them all", from, to)
	}

	s = &Screen{unitsQueue: queueOf(20), screenW: 700}
	if got := s.queueCapacity(); got >= queueMaxCards || got < 1 {
		t.Errorf("700 px wide: %d cards, want fewer than %d", got, queueMaxCards)
	}
}
