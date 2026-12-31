// Package crawler is the logic of the dungeon crawl adventure: the levels
// of the dungeon, how they are generated, and how the hero walks them. It
// draws nothing: screen/crawler does.
package crawler

import (
	"slices"

	"github.com/goplease-game/client/ds"
)

// MaxDepth is the number of levels of the dungeon. Taking the way out of the last one wins the
// adventure. A party that would rather stay goes on below it, without end: see Run.Stay.
const MaxDepth = 10

// Room is one room of a level: the floor cells it was carved from, and
// the cell nearest its middle.
type Room struct {
	Cells  []ds.HexCoord
	Center ds.HexCoord
}

// Level is one level of the dungeon: floor cells joined by corridors,
// walled in by every cell that is not floor. The hero comes in at Start
// and goes down the stairs at Exit.
type Level struct {
	Depth int // 1 for the first level, MaxDepth for the last, and more below it
	Seed  int64

	// Floor holds every cell the hero can stand on; any other cell is wall.
	Floor map[ds.HexCoord]bool
	// Rocks holds the wall cells that stand in rooms: pillars, walls and
	// islands, floor all round each.
	Rocks map[ds.HexCoord]bool
	Rooms []Room
	// Vaults are the small rooms behind locked doors. They are not among Rooms.
	Vaults []Vault
	// Hideout is the secret room; nil if there is none. A Run puts it there.
	Hideout *Hideout
	// Rest is whether it is no level but the place to rest after level Depth, see
	// newRest; Posts are those to talk to there.
	Rest  bool
	Posts []KeeperPost

	Start ds.HexCoord
	Exit  ds.HexCoord
}

// IsFloor reports whether c is a cell the hero can stand on.
func (l *Level) IsFloor(c ds.HexCoord) bool {
	return l.Floor[c]
}

// IsWall reports whether c is a wall next to the floor: the walls the
// level shows. Cells further away are solid rock, never seen.
func (l *Level) IsWall(c ds.HexCoord) bool {
	if l.Floor[c] {
		return false
	}
	for _, n := range c.Neighbors() {
		if l.Floor[n] {
			return true
		}
	}

	return false
}

// Walls returns every wall next to the floor.
func (l *Level) Walls() []ds.HexCoord {
	seen := make(map[ds.HexCoord]bool)
	var walls []ds.HexCoord
	for c := range l.Floor {
		for _, n := range c.Neighbors() {
			if !l.Floor[n] && !seen[n] {
				seen[n] = true
				walls = append(walls, n)
			}
		}
	}

	return walls
}

// RoomAt returns the index of the room c is in, or -1 for a corridor.
func (l *Level) RoomAt(c ds.HexCoord) int {
	for i, r := range l.Rooms {
		if slices.Contains(r.Cells, c) {
			return i
		}
	}

	return -1
}

// IsLast reports whether this is the last level of the dungeon: there is the way out. Those
// below it have stairs down, as those above.
func (l *Level) IsLast() bool {
	return l.Depth == MaxDepth
}

// HasBoss reports whether a boss keeps the exit of the level shut: on the last level, and on
// every MaxDepth-th below it.
func (l *Level) HasBoss() bool { return l.Depth%MaxDepth == 0 }

// deadEnd reports whether there is only one way into room i, so that whoever goes there has to
// come back by it. The way to a locked door is not counted: it may never be opened.
func (l *Level) deadEnd(i int) bool {
	mouth := l.mouth(i)
	if len(mouth) == 0 {
		return false
	}
	// What lies side by side is one way in.
	way := mouth[:1:1]
	for k := 0; k < len(way); k++ {
		for _, n := range way[k].Neighbors() {
			if slices.Contains(mouth, n) && !slices.Contains(way, n) {
				way = append(way, n)
			}
		}
	}

	return len(way) == len(mouth)
}

// mouth returns the floor just outside of room i, but for the ways to locked doors.
func (l *Level) mouth(i int) []ds.HexCoord {
	room := l.Rooms[i].Cells
	inside := make(map[ds.HexCoord]bool, len(room))
	for _, c := range room {
		inside[c] = true
	}
	for _, v := range l.Vaults {
		for _, c := range v.Passage {
			inside[c] = true
		}
	}

	var mouth []ds.HexCoord
	for _, c := range room {
		if !l.Floor[c] {
			continue
		}
		for _, n := range c.Neighbors() {
			if l.Floor[n] && !inside[n] && !slices.Contains(mouth, n) {
				mouth = append(mouth, n)
			}
		}
	}

	return mouth
}

// walls returns the cells round the floor that are not floor themselves. A
// line from floor to floor that leaves the floor crosses one of them.
func (l *Level) walls() []ds.HexCoord {
	found := map[ds.HexCoord]bool{}
	var walls []ds.HexCoord
	for c := range l.Floor {
		for _, n := range c.Neighbors() {
			if !l.IsFloor(n) && !found[n] {
				found[n] = true
				walls = append(walls, n)
			}
		}
	}

	return walls
}
