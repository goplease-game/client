package ui

import (
	"math"
	"strings"
	"testing"

	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

func TestTextEditInsertReplacesSelection(t *testing.T) {
	e := textEdit{text: "hello world", maxLen: 100}
	e.selectRange(6, 11)

	if !e.insert("мир") {
		t.Fatal("insert reported no change")
	}
	if e.text != "hello мир" || e.caret != len("hello мир") || e.hasSelection() {
		t.Fatalf("text %q caret %d anchor %d", e.text, e.caret, e.anchor)
	}
}

func TestTextEditInsertKeepsLimit(t *testing.T) {
	e := textEdit{text: "abcd", maxLen: 6}
	e.selectRange(1, 3) // "bc" goes, so 4 characters fit

	e.insert("при\tвет\x07")
	if e.text != "aпри d" {
		t.Fatalf("text %q, want %q", e.text, "aпри d")
	}
}

func TestTextEditDelete(t *testing.T) {
	cases := []struct {
		name  string
		caret int
		back  bool
		word  bool
		want  string
	}{
		{"backspace", 5, true, false, "one wo three"},
		{"backspace word", 7, true, true, "one  three"},
		{"delete", 4, false, false, "one wo three"},
		{"delete word", 3, false, true, "one three"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			e := textEdit{text: "one two three", maxLen: 100}
			e.moveTo(c.caret, false)
			if c.back {
				e.deleteBackward(c.word)
			} else {
				e.deleteForward(c.word)
			}
			if e.text != c.want {
				t.Errorf("text %q, want %q", e.text, c.want)
			}
		})
	}
}

func TestTextEditDeleteSelection(t *testing.T) {
	e := textEdit{text: "один два", maxLen: 100}
	e.selectRange(len("один два"), len("один "))

	e.deleteBackward(false)
	if e.text != "один " || e.caret != len("один ") {
		t.Fatalf("text %q caret %d", e.text, e.caret)
	}
}

func TestWords(t *testing.T) {
	s := "hi, мир! x"
	if got := nextWord(s, 0); got != 2 {
		t.Errorf("nextWord(0) = %d, want 2", got)
	}
	if got := nextWord(s, 2); got != len("hi, мир") {
		t.Errorf("nextWord(2) = %d, want %d", got, len("hi, мир"))
	}
	if got := prevWord(s, len(s)); got != len(s)-1 {
		t.Errorf("prevWord(end) = %d, want %d", got, len(s)-1)
	}
	if got := prevWord(s, len("hi, мир!")); got != len("hi, ") {
		t.Errorf("prevWord = %d, want %d", got, len("hi, "))
	}

	a, b := wordAt(s, len("hi, м"))
	if s[a:b] != "мир" {
		t.Errorf("wordAt in a word = %q, want %q", s[a:b], "мир")
	}
	a, b = wordAt(s, len("hi, мир"))
	if s[a:b] != "мир" {
		t.Errorf("wordAt right after a word = %q, want %q", s[a:b], "мир")
	}

	a, b = paragraphAt("one\ntwo three\nfour", 6)
	if got := "one\ntwo three\nfour"[a:b]; got != "two three" {
		t.Errorf("paragraphAt = %q, want %q", got, "two three")
	}
}

// Spans cover the text but the new lines, in order, and say which lines
// end a paragraph.
func TestWrapSpans(t *testing.T) {
	face := TextFace(16)
	width := text.AdvanceAt("hello world", len("hello world"), face)
	s := "hello world again\n\n" + strings.Repeat("x", 40)

	spans := wrapSpans(s, face, width)

	var rebuilt strings.Builder
	for i, sp := range spans {
		rebuilt.WriteString(s[sp.start:sp.end])
		if sp.hard && i < len(spans)-1 {
			rebuilt.WriteByte('\n')
		}
		if i > 0 && sp.start < spans[i-1].end {
			t.Errorf("span %d starts at %d, before the last one ends at %d", i, sp.start, spans[i-1].end)
		}
	}
	if rebuilt.String() != s {
		t.Fatalf("spans rebuild %q, want %q", rebuilt.String(), s)
	}
	if !spans[1].hard || spans[0].hard || !spans[2].hard || spans[2].start != spans[2].end {
		t.Errorf("spans %+v: want a soft break, then the paragraph end, then an empty line", spans[:3])
	}
}

// Up and Down keep the caret near the same place across lines, and Home
// and End stay on a line that wraps on.
func TestTextBoxCaretLines(t *testing.T) {
	face := TextFace(16)
	b := NewTextBox(int(math.Ceil(text.AdvanceAt("aaaa bbbb", len("aaaa bbbb"), face))), 3, 16, 100, "")
	b.SetText("aaaa bbbb cccc\nxy")
	// Lines: "aaaa bbbb ", "cccc", "xy".
	if len(b.spans) != 3 || b.spans[0].end != len("aaaa bbbb ") {
		t.Fatalf("spans %+v, want 3 lines", b.spans)
	}

	b.edit.moveTo(2, false) // aa|aa
	b.moveLines(1, false)
	if got := b.edit.caret; got != len("aaaa bbbb cc") {
		t.Errorf("down: caret %d, want %d", got, len("aaaa bbbb cc"))
	}
	b.moveLines(1, false)
	if got := b.edit.caret; got != len("aaaa bbbb cccc\nxy") {
		t.Errorf("down to a shorter line: caret %d, want its end %d", got, len("aaaa bbbb cccc\nxy"))
	}
	b.moveLines(-2, true)
	if !b.edit.hasSelection() || b.lineOf(b.edit.caret) != 0 {
		t.Errorf("shift+up twice: caret %d, want a selection up to the first line", b.edit.caret)
	}

	if got := b.lineEnd(0); got != len("aaaa bbbb") {
		t.Errorf("end of a wrapping line = %d, want %d, before its last space", got, len("aaaa bbbb"))
	}
	if got := b.lineOf(len("aaaa bbbb ")); got != 1 {
		t.Errorf("the offset where a line wraps is on line %d, want 1", got)
	}
}
