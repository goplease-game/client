package ui

import (
	stdimage "image"

	"github.com/ebitenui/ebitenui/input"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

// FocusTextBox is a TextBox for a window with other text inputs: it takes the
// player's typing only while it has the focus, got by a click or with Tab. When it
// goes away focused, take the focus off it, as UI.ClearFocus does.
type FocusTextBox struct {
	*TextBox

	next map[widget.FocusDirection]widget.Focuser
}

// NewFocusTextBox creates a text box without the focus; see NewTextBox.
func NewFocusTextBox(width, lines int, size float64, maxLen int, placeholder string) *FocusTextBox {
	b := &FocusTextBox{
		TextBox: NewTextBox(width, lines, size, maxLen, placeholder),
		next:    make(map[widget.FocusDirection]widget.Focuser),
	}
	b.blurred = true

	return b
}

// Update takes the focus on a click into the box, then updates it.
func (b *FocusTextBox) Update(updObj *widget.UpdateObject) {
	if b.blurred && !b.Disabled && inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		x, y := ebiten.CursorPosition()
		w := b.GetWidget()
		if stdimage.Pt(x, y).In(w.Rect) && w.EffectiveInputLayer().ActiveFor(x, y, input.LayerEventTypeAny) {
			b.Focus(true)
		}
	}
	b.TextBox.Update(updObj)
}

// Focus gives the box the focus, or takes it.
func (b *FocusTextBox) Focus(focused bool) {
	b.GetWidget().FireFocusEvent(b, focused, stdimage.Pt(-1, -1))
	if focused == b.IsFocused() {
		return
	}
	if !focused {
		b.Release()
		b.edit.moveTo(b.edit.caret, false)
		b.dragging = false
	}
	b.blurred = !focused
	b.ticks = 0
}

// IsFocused reports whether the box has the focus.
func (b *FocusTextBox) IsFocused() bool { return !b.blurred }

// TabOrder is that of the widgets with none set: in the order they are in.
func (*FocusTextBox) TabOrder() int { return 0 }

// GetFocus returns what gets the focus next in the direction, nil if not set.
func (b *FocusTextBox) GetFocus(direction widget.FocusDirection) widget.Focuser {
	return b.next[direction]
}

// AddFocus sets what gets the focus next in the direction.
func (b *FocusTextBox) AddFocus(direction widget.FocusDirection, focus widget.Focuser) {
	b.next[direction] = focus
}
