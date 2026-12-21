package arena

import (
	"image"
	"image/color"

	"github.com/goplease-game/client/asset"
	"github.com/goplease-game/client/ds"
	"github.com/goplease-game/client/sfx"
	"github.com/goplease-game/client/ui"
	"github.com/hajimehoshi/ebiten/v2"
)

const (
	moveDuration   = 30 // frames a move takes, a longer walk aside
	walkStepFrames = 15 // frames per cell of a walk too long for moveDuration
)

// moveUnitAnim creates a movement action using the unit's current position as the starting point.
// Note: This function only constructs the action object; it does NOT play the animation.
// To play the animation, you must add it to the queue: s.addMoveAnim(s.moveUnitAnim(u, to)).
func (s *Screen) moveUnitAnim(u *ds.Unit, to ds.HexCoord) unitMoveAnimAction {
	img := unitImage(u)
	if u.IsDead {
		img = asset.Image(unitKilledPic, 64)
	}

	from := s.queuedPos(u)

	act := unitMoveAnimAction{
		anim:   newMoveAnim(img, s.cellCentrePx(from), s.cellCentrePx(to)),
		unitID: u.ID,
		from:   from,
		to:     to,
	}
	act.anim.origin = s.laidOrigin()

	return act
}

// walkUnitAnim is moveUnitAnim for a unit that walks to the cell on its own
// feet: it goes cell by cell along the shortest path, around other units.
func (s *Screen) walkUnitAnim(u *ds.Unit, to ds.HexCoord) unitMoveAnimAction {
	act := s.moveUnitAnim(u, to)
	act.walks = true
	return act
}

// queuedPos returns where u stands once the moves already queued for it
// have played: u.Pos changes only when a move's animation ends. A move
// queued behind another one starts where that one ends, as when the server
// sends back a unit whose own move it refused.
func (s *Screen) queuedPos(u *ds.Unit) ds.HexCoord {
	pos := u.Pos
	for _, group := range s.unitMoveAnimQueue {
		for _, act := range group {
			if act.unitID == u.ID {
				pos = act.to
			}
		}
	}

	return pos
}

type unitMoveAnimAction struct {
	anim   *unitMoveAnim
	unitID string
	from   ds.HexCoord
	to     ds.HexCoord
	walks  bool // follows the path, see walkUnitAnim
}

// unitMoveAnim holds the state of an in-progress unit movement animation.
type unitMoveAnim struct {
	img     *ebiten.Image
	fromPx  image.Point
	toPx    image.Point
	tick    int
	useLift bool

	// pathPx are the centres of the cells a walking unit goes through, both
	// ends included; empty for a unit that moves straight.
	pathPx []image.Point
	// origin is where the board's cell 0:0 was on screen when the pixels
	// above were worked out: an open board moves with its camera since.
	origin image.Point
}

// newMoveAnim creates a unitMoveAnim and decides whether to use the lift arc.
func newMoveAnim(img *ebiten.Image, fromPx, toPx image.Point) *unitMoveAnim {
	return &unitMoveAnim{
		img:     img,
		fromPx:  fromPx,
		toPx:    toPx,
		tick:    0,
		useLift: fromPx.Y == toPx.Y,
	}
}

// active reports whether the animation is still in progress.
// Safe to call on a nil receiver.
func (a *unitMoveAnim) active() bool {
	return a != nil && a.tick <= a.duration()
}

// duration returns how many frames the move takes.
func (a *unitMoveAnim) duration() int {
	return max(moveDuration, (len(a.pathPx)-1)*walkStepFrames)
}

// update advances the animation frame, capping it at duration + 1.
func (a *unitMoveAnim) update() {
	if a.tick <= a.duration() {
		a.tick++
	}
}

// isDone checks if the animation has safely completed its full duration cycle.
func (a *unitMoveAnim) isDone() bool {
	return a.tick > a.duration()
}

// playingMoves returns the moves on screen now, nil if there are none.
func (s *Screen) playingMoves() []unitMoveAnimAction {
	if len(s.unitMoveAnimQueue) == 0 {
		return nil
	}
	return s.unitMoveAnimQueue[0]
}

// afterMoves runs fn once the moves queued for u have played: at once when
// there are none.
func (s *Screen) afterMoves(u *ds.Unit, fn func()) {
	for _, group := range s.unitMoveAnimQueue {
		for _, act := range group {
			if act.unitID == u.ID {
				s.delayedActions = append(s.delayedActions, delayedAction{
					frames: 1,
					fn:     func() { s.afterMoves(u, fn) },
				})
				return
			}
		}
	}
	fn()
}

// cellTaken tells whether the cell at coord, which u's move ends on, is
// another unit's by now. The server frees a cell before the client has shown
// the unit leave it, so an endless enemy may enter the cell u only passes
// through. A unit still seen teleporting off the cell doesn't hold it.
func (s *Screen) cellTaken(coord ds.HexCoord, u *ds.Unit) bool {
	cell := s.board.Cells[coord]
	return cell != nil && cell.Unit != nil && cell.Unit.ID != u.ID && !s.teleporting[cell.Unit.ID]
}

// isMoving tells whether u is on its way between two cells now.
func (s *Screen) isMoving(u *ds.Unit) bool {
	for _, action := range s.playingMoves() {
		if action.unitID == u.ID {
			return true
		}
	}
	return false
}

// vacatedCells returns the cells the moving units are leaving. They are
// drawn empty, as a moving unit carries its background along; the cells
// themselves are updated once the move is done. A cell another unit has
// entered meanwhile is not among them.
func (s *Screen) vacatedCells() map[ds.HexCoord]bool {
	moves := s.playingMoves()
	if len(moves) == 0 {
		return nil
	}

	vacated := make(map[ds.HexCoord]bool, len(moves))
	for _, action := range moves {
		cell := s.board.Cells[action.from]
		if cell == nil || cell.Unit == nil || cell.Unit.ID == action.unitID {
			vacated[action.from] = true
		}
	}
	return vacated
}

// movingUnitColor returns the background u moves with, the same its cell
// gets when it arrives.
func (s *Screen) movingUnitColor(u *ds.Unit) color.Color {
	if u.ID == s.activeUnitID {
		return s.pulseColor()
	}
	return unitCellColor(u)
}

// drawMoveAnims draws the moving units, each on its own background.
func (s *Screen) drawMoveAnims(screen *ebiten.Image) {
	for _, action := range s.playingMoves() {
		cx, cy := action.anim.currentCentre()
		dx, dy := s.boardShift(action.anim.origin)
		cx, cy = cx+dx, cy+dy
		// In the dark of a dungeon nobody sees a foe walk.
		if s.hiddenAt(cx, cy) {
			continue
		}
		if u := s.unitByID(action.unitID); u != nil {
			ui.DrawHex(screen, cx, cy, s.movingUnitColor(u), boardGridColor)
		}

		img := action.anim.img
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Translate(cx-float64(img.Bounds().Dx())/2, cy-float64(img.Bounds().Dy())/2)
		screen.DrawImage(img, op)
	}
}

// layOutWalks finds the paths of the walking units of group, which is about
// to play. Not earlier: the moves queued before it are on the board only
// now. A unit with no path to its cell moves straight.
func (s *Screen) layOutWalks(group []unitMoveAnimAction) {
	for _, action := range group {
		if action.walks {
			action.anim.pathPx = s.cellCentresPx(s.board.Path(action.from, action.to))
			// The ends too, from the board as it lies now.
			action.anim.fromPx = s.cellCentrePx(action.from)
			action.anim.toPx = s.cellCentrePx(action.to)
			action.anim.origin = s.laidOrigin()
		}
	}
}

func (s *Screen) updateMoveAnimations() {
	if len(s.unitMoveAnimQueue) == 0 {
		return
	}

	currentGroup := s.unitMoveAnimQueue[0]
	allDone := true

	if len(currentGroup) > 0 && currentGroup[0].anim.tick == 0 {
		sfx.Play(moveSound)
		s.layOutWalks(currentGroup)
	}

	for i := range currentGroup {
		if !currentGroup[i].anim.isDone() {
			allDone = false
		}
		currentGroup[i].anim.update()
	}

	if allDone {
		// Collect all destination positions to avoid clearing them.
		toPositions := make(map[ds.HexCoord]bool)
		for _, action := range currentGroup {
			toPositions[action.to] = true
		}

		// A "from" cell another unit took while the move played, as an endless
		// enemy entering it the moment the server freed it, is that unit's.
		left := make([]bool, len(currentGroup))
		for i, action := range currentGroup {
			cell := s.board.Cells[action.from]
			left[i] = cell == nil || cell.Unit == nil || cell.Unit.ID == action.unitID
		}

		// First pass: clear all "from" cells that are not a destination for another unit.
		// Those that are, as when two units swap, only lose the mover's pulse.
		for i, action := range currentGroup {
			if !left[i] {
				continue
			}
			if fromW := s.boardCellWidgets[action.from]; fromW != nil {
				s.removePulseWidget(fromW)
				if toPositions[action.from] {
					continue
				}
				fromW.SetColor(boardCellBgColor)
				fromW.RemoveChildren()
			}
		}

		// Second pass: clear board state for all "from" positions.
		for i, action := range currentGroup {
			if !left[i] {
				continue
			}
			if cell := s.board.Cells[action.from]; cell != nil {
				cell.Unit = nil
			}
		}

		// Third pass: place all units on their destination positions.
		for _, action := range currentGroup {
			u := s.unitByID(action.unitID)
			u.Pos = action.to
			if s.isGoneCorpse(u) { // destroyed right after being moved
				continue
			}
			if s.cellTaken(action.to, u) {
				continue
			}
			if cell := s.board.Cells[action.to]; cell != nil {
				cell.Unit = u
			}
		}

		// Fourth pass: update game logic and render on destination.
		for _, action := range currentGroup {
			u := s.unitByID(action.unitID)
			if s.isGoneCorpse(u) {
				continue
			}

			if s.selectedUnitID == u.ID || !u.IsOpponent {
				s.rebuildQueuePanel()
				s.updateActiveUnitStatusLabel()
				s.updateNextActionLabel()
			}

			if toW := s.boardCellWidgets[action.to]; toW != nil && s.standsOnBoard(u) {
				targetBg := unitCellColor(u)
				toW.SetColor(targetBg)
				toW.RemoveChildren()
				s.buildBoardCard(toW, u)

				if u.ID == s.activeUnitID {
					s.pulseHexWidgets = append(s.pulseHexWidgets, toW)
				}
			}
		}

		sfx.Play(moveSound)
		s.unitMoveAnimQueue = s.unitMoveAnimQueue[1:]
	}
}

// addMoveAnim schedules a group of animations to be executed simultaneously.
func (s *Screen) addMoveAnim(anims ...unitMoveAnimAction) {
	if len(anims) == 0 {
		return
	}

	group := make([]unitMoveAnimAction, len(anims))
	copy(group, anims)

	s.unitMoveAnimQueue = append(s.unitMoveAnimQueue, group)
}

// moveUnitForced plays the movement animation immediately without using a lift arc.
// This is useful for displaying movement animations received from the server or an opponent.
// If you need scheduled animations (e.g., to support simultaneous animations), see moveUnitAnim and addMoveAnim.
func (s *Screen) moveUnitForced(u *ds.Unit, to ds.HexCoord) {
	from := s.queuedPos(u)
	act := unitMoveAnimAction{
		anim: &unitMoveAnim{
			img:     unitImage(u),
			fromPx:  s.cellCentrePx(from),
			toPx:    s.cellCentrePx(to),
			useLift: false,
		},
		unitID: u.ID,
		from:   from,
		to:     to,
	}
	act.anim.origin = s.laidOrigin()

	s.unitMoveAnimQueue = append(s.unitMoveAnimQueue, []unitMoveAnimAction{act})
}

const liftPx = 20.0 // pixels the unit rises above the source cell during the arc

// Motion phase boundaries as fractions of total duration.
const (
	liftEnd   = 0.15 // 0.00–0.15: rise straight up above source cell
	travelEnd = 0.85 // 0.15–0.85: move horizontally at full lift height
	// landEnd = 1.00 // 0.85–1.00: descend onto destination cell.
)

// currentCentre returns the interpolated pixel position of the unit's centre
// for the current animation frame.
//
// When useLift is true the motion has three phases:
//  1. Lift   (0 → liftEnd):         rise above source cell, no X movement.
//  2. Travel (liftEnd → travelEnd): move to destination at constant height.
//  3. Land   (travelEnd → 1):       descend onto destination, no X movement.
//
// When useLift is false (diagonal/vertical move), simple ease-in-out on both axes.
// A walking unit eases in and out of its whole path, see pathPx.
func (a *unitMoveAnim) currentCentre() (cx, cy float64) {
	t := float64(a.tick) / float64(a.duration())
	if t > 1.0 {
		t = 1.0
	}

	if steps := len(a.pathPx) - 1; steps > 0 {
		walked := easeInOut(t) * float64(steps)
		i := min(int(walked), steps-1)
		part := walked - float64(i)
		p, q := a.pathPx[i], a.pathPx[i+1]
		return float64(p.X) + float64(q.X-p.X)*part, float64(p.Y) + float64(q.Y-p.Y)*part
	}

	fx, fy := float64(a.fromPx.X), float64(a.fromPx.Y)
	tx, ty := float64(a.toPx.X), float64(a.toPx.Y)

	if !a.useLift {
		e := easeInOut(t)
		cx = fx + (tx-fx)*e
		cy = fy + (ty-fy)*e
	} else {
		switch {
		case t < liftEnd:
			tPhase := t / liftEnd
			cx = fx
			cy = fy - liftPx*easeInOut(tPhase)

		case t < travelEnd:
			tPhase := (t - liftEnd) / (travelEnd - liftEnd)
			cx = fx + (tx-fx)*easeInOut(tPhase)
			cy = fy - liftPx

		default:
			tPhase := (t - travelEnd) / (1 - travelEnd)
			cx = tx
			cy = ty - liftPx*(1-easeInOut(tPhase))
		}
	}

	return cx, cy
}

// easeInOut applies a smooth cubic ease-in-out curve to t in [0, 1].
func easeInOut(t float64) float64 {
	return t * t * (3 - 2*t)
}

// cellCentresPx returns cellCentrePx of each of coords.
func (s *Screen) cellCentresPx(coords []ds.HexCoord) []image.Point {
	centres := make([]image.Point, len(coords))
	for i, coord := range coords {
		centres[i] = s.cellCentrePx(coord)
	}
	return centres
}

// cellCentrePx returns the screen pixel centre of the hex cell at coord.
// Returns the zero point if the cell does not exist in boardCellWidgets.
func (s *Screen) cellCentrePx(coord ds.HexCoord) image.Point {
	w := s.boardCellWidgets[coord]
	if w == nil {
		return image.Point{}
	}
	rect := w.GetWidget().Rect
	return image.Point{
		X: (rect.Min.X + rect.Max.X) / 2,
		Y: (rect.Min.Y + rect.Max.Y) / 2,
	}
}
