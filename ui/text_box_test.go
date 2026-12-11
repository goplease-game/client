package ui_test

import (
	"strings"
	"testing"

	"github.com/goplease-game/client/ui"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

func TestWrapText(t *testing.T) {
	face := ui.TextFace(16)
	width := advance("hello world", face) // fits "hello world", not more

	cases := map[string]struct {
		in   string
		want []string
	}{
		"fits":          {"hello world", []string{"hello world"}},
		"between words": {"hello world again", []string{"hello world ", "again"}},
		"new lines":     {"a\n\nb", []string{"a", "", "b"}},
		"empty":         {"", []string{""}},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			got := ui.WrapText(c.in, face, width)
			if strings.Join(got, "|") != strings.Join(c.want, "|") {
				t.Errorf("WrapText(%q) = %q, want %q", c.in, got, c.want)
			}
		})
	}
}

// A word longer than a line is broken inside, and no line is wider than
// the box.
func TestWrapTextBreaksLongWord(t *testing.T) {
	face := ui.TextFace(16)
	width := advance("hello", face)

	got := ui.WrapText("hi "+strings.Repeat("x", 40)+" end", face, width)
	if len(got) < 3 {
		t.Fatalf("WrapText gave %q, want the long word over several lines", got)
	}
	for _, line := range got {
		if w := advance(strings.TrimRight(line, " "), face); w > width {
			t.Errorf("line %q is %.1f wide, more than %.1f", line, w, width)
		}
	}
	if strings.Join(got, "") != "hi "+strings.Repeat("x", 40)+" end" {
		t.Errorf("WrapText lost or added text: %q", got)
	}
}

func TestTextBoxSetTextCutsToLimit(t *testing.T) {
	b := ui.NewTextBox(200, 3, 16, 5, "")

	b.SetText("при\tвет!\x07")
	if got := b.Text(); got != "при в" {
		t.Errorf("Text() = %q, want %q", got, "при в")
	}
}

func advance(s string, face text.Face) float64 {
	return text.AdvanceAt(s, len(s), face)
}

// longTextBox returns a 3-line box holding 20 lines of text, scrolled to
// the top.
func longTextBox() *ui.TextBox {
	b := ui.NewTextBox(200, 3, 16, 1000, "")
	b.SetText(strings.Repeat("line\n", 19) + "last")
	for b.Top() > 0 {
		b.ScrollWheel(1)
	}

	return b
}

// Small wheel offsets, as a touchpad sends, add up to whole lines instead
// of being lost.
func TestTextBoxWheelAddsUpFractions(t *testing.T) {
	b := longTextBox()

	for range 10 {
		b.ScrollWheel(-0.1)
	}
	if got := b.Top(); got != 3 {
		t.Errorf("after ten -0.1 wheel steps top = %d, want 3", got)
	}
}

// Wheel scrolling keeps going frame after frame: the slider does not pull
// the box back to where it was a frame before.
func TestTextBoxWheelIsNotUndoneBySlider(t *testing.T) {
	b := longTextBox()

	for i := 1; i <= 4; i++ {
		b.ScrollWheel(-1)
		if got := b.Top(); got != 3*i {
			t.Fatalf("after %d notches top = %d, want %d", i, got, 3*i)
		}
	}
}

func TestTextBoxFollowsDraggedSlider(t *testing.T) {
	b := longTextBox()

	b.MoveSlider(10)
	b.Follow()
	if got := b.Top(); got != 10 {
		t.Errorf("after dragging the slider top = %d, want 10", got)
	}

	// Without the player touching it, the slider changes nothing.
	b.Follow()
	if got := b.Top(); got != 10 {
		t.Errorf("top = %d, want it to stay 10", got)
	}
}
