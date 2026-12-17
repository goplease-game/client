package ui

import (
	stdimage "image"
	"image/color"
	"math"
	"strings"
	"unicode/utf8"

	"github.com/ebitenui/ebitenui/input"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/goplease-game/client/posttext"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// RichTextStyle is how a RichText looks.
type RichTextStyle struct {
	// Size is the size of the body text; headings are larger.
	Size  float64
	Color color.Color
	// LinkColor and LinkHoverColor are the colours of links, and of a link
	// under the cursor.
	LinkColor      color.Color
	LinkHoverColor color.Color
	// RuleColor is the colour of a horizontal rule.
	RuleColor color.Color
}

const (
	// richTextGap is the space between blocks; between the items of a list
	// it is richTextItemGap, and above a heading richTextHeadingGap.
	richTextGap        = 10
	richTextItemGap    = 4
	richTextHeadingGap = 16
	// richTextIndent is how far each level of a list is indented, and
	// richTextMarkerGap the space between an item's marker and its text.
	richTextIndent    = 22
	richTextMarkerGap = 6
)

// richTextHeadingScale is how much larger than the body each heading
// level is.
var richTextHeadingScale = [...]float64{1: 1.45, 2: 1.25, 3: 1.1}

// RichText shows a post's body (see posttext) laid out to a set width:
// paragraphs, headings, rules and lists, with bold, coloured and linked
// text. ebitenui's Text has one face and only colour and links, so it
// cannot.
type RichText struct {
	// OnLink runs with a link's address when the player clicks it.
	OnLink func(url string)

	widget *widget.Widget
	style  RichTextStyle
	width  int
	height int
	frags  []richFrag
	rules  []stdimage.Rectangle
	// links are the parts of the text that are links, which may be split
	// over lines; hover is the one under the cursor, -1 for none.
	links []richLink
	hover int
}

// richFrag is text drawn in one face and colour; link is the index of the
// link it belongs to, -1 if none.
type richFrag struct {
	text  string
	face  text.Face
	color color.Color
	x, y  float64
	link  int
}

type richLink struct {
	url   string
	areas []stdimage.Rectangle
}

// NewRichText lays out blocks width pixels wide.
func NewRichText(blocks []posttext.Block, width int, style RichTextStyle, opts ...widget.WidgetOpt) *RichText {
	t := &RichText{
		widget: widget.NewWidget(opts...),
		style:  style,
		width:  width,
		hover:  -1,
	}
	t.layout(blocks)

	return t
}

// GetWidget implements widget.HasWidget.
func (t *RichText) GetWidget() *widget.Widget { return t.widget }

// SetLocation implements widget.Locateable.
func (t *RichText) SetLocation(rect stdimage.Rectangle) { t.widget.Rect = rect }

// PreferredSize implements widget.PreferredSizer: the set width, and as
// tall as the laid-out text.
func (t *RichText) PreferredSize() (int, int) { return t.width, t.height }

// Validate implements widget.PreferredSizeLocateableWidget.
func (t *RichText) Validate() {}

// Update finds the link under the cursor, and opens it on a click.
func (t *RichText) Update(updObj *widget.UpdateObject) {
	t.widget.Update(updObj)

	t.hover = -1
	x, y := input.CursorPosition()
	layer := t.widget.EffectiveInputLayer()
	if !t.widget.IsVisible() || !stdimage.Pt(x, y).In(t.widget.Rect) || !layer.ActiveFor(x, y, input.LayerEventTypeAny) {
		return
	}

	p := stdimage.Pt(x, y).Sub(t.widget.Rect.Min)
	for i, l := range t.links {
		for _, a := range l.areas {
			if p.In(a) {
				t.hover = i
			}
		}
	}
	if t.hover < 0 {
		return
	}

	input.SetCursorShape(input.CURSOR_POINTER)
	if input.MouseButtonJustPressedLayer(ebiten.MouseButtonLeft, layer) && t.OnLink != nil {
		t.OnLink(t.links[t.hover].url)
	}
}

// Render draws the text and the rules.
func (t *RichText) Render(screen *ebiten.Image) {
	t.widget.Render(screen)
	if !t.widget.IsVisible() {
		return
	}

	origin := t.widget.Rect.Min
	bounds := screen.Bounds()
	for _, r := range t.rules {
		r = r.Add(origin)
		vector.FillRect(screen, float32(r.Min.X), float32(r.Min.Y), float32(r.Dx()), float32(r.Dy()), t.style.RuleColor, false)
	}

	for _, f := range t.frags {
		x, y := float64(origin.X)+f.x, float64(origin.Y)+f.y
		if y > float64(bounds.Max.Y) || y+f.face.Metrics().HAscent*3 < float64(bounds.Min.Y) {
			continue // off the screen
		}
		clr := f.color
		if f.link >= 0 && f.link == t.hover {
			clr = t.style.LinkHoverColor
		}
		op := &text.DrawOptions{}
		op.GeoM.Translate(x, y)
		op.ColorScale.ScaleWithColor(clr)
		text.Draw(screen, f.text, f.face, op)
	}
}

// layout places every block, one under another.
func (t *RichText) layout(blocks []posttext.Block) {
	y := 0.0
	for i, b := range blocks {
		if i > 0 {
			y += blockGap(blocks[i-1], b)
		}

		if b.Kind == posttext.Rule {
			t.rules = append(t.rules, stdimage.Rect(0, int(y), t.width, int(y)+1))
			y++
			continue
		}

		y = t.layoutBlock(b, y)
	}
	t.height = int(math.Ceil(y))
}

// blockGap is the space between blocks a and b.
func blockGap(a, b posttext.Block) float64 {
	switch {
	case b.Kind == posttext.Heading && a.Kind != posttext.Heading:
		return richTextHeadingGap
	case a.Kind == posttext.ListItem && b.Kind == posttext.ListItem:
		return richTextItemGap
	default:
		return richTextGap
	}
}

// richFace returns the face for size, bold or not.
func richFace(size float64, bold bool) text.Face {
	if bold {
		return TextFaceBold(size)
	}

	return TextFace(size)
}

// layoutBlock lays out a block of text from y, returning where it ends.
func (t *RichText) layoutBlock(b posttext.Block, y float64) float64 {
	size := t.style.Size
	bold := false
	if b.Kind == posttext.Heading {
		size *= richTextHeadingScale[min(max(b.Level, 1), len(richTextHeadingScale)-1)]
		bold = true
	}
	m := TextFace(size).Metrics()
	lineH := math.Ceil(m.HAscent + m.HDescent + m.HLineGap)

	indent := 0.0
	if b.Kind == posttext.ListItem {
		indent = float64(b.Depth * richTextIndent)
		if b.Marker != "" {
			face := TextFace(size)
			w := textAdvance(b.Marker, face)
			t.frags = append(t.frags, richFrag{
				text: b.Marker, face: face, color: t.style.Color,
				x: indent - richTextMarkerGap - w, y: y, link: -1,
			})
		}
	}

	w := &richWrap{t: t, x0: indent, maxW: float64(t.width) - indent, x: indent, y: y, lineH: lineH, link: -1}
	for _, r := range b.Runs {
		if r.Text == "\n" {
			w.newLine()
			continue
		}
		w.run(r, size, bold)
	}

	return w.y + lineH
}

// richWrap fills lines of a block with the words of its runs.
type richWrap struct {
	t     *RichText
	x0    float64
	maxW  float64
	x, y  float64
	lineH float64
	// link is the link the last run was in, -1 if none, and linkURL its
	// address: runs next to each other with the same address are one link.
	link    int
	linkURL string
}

func (w *richWrap) newLine() {
	w.x = w.x0
	w.y += w.lineH
}

// run adds a run's words, each with the spaces after it.
func (w *richWrap) run(r posttext.Run, size float64, bold bool) {
	face := richFace(size, bold || r.Bold)
	clr := w.t.style.Color
	if r.Color != nil {
		clr = r.Color
	}

	link := -1
	if r.Link != "" {
		clr = w.t.style.LinkColor
		if w.link < 0 || w.linkURL != r.Link {
			w.t.links = append(w.t.links, richLink{url: r.Link})
			w.link, w.linkURL = len(w.t.links)-1, r.Link
		}
		link = w.link
	} else {
		w.link, w.linkURL = -1, ""
	}

	s := r.Text
	for s != "" {
		word, spaces := splitWord(s)
		s = s[len(word)+len(spaces):]

		wordW := textAdvance(word, face)
		if w.x > w.x0 && w.x+wordW > w.x0+w.maxW {
			w.newLine()
			if word == "" {
				continue // spaces at the start of a line show nothing
			}
		}
		// A word longer than a line breaks where the line ends.
		for wordW > w.maxW && utf8.RuneCountInString(word) > 1 {
			head := fitRunes(word, face, w.x0+w.maxW-w.x)
			w.add(head, face, clr, link)
			w.newLine()
			word = word[len(head):]
			wordW = textAdvance(word, face)
		}
		w.add(word+spaces, face, clr, link)
	}
}

// add puts s at the end of the line.
func (w *richWrap) add(s string, face text.Face, clr color.Color, link int) {
	if s == "" {
		return
	}
	w.t.frags = append(w.t.frags, richFrag{text: s, face: face, color: clr, x: w.x, y: w.y, link: link})

	adv := textAdvance(s, face)
	if link >= 0 {
		shown := textAdvance(strings.TrimRight(s, " "), face)
		l := &w.t.links[link]
		l.areas = append(l.areas, stdimage.Rect(
			int(w.x), int(w.y), int(math.Ceil(w.x+shown)), int(math.Ceil(w.y+w.lineH))))
	}
	w.x += adv
}

// splitWord splits off the start of s: its first word and the spaces after
// it. Either may be empty.
func splitWord(s string) (word, spaces string) {
	i := strings.IndexByte(s, ' ')
	if i < 0 {
		return s, ""
	}
	j := i
	for j < len(s) && s[j] == ' ' {
		j++
	}

	return s[:i], s[i:j]
}

// fitRunes returns as much of the start of s as fits in width, at least
// one character.
func fitRunes(s string, face text.Face, width float64) string {
	end := 0
	for i := range s {
		if i > 0 && textAdvance(s[:i], face) > width {
			break
		}
		end = i
	}
	if end == 0 {
		_, n := utf8.DecodeRuneInString(s)
		return s[:n]
	}
	if textAdvance(s, face) <= width {
		return s
	}

	return s[:end]
}

// textAdvance is how wide s is in face.
func textAdvance(s string, face text.Face) float64 {
	return text.AdvanceAt(s, len(s), face)
}
