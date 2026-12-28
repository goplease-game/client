package crawler

import "github.com/hajimehoshi/ebiten/v2"

// thingUnderCursor returns what a click on the thing under the cursor does, stairs, a shut
// chest or a locked door, and how far down it goes from the middle of its cell; ok is false if the
// party can get to no such thing there.
func (s *Screen) thingUnderCursor() (does string, reach float64, ok bool) {
	if s.overDoor() {
		return "Open door", hexR, true
	}
	if !s.hoverOK || !s.run.CanWalkTo(s.hover) {
		return "", 0, false
	}
	switch l := s.run.Level; {
	case l.IsStairs(s.hover) && l.IsLast() && s.hover == l.Exit:
		return "Leave the dungeon", hexR, true
	case l.IsStairs(s.hover):
		return "Descend", hexR, true
	case s.run.ShutChestAt(s.hover):
		return "Open chest", chestSize / 2, true //nolint:mnd
	default:
		return "", 0, false
	}
}

// drawThingName says under the thing under the cursor what a click there does, as the name of
// one to talk to is told.
func (s *Screen) drawThingName(screen *ebiten.Image) {
	if s.menu != nil || s.run.Fighting() {
		return
	}
	if does, reach, ok := s.thingUnderCursor(); ok {
		x, y := s.cellScreen(s.hover)
		drawName(screen, x, y+reach+nameGap, does)
	}
}
