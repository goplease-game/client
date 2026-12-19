// Package tutorial defines tutorial step sequences and trigger events
// used to guide the player through game mechanics.
package tutorial

import "slices"

// TriggerEvent is a game event that unlocks the next tutorial step.
type TriggerEvent int

const (
	// TriggerNone means the step advances immediately on button press.
	TriggerNone TriggerEvent = iota

	// TriggerPlayUnit unlocks the step when the first play_unit message is received,
	// indicating that the placement phase is complete and the first unit is active.
	TriggerPlayUnit

	// TriggerUnitMoved unlocks the step when one of the player's own units
	// moves on the board.
	TriggerUnitMoved
)

// HighlightTarget identifies a UI element to highlight after a step is acknowledged.
type HighlightTarget int

// Highlight targets.
const (
	HighlightNone HighlightTarget = iota
	HighlightUnitPanel
	HighlightQueue
	HighlightAbilityPanel
	HighlightMoveButton
	HighlightEndTurn
)

// Chapter is a named sequence of steps shown over a game: a tutorial lesson,
// or a scenario's briefing.
type Chapter struct {
	// ID is what the player's config remembers the chapter by once it is
	// done. The player never sees it; changing one loses their progress.
	ID string
	// Name is the chapter's heading, as the player sees it.
	Name  string
	Steps []Step
	// Briefing makes the chapter a scenario's briefing, not a lesson. It shows
	// at the start of every game of the scenario until the player wins one,
	// whatever the tutorial settings, and skipping it hides it for that game
	// only. A lesson shows until it is done, unless tutorials are skipped.
	Briefing bool
	// Objectives are what a scenario asks of the player to win, one each. The
	// chapter ends with a step that lists them, and the arena can show them
	// at any time during the game.
	Objectives []Objective
}

// ObjectivesTitle heads the list of a scenario's objectives.
const ObjectivesTitle = "Scenario Objectives"

// Objective is one thing a scenario asks of the player to win.
type Objective struct {
	Text string
	// FailedBy is the way of losing that breaks the objective: a game lost
	// so ends with it marked failed. LossNone for an objective that is
	// simply not met when the game is lost.
	FailedBy Loss
}

// Loss is a way to lose a scenario.
type Loss int

// The ways to lose.
const (
	// LossNone is no particular way: the player surrendered, say.
	LossNone Loss = iota
	// LossHeroDied is a loss to one of the player's heroes dying.
	LossHeroDied
)

// ObjectiveState is where an objective stands.
type ObjectiveState int

// Where an objective can stand.
const (
	// ObjectivePending is an objective not met, nor failed: during the
	// game, or one a loss leaves unmet.
	ObjectivePending ObjectiveState = iota
	ObjectiveMet
	ObjectiveFailed
)

// ObjectiveStates says where each objective stands when the game is over:
// a win meets them all; a loss fails those it breaks and leaves the rest
// unmet.
func ObjectiveStates(objectives []Objective, won bool, loss Loss) []ObjectiveState {
	states := make([]ObjectiveState, len(objectives))
	for i, o := range objectives {
		switch {
		case won:
			states[i] = ObjectiveMet
		case loss != LossNone && o.FailedBy == loss:
			states[i] = ObjectiveFailed
		}
	}
	return states
}

// SkipLabel is the text of the button that closes the chapter early.
func (c Chapter) SkipLabel() string {
	if c.Briefing {
		return "Skip"
	}
	return "Skip tutorial"
}

// AllSteps returns the chapter's steps and then, if it has objectives, a
// step that lists them: they are always the last thing the player reads.
func (c Chapter) AllSteps() []Step {
	if len(c.Objectives) == 0 {
		return c.Steps
	}

	anchor := AnchorCenter
	if n := len(c.Steps); n > 0 {
		anchor = c.Steps[n-1].Anchor // the panel stays where it was
	}

	return append(slices.Clone(c.Steps), Step{
		Title:      ObjectivesTitle,
		Objectives: c.Objectives,
		ButtonText: "Start",
		Anchor:     anchor,
	})
}

// Step is a single tutorial message shown to the player during a game session.
type Step struct {
	// Title, if set, heads the step in place of the chapter's name.
	Title   string
	Message string
	// Objectives, if set, are listed under the message, one a row.
	Objectives []Objective

	ButtonText string
	Highlight  HighlightTarget
	WaitFor    TriggerEvent
	Anchor     AnchorTarget
}

// AnchorTarget defines where the tutorial overlay is positioned on screen.
type AnchorTarget int

// Anchor targets.
const (
	AnchorBottomRight AnchorTarget = iota // default
	AnchorTopLeft
	AnchorTopCenter
	AnchorTopRight
	AnchorCenterLeft
	AnchorCenter
	AnchorCenterRight
	AnchorBottomLeft
	AnchorBottomCenter
)
