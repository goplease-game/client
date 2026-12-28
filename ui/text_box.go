package ui

import (
	stdimage "image"
	"image/color"
	"log"
	"math"
	"runtime"
	"unicode/utf8"

	"github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/goplease-game/client/clipboard"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/exp/textinput"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	textBoxPadding = 8
	// textBoxBlink is how many ticks the caret stays shown, then hidden.
	textBoxBlink = 30
	// A key held down starts repeating after textBoxRepeatDelay ticks, then
	// acts every textBoxRepeatEvery ticks.
	textBoxRepeatDelay = 30
	textBoxRepeatEvery = 3
	// textBoxClickTicks is how soon a click must follow the last one to
	// make a double or triple click.
	textBoxClickTicks = 30
	// textBoxDragScrollEvery is how often, in ticks, dragging a selection
	// past the top or bottom scrolls a line.
	textBoxDragScrollEvery = 4
	// textBoxWheelLines is how many lines one wheel notch scrolls.
	textBoxWheelLines = 3
	textBoxCaretWidth = 2
	// textBoxSliderWidth and textBoxSliderGap size the scrollbar and the
	// space between it and the text.
	textBoxSliderWidth = 4
	textBoxSliderGap   = 6
)

// TextBoxExtraW is how much wider a TextBox is than its text area.
const TextBoxExtraW = textBoxSliderGap + textBoxSliderWidth + 2*textBoxPadding

var (
	textBoxBgColor          = RGBFromHex("3c5064")
	textBoxTextColor        = color.Color(color.White)
	textBoxPlaceholderColor = RGBFromHex("9aa8b5")
	textBoxSelectionColor   = RGBFromHex("4f7fae")
)

// TextBox is a multi-line text field, which ebitenui does not have. It
// takes what the player types while it is in a UI being updated: there is
// no focus, so it is for a window with no other text input, see FocusTextBox for
// one with. Call Release when the window closes.
//
// Text wraps to the box's width and scrolls, with a scrollbar when it does
// not fit. The player can place the caret and select with the mouse (a
// double click selects a word, a triple click a paragraph) and the
// keyboard: arrows, Home and End, Page Up and Page Down, with Shift to
// select and Ctrl (Alt on macOS) to move by word; Ctrl+A, Ctrl+C, Ctrl+X
// and Ctrl+V (Cmd on macOS) select all, copy, cut and paste. Typing goes
// through the platform's input method, so IMEs work too.
type TextBox struct {
	*widget.Container

	// OnChange runs after the text changed by typing, deleting or pasting.
	OnChange func(text string)
	// Disabled stops it taking input, such as while its text is being sent.
	Disabled bool
	// blurred is set while a FocusTextBox is without the focus: it takes no typing.
	blurred bool

	edit        textEdit
	face        text.Face
	lineH       float64
	textW       float64
	visLines    int
	placeholder string
	slider      *widget.Slider

	// composer feeds typing in; composition is the text the IME is still
	// composing, shown at the caret but not yet part of the text, and
	// compCaret the IME's caret inside it.
	composer    textinput.Composer
	composition string
	compCaret   int
	// imeStart and imeEnd are the bytes of the text the IME session was
	// given around the caret, which a commit may replace.
	imeStart, imeEnd int

	// spans are the wrapped lines of rendered, the text with the
	// composition in, as last laid out.
	spans    []lineSpan
	rendered string
	laidOut  bool
	// top is the first line shown.
	top int
	// sliderTop is the value last put into the slider; a different one
	// there means the player moved it.
	sliderTop int
	// wheelLines is wheel scrolling not applied yet, in lines: a touchpad
	// sends a fraction of a line at a time. wheeled is set when the wheel
	// scrolled in the last update.
	wheelLines float64
	wheeled    bool
	// goalX is where Up and Down keep the caret across lines of different
	// lengths; negative when not moving up or down.
	goalX float64

	// edited and caretMoved are set during an update when the text or the
	// caret changed.
	edited, caretMoved bool

	pasted chan string
	chars  []rune
	// frame counts updates; ticks does too, but restarts whenever the caret
	// moves, to keep it shown.
	frame, ticks int

	dragging   bool
	lastClick  int
	clicks     int
	clickPoint stdimage.Point
}

// NewTextBox creates a text box whose text area is width pixels wide and
// shows that many lines of text of the given size. It holds at most maxLen
// characters.
func NewTextBox(width, lines int, size float64, maxLen int, placeholder string) *TextBox {
	face := TextFace(size)
	m := face.Metrics()

	b := &TextBox{
		edit:        textEdit{maxLen: maxLen},
		face:        face,
		lineH:       math.Ceil(m.HAscent + m.HDescent + m.HLineGap),
		textW:       float64(width),
		visLines:    lines,
		placeholder: placeholder,
		goalX:       -1,
		pasted:      make(chan string, 1),
		lastClick:   -textBoxClickTicks,
	}

	b.composer.OnNewSession = b.onNewSession
	b.composer.OnComposition = b.onComposition
	b.composer.OnCommit = b.onCommit

	b.slider = widget.NewSlider(
		widget.SliderOpts.Orientation(widget.DirectionVertical),
		widget.SliderOpts.Images(ScrollTrackImage(), ScrollHandleImage()),
		// For a vertical slider the minimum handle size is also its width.
		widget.SliderOpts.MinHandleSize(textBoxSliderWidth),
		widget.SliderOpts.PageSizeFunc(b.sliderPage),
		// Arrows move the caret, not the scrollbar.
		widget.SliderOpts.DisableDefaultKeys(true),
		// No ChangedHandler: the slider fires it from Render and ebitenui
		// runs it at the end of the next Update, with the value of a frame
		// before, which would undo the scrolling done since. followSlider
		// reads the slider instead.
		widget.SliderOpts.WidgetOpts(
			widget.WidgetOpts.MinSize(textBoxSliderWidth, 0),
			widget.WidgetOpts.LayoutData(widget.AnchorLayoutData{
				HorizontalPosition: widget.AnchorLayoutPositionEnd,
				StretchVertical:    true,
			}),
		),
	)

	b.Container = widget.NewContainer(
		widget.ContainerOpts.BackgroundImage(image.NewNineSliceColor(textBoxBgColor)),
		widget.ContainerOpts.Layout(widget.NewAnchorLayout(
			widget.AnchorLayoutOpts.Padding(widget.NewInsetsSimple(textBoxPadding)),
		)),
		widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.MinSize(
			width+TextBoxExtraW,
			int(b.lineH)*lines+2*textBoxPadding,
		)),
	)
	b.AddChild(b.slider)
	b.layout()
	b.syncSlider()

	return b
}

// ScrollTrackImage is the look of a scrollbar's track.
func ScrollTrackImage() *widget.SliderTrackImage {
	idle := image.NewNineSliceColor(RGBFromHex("#2A3540"))
	return &widget.SliderTrackImage{
		Idle:     idle,
		Hover:    idle,
		Disabled: idle,
	}
}

// ScrollHandleImage is the look of a scrollbar's handle.
func ScrollHandleImage() *widget.ButtonImage {
	idle := image.NewNineSliceColor(MenuButtonBgColor)
	hover := image.NewNineSliceColor(MenuButtonHoverBgColor)
	return &widget.ButtonImage{
		Idle:    idle,
		Hover:   hover,
		Pressed: hover,
	}
}

// Text returns the text typed so far.
func (b *TextBox) Text() string {
	return b.edit.text
}

// SetText replaces the text, cutting it to the box's limit, and puts the
// caret at its end.
func (b *TextBox) SetText(s string) {
	b.composer.Cancel()
	b.composition = ""
	b.edit.text = cleanText(s, b.edit.maxLen)
	b.edit.moveTo(len(b.edit.text), false)
	b.goalX = -1
	b.layout()
	b.scrollToCaret()
	b.syncSlider()
}

// Release ends typing into the box, keeping what the IME was still
// composing. Call it when the box goes away: the platform's text input
// stays on otherwise, such as the on-screen keyboard.
func (b *TextBox) Release() {
	b.edited = false
	b.confirm()
	b.composition = ""
	if b.edited && b.OnChange != nil {
		b.OnChange(b.Text())
	}
	b.edited = false
}

// Update takes the player's typing and mouse, then updates the box as a
// container.
func (b *TextBox) Update(updObj *widget.UpdateObject) {
	b.frame++
	b.ticks++
	b.edited, b.caretMoved = false, false
	b.followSlider()

	switch {
	case b.Disabled:
		b.composer.Cancel()
		b.composition = ""
		b.dragging = false
		b.wheeled = false
	case b.blurred:
		b.handleMouse() // only the wheel: a click brings the focus
	default:
		b.handleInput()
	}

	b.layout()
	if b.caretMoved || b.edited {
		b.ticks = 0 // keep the caret shown while typing
		b.scrollToCaret()
	}
	b.syncSlider()

	if b.edited && b.OnChange != nil {
		b.OnChange(b.Text())
	}

	b.Container.Update(updObj)
}

// Render draws the box, then the selection, the text and the caret.
func (b *TextBox) Render(screen *ebiten.Image) {
	b.Container.Render(screen)

	r := b.textRect()
	dst, ok := screen.SubImage(r).(*ebiten.Image)
	if !ok {
		return
	}
	caretOn := !b.Disabled && !b.blurred && (b.ticks/textBoxBlink)%2 == 0 //nolint:mnd

	if b.rendered == "" {
		b.drawText(dst, b.placeholder, r.Min.X, r.Min.Y, textBoxPlaceholderColor)
		if caretOn {
			b.drawCaret(dst, float32(r.Min.X), float32(r.Min.Y))
		}
		return
	}

	selA, selB := b.edit.selection()
	if b.composition != "" {
		selA, selB = 0, 0 // the selection gives way to what is composed
	}
	compA, compB := selA, selA
	if b.composition != "" {
		compA, _ = b.edit.selection()
		compB = compA + len(b.composition)
	}

	spaceW := text.AdvanceAt(" ", 1, b.face)
	for li := b.top; li < min(b.top+b.visLines, len(b.spans)); li++ {
		sp := b.spans[li]
		x := float32(r.Min.X)
		y := float32(r.Min.Y) + float32(float64(li-b.top)*b.lineH)

		// The selection, with a space's width more where it takes in the
		// new line.
		if a, z := max(selA, sp.start), min(selB, sp.end); a < z || selA <= sp.end && selB > sp.end {
			x0 := x + float32(b.advance(sp.start, a))
			x1 := x + float32(b.advance(sp.start, max(a, z)))
			if selB > sp.end && sp.hard {
				x1 += float32(spaceW)
			}
			vector.FillRect(dst, x0, y, x1-x0, float32(b.lineH), textBoxSelectionColor, false)
		}

		b.drawText(dst, b.rendered[sp.start:sp.end], r.Min.X, int(y), textBoxTextColor)

		// What the IME is composing is underlined.
		if a, z := max(compA, sp.start), min(compB, sp.end); a < z {
			x0 := x + float32(b.advance(sp.start, a))
			x1 := x + float32(b.advance(sp.start, z))
			vector.FillRect(dst, x0, y+float32(b.lineH)-2, x1-x0, 1, textBoxTextColor, false)
		}
	}

	if caretOn {
		caret := b.renderedCaret()
		li := b.lineOf(caret)
		if li >= b.top && li < b.top+b.visLines {
			sp := b.spans[li]
			b.drawCaret(dst,
				float32(r.Min.X)+float32(b.advance(sp.start, caret)),
				float32(r.Min.Y)+float32(float64(li-b.top)*b.lineH))
		}
	}
}

// handleInput applies this tick's pasting, typing, keys and mouse.
func (b *TextBox) handleInput() {
	select {
	case s := <-b.pasted:
		b.confirm()
		b.change(b.edit.insert(s))
	default:
	}

	// A browser starts the input session only on the next key or click
	// after it is asked for, so what is typed before goes to the game's
	// canvas as plain characters; take those, first, as they came first.
	// Elsewhere the session gets every character, and they also arrive
	// here, so not there.
	if runtime.GOOS == "js" {
		b.chars = ebiten.AppendInputChars(b.chars[:0])
		if len(b.chars) > 0 {
			b.confirm()
			b.change(b.edit.insert(string(b.chars)))
		}
	}

	composing := b.composition != ""
	handled, err := b.composer.Update()
	if err != nil {
		log.Printf("[ui] text input: %v", err)
	}
	// Keys the IME took for composing are not the box's. A plain commit
	// in the same tick as a key, as when typing fast, leaves the key ours.
	if !handled || !composing && b.composition == "" {
		b.handleKeys()
	}
	b.handleMouse()
}

// confirm commits what the IME is composing, before an edit or a caret
// move of the box's own, and lays the text out again for it.
func (b *TextBox) confirm() {
	b.composer.Confirm()
	b.layout()
}

// change records an edit that did or did not change the text.
func (b *TextBox) change(changed bool) {
	if changed {
		b.edited = true
		b.caretMoved = true
		b.goalX = -1
	}
}

// moveCaret moves the caret to pos, extending the selection with extend.
func (b *TextBox) moveCaret(pos int, extend bool) {
	b.edit.moveTo(pos, extend)
	b.caretMoved = true
	b.goalX = -1
}

func (b *TextBox) handleKeys() {
	b.layout()
	ctrl := ebiten.IsKeyPressed(ebiten.KeyControl) || ebiten.IsKeyPressed(ebiten.KeyMeta)
	// On macOS moving by word is Option (Alt), as Cmd is for commands.
	word := ebiten.IsKeyPressed(ebiten.KeyControl) || ebiten.IsKeyPressed(ebiten.KeyAlt)
	shift := ebiten.IsKeyPressed(ebiten.KeyShift)

	// The first key that acts wins, edits before moves before commands.
	if b.handleEditKeys(word) || b.handleMoveKeys(ctrl, word, shift) {
		return
	}
	b.handleCommandKeys(ctrl)
}

// handleEditKeys applies Enter, Backspace and Delete, by word with word,
// and reports whether one of them acted.
func (b *TextBox) handleEditKeys(word bool) bool {
	e := &b.edit
	switch {
	case repeating(ebiten.KeyEnter) || repeating(ebiten.KeyNumpadEnter):
		b.confirm()
		b.change(e.insert("\n"))
	case repeating(ebiten.KeyBackspace):
		b.confirm()
		b.change(e.deleteBackward(word))
	case repeating(ebiten.KeyDelete):
		b.confirm()
		b.change(e.deleteForward(word))
	default:
		return false
	}

	return true
}

// handleMoveKeys moves the caret by the arrows, Page Up and Down, Home and
// End, selecting with shift, and reports whether one of them acted.
func (b *TextBox) handleMoveKeys(ctrl, word, shift bool) bool {
	e := &b.edit
	switch {
	case repeating(ebiten.KeyLeft):
		b.confirm()
		switch {
		case e.hasSelection() && !shift:
			a, _ := e.selection()
			b.moveCaret(a, false)
		case word:
			b.moveCaret(prevWord(e.text, e.caret), shift)
		case e.caret > 0:
			b.moveCaret(prevRune(e.text, e.caret), shift)
		}
	case repeating(ebiten.KeyRight):
		b.confirm()
		switch {
		case e.hasSelection() && !shift:
			_, z := e.selection()
			b.moveCaret(z, false)
		case word:
			b.moveCaret(nextWord(e.text, e.caret), shift)
		case e.caret < len(e.text):
			b.moveCaret(nextRune(e.text, e.caret), shift)
		}
	case repeating(ebiten.KeyUp):
		b.confirm()
		b.moveLines(-1, shift)
	case repeating(ebiten.KeyDown):
		b.confirm()
		b.moveLines(1, shift)
	case repeating(ebiten.KeyPageUp):
		b.confirm()
		b.moveLines(-b.visLines, shift)
	case repeating(ebiten.KeyPageDown):
		b.confirm()
		b.moveLines(b.visLines, shift)
	case inpututil.IsKeyJustPressed(ebiten.KeyHome):
		b.confirm()
		if ctrl {
			b.moveCaret(0, shift)
		} else {
			b.moveCaret(b.spans[b.lineOf(e.caret)].start, shift)
		}
	case inpututil.IsKeyJustPressed(ebiten.KeyEnd):
		b.confirm()
		if ctrl {
			b.moveCaret(len(e.text), shift)
		} else {
			b.moveCaret(b.lineEnd(b.lineOf(e.caret)), shift)
		}
	default:
		return false
	}

	return true
}

// handleCommandKeys applies select all, copy, cut and paste, with ctrl.
func (b *TextBox) handleCommandKeys(ctrl bool) {
	e := &b.edit
	switch {
	case ctrl && inpututil.IsKeyJustPressed(ebiten.KeyA):
		b.confirm()
		e.selectAll()
		b.caretMoved = true
	case ctrl && inpututil.IsKeyJustPressed(ebiten.KeyC):
		if e.hasSelection() {
			clipboard.Write(e.selectedText())
		}
	case ctrl && inpututil.IsKeyJustPressed(ebiten.KeyX):
		b.confirm()
		if e.hasSelection() {
			clipboard.Write(e.selectedText())
			b.change(e.insert(""))
		}
	case ctrl && inpututil.IsKeyJustPressed(ebiten.KeyV):
		// The browser hands the clipboard over later, on its own goroutine.
		clipboard.Read(func(s string) {
			select {
			case b.pasted <- s:
			default:
			}
		})
	}
}

// repeating reports whether key was just pressed, or is held down long
// enough to act again this tick.
func repeating(key ebiten.Key) bool {
	// JustPressed catches a tap shorter than a tick, which the duration misses.
	d := inpututil.KeyPressDuration(key)
	return inpututil.IsKeyJustPressed(key) ||
		d >= textBoxRepeatDelay && (d-textBoxRepeatDelay)%textBoxRepeatEvery == 0
}

// moveLines moves the caret n lines down (up when negative), keeping it
// as near as it can to where it was across the line.
func (b *TextBox) moveLines(n int, extend bool) {
	b.layout()
	li := b.lineOf(b.edit.caret)
	if b.goalX < 0 {
		b.goalX = b.advance(b.spans[li].start, b.edit.caret)
	}
	goal := b.goalX

	switch target := li + n; {
	case target < 0:
		b.moveCaret(0, extend)
	case target >= len(b.spans):
		b.moveCaret(len(b.edit.text), extend)
	default:
		b.moveCaret(b.offsetInLine(target, goal), extend)
	}
	b.goalX = goal
}

func (b *TextBox) handleMouse() {
	b.layout()
	x, y := ebiten.CursorPosition()
	p := stdimage.Pt(x, y)
	box := b.GetWidget().Rect

	_, wy := ebiten.Wheel()
	b.wheeled = wy != 0 && p.In(box)
	if b.wheeled {
		b.scrollWheel(wy)
	}

	if inpututil.IsMouseButtonJustReleased(ebiten.MouseButtonLeft) {
		b.dragging = false
	}

	// The text area with the padding around it; the scrollbar is not in it.
	textArea := box
	textArea.Max.X = b.textRect().Max.X + textBoxSliderGap/2 //nolint:mnd
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) && p.In(textArea) {
		b.press(p)
		return
	}

	if b.dragging && ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) {
		r := b.textRect()
		// Past the top or bottom the selection scrolls, at a pace one can
		// follow.
		if (y < r.Min.Y || y >= r.Max.Y) && b.frame%textBoxDragScrollEvery != 0 {
			return
		}
		pos := b.offsetAt(p)
		if pos != b.edit.caret {
			b.edit.moveTo(pos, true)
			b.caretMoved = true
			b.goalX = -1
		}
	}
}

// press handles a click in the text: it places the caret, or with Shift
// extends the selection; a double click selects a word and a triple click
// a paragraph.
func (b *TextBox) press(p stdimage.Point) {
	b.confirm()
	b.layout()

	near := abs(p.X-b.clickPoint.X) <= 4 && abs(p.Y-b.clickPoint.Y) <= 4 //nolint:mnd
	if b.frame-b.lastClick <= textBoxClickTicks && near {
		b.clicks++
	} else {
		b.clicks = 1
	}
	b.lastClick, b.clickPoint = b.frame, p

	pos := b.offsetAt(p)
	switch b.clicks {
	case 1:
		b.moveCaret(pos, ebiten.IsKeyPressed(ebiten.KeyShift))
		b.dragging = true
	case 2: //nolint:mnd
		b.edit.selectRange(wordAt(b.edit.text, pos))
		b.caretMoved = true
		b.dragging = false
	default:
		b.edit.selectRange(paragraphAt(b.edit.text, pos))
		b.caretMoved = true
		b.dragging = false
	}
}

func abs(n int) int {
	return max(n, -n)
}

// textRect is where the text is drawn, in screen pixels.
func (b *TextBox) textRect() stdimage.Rectangle {
	r := b.GetWidget().Rect
	minX, minY := r.Min.X+textBoxPadding, r.Min.Y+textBoxPadding

	return stdimage.Rect(minX, minY, minX+int(b.textW), minY+int(b.lineH)*b.visLines)
}

// offsetAt returns the text offset nearest to the screen point p. Above
// or below the text it is on the line before or after the first shown.
func (b *TextBox) offsetAt(p stdimage.Point) int {
	r := b.textRect()
	li := b.top + int(math.Floor(float64(p.Y-r.Min.Y)/b.lineH))
	switch {
	case li < 0:
		return 0
	case li >= len(b.spans):
		return len(b.edit.text)
	}

	return b.offsetInLine(li, float64(p.X-r.Min.X))
}

// offsetInLine returns the offset in line li whose position is nearest to
// x pixels from the line's start.
func (b *TextBox) offsetInLine(li int, x float64) int {
	sp := b.spans[li]
	last := b.lineEnd(li)

	best, prevX := sp.start, 0.0
	for i := sp.start; i < last; {
		next := nextRune(b.edit.text, i)
		nextX := b.advance(sp.start, next)
		if x < (prevX+nextX)/2 { //nolint:mnd
			return i
		}
		best, prevX = next, nextX
		i = next
	}

	return best
}

// lineEnd returns the last caret position on line li: its end, or for a
// line that wraps on, before its last character, since its end is where
// the next line starts.
func (b *TextBox) lineEnd(li int) int {
	sp := b.spans[li]
	if sp.hard || sp.end == sp.start {
		return sp.end
	}

	return prevRune(b.edit.text, sp.end)
}

// lineOf returns the line the offset is on in the laid-out text: the last
// one starting at or before it.
func (b *TextBox) lineOf(off int) int {
	lo, hi := 0, len(b.spans)-1
	for lo < hi {
		mid := (lo + hi + 1) / 2 //nolint:mnd
		if b.spans[mid].start <= off {
			lo = mid
		} else {
			hi = mid - 1
		}
	}

	return lo
}

// advance returns how wide the laid-out text from start to end is, on the
// line start is on: shaped as the whole line, as it is drawn.
func (b *TextBox) advance(start, end int) float64 {
	sp := b.spans[b.lineOf(start)]
	line := b.rendered[sp.start:sp.end]
	at := func(off int) float64 {
		return text.AdvanceAt(line, min(max(off-sp.start, 0), len(line)), b.face)
	}

	return at(end) - at(start)
}

// renderedCaret returns where the caret is in the laid-out text.
func (b *TextBox) renderedCaret() int {
	if b.composition != "" {
		a, _ := b.edit.selection()
		return a + b.compCaret
	}

	return b.edit.caret
}

// layout wraps the text, with the composition in, when it changed.
func (b *TextBox) layout() {
	s := b.edit.text
	if b.composition != "" {
		a, _ := b.edit.selection()
		s = s[:a] + b.composition + s[a:]
	}
	if b.laidOut && s == b.rendered {
		return
	}

	b.rendered = s
	b.spans = wrapSpans(s, b.face, b.textW)
	b.laidOut = true
	b.clampTop()
}

// maxTop is the last line that can be shown first.
func (b *TextBox) maxTop() int {
	return max(len(b.spans)-b.visLines, 0)
}

func (b *TextBox) clampTop() {
	b.top = min(max(b.top, 0), b.maxTop())
}

// scrollToCaret scrolls just enough for the caret's line to show.
func (b *TextBox) scrollToCaret() {
	li := b.lineOf(b.renderedCaret())
	if li < b.top {
		b.top = li
	}
	if li >= b.top+b.visLines {
		b.top = li - b.visLines + 1
	}
	b.clampTop()
}

// scrollWheel scrolls by a wheel offset: lines on desktop, pixels in a
// browser. Fractions of a line add up until they make one.
func (b *TextBox) scrollWheel(wy float64) {
	if runtime.GOOS == "js" {
		b.wheelLines += wy / b.lineH
	} else {
		b.wheelLines += wy * textBoxWheelLines
	}

	n := int(b.wheelLines) // whole lines, toward zero
	b.wheelLines -= float64(n)
	b.top -= n
	b.clampTop()

	// At an end, what is left over would only delay scrolling back.
	if b.top == 0 && b.wheelLines > 0 || b.top == b.maxTop() && b.wheelLines < 0 {
		b.wheelLines = 0
	}
}

// followSlider scrolls to where the player put the slider by dragging it
// or clicking its track since the last update. The slider's own wheel
// handling is left out: the box has already scrolled for that wheel.
func (b *TextBox) followSlider() {
	if b.slider.Current != b.sliderTop && !b.wheeled {
		b.top = b.slider.Current
		b.clampTop()
	}
}

// syncSlider fits the scrollbar to the text and the scroll position, and
// shows it only when the text does not fit.
func (b *TextBox) syncSlider() {
	b.slider.Min, b.slider.Max = 0, max(b.maxTop(), 1)
	b.slider.Current = b.top
	b.sliderTop = b.top

	vis := widget.Visibility_Show
	if b.maxTop() == 0 {
		vis = widget.Visibility_Hide_Blocking
	}
	b.slider.GetWidget().SetVisibility(vis)
}

// sliderPage sizes the scrollbar handle to the share of lines shown: the
// slider makes it page / (Max - Min + 1) of the track.
func (b *TextBox) sliderPage() int {
	maxTop := b.maxTop()
	return max(int(math.Round(float64(b.visLines*(maxTop+1))/float64(maxTop+b.visLines))), 1)
}

func (b *TextBox) drawText(dst *ebiten.Image, s string, x, y int, clr color.Color) {
	op := &text.DrawOptions{}
	op.GeoM.Translate(float64(x), float64(y))
	op.ColorScale.ScaleWithColor(clr)
	text.Draw(dst, s, b.face, op)
}

func (b *TextBox) drawCaret(dst *ebiten.Image, x, y float32) {
	vector.FillRect(dst, x, y, textBoxCaretWidth, float32(b.lineH), textBoxTextColor, false)
}

// onNewSession starts an IME session at the caret, telling the IME about
// the paragraph around it.
func (b *TextBox) onNewSession() *textinput.SessionOptions {
	if b.Disabled {
		return nil
	}

	s := b.edit.text
	a, _ := b.edit.selection()
	start, end := paragraphAt(s, a)
	b.imeStart, b.imeEnd = start, end

	return &textinput.SessionOptions{
		CaretBounds:     b.caretBounds(),
		TextBeforeCaret: s[start:a],
		TextAfterCaret:  s[a:end],
	}
}

// caretBounds is where the caret is on screen, for the IME's window.
func (b *TextBox) caretBounds() stdimage.Rectangle {
	b.layout()
	r := b.textRect()
	caret := b.renderedCaret()
	li := b.lineOf(caret)
	x := r.Min.X + int(b.advance(b.spans[li].start, caret))
	y := r.Min.Y + int(float64(li-b.top)*b.lineH)

	return stdimage.Rect(x, y, x+1, y+int(b.lineH))
}

// onComposition shows what the IME is composing. The composer calls it on
// every tick of a live session, idle ones too, so only a real change counts
// as a caret move: otherwise the box would scroll back to the caret each
// tick and the player could not scroll away from it.
func (b *TextBox) onComposition(c *textinput.Composition) {
	text := c.Text()
	caret, _ := c.SelectionRangeInBytes()
	if text == b.composition && caret == b.compCaret {
		return
	}

	b.composition, b.compCaret = text, caret
	b.caretMoved = true
}

// onCommit applies what the IME committed: usually text to insert at the
// caret, sometimes a new version of the text it was given around it.
func (b *TextBox) onCommit(c *textinput.Commit) {
	b.composition = ""
	if before, after := c.IsSurroundingTextReplaced(); before || after {
		newBefore, newAfter := c.SurroundingText()
		e := &b.edit
		s := e.text[:b.imeStart] + newBefore + c.Text() + newAfter + e.text[b.imeEnd:]
		e.text = cleanText(s, e.maxLen)
		caret := min(b.imeStart+len(newBefore)+len(c.Text()), len(e.text))
		// Cleaning may have shortened the text before it, so the offset can
		// fall inside a character.
		for caret > 0 && caret < len(e.text) && !utf8.RuneStart(e.text[caret]) {
			caret--
		}
		e.moveTo(caret, false)
		b.change(true)
		return
	}

	b.change(b.edit.insert(c.Text()))
}
