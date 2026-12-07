package arena

import (
	"image"

	"github.com/goplease-game/client/config"
	"github.com/goplease-game/client/ds"
)

// Internals the arena_test package tests.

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
