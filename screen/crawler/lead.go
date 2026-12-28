package crawler

import (
	"image"
	"slices"

	"github.com/goplease-game/client/ds"
)

// leadDelay is for how many ticks the button is held before the party sets out into the
// dark: a mere click there sends it nowhere.
const leadDelay = 12

// leadNudge is how many pixels the cursor has to move for the party to go on after it has
// stopped at the sight of foes. The camera settling moves the cells under it, and is no sign.
const leadNudge = 8

// lead is the party being led by the cursor with the button held down.
type lead struct {
	cell    ds.HexCoord   // the cell the cursor is over
	from    []ds.HexCoord // where the party was when it was last sent
	noticed int           // how many packs of foes it has seen
	stopped bool          // whether it has stopped at the sight of one, the cursor being at
	at      image.Point
	off     bool // the button went down elsewhere than on the level
}

// beginLead is for the button going down over cell, where the party is sent by the click.
func (s *Screen) beginLead(cell ds.HexCoord) {
	s.target = cell
	s.lead = lead{cell: cell, noticed: s.run.Noticed()}
}

// leadOn sends the party after the cursor, over cell with the button held down for so
// many ticks, at on the screen. In the dark, or over a wall, it goes as near as it can, and on as
// it sees more. When it has stopped at the sight of foes, it waits for the cursor to move.
func (s *Screen) leadOn(cell ds.HexCoord, at image.Point, ticks int) {
	if s.lead.off {
		return
	}
	known := s.run.CanWalkTo(cell)
	if !known && ticks < leadDelay {
		return
	}
	if n := s.run.Noticed(); n != s.lead.noticed {
		s.lead.noticed, s.lead.stopped, s.lead.at = n, true, at
	}
	if s.lead.stopped {
		if d := at.Sub(s.lead.at); max(d.X, -d.X, d.Y, -d.Y) < leadNudge {
			return
		}
		s.lead.stopped = false
	}
	party := s.partyCells()
	if cell == s.lead.cell && slices.Equal(party, s.lead.from) {
		return
	}
	s.lead.cell, s.lead.from = cell, party

	goal := cell
	if !known && (!s.run.Seen(cell) || !s.run.Level.IsFloor(cell)) { // not where a foe stands
		if near, ok := s.run.Toward(cell); ok {
			goal = near
		}
	}
	if goal != s.target {
		s.target = goal
		s.send(goal, false)
	}
}
