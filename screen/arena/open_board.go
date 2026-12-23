package arena

import (
	"cmp"
	"encoding/json"
	"image"
	"image/color"
	"log"
	"math"
	"slices"

	"github.com/ebitenui/ebitenui/widget"
	"github.com/goplease-game/client/ds"
	"github.com/goplease-game/client/sfx"
	"github.com/goplease-game/client/ui"
	server "github.com/goplease-game/game-server"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// camFollow is how much of the way to the unit whose turn it is the camera
// over an open board moves each tick.
const camFollow = 0.12

// boardCam is where the camera over an open board looks: the board pixel,
// from the middle of cell 0:0, at the middle of the board's room on screen.
type boardCam struct {
	x, y float64
	// minX and minY are the top left of the board's cells, as HexLayout
	// lays them out from; set is false until they are worked out.
	minX, minY float64
	set        bool
	// laid is where cell 0:0 was on screen when the cells were last laid out.
	laid image.Point
}

// hexPixel returns where the middle of cell c is on the board, from the
// middle of cell 0:0, as HexLayout lays the cells out.
func hexPixel(c ds.HexCoord) (x, y float64) {
	w := math.Round(math.Sqrt(3) * ui.HexRadius)
	h := math.Round(2 * ui.HexRadius)

	return float64(c.Q)*w + float64(c.R)*w/2, float64(c.R) * h * 3 / 4 //nolint:mnd
}

// updateCam moves the camera over an open board on towards the unit whose
// turn it is, and the board with it.
func (s *Screen) updateCam() {
	if s.cam == nil {
		return
	}
	u := s.unitByID(s.activeUnitID)
	if u == nil {
		return
	}
	tx, ty := hexPixel(u.Pos)
	dx, dy := (tx-s.cam.x)*camFollow, (ty-s.cam.y)*camFollow
	if math.Abs(dx) < 0.01 && math.Abs(dy) < 0.01 { //nolint:mnd
		return
	}
	s.cam.x += dx
	s.cam.y += dy
	s.boardContainerRef.RequestRelayout()
}

// boardCamLayout lays an open board out where the camera looks: cell 0:0
// at the middle of the board's room, less how far the camera has moved.
type boardCamLayout struct {
	s *Screen
}

// PreferredSize implements widget.Layouter: the room the board is shown
// in sets the size, not the board.
func (l *boardCamLayout) PreferredSize(_ []widget.PreferredSizeLocateableWidget) (int, int) {
	return 0, 0
}

// Layout implements widget.Layouter.
func (l *boardCamLayout) Layout(widgets []widget.PreferredSizeLocateableWidget, rect image.Rectangle) {
	cam := l.s.cam
	if !cam.set {
		cam.minX, cam.minY = math.Inf(1), math.Inf(1)
		for c := range l.s.boardCellWidgets {
			x, y := hexPixel(c)
			cam.minX, cam.minY = min(cam.minX, x), min(cam.minY, y)
		}
		cam.set = true
	}
	w := math.Round(math.Sqrt(3) * ui.HexRadius)
	h := math.Round(2 * ui.HexRadius)
	ox, oy := cam.origin(rect)
	cam.laid = image.Pt(int(ox), int(oy))
	x := int(ox + cam.minX - w/2) //nolint:mnd
	y := int(oy + cam.minY - h/2) //nolint:mnd
	for _, wd := range widgets {
		pw, ph := wd.PreferredSize()
		wd.SetLocation(image.Rect(x, y, x+pw, y+ph))
	}
}

// drawOpenBoard draws the cells of an open board that are on screen and in
// sight: only those lit up for something, a move or a target, and the
// units' cells, each with the grid's line round it, which smooths its
// edge as the grid does the round board's. The rest of the board is the
// dungeon's floor under it, Backdrop's to draw.
func (s *Screen) drawOpenBoard(screen *ebiten.Image, vacated map[ds.HexCoord]bool) {
	bounds := screen.Bounds()
	r, g, b, a := boardCellBgColor.RGBA()
	plain := color.RGBA{R: uint8(r >> 8), G: uint8(g >> 8), B: uint8(b >> 8), A: uint8(a >> 8)} //nolint:gosec,mnd // 16-bit to 8-bit
	var outline vector.Path
	for _, cell := range s.sortedCells {
		c := cell.Coord
		if vacated[c] || s.hidden(c) || !cell.GetWidget().Rect.Overlaps(bounds) || cell.Color() == plain {
			continue
		}
		cell.RenderFill(screen)
		cell.AppendHexPath(&outline)
	}

	var opts vector.DrawPathOptions
	opts.AntiAlias = true
	opts.ColorScale.ScaleWithColor(boardGridColor)
	vector.StrokePath(screen, &outline, &vector.StrokeOptions{Width: 1}, &opts)
}

// hidden reports whether cell c of an open board is not drawn as the rest:
// out of sight, see CellShown, or fading out, see drawFading.
func (s *Screen) hidden(c ds.HexCoord) bool {
	return s.unseen(c) || s.fading(c)
}

// unseen reports whether cell c of an open board is out of sight, see
// CellShown.
func (s *Screen) unseen(c ds.HexCoord) bool {
	return s.cam != nil && s.CellShown != nil && !s.CellShown(c)
}

// BoardUnit is a unit on the board and the cell it stands on.
type BoardUnit struct {
	Unit *ds.Unit
	At   ds.HexCoord
}

// BoardUnits returns the units on the board, the fallen with them, each
// with the cell it stands on as the arena knows it.
func (s *Screen) BoardUnits() []BoardUnit {
	var units []BoardUnit
	for c, cell := range s.board.Cells {
		if cell != nil && cell.Unit != nil {
			units = append(units, BoardUnit{Unit: cell.Unit, At: c})
		}
	}

	return units
}

// continueDelay is how many ticks a battle of an adventure won lingers,
// for its last blow to play out, before it goes on.
const continueDelay = 60

// origin returns where on screen the middle of cell 0:0 is, the board
// shown in rect: whole pixels, so the board and what lies under it move
// together.
func (c *boardCam) origin(rect image.Rectangle) (x, y float64) {
	return math.Round(float64(rect.Min.X+rect.Max.X)/2 - c.x), //nolint:mnd
		math.Round(float64(rect.Min.Y+rect.Max.Y)/2 - c.y) //nolint:mnd
}

// camOrigin returns where on screen the middle of an open board's cell 0:0
// is this frame; ok is false before the board has its place on screen.
func (s *Screen) camOrigin() (x, y float64, ok bool) {
	rect := s.boardContainerRef.GetWidget().Rect
	if rect.Empty() {
		return 0, 0, false
	}
	x, y = s.cam.origin(rect)

	return x, y, true
}

// handleEscaped has the adventure go on after a battle the party got away
// from.
func (s *Screen) handleEscaped(data json.RawMessage) {
	var stats server.Stats
	err := json.Unmarshal(data, &stats)
	if err != nil {
		log.Fatal("handleEscaped unmarshal:", err)
	}
	s.matchOver, s.Escaped = true, true
	s.stopTurnTimer()
	if s.OnMatchOver != nil {
		s.OnMatchOver()
	}
	if s.leavingTo != nil {
		s.finishLeaving(s.leavingTo.next)
		return
	}
	s.tellStats(&stats)
	s.continueIn = continueDelay
}

// openCell puts cell c on the board, if it is not on it: a foe out of the
// battle stood there until now.
func (s *Screen) openCell(c ds.HexCoord) {
	if s.board.Cells[c] == nil {
		s.board.Cells[c] = &ds.BoardCell{Coord: c}
	}
	if s.boardCellWidgets[c] != nil {
		return
	}
	cell := s.createCell(c, s.board.Cells[c])
	s.boardCellWidgets[c] = cell
	s.boardWidgetRef.AddChild(cell)
	at, _ := slices.BinarySearchFunc(s.sortedCells, c, func(w *ui.HexCellWidget, c ds.HexCoord) int {
		return cmp.Or(cmp.Compare(w.Coord.R, c.R), cmp.Compare(w.Coord.Q, c.Q))
	})
	s.sortedCells = slices.Insert(s.sortedCells, at, cell)
	s.cam.set = false // the cell may be the leftmost or the topmost now
	s.boardContainerRef.RequestRelayout()
}

// foeJoined shows foe u, which has just joined the battle, where it stood.
// The bell rings as at the start of one, once for a whole pack.
func (s *Screen) foeJoined(u *ds.Unit) {
	s.showUnitOnBoard(u)
	if now := ebiten.Tick(); s.joinedAt != now {
		s.joinedAt = now
		sfx.Play("new_round.ogg")
	}
}

// updateContinue goes on with the adventure once a battle won has
// lingered its continueDelay.
func (s *Screen) updateContinue() {
	if s.continueIn == 0 {
		return
	}
	s.continueIn--
	if s.continueIn == 0 && s.OnContinueScreen != nil {
		s.nextScreen = s.OnContinueScreen()
	}
}

// laidOrigin returns where the board's cell 0:0 is on screen as the cells
// were last laid out; the zero point on a board that does not move.
func (s *Screen) laidOrigin() image.Point {
	if s.cam == nil {
		return image.Point{}
	}

	return s.cam.laid
}

// boardShift returns how far an open board has moved on screen since its
// cell 0:0 was at origin: pixels worked out then are that far off now.
func (s *Screen) boardShift(origin image.Point) (dx, dy float64) {
	if s.cam == nil {
		return 0, 0
	}
	x, y, ok := s.camOrigin()
	if !ok {
		return 0, 0
	}

	return x - float64(origin.X), y - float64(origin.Y)
}

// hiddenAt reports whether the cell under screen pixel (px, py) of an open
// board is out of sight, see CellShown.
func (s *Screen) hiddenAt(px, py float64) bool {
	if s.cam == nil || s.CellShown == nil {
		return false
	}
	ox, oy, ok := s.camOrigin()
	if !ok {
		return false
	}
	w := math.Round(math.Sqrt(3) * ui.HexRadius)
	h := math.Round(2 * ui.HexRadius)
	r := (py - oy) / (h * 3 / 4) //nolint:mnd
	q := (px-ox)/w - r/2         //nolint:mnd

	return s.hidden(roundHex(q, r))
}

// roundHex returns the cell fractional axial coordinates (q, r) fall in.
func roundHex(q, r float64) ds.HexCoord {
	s := -q - r
	rq, rr, rs := math.Round(q), math.Round(r), math.Round(s)
	dq, dr, ds2 := math.Abs(rq-q), math.Abs(rr-r), math.Abs(rs-s)
	switch {
	case dq > dr && dq > ds2:
		rq = -rr - rs
	case dr > ds2:
		rr = -rq - rs
	}

	return ds.HexCoord{Q: int(rq), R: int(rr)}
}

// walkableBoard returns the board as the player's units may walk it: on an
// open board, without the cells CellWalkable keeps them off.
func (s *Screen) walkableBoard() ds.Board {
	if s.cam == nil || s.CellWalkable == nil {
		return s.board
	}
	b := s.board
	b.Cells = make(ds.BoardCells, len(s.board.Cells))
	for c, cell := range s.board.Cells {
		if s.CellWalkable(c) {
			b.Cells[c] = cell
		}
	}

	return b
}

// fadeTicks is how many ticks the foes and the fallen take to fade out
// after a battle won, at the start of its continueDelay.
const fadeTicks = 24

// fading reports whether cell c holds a unit fading out after a battle
// won: a foe, or anyone fallen.
func (s *Screen) fading(c ds.HexCoord) bool {
	if s.continueIn == 0 {
		return false
	}
	cell := s.board.Cells[c]

	return cell != nil && cell.Unit != nil && (cell.Unit.IsOpponent || cell.Unit.IsDead)
}

// drawFading draws the cells fading out after a battle won, their units
// on them, ever fainter until they are gone.
func (s *Screen) drawFading(screen *ebiten.Image) {
	if s.continueIn == 0 {
		return
	}
	alpha := float32(s.continueIn-(continueDelay-fadeTicks)) / fadeTicks
	if alpha <= 0 {
		return
	}
	b := screen.Bounds()
	// A layer of the screen keeps the screen's pixels: the image spans to its
	// far corner.
	if s.fadeImg == nil || s.fadeImg.Bounds().Max != b.Max {
		s.fadeImg = ebiten.NewImage(b.Max.X, b.Max.Y)
	}
	s.fadeImg.Clear()
	var outline vector.Path
	for _, cell := range s.sortedCells {
		c := cell.Coord
		if !s.fading(c) || s.unseen(c) || !cell.GetWidget().Rect.Overlaps(b) {
			continue
		}
		cell.RenderFill(s.fadeImg)
		cell.AppendHexPath(&outline)
	}
	var opts vector.DrawPathOptions
	opts.AntiAlias = true
	opts.ColorScale.ScaleWithColor(boardGridColor)
	vector.StrokePath(s.fadeImg, &outline, &vector.StrokeOptions{Width: 1}, &opts)
	for _, cell := range s.sortedCells {
		if s.fading(cell.Coord) && !s.unseen(cell.Coord) {
			cell.RenderUnitLayer(s.fadeImg)
			cell.RenderHUDLayer(s.fadeImg)
		}
	}

	op := &ebiten.DrawImageOptions{}
	op.ColorScale.ScaleAlpha(alpha)
	screen.DrawImage(s.fadeImg, op)
}

// boardLayer returns what of screen the board is drawn on: on an open
// board, the room between the top bar and the bottom ones, so the board
// slides under them; the whole screen on any other.
func (s *Screen) boardLayer(screen *ebiten.Image) *ebiten.Image {
	if s.cam == nil || s.boardContainerRef == nil {
		return screen
	}
	area := s.boardContainerRef.GetWidget().Rect.Intersect(screen.Bounds())
	if area.Empty() {
		return screen
	}
	sub, ok := screen.SubImage(area).(*ebiten.Image)
	if !ok {
		return screen
	}

	return sub
}
