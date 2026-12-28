package crawler

import (
	"cmp"
	"image"
	"math"
	"slices"

	"github.com/ebitenui/ebitenui/input"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"github.com/goplease-game/client/ds"
)

// minimapReach is how many pixels of the mini-map from the cursor the party is sent at most:
// a cell there is too small to be hit exactly.
const minimapReach = 10

// handleMap sends the party where the player clicks on the mini-map, and shows the way there
// while the cursor is over it. A right click stops the party, as on the level.
func (s *Screen) handleMap(p image.Point) {
	goal, ok := s.goalOnMap(p)
	if party := s.partyCells(); !ok {
		s.hoverPath, s.pathFrom = nil, nil
	} else if goal != s.hover || !slices.Equal(party, s.pathFrom) || s.run.Walking() {
		s.hover, s.pathFrom = goal, party
		s.hoverPath = s.run.PlanPath(goal)
	}
	if ok {
		input.SetCursorShape(input.CURSOR_POINTER)
	}

	switch {
	case inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonRight):
		s.run.Stop()
	case inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft):
		s.clickMap(goal, ok)
	}
}

// clickMap sends the party to goal, if there is one. The button held on does not lead it from
// there when the cursor leaves the mini-map.
func (s *Screen) clickMap(goal ds.HexCoord, ok bool) {
	s.beginLead(goal)
	s.lead.off = true
	if ok {
		s.send(goal, true)
	}
}

// goalOnMap returns where the party goes by a click at p on the screen, over the mini-map: to
// the cell drawn nearest to it that it knows the way to. Down the stairs it is not taken
// by a click so rough, only up to them. ok is false if there is no such cell near.
func (s *Screen) goalOnMap(p image.Point) (goal ds.HexCoord, ok bool) {
	m := &s.mini
	r := m.rect(s.w, s.h)
	away := func(c ds.HexCoord) float64 {
		x, y := m.toMap(world(float64(c.Q), float64(c.R)))
		return math.Hypot(float64(p.X-r.Min.X)-x, float64(p.Y-r.Min.Y)-y)
	}
	var near []ds.HexCoord
	for c := range m.found {
		if m.onMap(c) && away(c) <= minimapReach && s.run.CanWalkTo(c) && !s.run.Level.IsStairs(c) {
			near = append(near, c)
		}
	}
	slices.SortFunc(near, func(a, b ds.HexCoord) int {
		return cmp.Or(cmp.Compare(away(a), away(b)), a.R-b.R, a.Q-b.Q)
	})
	party := s.partyCells()
	for _, c := range near {
		if slices.Contains(party, c) || len(s.run.PlanPath(c)) > 0 {
			return c, true
		}
	}

	return ds.HexCoord{}, false
}
