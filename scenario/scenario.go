// Package scenario ...
package scenario

import (
	"fmt"
	"log"

	"github.com/goplease-game/client/ds"
	"github.com/goplease-game/client/tutorial"
	server "github.com/goplease-game/game-server"
	"github.com/goplease-game/game-server/bot"
	sds "github.com/goplease-game/game-server/ds"
	"github.com/goplease-game/game-server/party"
)

// Default represents the fallback or standard arena scenario: Practice's.
// The challenges have a screen of their own.
const Default = ClassicFairArena

// Scenarios maps scenario IDs to their respective initialization functions.
var Scenarios = map[ID]func(p1 party.Party) *Scenario{}

// addScenario registers a new scenario factory function under the given ID.
// The factory gets the party the player plays.
func addScenario(id ID, scenario func(p1 party.Party) *Scenario) {
	// A second scenario under a taken ID would silently replace the first.
	if _, taken := Scenarios[id]; taken {
		panic(fmt.Sprintf("scenario %q is registered twice", id))
	}
	Scenarios[id] = scenario
}

// Unit template IDs used to identify specific units within scenarios.
const (
	BasID    = 1
	GritID   = 2
	FletchID = 3
	SilverID = 4
	MistID   = 5
	JulyID   = 6
)

// ID identifies a scenario in the code and in the player's config, which
// remembers the challenges won. The player never sees it, see
// Scenario.Title; changing one loses the players' progress.
type ID string

// Load returns a new Scenario instance for the given ID, with the heroes
// of p1 for the player. Panics if id is not registered in Scenarios.
func Load(id ID, p1 party.Party) *Scenario {
	return Scenarios[id](p1)
}

// Scenario holds the pre-configured initial state of a game arena,
// including players, board layout, queue order, and tutorial steps.
type Scenario struct {
	ID              sds.ID
	P1              *server.Player
	P2              *server.Player
	Queue           []*server.Unit
	Board           *server.Board
	ActiveUnitID    sds.ID
	DisableGameOver bool
	DisableBot      bool
	// LoseOnFirstDeath makes the player lose as soon as one of their heroes dies.
	LoseOnFirstDeath bool
	// DisablePhantomAP turns Phantom AP off, so an outnumbered side stays outnumbered.
	DisablePhantomAP bool
	// SurviveRounds, when above zero, wins the scenario for the player once
	// that many rounds are over.
	SurviveRounds int
	// OwnHeroes is set when the scenario fields heroes of its own, made for it,
	// instead of the player's party: a puzzle needs exactly its abilities.
	OwnHeroes bool
	// Title is the scenario's name as the player sees it.
	Title string
	// Description tells in a line what the scenario is about, under its title
	// on the Challenges screen.
	Description string
	Tutorial    tutorial.Chapter
	// HideGameLog keeps the game log closed and drops its button.
	HideGameLog bool
	// HideInfoPanel keeps the unit info panel at the top left closed.
	HideInfoPanel bool
	// HideRoundBanner drops the "ROUND X" banner at the start of each round.
	HideRoundBanner bool
	// EndScreen, if set, ends the game with the scenario's objectives in
	// place of the match's results.
	EndScreen *ds.EndScreen
	// Endless makes the match an endless run, see Endless.
	Endless bool
	// OpenBoard is set when the board is a whole dungeon level, see
	// ds.GameSnapshot.OpenBoard.
	OpenBoard bool
	// Joining and InSight are those of server.Arena, for a battle of the
	// adventure.
	Joining func() []*server.Unit
	InSight func() bool
	// BotSeed, if not 0, is what the bot decides by: the same moves come to the same.
	BotSeed uint64
	// OnSession, if set, is given the session the scenario is played in, before it starts.
	OnSession func(*server.Session)
}

// NewSimpleScenario initializes and returns a Scenario with two players and
// an empty board: the player with the heroes of p1 in hand, the bot with the
// default party. Scenarios place units from these hands, by slot.
func NewSimpleScenario(p1Party party.Party) *Scenario {
	p1ID := sds.NewID()
	p2ID := sds.NewID()

	p1 := server.NewPlayer(p1ID, "Player 1", 0, server.StartingUnits(p1ID, p1Party))
	p2 := server.NewPlayer(p2ID, bot.PlayerName(), 1, server.StartingUnits(p2ID, party.Default()))

	s := &Scenario{
		ID:    sds.NewID(),
		P1:    p1,
		P2:    p2,
		Queue: []*server.Unit{},
		Board: server.NewBoard(),
	}

	return s
}

// Arena constructs and returns a fully initialized server Arena state
// populated with the data defined in the current Scenario.
func (s *Scenario) Arena() *server.Arena {
	ar := &server.Arena{
		ID:                     s.ID,
		Board:                  s.Board,
		Players:                [2]*server.Player{s.P1, s.P2},
		UnitsQueue:             s.Queue,
		CurrentRound:           0,
		ActivePlayer:           0,
		ActiveUnitID:           s.ActiveUnitID,
		Phase:                  server.PlacementPhase,
		UnitsPerPlacementPhase: server.UnitsPerPlacementPhase,
		DisableGameOver:        s.DisableGameOver,
		DisableBot:             s.DisableBot,
		DisableTurnTimer:       true,
		LoseOnFirstDeath:       s.LoseOnFirstDeath,
		DisablePhantomAP:       s.DisablePhantomAP,
		WinAfterRounds:         s.SurviveRounds,
		Joining:                s.Joining,
		InSight:                s.InSight,
	}
	if s.Endless {
		ar.EnableEndless()
	}

	return ar
}

// placeNewAt makes a unit of owner from u, not dealt from their hand, and
// places it at (q, r). Puzzle scenarios field such units on both sides.
func (s *Scenario) placeNewAt(owner *server.Player, u party.Unit, q, r int) *server.Unit {
	owner.Units = append(owner.Units, server.NewUnit(u, owner.ID))
	if owner == s.P2 {
		return s.placeEnemyAt(owner, u.Slot, q, r)
	}

	return s.placeUnitAt(owner, u.Slot, q, r)
}

// placeUnitAt picks a unit by templateID from player's hand,
// sets its position and places it on the board cell at coord.
// The unit is also appended to the scenario queue.
func (s *Scenario) placeUnitAt(from *server.Player, unitID, atQ, atR int) *server.Unit {
	var unit *server.Unit
	unit, from.Units = pickUnitByTemplateID(from.Units, unitID)
	at := server.HexCoord{Q: atQ, R: atR}

	_, ok := s.Board.Cells[at]
	if !ok {
		fmt.Printf("[scenario] [placeUnitAt] cell at %s not exists!\n", at)
		return nil
	}

	unit.Pos = &at
	unit.OwnerID = from.ID

	s.Board.Cells[at].Unit = unit
	s.Queue = append(s.Queue, unit)

	return unit
}

// placeEnemyAt is the same as placeUnitAt, but sets IsOpponent to true.
func (s *Scenario) placeEnemyAt(from *server.Player, unitID, atQ, atR int) *server.Unit {
	unit := s.placeUnitAt(from, unitID, atQ, atR)
	if unit == nil {
		return unit
	}

	unit.IsOpponent = true
	return unit
}

// placeCorpseAt puts a dead unit of the given player on the board. It is not in the queue.
// hp is the corpse HP once round 1 starts: scenarios begin before round 1, and the start
// of every round (round 1 included) takes 1 HP from each corpse.
func (s *Scenario) placeCorpseAt(from *server.Player, unitID, atQ, atR, hp int) {
	unit := s.placeUnitAt(from, unitID, atQ, atR)
	if unit == nil {
		return
	}

	s.Queue = s.Queue[:len(s.Queue)-1] // placeUnitAt appended it last
	unit.IsDead = true
	unit.CurrentHP = hp + 1
	unit.CurrentShield = 0
	unit.IsOpponent = from == s.P2
}

// pickUnitByTemplateID finds the first unit with the given template ID,
// removes it from the slice and returns it alongside the updated slice.
// Calls log.Fatalf if no unit with the given ID is found.
func pickUnitByTemplateID(units []*server.Unit, id int) (*server.Unit, []*server.Unit) {
	for i, u := range units {
		if u.TemplateID == id {
			newUnits := make([]*server.Unit, 0, len(units)-1)
			newUnits = append(newUnits, units[:i]...)
			newUnits = append(newUnits, units[i+1:]...)

			return u, newUnits
		}
	}

	log.Fatalf("unit with template id %d not found", id)
	return nil, units
}
