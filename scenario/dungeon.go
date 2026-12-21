package scenario

import (
	"github.com/goplease-game/client/ds"
	server "github.com/goplease-game/game-server"
	"github.com/goplease-game/game-server/party"
)

// Fighter is a unit of a dungeon battle: who they are, their HP left and
// the cell they stand on.
type Fighter struct {
	Unit party.Unit
	HP   int
	At   server.HexCoord
}

// Dungeon sets up a battle of the dungeon crawl: the heroes against a pack
// of foes on board, the floor of the level they meet on. Each fighter is on
// their cell already; the heroes and the foes take turns, a hero first. It
// returns the heroes' units too, as they are fielded, to read how they
// came out of the battle.
func Dungeon(board []server.HexCoord, heroes, foes []Fighter) (*Scenario, []*server.Unit) {
	s := NewSimpleScenario(party.Party{})
	s.P1.Units = nil
	s.P2.Units = nil
	s.Title = "Foes ahead!"
	s.OwnHeroes = true
	// The party is often more than the pack, or less: so the dungeon is.
	s.DisablePhantomAP = true
	s.EndScreen = &ds.EndScreen{ShowUnits: true}
	s.OpenBoard = true

	s.Board = &server.Board{Cells: server.BoardCells{}}
	for _, c := range board {
		s.Board.Cells[c] = &server.BoardCell{Coord: c}
	}

	units := make([]*server.Unit, 0, len(heroes))
	for i := range max(len(heroes), len(foes)) {
		if i < len(heroes) {
			units = append(units, s.field(s.P1, heroes[i]))
		}
		if i < len(foes) {
			s.field(s.P2, foes[i])
		}
	}

	return s, units
}

// field puts f on the board for owner, hurt as f says.
func (s *Scenario) field(owner *server.Player, f Fighter) *server.Unit {
	u := s.placeNewAt(owner, f.Unit, f.At.Q, f.At.R)
	u.CurrentHP = min(max(f.HP, 1), u.BaseHP)

	return u
}
