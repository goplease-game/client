package arena

import (
	"image"
	"image/color"
	"math"

	uiimage "github.com/ebitenui/ebitenui/image"
	"github.com/goplease-game/client/ui"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

const (
	// deployReminderDelay is how long the player may wait in the deploy
	// phase before the hand panel first blinks.
	deployReminderDelay = 5 * ebiten.DefaultTPS
	// deployReminderRepeat is the pause after a round of blinks before the
	// next one, if the player still has not started deploying.
	deployReminderRepeat = 6 * ebiten.DefaultTPS
	// deployReminderBlinkTicks is the length of one blink, dark to bright and back.
	deployReminderBlinkTicks = ebiten.DefaultTPS * 7 / 10
	// deployReminderBlinks is how many blinks make one reminder.
	deployReminderBlinks = 2

	deployReminderBlinkDuration = deployReminderBlinks * deployReminderBlinkTicks
	deployReminderCycle         = deployReminderBlinkDuration + deployReminderRepeat
)

// The brightest colours the hand panel and its cards reach while blinking:
// their own backgrounds blended towards the game's gold pulse colour.
var (
	deployReminderPanelColor = ui.LerpColor(unitPanelBgColor, unitPulseColor1, 0.55)
	deployReminderCardColor  = ui.LerpColor(unitCardBgColor, unitPulseColor1, 0.4)
)

// deployReminderLevel returns how far the hand panel is towards the reminder
// colour (0 = normal background, 1 = full reminder colour) after idleTicks
// ticks in the deploy phase without the player starting to deploy.
//
// Nothing happens for deployReminderDelay; then the panel blinks quickly
// deployReminderBlinks times, rests for deployReminderRepeat, and blinks
// again, for as long as the player stays idle. Each blink starts and ends at
// the normal background.
func deployReminderLevel(idleTicks int) float64 {
	if idleTicks < deployReminderDelay {
		return 0
	}
	elapsed := (idleTicks - deployReminderDelay) % deployReminderCycle
	if elapsed >= deployReminderBlinkDuration {
		return 0
	}
	phase := float64(elapsed) / deployReminderBlinkTicks
	return (1 - math.Cos(2*math.Pi*phase)) / 2
}

// deployPending reports whether the player is expected to deploy a unit now:
// the hand panel is shown and no unit was placed this turn.
func (s *Screen) deployPending() bool {
	return s.ready && !s.unitPlacedThisTurn && s.unitPanelIn && s.unitPanelRef != nil
}

// inputActivity tells whether the player did anything since the last tick:
// moved the cursor, or pressed a key, mouse button or screen, or scrolled.
type inputActivity struct {
	cursor image.Point
	known  bool // cursor holds a real position
}

// seen records this tick's cursor position and reports whether it moved or
// pressed is set. The first call only records the position.
func (a *inputActivity) seen(cursor image.Point, pressed bool) bool {
	moved := a.known && cursor != a.cursor
	a.cursor = cursor
	a.known = true
	return moved || pressed
}

// playerInputThisTick reports whether the player used the mouse, keyboard or
// touch screen this tick.
func (s *Screen) playerInputThisTick() bool {
	pressed := len(inpututil.AppendJustPressedKeys(nil)) > 0 ||
		len(inpututil.AppendJustPressedTouchIDs(nil)) > 0 ||
		inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) ||
		inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonRight) ||
		inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonMiddle)
	if wx, wy := ebiten.Wheel(); wx != 0 || wy != 0 {
		pressed = true
	}
	x, y := ebiten.CursorPosition()
	return s.deployInput.seen(image.Pt(x, y), pressed)
}

// updateDeployReminder blinks the hand panel while the player idles in the
// deploy phase, in every arena game. Any input from the player stops the blink
// and starts the idle count again, and so do a unit drag and the tutorial
// overlay. input tells whether the player used any input this tick.
func (s *Screen) updateDeployReminder(input bool) {
	if !s.deployPending() || s.handDragging || s.tutorialOverlay.IsVisible() || input {
		s.deployIdleTicks = 0
		s.stopDeployReminder()
		return
	}

	s.deployIdleTicks++
	level := deployReminderLevel(s.deployIdleTicks)
	if level == 0 {
		s.stopDeployReminder()
		return
	}

	s.deployReminderOn = true
	s.paintHand(
		ui.LerpColor(unitPanelBgColor, deployReminderPanelColor, level),
		ui.LerpColor(unitCardBgColor, deployReminderCardColor, level),
	)
}

// onHandDragStart is called when the player starts dragging a unit card: the
// reminder stops at once and waits until the drag is over. The cursor is
// hidden meanwhile (see Update).
func (s *Screen) onHandDragStart() {
	s.handDragging = true
	s.deployIdleTicks = 0
	s.stopDeployReminder()
}

// onHandDragEnd is called when a unit drag ends, dropped or cancelled.
func (s *Screen) onHandDragEnd() {
	s.handDragging = false
}

// handCardBgColor is the background a hand card returns to when the cursor
// leaves it: the current blink colour while the reminder runs.
func (s *Screen) handCardBgColor() color.Color {
	if !s.deployReminderOn {
		return unitCardBgColor
	}
	return ui.LerpColor(unitCardBgColor, deployReminderCardColor, deployReminderLevel(s.deployIdleTicks))
}

// stopDeployReminder restores the hand panel and card backgrounds if they
// were blinking.
func (s *Screen) stopDeployReminder() {
	if !s.deployReminderOn {
		return
	}
	s.deployReminderOn = false
	s.paintHand(unitPanelBgColor, unitCardBgColor)

	// A tutorial step may have just highlighted the panel; put that back.
	s.refreshTutorialStep()
}

// paintHand sets the hand panel background and every card's background,
// except the card under the cursor, which keeps its hover colour.
func (s *Screen) paintHand(panel, card color.Color) {
	if s.unitPanelRef == nil {
		return
	}
	s.unitPanelRef.SetBackgroundImage(uiimage.NewNineSliceColor(panel))

	cardImg := uiimage.NewNineSliceColor(card)
	for _, c := range s.unitCards {
		if c != s.hoveredHandCard {
			c.SetBackgroundImage(cardImg)
		}
	}
}
