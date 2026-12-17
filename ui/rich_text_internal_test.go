package ui

import (
	"image/color"
	"strings"
	"testing"

	"github.com/goplease-game/client/posttext"
)

var testRichStyle = RichTextStyle{
	Size:           14,
	Color:          color.White,
	LinkColor:      color.NRGBA{B: 0xff, A: 0xff},
	LinkHoverColor: color.NRGBA{R: 0xff, A: 0xff},
	RuleColor:      color.White,
}

// Every line stays inside the width, and all the text is drawn.
func TestRichTextWraps(t *testing.T) {
	const width = 120
	words := strings.Repeat("lorem ipsum dolor ", 10)
	blocks := posttext.Parse("<p>" + words + "<strong>bold words here</strong> " +
		"averyveryveryverylongwordthatcannotfitonone</p>")
	rt := NewRichText(blocks, width, testRichStyle)

	lines := map[float64]float64{} // y → where the line ends
	var drawn strings.Builder
	for _, f := range rt.frags {
		end := f.x + textAdvance(strings.TrimRight(f.text, " "), f.face)
		if end > width+0.5 {
			t.Errorf("%q ends at %.1f, past %d", f.text, end, width)
		}
		lines[f.y] = max(lines[f.y], end)
		drawn.WriteString(f.text)
	}
	if len(lines) < 5 {
		t.Errorf("%d lines, want the text wrapped over more", len(lines))
	}

	want := strings.ReplaceAll(words+"bold words here averyveryveryverylongwordthatcannotfitonone", " ", "")
	if got := strings.ReplaceAll(drawn.String(), " ", ""); got != want {
		t.Errorf("drawn %q\nwant %q", got, want)
	}

	_, h := rt.PreferredSize()
	if h <= 0 {
		t.Errorf("height %d", h)
	}
}

// A link split over lines is one link with an area on each line.
func TestRichTextLinkAreas(t *testing.T) {
	const linkText = "the long link text that wraps"
	blocks := posttext.Parse(`<p>see <a href="https://example.com">` + linkText + `</a> ok</p>`)
	rt := NewRichText(blocks, 90, testRichStyle)

	if len(rt.links) != 1 {
		t.Fatalf("%d links, want 1", len(rt.links))
	}
	l := rt.links[0]
	if l.url != "https://example.com" {
		t.Errorf("url %q", l.url)
	}
	rows := map[int]bool{}
	for _, a := range l.areas {
		rows[a.Min.Y] = true
	}
	if len(rows) < 2 {
		t.Errorf("link areas on %d lines, want it wrapped", len(rows))
	}
	for _, f := range rt.frags {
		if strings.TrimSpace(f.text) == "" {
			continue
		}
		if (f.link == 0) != strings.Contains(linkText, strings.TrimSpace(f.text)) {
			t.Errorf("%q link %d", f.text, f.link)
		}
	}
}

// List items are indented by depth and keep their markers; rules are laid
// out across the width.
func TestRichTextBlocks(t *testing.T) {
	blocks := posttext.Parse("<h1>Title</h1><hr/><ul><li>one<ol><li>two</li></ol></li></ul>")
	rt := NewRichText(blocks, 200, testRichStyle)

	if len(rt.rules) != 1 || rt.rules[0].Dx() != 200 {
		t.Errorf("rules %v", rt.rules)
	}

	x := map[string]float64{}
	for _, f := range rt.frags {
		x[f.text] = f.x
	}
	if x["one"] != richTextIndent || x["two"] != 2*richTextIndent {
		t.Errorf("items at %v and %v", x["one"], x["two"])
	}
	if !(x[posttext.Bullet] < x["one"]) || !(x["1."] < x["two"]) || x["1."] <= x["one"] {
		t.Errorf("markers at %v", x)
	}
	if x["Title"] != 0 {
		t.Errorf("heading at %v", x["Title"])
	}
}
