package ui

import (
	"testing"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/widget"
)

func TestFocusTextBoxTakesTurns(t *testing.T) {
	a, b := NewFocusTextBox(100, 2, 14, 50, ""), NewFocusTextBox(100, 2, 14, 50, "")
	root := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout()))
	root.AddChild(a, b)
	u := &ebitenui.UI{Container: root}
	u.Update()
	if a.IsFocused() || b.IsFocused() {
		t.Fatal("a box has the focus from the start")
	}

	u.ChangeFocus(widget.FOCUS_NEXT)
	if !a.IsFocused() || b.IsFocused() {
		t.Fatal("the first box does not get the focus first")
	}
	u.ChangeFocus(widget.FOCUS_NEXT)
	if a.IsFocused() || !b.IsFocused() {
		t.Fatal("the focus does not go on to the second box")
	}

	b.SetText("one two")
	b.edit.selectAll()
	u.ClearFocus()
	if b.IsFocused() || b.edit.hasSelection() || b.Text() != "one two" {
		t.Fatal("the box does not let the focus go, or loses its text")
	}
}
