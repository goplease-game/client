package scenario

import (
	"slices"

	"github.com/goplease-game/client/ds"
	server "github.com/goplease-game/game-server"
	"github.com/goplease-game/game-server/ability"
	"github.com/goplease-game/game-server/party"
)

// Fighter is a unit of a dungeon battle: who they are, their HP left and
// the cell they stand on.
type Fighter struct {
	Unit party.Unit
	HP   int
	At   server.HexCoord
	// Abilities are what they can do, their basic attack first; if empty, what
	// Unit can. They are not in Unit, whose slots are those of an arena party.
	Abilities []ability.ID
	// ExtraCooldown is how many turns longer they wait for an ability, see server.Unit.
	ExtraCooldown map[ability.ID]int
	// Learn is called with each ability they use, see server.Unit.
	Learn func(used ability.ID) []server.Lesson
	// Item is what they carry to use in the battle, nil if nothing.
	Item *server.Item
	// NextItem is called with the item they have used up, see server.Unit.
	NextItem func(used *server.Item) *server.Item
}

// Around is what there is round a battle of the dungeon crawl. What it is
// asked, it is asked on another goroutine than the game's.
type Around struct {
	// Packs are the foes elsewhere on the level: they stand where they are, off
	// the board, until they join.
	Packs [][]Fighter
	// Joins reports whether pack n joins the battle, the heroes still standing
	// being on the cells heroes. Without it none does.
	Joins func(n int, heroes []server.HexCoord) bool
	// Sees reports whether a hero on cell from sees cell at. Without it nobody
	// gets away.
	Sees func(from, at server.HexCoord) bool
	// FoesFirst has a foe take the first turn, not a hero.
	FoesFirst bool
	// Pets fight for the heroes, and are commanded by nobody.
	Pets []Fighter
}

// Fielded are the units of a dungeon battle, to read how they came out of it:
// the heroes, the foes, and by pack those of Around, whether they have joined
// or not.
type Fielded struct {
	Heroes, Foes []*server.Unit
	Packs        [][]*server.Unit
	Pets         []*server.Unit
	// Joined tells which of Packs have joined.
	Joined []bool
}

// Dungeon sets up a battle of the dungeon crawl: the heroes against a pack
// of foes on board, the floor of the level they meet on, with walls that
// nobody sees or shoots through round it. Each fighter is on
// their cell already; the heroes and the foes take turns, a hero first unless
// around says otherwise.
func Dungeon(board, walls []server.HexCoord, heroes, foes []Fighter, around Around) (*Scenario, *Fielded) {
	s := NewSimpleScenario(party.Party{})
	s.P1.Units = nil
	s.P2.Units = nil
	s.Title = "Foes ahead!"
	s.OwnHeroes = true
	// The party is often more than the pack, or less: so the dungeon is.
	s.DisablePhantomAP = true
	s.EndScreen = &ds.EndScreen{ShowUnits: true}
	s.OpenBoard = true
	s.HideRoundBanner = true

	s.Board = &server.Board{Cells: server.BoardCells{}, Walls: server.Walls{}}
	for _, c := range board {
		s.Board.Cells[c] = &server.BoardCell{Coord: c}
	}
	for _, c := range walls {
		s.Board.Walls[c] = true
	}

	units := &Fielded{}
	for i := range max(len(heroes), len(foes)) {
		if around.FoesFirst && i < len(foes) {
			units.Foes = append(units.Foes, s.field(s.P2, foes[i]))
		}
		if i < len(heroes) {
			units.Heroes = append(units.Heroes, s.field(s.P1, heroes[i]))
		}
		if !around.FoesFirst && i < len(foes) {
			units.Foes = append(units.Foes, s.field(s.P2, foes[i]))
		}
	}
	for _, f := range around.Pets {
		u := s.field(s.P1, f)
		u.Pet = true
		units.Pets = append(units.Pets, u)
	}
	s.surround(units, around)

	return s, units
}

// field puts f on the board for owner, hurt as f says.
func (s *Scenario) field(owner *server.Player, f Fighter) *server.Unit {
	return f.ready(s.placeNewAt(owner, f.Unit, f.At.Q, f.At.R))
}

// ready makes u, the unit of f, as hurt and as able as f says.
func (f *Fighter) ready(u *server.Unit) *server.Unit {
	u.CurrentHP = min(max(f.HP, 1), u.BaseHP)
	u.Item = f.Item
	u.NextItem = f.NextItem
	u.Learn = f.Learn
	u.ExtraCooldown = f.ExtraCooldown
	if len(f.Abilities) > 0 {
		u.Abilities = slices.Clone(f.Abilities)
	}

	return u
}

// surround has the packs of around join the battle of units as it says, and
// the heroes get away from it.
func (s *Scenario) surround(units *Fielded, around Around) {
	units.Packs = make([][]*server.Unit, len(around.Packs))
	for n, pack := range around.Packs {
		for _, f := range pack {
			u := f.ready(server.NewUnit(f.Unit, s.P2.ID))
			u.Pos = new(f.At)
			u.IsOpponent = true
			units.Packs[n] = append(units.Packs[n], u)
		}
	}

	joined := make([]bool, len(units.Packs))
	units.Joined = joined
	if around.Joins != nil {
		s.Joining = func() []*server.Unit {
			var joining []*server.Unit
			for n, pack := range units.Packs {
				if !joined[n] && len(pack) > 0 && around.Joins(n, standing(units.Heroes)) {
					joined[n] = true
					joining = append(joining, pack...)
				}
			}

			return joining
		}
	}
	if around.Sees != nil {
		s.InSight = func() bool {
			foes := standing(units.Foes)
			for n, pack := range units.Packs {
				if joined[n] {
					foes = append(foes, standing(pack)...)
				}
			}
			for _, h := range standing(units.Heroes) {
				if slices.ContainsFunc(foes, func(f server.HexCoord) bool { return around.Sees(h, f) }) {
					return true
				}
			}

			return false
		}
	}
}

// standing returns the cells of those of units still alive.
func standing(units []*server.Unit) []server.HexCoord {
	cells := make([]server.HexCoord, 0, len(units))
	for _, u := range units {
		if u.Alive() && u.Pos != nil {
			cells = append(cells, *u.Pos)
		}
	}

	return cells
}
