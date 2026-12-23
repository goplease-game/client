package crawler

import (
	"container/heap"
	"math"

	"github.com/goplease-game/client/ds"
	"github.com/goplease-game/client/grid"
)

// FindPath returns the shortest walk between two cells over those walkable
// allows: the cells to step on, without from and with to; nil if there is
// none, or from is to.
func FindPath(from, to ds.HexCoord, walkable func(ds.HexCoord) bool) []ds.HexCoord {
	if from == to || !walkable(to) {
		return nil
	}

	came := map[ds.HexCoord]ds.HexCoord{}
	cost := map[ds.HexCoord]int{from: 0}
	open := &pathQueue{{coord: from, priority: grid.Distance(from, to)}}
	for open.Len() > 0 {
		cur := heap.Pop(open).(pathItem).coord //nolint:forcetypeassert // the queue holds only pathItem
		if cur == to {
			break
		}
		for _, n := range cur.Neighbors() {
			if !walkable(n) {
				continue
			}
			c := cost[cur] + 1
			if old, seen := cost[n]; seen && old <= c {
				continue
			}
			cost[n] = c
			came[n] = cur
			heap.Push(open, pathItem{coord: n, priority: c + grid.Distance(n, to)})
		}
	}

	if _, ok := came[to]; !ok {
		return nil
	}

	path := make([]ds.HexCoord, cost[to])
	for c, i := to, cost[to]-1; i >= 0; c, i = came[c], i-1 {
		path[i] = c
	}

	return path
}

// Line returns the cells a straight line from a to b crosses, a and b
// included. nudge shifts the line a hair to one side, which decides the
// cells it runs exactly between two of: pass 1 or -1.
func Line(a, b ds.HexCoord, nudge float64) []ds.HexCoord {
	n := grid.Distance(a, b)
	if n == 0 {
		return []ds.HexCoord{a}
	}

	// R is shifted twice as far as Q: shifted alike, a line along q = r would
	// only slide along itself.
	const eps = 1e-6
	aq, ar := float64(a.Q)+eps*nudge, float64(a.R)+2*eps*nudge
	bq, br := float64(b.Q)+eps*nudge, float64(b.R)+2*eps*nudge

	cells := make([]ds.HexCoord, 0, n+1)
	for i := range n + 1 {
		t := float64(i) / float64(n)
		cells = append(cells, RoundHex(aq+(bq-aq)*t, ar+(br-ar)*t))
	}

	return cells
}

// RoundHex returns the cell fractional axial coordinates fall in.
func RoundHex(q, r float64) ds.HexCoord {
	s := -q - r
	rq, rr, rs := math.Round(q), math.Round(r), math.Round(s)
	dq, dr, ds2 := math.Abs(rq-q), math.Abs(rr-r), math.Abs(rs-s)

	switch {
	case dq > dr && dq > ds2:
		rq = -rr - rs
	case dr > ds2:
		rr = -rq - rs
	}

	return ds.HexCoord{Q: int(rq), R: int(rr)}
}

type pathItem struct {
	coord    ds.HexCoord
	priority int
}

// pathQueue is a min-heap of pathItem by priority.
type pathQueue []pathItem

func (q *pathQueue) Len() int           { return len(*q) }
func (q *pathQueue) Less(i, j int) bool { return (*q)[i].priority < (*q)[j].priority }
func (q *pathQueue) Swap(i, j int)      { (*q)[i], (*q)[j] = (*q)[j], (*q)[i] }
func (q *pathQueue) Push(x any)         { *q = append(*q, x.(pathItem)) } //nolint:forcetypeassert // heap pushes what we give it
func (q *pathQueue) Pop() any {
	old := *q
	it := old[len(old)-1]
	*q = old[:len(old)-1]

	return it
}
