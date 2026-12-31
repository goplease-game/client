package crawler

import (
	"math/rand/v2"
	"reflect"
	"slices"
	"testing"

	"github.com/goplease-game/client/ds"
	"github.com/goplease-game/client/grid"
	server "github.com/goplease-game/game-server"
)

func TestGenerateLevels(t *testing.T) {
	t.Parallel()

	for seed := int64(1); seed <= 20; seed++ {
		for depth := 1; depth <= MaxDepth; depth++ {
			l := Generate(seed, depth)

			if l.Depth != depth {
				t.Fatalf("seed %d depth %d: level depth %d", seed, depth, l.Depth)
			}
			if len(l.Rooms) < 2 {
				t.Fatalf("seed %d depth %d: %d rooms", seed, depth, len(l.Rooms))
			}
			if !l.IsFloor(l.Start) || !l.IsFloor(l.Exit) {
				t.Fatalf("seed %d depth %d: start or exit is not floor", seed, depth)
			}
			if l.Start == l.Exit || l.RoomAt(l.Start) == l.RoomAt(l.Exit) {
				t.Fatalf("seed %d depth %d: start and exit in one room", seed, depth)
			}
			if !l.connected() {
				t.Fatalf("seed %d depth %d: floor is not connected", seed, depth)
			}
			if FindPath(l.Start, l.Exit, l.IsFloor) == nil {
				t.Fatalf("seed %d depth %d: no path from start to exit", seed, depth)
			}
		}
	}
}

func TestRoomsFitBattles(t *testing.T) {
	t.Parallel()

	for seed := int64(1); seed <= 20; seed++ {
		for depth := 1; depth <= MaxDepth; depth++ {
			for i, r := range Generate(seed, depth).Rooms {
				// The smallest room, 7×5 or a hall of radius 3, has 35 cells.
				if len(r.Cells) < 35 { //nolint:mnd
					t.Fatalf("seed %d depth %d: room %d has %d cells", seed, depth, i, len(r.Cells))
				}
			}
		}
	}
}

// corridorCells returns the floor of l outside its rooms and the
// passages to its vaults.
func corridorCells(l *Level) []ds.HexCoord {
	in := map[ds.HexCoord]bool{}
	for _, r := range l.Rooms {
		for _, c := range r.Cells {
			in[c] = true
		}
	}
	for _, v := range l.Vaults {
		for _, c := range v.Passage {
			in[c] = true
		}
	}
	var cells []ds.HexCoord
	for c := range l.Floor {
		if !in[c] {
			cells = append(cells, c)
		}
	}

	return cells
}

func TestCorridorsTwoWide(t *testing.T) {
	t.Parallel()

	// A cell of a two-lane corridor has at least three floor neighbors:
	// both ways along its lane and one in the other. One of a single-lane
	// choke point has two.
	narrow, total := 0, 0
	for seed := int64(1); seed <= 20; seed++ {
		for depth := 1; depth <= MaxDepth; depth++ {
			l := Generate(seed, depth)
			for _, c := range corridorCells(l) {
				floor := 0
				for _, n := range c.Neighbors() {
					if l.IsFloor(n) {
						floor++
					}
				}
				total++
				if floor <= 2 { //nolint:mnd
					narrow++
				}
			}
		}
	}
	if total == 0 {
		t.Fatal("no corridors")
	}
	if share := float64(narrow) / float64(total); share > 0.03 { //nolint:mnd
		t.Fatalf("%d of %d corridor cells (%.1f%%) are one cell wide", narrow, total, share*100) //nolint:mnd
	}
}

func TestChokePointsAreShort(t *testing.T) {
	// A one-lane corridor carved from a to b, with no rooms in the way, is
	// short enough to be a choke point; a long one never is.
	chokes := 0
	for seed := range uint64(200) {
		for _, length := range []int{chokeMaxLen, chokeMaxLen + 5} {
			l := &Level{Floor: map[ds.HexCoord]bool{}}
			rng := rand.New(rand.NewPCG(seed, 0)) //nolint:gosec // a test
			l.carveCorridor(rng, toAxial(0, 0), toAxial(length-1, 0))
			if len(l.Floor) == length {
				if length > chokeMaxLen {
					t.Fatalf("a corridor of %d cells is one wide", length)
				}
				chokes++
			}
		}
	}
	if chokes == 0 || chokes > 100 { //nolint:mnd
		t.Fatalf("%d of 200 short corridors are choke points", chokes)
	}
}

func TestGenerateDeterministic(t *testing.T) {
	a, b := Generate(42, 5), Generate(42, 5)
	if !reflect.DeepEqual(a, b) {
		t.Fatal("the same seed and depth gave two levels")
	}
	if reflect.DeepEqual(a.Floor, Generate(43, 5).Floor) {
		t.Fatal("two seeds gave one level")
	}
}

func TestGenerateGrows(t *testing.T) {
	small, big := 0, 0
	for seed := int64(1); seed <= 10; seed++ {
		small += len(Generate(seed, 1).Floor)
		big += len(Generate(seed, MaxDepth).Floor)
	}
	if big <= small {
		t.Fatalf("the last levels (%d cells) are no bigger than the first (%d)", big, small)
	}
}

func TestFindPath(t *testing.T) {
	l := Generate(7, 3)
	path := FindPath(l.Start, l.Exit, l.IsFloor)
	if path[len(path)-1] != l.Exit {
		t.Fatal("path does not end at the exit")
	}
	prev := l.Start
	for _, c := range path {
		if grid.Distance(prev, c) != 1 || !l.IsFloor(c) {
			t.Fatalf("bad step %v -> %v", prev, c)
		}
		prev = c
	}
	if want := l.distances(l.Start)[l.Exit]; len(path) != want {
		t.Fatalf("path is %d steps, shortest is %d", len(path), want)
	}

	if FindPath(l.Start, l.Start, l.IsFloor) != nil {
		t.Fatal("a path to where one stands")
	}
	if FindPath(l.Start, ds.HexCoord{Q: -100, R: -100}, l.IsFloor) != nil {
		t.Fatal("a path into the rock")
	}
}

func TestVisibleStopsAtWalls(t *testing.T) {
	l := Generate(3, 4)
	vis := Visible(l, l.Start, SightRadius)
	if !vis[l.Start] {
		t.Fatal("the hero does not see where they stand")
	}
	for c := range vis {
		if l.IsFloor(c) && grid.Distance(c, l.Start) > SightRadius {
			t.Fatalf("floor %v is beyond sight", c)
		}
		if !l.IsFloor(c) && !l.IsWall(c) {
			t.Fatalf("%v is rock", c)
		}
	}
	if vis[l.Exit] && grid.Distance(l.Start, l.Exit) > SightRadius {
		t.Fatal("the exit is seen from too far")
	}
}

func TestVisibleCorridorWalls(t *testing.T) {
	// A straight corridor along a row, the hero at its east end.
	l := &Level{Floor: map[ds.HexCoord]bool{}}
	for q := -10; q <= 0; q++ {
		l.Floor[ds.HexCoord{Q: q, R: 0}] = true
	}
	vis := Visible(l, ds.HexCoord{}, SightRadius)
	for q := -SightRadius; q <= 0; q++ {
		if !vis[ds.HexCoord{Q: q, R: 0}] {
			t.Fatalf("corridor cell %d is not seen", q)
		}
		if !vis[ds.HexCoord{Q: q, R: -1}] || !vis[ds.HexCoord{Q: q - 1, R: 1}] {
			t.Fatalf("the walls beside corridor cell %d are not seen", q)
		}
	}
	if vis[ds.HexCoord{Q: -SightRadius - 1, R: 0}] {
		t.Fatal("corridor beyond sight is seen")
	}
}

func TestVisibleBehindWall(t *testing.T) {
	// Two rooms side by side, a wall between them with no door.
	l := &Level{Floor: map[ds.HexCoord]bool{}}
	for q := -4; q <= 4; q++ {
		if q != 0 {
			for r := -1; r <= 1; r++ {
				l.Floor[ds.HexCoord{Q: q, R: r}] = true
			}
		}
	}
	vis := Visible(l, ds.HexCoord{Q: -2, R: 0}, SightRadius)
	if vis[ds.HexCoord{Q: 2, R: 0}] {
		t.Fatal("the hero sees through the wall")
	}
}

// walkToExit walks r's hero to the stairs as if they knew the level.
func walkToExit(t *testing.T, r *Run) Event {
	t.Helper()
	r.packs, r.cat = nil, nil // the walk is what is tested, not the foes on the way, nor the cat, who stops the party
	for c := range r.Level.Floor {
		r.seen[c] = true
	}
	if !r.WalkTo(r.Level.Exit) {
		t.Fatalf("depth %d: cannot walk to the exit", r.Depth())
	}
	for range 100000 {
		if ev := r.Tick(); ev != EventNone {
			return ev
		}
	}
	t.Fatalf("depth %d: never reached the exit", r.Depth())

	return EventNone
}

func TestRunThroughDungeon(t *testing.T) {
	t.Parallel()

	r := NewRun(11, PartySize)
	for depth := 1; depth < MaxDepth; depth++ {
		if r.Depth() != depth {
			t.Fatalf("on depth %d, want %d", r.Depth(), depth)
		}
		if ev := walkToExit(t, r); ev != EventDescended {
			t.Fatalf("depth %d: event %d, want descended", depth, ev)
		}
		if r.Hero(0) != r.Level.Start || r.Heroes() != PartySize || len(r.seen) == 0 {
			t.Fatalf("depth %d: party not at the next level's start", depth)
		}
		if r.Level.Rest {
			if ev := walkToExit(t, r); ev != EventDescended {
				t.Fatalf("the rest after depth %d: event %d, want descended", depth, ev)
			}
		}
	}
	if ev := walkToExit(t, r); ev != EventWon || !r.Won() {
		t.Fatalf("last level: event %d, want won", ev)
	}
	if r.WalkTo(r.Level.Start) {
		t.Fatal("the hero walks after winning")
	}
}

func TestWalkOnlyWhereSeen(t *testing.T) {
	r := NewRun(5, PartySize)
	if r.CanWalkTo(r.Level.Exit) && grid.Distance(r.Hero(0), r.Level.Exit) > SightRadius+PartySize {
		t.Fatal("the hero may walk to an exit they have not seen")
	}
	for c := range r.Level.Floor {
		if !r.Seen(c) && r.WalkTo(c) {
			t.Fatalf("walked to %v, unseen", c)
		}
	}
}

func TestRetargetMidStep(t *testing.T) {
	r := NewRun(9, PartySize)
	for c := range r.Level.Floor {
		r.seen[c] = true
	}
	r.WalkTo(r.Level.Exit)
	ticks(r, StepTicks/2) // half way to the first cell
	next := make([]ds.HexCoord, 0, len(r.heroes))
	for i := range r.heroes {
		next = append(next, r.heroes[i].path[0])
	}
	if !r.WalkTo(r.Level.Start) {
		t.Fatal("cannot turn back")
	}
	for i := range r.heroes {
		if r.heroes[i].path[0] != next[i] {
			t.Fatalf("hero %d: turning back skipped the step under way", i)
		}
	}
}

// ends returns the cells the heroes stop on.
func ends(r *Run) map[ds.HexCoord]int {
	at := make(map[ds.HexCoord]int)
	for i := range r.heroes {
		at[r.heroes[i].end()]++
	}

	return at
}

func TestPartyStopsApart(t *testing.T) {
	r := NewRun(4, PartySize)
	r.packs = nil // a foe may stand where the party is sent
	for c := range r.Level.Floor {
		r.seen[c] = true
	}
	if len(ends(r)) != PartySize {
		t.Fatal("the party starts on shared cells")
	}

	target := r.Level.Rooms[len(r.Level.Rooms)/2].Center
	if !r.WalkTo(target) {
		t.Fatal("cannot walk to a room")
	}
	if len(ends(r)) != PartySize {
		t.Fatal("two heroes are sent to one cell")
	}
	if ends(r)[target] != 1 {
		t.Fatal("no hero is sent to the cell clicked")
	}
	for c := range ends(r) {
		if grid.Distance(c, target) > 2 {
			t.Fatalf("%v is far from the cell clicked", c)
		}
	}

	// Stopped on the way, the heroes still stop apart.
	for range 7 {
		r.Tick()
	}
	r.Stop()
	if len(ends(r)) != PartySize {
		t.Fatal("stopped heroes share a cell")
	}
}

func TestPartyPassesStairsBy(t *testing.T) {
	r := NewRun(6, PartySize)
	r.packs = nil
	for c := range r.Level.Floor {
		r.seen[c] = true
	}
	// Sent next to the stairs, nobody takes them.
	var by ds.HexCoord
	for _, nb := range r.Level.Exit.Neighbors() {
		if r.Level.IsFloor(nb) {
			by = nb
		}
	}
	r.WalkTo(by)
	for range 100000 {
		if ev := r.Tick(); ev != EventNone {
			t.Fatal("the party took the stairs without being sent there")
		}
		if !r.Walking() {
			break
		}
	}
	if ends(r)[r.Level.Exit] != 0 {
		t.Fatal("a hero stands on the stairs")
	}
}

func TestOffsetRoundTrip(t *testing.T) {
	for row := range 6 {
		for col := range 6 {
			x, y := toOffset(toAxial(col, row))
			if x != col || y != row {
				t.Fatalf("(%d,%d) -> (%d,%d)", col, row, x, y)
			}
			if row > 0 && grid.Distance(toAxial(col, row), toAxial(col, row-1)) != 1 {
				t.Fatalf("(%d,%d) is not next to the cell above", col, row)
			}
		}
	}
}

func TestRunAlone(t *testing.T) {
	r := NewRun(2, 1)
	if r.Heroes() != 1 || r.Hero(0) != r.Level.Start {
		t.Fatalf("a run for one hero has %d", r.Heroes())
	}
	if ev := walkToExit(t, r); ev != EventDescended || r.Heroes() != 1 {
		t.Fatal("the hero does not go down alone")
	}
}

func TestLargeRoomsHaveRocks(t *testing.T) {
	t.Parallel()

	sizes := map[int]int{} // pieces of rock by their size
	for seed := int64(1); seed <= 20; seed++ {
		for depth := 1; depth <= MaxDepth; depth++ {
			l := Generate(seed, depth)
			large, bare := 0, 0
			for _, r := range l.Rooms {
				if len(r.Cells) <= smallRoom {
					continue
				}
				large++
				if !slices.ContainsFunc(r.Cells, func(c ds.HexCoord) bool { return l.Rocks[c] }) {
					bare++
				}
			}
			if bare > 0 {
				t.Errorf("seed %d depth %d: %d of %d large rooms are bare", seed, depth, bare, large)
			}

			// The whole floor is in one piece.
			if got := len(l.distances(l.Start)); got != len(l.Floor) {
				t.Fatalf("seed %d depth %d: %d of %d cells can be reached", seed, depth, got, len(l.Floor))
			}
			left := map[ds.HexCoord]bool{}
			for c := range l.Rocks {
				if l.Floor[c] || !l.IsWall(c) {
					t.Fatalf("seed %d depth %d: the rock at %v is not a wall", seed, depth, c)
				}
				left[c] = true
			}
			for c := range l.Rocks {
				if left[c] {
					n := 0
					for _, r := range nearest(c, len(left), func(d ds.HexCoord) bool { return left[d] }, func(ds.HexCoord) bool { return true }) {
						delete(left, r)
						n++
					}
					sizes[n]++
				}
			}
		}
	}
	large := 0
	for n, k := range sizes {
		if n > hugeCrag {
			t.Errorf("a rock of %d cells", n)
		}
		if n >= minCrag {
			large += k
		}
	}
	if large == 0 {
		t.Error("there are no crags")
	}
	for n := 1; n <= maxRock; n++ {
		if sizes[n] == 0 {
			t.Errorf("no rock of %d cells: %v", n, sizes)
		}
	}
	t.Logf("rocks by size: %v", sizes)
}

func TestSightIsInOnePiece(t *testing.T) {
	t.Parallel()

	for seed := int64(1); seed <= 5; seed++ {
		l := Generate(seed, MaxDepth/2)
		for from := range l.Floor {
			vis := Visible(l, from, SightRadius)
			floor := 0
			for c := range vis {
				if l.IsFloor(c) {
					floor++
				}
			}
			reached, queue := map[ds.HexCoord]bool{from: true}, []ds.HexCoord{from}
			for len(queue) > 0 {
				c := queue[0]
				queue = queue[1:]
				for _, nb := range c.Neighbors() {
					if vis[nb] && l.IsFloor(nb) && !reached[nb] {
						reached[nb] = true
						queue = append(queue, nb)
					}
				}
			}
			if len(reached) != floor {
				t.Fatalf("seed %d: from %v %d cells are seen, %d of them joined", seed, from, floor, len(reached))
			}
		}
	}
}

// In a battle the server tells by the walls who sees whom: it must agree
// with what the party sees on the level.
func TestBattleSightIsTheLevels(t *testing.T) {
	t.Parallel()

	for seed := int64(1); seed <= 3; seed++ {
		l := Generate(seed, 2)
		walls := server.Walls{}
		for _, c := range l.walls() {
			walls[server.HexCoord(c)] = true
		}
		blocked := 0
		for a := range l.Floor {
			for q := -4; q <= 4; q++ {
				for r := -4; r <= 4; r++ {
					b := ds.HexCoord{Q: a.Q + q, R: a.R + r}
					if !l.IsFloor(b) {
						continue
					}
					want := clearLine(l, a, b, 1) || clearLine(l, a, b, -1)
					if !want {
						blocked++
					}
					if walls.ClearSight(server.HexCoord(a), server.HexCoord(b)) != want {
						t.Fatalf("seed %d: from %v to %v the level is clear: %v, the battle is not", seed, a, b, want)
					}
				}
			}
		}
		if blocked == 0 {
			t.Fatalf("seed %d: no wall stands in the way of anything", seed)
		}
	}
}

func TestDiagonalCorridors(t *testing.T) {
	t.Parallel()

	from := ds.HexCoord{Q: 20, R: 20}
	for q := -9; q <= 9; q++ {
		for r := -9; r <= 9; r++ {
			to := ds.HexCoord{Q: from.Q + q, R: from.R + r}
			if to == from {
				continue
			}
			for _, flip := range [2]bool{true, false} {
				lane, second := diagonalLegs(from, to, flip)
				if lane[0] != from || lane[len(lane)-1] != to {
					t.Fatalf("the corridor to %v goes from %v to %v", to, lane[0], lane[len(lane)-1])
				}
				steps, bends := 0, 0
				var last ds.HexCoord
				for i, c := range lane {
					if grid.Distance(c, second[i]) != 1 {
						t.Fatalf("to %v: %v is not beside %v", to, second[i], c)
					}
					if i == 0 || c == lane[i-1] {
						continue
					}
					dir := ds.HexCoord{Q: c.Q - lane[i-1].Q, R: c.R - lane[i-1].R}
					if grid.Distance(c, lane[i-1]) != 1 {
						t.Fatalf("to %v: a gap before %v", to, c)
					}
					if steps > 0 && dir != last {
						bends++
					}
					last = dir
					steps++
				}
				if steps != grid.Distance(from, to) || bends > 1 {
					t.Fatalf("the corridor to %v is %d long with %d bends, the way is %d", to, steps, bends, grid.Distance(from, to))
				}
			}
		}
	}
}
