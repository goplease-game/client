package crawler

import (
	"image"
	"testing"

	dungeon "github.com/goplease-game/client/crawler"
	"github.com/goplease-game/client/ds"
	"github.com/goplease-game/client/grid"
	"github.com/goplease-game/game-server/party"
)

// leadScreen is a hero on a level of one long bent corridor, all of it in the dark but
// what is in sight.
func leadScreen() (s *Screen, end ds.HexCoord) {
	s = NewScreen([]Hero{{Unit: party.Unit{Name: "Bas", HP: 20}, Weapon: dungeon.ItemGladius}}, nil, func() int64 { return 1 })
	clearOfFoes(s.run)
	l, at := s.run.Level, s.run.Level.Start
	clear(l.Floor)
	clear(l.Rocks)
	l.Vaults, l.Hideout = nil, nil
	l.Floor[at] = true
	for _, leg := range [...]ds.HexCoord{{Q: 1}, {R: 1}, {Q: 1}} {
		for range 12 {
			at = ds.HexCoord{Q: at.Q + leg.Q, R: at.R + leg.R}
			l.Floor[at] = true
		}
	}

	return s, at
}

// With the button held over the dark the party goes on till it is there; a click there
// sends it nowhere.
func TestTheCursorLeadsIntoTheDark(t *testing.T) {
	s, end := leadScreen()
	if s.run.Seen(end) {
		t.Fatal("the end is in sight")
	}
	s.beginLead(end)
	s.leadOn(end, image.Point{}, leadDelay-1)
	if s.run.Walking() {
		t.Fatal("a click sends the party into the dark")
	}
	for tick := range 40 * dungeon.StepTicks {
		s.leadOn(end, image.Point{}, leadDelay+tick)
		s.run.Tick()
	}
	if got := s.run.Hero(0); got != end {
		t.Fatalf("the hero is on %v, %d cells from %v", got, grid.Distance(got, end), end)
	}
}

// At the sight of foes the party waits for the cursor to move.
func TestTheLeadStopsAtTheSightOfFoes(t *testing.T) {
	s, end := leadScreen()
	s.beginLead(end)
	s.lead.noticed-- // one more is seen now
	cursor := image.Pt(100, 100)
	s.leadOn(end, cursor, leadDelay)
	s.leadOn(ds.HexCoord{Q: end.Q, R: end.R - 1}, cursor, leadDelay) // the camera moves on
	if s.run.Walking() {
		t.Fatal("the party goes on by itself")
	}
	s.leadOn(end, cursor.Add(image.Pt(leadNudge, 0)), leadDelay)
	if !s.run.Walking() {
		t.Fatal("the party does not go on")
	}
}
