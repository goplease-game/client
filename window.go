package game

import (
	"log"

	"github.com/goplease-game/client/config"
	"github.com/hajimehoshi/ebiten/v2"
)

// windowSaveDelay is how many ticks the window has to keep its size before
// it is saved: half a second, so dragging its edge saves once, at the end.
const windowSaveDelay = 30

// windowState is the window's size, and whether it is maximized; the size
// is the one it has when it is not.
type windowState struct {
	width, height int
	maximized     bool
}

// windowTracker saves the window's size when the player changes it.
type windowTracker struct {
	last windowState
	// wait counts down the ticks until a changed window is saved; 0 when
	// nothing waits.
	wait int
}

// newWindowTracker starts tracking from the window the game opened with.
func newWindowTracker(conf *config.Config) *windowTracker {
	w, h := conf.StartWindowSize()
	maximized := conf.Window != nil && conf.Window.Maximized

	return &windowTracker{last: windowState{width: w, height: h, maximized: maximized}}
}

// step takes the window as it is this tick and reports whether to save it
// now: once it has kept a new state for windowSaveDelay ticks.
func (t *windowTracker) step(now windowState) bool {
	if now != t.last {
		t.last = now
		t.wait = windowSaveDelay

		return false
	}
	if t.wait == 0 {
		return false
	}
	t.wait--

	return t.wait == 0
}

// update saves the window to the config once the player has changed it.
// A full-screen, minimized or browser game has no window of its own to keep.
func (t *windowTracker) update() {
	if config.IsWASM() || ebiten.IsFullscreen() || ebiten.IsWindowMinimized() {
		return
	}

	now := windowState{maximized: ebiten.IsWindowMaximized()}
	if now.maximized {
		// A maximized window fills the screen; the size to keep is the one
		// it goes back to.
		now.width, now.height = t.last.width, t.last.height
	} else {
		now.width, now.height = ebiten.WindowSize()
	}

	if !t.step(now) {
		return
	}

	config.Get().Window = &config.Window{Width: now.width, Height: now.height, Maximized: now.maximized}
	err := config.Save()
	if err != nil {
		log.Printf("save window size: %v", err)
	}
}

// FitWindow shrinks a window size to fit the monitor, for a window saved on
// a bigger one.
func FitWindow(width, height int) (int, int) {
	m := ebiten.Monitor()
	if m == nil {
		return width, height
	}
	mw, mh := m.Size()
	if mw > 0 && width > mw {
		width = mw
	}
	if mh > 0 && height > mh {
		height = mh
	}

	return width, height
}
