package ui

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

// textEdit is the text of a TextBox with its caret and selection, without
// any drawing or input. Offsets are in bytes into text and always fall on
// rune boundaries.
type textEdit struct {
	text string
	// anchor is where the selection started, caret where it ends and the
	// caret is drawn; they are equal when nothing is selected.
	anchor, caret int
	// maxLen is the most characters (runes) the text may hold.
	maxLen int
}

// selection returns the selected range, start first.
func (e *textEdit) selection() (start, end int) {
	return min(e.anchor, e.caret), max(e.anchor, e.caret)
}

func (e *textEdit) hasSelection() bool {
	return e.anchor != e.caret
}

func (e *textEdit) selectedText() string {
	a, b := e.selection()
	return e.text[a:b]
}

// moveTo puts the caret at pos; with extend the selection grows or shrinks
// to it, otherwise it is dropped.
func (e *textEdit) moveTo(pos int, extend bool) {
	e.caret = min(max(pos, 0), len(e.text))
	if !extend {
		e.anchor = e.caret
	}
}

// selectRange selects [start, end), with the caret at end.
func (e *textEdit) selectRange(start, end int) {
	e.anchor, e.caret = start, end
}

func (e *textEdit) selectAll() {
	e.selectRange(0, len(e.text))
}

// insert replaces the selection with s, cleaned of control characters and
// cut to what the length limit leaves room for, and reports whether the
// text changed.
func (e *textEdit) insert(s string) bool {
	a, b := e.selection()
	room := e.maxLen - (utf8.RuneCountInString(e.text) - utf8.RuneCountInString(e.text[a:b]))
	s = cleanText(s, room)
	if s == "" && a == b {
		return false
	}

	e.text = e.text[:a] + s + e.text[b:]
	e.moveTo(a+len(s), false)

	return true
}

// deleteBackward deletes the selection, or else what is before the caret:
// a character, or with word a word.
func (e *textEdit) deleteBackward(word bool) bool {
	if !e.hasSelection() {
		if e.caret == 0 {
			return false
		}
		if word {
			e.anchor = prevWord(e.text, e.caret)
		} else {
			e.anchor = prevRune(e.text, e.caret)
		}
	}

	return e.insert("")
}

// deleteForward deletes the selection, or else what is after the caret:
// a character, or with word a word.
func (e *textEdit) deleteForward(word bool) bool {
	if !e.hasSelection() {
		if e.caret == len(e.text) {
			return false
		}
		if word {
			e.anchor = nextWord(e.text, e.caret)
		} else {
			e.anchor = nextRune(e.text, e.caret)
		}
	}

	return e.insert("")
}

// cleanText turns tabs into spaces and drops control characters but new
// lines, keeping at most room characters.
func cleanText(s string, room int) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")

	var b strings.Builder
	for _, r := range s {
		if room <= 0 {
			break
		}
		switch {
		case r == '\n':
		case r == '\t' || r == '\r':
			r = ' '
		case !unicode.IsPrint(r):
			continue
		}
		b.WriteRune(r)
		room--
	}

	return b.String()
}

// prevRune returns the offset of the character before i.
func prevRune(s string, i int) int {
	_, n := utf8.DecodeLastRuneInString(s[:i])
	return i - n
}

// nextRune returns the offset after the character at i.
func nextRune(s string, i int) int {
	_, n := utf8.DecodeRuneInString(s[i:])
	return i + n
}

func isWordRune(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_'
}

// prevWord returns the start of the word before i, skipping what is not a
// word in between.
func prevWord(s string, i int) int {
	for i > 0 {
		r, n := utf8.DecodeLastRuneInString(s[:i])
		if isWordRune(r) {
			break
		}
		i -= n
	}
	for i > 0 {
		r, n := utf8.DecodeLastRuneInString(s[:i])
		if !isWordRune(r) {
			break
		}
		i -= n
	}

	return i
}

// nextWord returns the end of the word after i, skipping what is not a
// word in between.
func nextWord(s string, i int) int {
	for i < len(s) {
		r, n := utf8.DecodeRuneInString(s[i:])
		if isWordRune(r) {
			break
		}
		i += n
	}
	for i < len(s) {
		r, n := utf8.DecodeRuneInString(s[i:])
		if !isWordRune(r) {
			break
		}
		i += n
	}

	return i
}

// wordAt returns the word around i, for a double click; off a word, it is
// the one character at i.
func wordAt(s string, i int) (start, end int) {
	if i < len(s) {
		if r, _ := utf8.DecodeRuneInString(s[i:]); !isWordRune(r) {
			if i > 0 {
				if r, _ := utf8.DecodeLastRuneInString(s[:i]); isWordRune(r) {
					return prevWord(s, i), i
				}
			}
			return i, nextRune(s, i)
		}
	} else if i == 0 {
		return 0, 0
	}

	start, end = i, i
	for start > 0 {
		r, n := utf8.DecodeLastRuneInString(s[:start])
		if !isWordRune(r) {
			break
		}
		start -= n
	}
	for end < len(s) {
		r, n := utf8.DecodeRuneInString(s[end:])
		if !isWordRune(r) {
			break
		}
		end += n
	}

	return start, end
}

// paragraphAt returns the paragraph (the text between new lines) around i,
// for a triple click.
func paragraphAt(s string, i int) (start, end int) {
	start = strings.LastIndexByte(s[:i], '\n') + 1
	end = len(s)
	if n := strings.IndexByte(s[i:], '\n'); n >= 0 {
		end = i + n
	}

	return start, end
}

// lineSpan is one line of wrapped text: the bytes [start, end) of it.
// hard is set when the line ends the paragraph, at a new line or at the
// end of the text; the new line itself is in no span.
type lineSpan struct {
	start, end int
	hard       bool
}

// wrapSpans breaks s into lines no wider than width: at its new lines,
// then between words, and inside a word too long for a line of its own.
// A space at a soft break stays at the end of its line.
func wrapSpans(s string, face text.Face, width float64) []lineSpan {
	spans := make([]lineSpan, 0, strings.Count(s, "\n")+1)
	start := 0
	for {
		end := len(s)
		if n := strings.IndexByte(s[start:], '\n'); n >= 0 {
			end = start + n
		}
		spans = wrapParagraph(spans, s, start, end, face, width)
		if end == len(s) {
			return spans
		}
		start = end + 1
	}
}

// wrapText is wrapSpans returning the lines' text.
func wrapText(s string, face text.Face, width float64) []string {
	spans := wrapSpans(s, face, width)
	lines := make([]string, len(spans))
	for i, sp := range spans {
		lines[i] = s[sp.start:sp.end]
	}

	return lines
}

// wrapParagraph appends to spans the lines of the paragraph s[start:end].
func wrapParagraph(spans []lineSpan, s string, start, end int, face text.Face, width float64) []lineSpan {
	line := start
	// afterSpace is the offset after the line's last space, -1 if none.
	afterSpace := -1
	for i := start; i < end; {
		r, n := utf8.DecodeRuneInString(s[i:])
		next := i + n
		if r == ' ' {
			afterSpace = next
			i = next
			continue // a trailing space may stick out
		}
		if fits(s[line:next], face, width) {
			i = next
			continue
		}

		if afterSpace > line {
			spans = append(spans, lineSpan{start: line, end: afterSpace})
			line, afterSpace = afterSpace, -1
			if fits(s[line:next], face, width) {
				i = next
				continue
			}
		}
		// A word wider than the line: break it before r.
		if i > line {
			spans = append(spans, lineSpan{start: line, end: i})
			line = i
		}
		i = next
	}

	return append(spans, lineSpan{start: line, end: end, hard: true})
}

// fits reports whether s fits in width, or is one character that has to.
func fits(s string, face text.Face, width float64) bool {
	return utf8.RuneCountInString(s) <= 1 || text.AdvanceAt(s, len(s), face) <= width
}
