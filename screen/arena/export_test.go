package arena

import (
	"image"
	"time"

	game "github.com/goplease-game/client"
	"github.com/goplease-game/client/config"
	contentclient "github.com/goplease-game/client/content-client"
	"github.com/goplease-game/client/ds"
	"github.com/goplease-game/client/ws"
	"github.com/goplease-game/game-server/ability"
)

// Internals the arena_test package tests.

// CanTarget tells whether the active unit casterID may aim abID at coord,
// on an arena with board and the living units queue.
func CanTarget(board ds.Board, queue []*ds.Unit, casterID string, abID ability.ID, coord ds.HexCoord) bool {
	s := &Screen{board: board, unitsQueue: queue, activeUnitID: casterID}
	return s.isValidAbilityTarget(ability.ByID(abID), coord)
}

const (
	DeployReminderDelay         = deployReminderDelay
	DeployReminderCycle         = deployReminderCycle
	DeployReminderBlinks        = deployReminderBlinks
	DeployReminderBlinkTicks    = deployReminderBlinkTicks
	DeployReminderBlinkDuration = deployReminderBlinkDuration
)

func DeployReminderLevel(idleTicks int) float64 { return deployReminderLevel(idleTicks) }

// NewInputActivity returns the seen method of a fresh inputActivity.
func NewInputActivity() func(cursor image.Point, pressed bool) bool {
	var a inputActivity
	return a.seen
}

func DimRects(bounds, hole image.Rectangle) []image.Rectangle { return dimRects(bounds, hole) }

func ExpandTutorialKeys(msg string, kb *config.Keybindings) string {
	return expandTutorialKeys(msg, kb)
}

// IsDetailsTarget asks an arena whose active unit is activeUnitID whether a
// click on u opens its details.
func IsDetailsTarget(activeUnitID string, u *ds.Unit) bool {
	s := &Screen{activeUnitID: activeUnitID}
	return s.isDetailsTarget(u)
}

// DeployCellTaken restores board on an arena whose deploy cells are coords
// and tells whether the deploy cell at coord counts as taken.
func DeployCellTaken(board ds.Board, coords []ds.HexCoord, coord ds.HexCoord) bool {
	s := &Screen{board: board}
	for _, c := range coords {
		s.dropZoneCells = append(s.dropZoneCells, &DropZoneCell{coord: c})
	}
	s.takeOccupiedDeployCells()

	for _, sc := range s.dropZoneCells {
		if sc.coord == coord {
			return sc.occupied
		}
	}
	return false
}

// DeployCellsAfterTeleport restores board on an arena whose deploy cells are
// coords, moves the unit from the cell from onto the cell to as Shadow Step does, and tells
// which deploy cells count as taken.
func DeployCellsAfterTeleport(board ds.Board, coords []ds.HexCoord, from, to ds.HexCoord) map[ds.HexCoord]bool {
	s := &Screen{board: board}
	for _, c := range coords {
		s.dropZoneCells = append(s.dropZoneCells, &DropZoneCell{coord: c})
	}
	s.takeOccupiedDeployCells()
	s.moveUnit(board.Cells[from].Unit, to)

	taken := map[ds.HexCoord]bool{}
	for _, sc := range s.dropZoneCells {
		taken[sc.coord] = sc.occupied
	}
	return taken
}

// LeaveProbe drives leaving a match on an arena that talks to server.
type LeaveProbe struct{ s *Screen }

func NewLeaveProbe(server ws.Client) *LeaveProbe {
	return &LeaveProbe{s: &Screen{server: server}}
}

// Leave leaves the match for next, or out of the game when next is nil.
func (p *LeaveProbe) Leave(next func() game.Screen) { p.s.leave(next) }

// Answer hands the arena the server's game over.
func (p *LeaveProbe) Answer(action ws.Action) {
	p.s.handleGameOver(ws.InMessage{Action: action, Data: []byte("{}")})
}

// Wait lets the time for the server's answer run out, then updates.
func (p *LeaveProbe) Wait() {
	if p.s.leavingTo != nil {
		p.s.leavingTo.since = time.Now().Add(-time.Hour)
	}
	p.s.updateLeaving()
}

// Next is the screen the arena goes to, and whether it closes the game.
func (p *LeaveProbe) Next() (game.Screen, bool) { return p.s.nextScreen, p.s.exitGame }

// PlayerLogText converts a log line naming the player and the opponent
// to BBCode, for an arena played by playerID against a bot or not.
func PlayerLogText(playerID string, opponentIsBot bool, text string) string {
	s := &Screen{player: ds.Player{ID: playerID}, opponentIsBot: opponentIsBot}
	return s.toBBCode(text)
}

// LogLine is a game log message from the server, for GameLogOf.
type LogLine struct{ Kind, Text string }

// GameLogOf returns the game log an arena played by playerID sends with
// feedback, once the server logged lines.
func GameLogOf(playerID string, at time.Time, lines ...LogLine) []contentclient.GameLogEntry {
	s := &Screen{player: ds.Player{ID: playerID}, logWindow: &gameLogWindow{}}
	for _, l := range lines {
		s.logWindow.messages = append(s.logWindow.messages, logMessage{Time: at, Kind: l.Kind, Text: l.Text})
	}

	return s.GameLog()
}

// MoveStarts queues u's move to first, then its move to second, and tells
// where each of the two moves starts.
func MoveStarts(board ds.Board, u *ds.Unit, first, second ds.HexCoord) (ds.HexCoord, ds.HexCoord) {
	s := &Screen{board: board}
	s.addMoveAnim(s.moveUnitAnim(u, first))
	s.addMoveAnim(s.moveUnitAnim(u, second))

	return s.unitMoveAnimQueue[0][0].from, s.unitMoveAnimQueue[1][0].from
}

// ShowTutorial tells whether a chapter opens at the start of a game.
var ShowTutorial = showTutorial

var BriefingText = briefingText
