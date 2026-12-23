package ds

import (
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"

	server "github.com/goplease-game/game-server"
)

// HexCoord represents a position on the hex board using axial coordinates.
type HexCoord struct {
	Q int `json:"q"`
	R int `json:"r"`
}

// String returns the coordinate as a "(q,r)" string.
func (c HexCoord) String() string {
	return fmt.Sprintf("(%d,%d)", c.Q, c.R)
}

// Neighbors returns the 6 cells around c, on the board or not.
func (c HexCoord) Neighbors() [6]HexCoord {
	return [6]HexCoord{
		{c.Q + 1, c.R}, {c.Q + 1, c.R - 1}, {c.Q, c.R - 1},
		{c.Q - 1, c.R}, {c.Q - 1, c.R + 1}, {c.Q, c.R + 1},
	}
}

// BoardCell represents a single cell on the board, optionally occupied by a unit.
type BoardCell struct {
	Coord      HexCoord `json:"coord"`
	Unit       *Unit    `json:"unit"`
	IsSafeZone bool     `json:"is_safe_zone"`
}

// BoardCells maps hex coordinates to the cells on the board.
type BoardCells map[HexCoord]*BoardCell

// Board represents the hex board and its cells.
type Board struct {
	Cells BoardCells `json:"cells"`
	// Walls stand in the way of sight; a match arena has none.
	Walls server.Walls `json:"walls"`
}

// ClearSight reports whether no wall stands between two cells: an ability
// can be aimed from one at the other.
func (b *Board) ClearSight(from, to HexCoord) bool {
	return b.Walls.ClearSight(server.HexCoord(from), server.HexCoord(to))
}

// UnmarshalJSON decodes BoardCells from a JSON object keyed by "q:r" coordinate strings.
func (b *BoardCells) UnmarshalJSON(data []byte) error {
	tmp := make(map[string]*BoardCell)
	err := json.Unmarshal(data, &tmp)
	if err != nil {
		return err
	}

	if *b == nil {
		*b = make(BoardCells, len(tmp))
	}

	for k, cell := range tmp {
		parts := strings.Split(k, ":")
		q, _ := strconv.Atoi(parts[0])
		r, _ := strconv.Atoi(parts[1])
		coord := HexCoord{Q: q, R: r}

		(*b)[coord] = cell
	}

	return nil
}

// MarshalJSON encodes BoardCells as a JSON object keyed by "q:r" coordinate strings.
func (b BoardCells) MarshalJSON() ([]byte, error) {
	type Alias BoardCell

	out := make(map[string]*BoardCell, len(b))
	for coord, cell := range b {
		if cell == nil {
			continue
		}

		key := fmt.Sprintf("%d:%d", coord.Q, coord.R)

		out[key] = cell
	}

	return json.Marshal(out)
}

// Path returns the cells of a shortest walk from one cell to another, both
// included, stepping on free cells only. It is nil if there is no such walk.
// The same board always gives the same path.
func (b *Board) Path(from, to HexCoord) []HexCoord {
	cameFrom := map[HexCoord]HexCoord{from: from}
	queue := []HexCoord{from}

	for len(queue) > 0 && queue[0] != to {
		cur := queue[0]
		queue = queue[1:]

		for _, next := range cur.Neighbors() {
			cell, ok := b.Cells[next]
			if !ok || (cell != nil && cell.Unit != nil) {
				continue
			}
			if _, seen := cameFrom[next]; seen {
				continue
			}
			cameFrom[next] = cur
			queue = append(queue, next)
		}
	}
	if len(queue) == 0 {
		return nil
	}

	path := []HexCoord{to}
	for cur := to; cur != from; {
		cur = cameFrom[cur]
		path = append(path, cur)
	}
	slices.Reverse(path)

	return path
}

// InBounds checks if the given hex coordinate exists within the board boundaries.
func (b *Board) InBounds(coord HexCoord) bool {
	_, exists := b.Cells[coord]
	return exists
}
