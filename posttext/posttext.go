// Package posttext reads the body of a post, the HTML the content server
// renders from its Markdown, into blocks of styled text the client can lay
// out and draw.
//
// The server allows only a few tags: p, br, h1 to h3, hr, ul, ol and li,
// strong, span with a colour (style="color:#rrggbb") and a with an http or
// https href. Anything else is read for its text.
package posttext

import (
	"image/color"
	"strconv"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// Kind is what a block is.
type Kind int

// Block kinds.
const (
	Paragraph Kind = iota
	Heading
	Rule
	ListItem
)

// Style is how a run of text looks. A nil Color is the text's own colour.
type Style struct {
	Bold  bool
	Color color.Color
	// Link is where the run leads when clicked; empty if it is not a link.
	Link string
}

// Run is text in one style. A run of "\n" is a line break.
type Run struct {
	Style

	Text string
}

// Block is a paragraph, a heading, a rule or a list item.
type Block struct {
	Kind Kind
	// Level is a heading's level, 1 to 3.
	Level int
	// Depth is how deep a list item is nested, from 1.
	Depth int
	// Marker is a list item's bullet or number, such as "•" or "2.";
	// empty for a further paragraph of the same item.
	Marker string
	Runs   []Run
}

// Bullet marks the items of a list that is not numbered.
const Bullet = "•"

// Parse reads the body of a post into blocks.
func Parse(body string) []Block {
	ctx := &html.Node{Type: html.ElementNode, Data: "div", DataAtom: atom.Div}
	nodes, err := html.ParseFragment(strings.NewReader(body), ctx)
	if err != nil {
		// Reading from a string does not fail; show the text as it is.
		return []Block{{Kind: Paragraph, Runs: []Run{{Text: body}}}}
	}

	p := &parser{}
	for _, n := range nodes {
		p.walk(n, Style{})
	}
	p.flush()

	return p.blocks
}

// list is a list being read: whether it is numbered, and how many items
// it has had so far.
type list struct {
	ordered bool
	n       int
}

type parser struct {
	blocks []Block
	cur    *Block
	lists  []list
	// heading is the level of the heading being read, 0 outside one.
	heading int
	// marker is the marker of the list item being read, until its first
	// block takes it.
	marker string
}

func (p *parser) walk(n *html.Node, st Style) {
	switch n.Type {
	case html.TextNode:
		p.text(n.Data, st)
		return
	case html.ElementNode:
	default:
		return
	}

	switch n.DataAtom {
	case atom.Br:
		p.lineBreak(st)
		return
	case atom.Hr:
		p.flush()
		p.blocks = append(p.blocks, Block{Kind: Rule})
		return
	case atom.P:
		p.flush()
		p.children(n, st)
		p.flush()
		return
	case atom.H1, atom.H2, atom.H3:
		p.flush()
		p.heading = int(n.Data[1] - '0')
		p.children(n, st)
		p.flush()
		p.heading = 0
		return
	case atom.Ul, atom.Ol:
		p.flush()
		p.markerOnly()
		p.lists = append(p.lists, list{ordered: n.DataAtom == atom.Ol})
		p.children(n, st)
		p.flush()
		p.lists = p.lists[:len(p.lists)-1]
		return
	case atom.Li:
		p.flush()
		p.marker = p.nextMarker()
		p.children(n, st)
		p.flush()
		p.markerOnly()
		return
	case atom.Strong, atom.B:
		st.Bold = true
	case atom.Span:
		if c, ok := spanColor(attr(n, "style")); ok {
			st.Color = c
		}
	case atom.A:
		if href := attr(n, "href"); href != "" {
			st.Link = href
		}
	}

	p.children(n, st)
}

func (p *parser) children(n *html.Node, st Style) {
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		p.walk(c, st)
	}
}

// nextMarker counts an item into the innermost list and returns its marker.
func (p *parser) nextMarker() string {
	if len(p.lists) == 0 {
		return Bullet
	}
	l := &p.lists[len(p.lists)-1]
	l.n++
	if l.ordered {
		return strconv.Itoa(l.n) + "."
	}

	return Bullet
}

// markerOnly adds the marker not taken yet as an item of its own: an item
// with no text of its own before a nested list still shows its marker.
func (p *parser) markerOnly() {
	if p.marker == "" {
		return
	}
	p.blocks = append(p.blocks, Block{Kind: ListItem, Depth: max(len(p.lists), 1), Marker: p.marker})
	p.marker = ""
}

// text adds s to the block being read, starting one if there is none.
func (p *parser) text(s string, st Style) {
	if p.cur == nil {
		if strings.TrimSpace(s) == "" {
			return // the space between blocks
		}
		p.cur = p.newBlock()
	}
	// Only a br breaks the line: a new line in the text is a space.
	s = strings.Map(func(c rune) rune {
		if isSpace(c) {
			return ' '
		}
		return c
	}, s)
	p.cur.Runs = append(p.cur.Runs, Run{Text: s, Style: st})
}

// lineBreak breaks the line in the block being read.
func (p *parser) lineBreak(st Style) {
	if p.cur == nil {
		p.cur = p.newBlock()
	}
	p.cur.Runs = append(p.cur.Runs, Run{Text: "\n", Style: st})
}

// newBlock starts the block text outside any other goes into.
func (p *parser) newBlock() *Block {
	switch {
	case p.heading > 0:
		return &Block{Kind: Heading, Level: p.heading}
	case len(p.lists) > 0:
		b := &Block{Kind: ListItem, Depth: len(p.lists), Marker: p.marker}
		p.marker = ""
		return b
	default:
		return &Block{Kind: Paragraph}
	}
}

// flush ends the block being read, collapsing its spaces as a browser
// would. A block left with no text is dropped.
func (p *parser) flush() {
	if p.cur == nil {
		return
	}
	b := p.cur
	p.cur = nil

	b.Runs = collapse(b.Runs)
	if len(b.Runs) == 0 {
		if b.Marker != "" {
			p.blocks = append(p.blocks, *b)
		}
		return
	}
	p.blocks = append(p.blocks, *b)
}

// collapse turns each stretch of white space into one space, and drops
// the spaces at the start and end of the block and around line breaks.
func collapse(runs []Run) []Run {
	out := make([]Run, 0, len(runs))
	// space is set after a space or a line break, and at the start: a space
	// there is dropped.
	space := true
	for _, r := range runs {
		if r.Text == "\n" {
			out = trimEnd(out)
			out = append(out, r)
			space = true
			continue
		}

		var b strings.Builder
		for _, c := range r.Text {
			if isSpace(c) {
				if !space {
					b.WriteByte(' ')
				}
				space = true
				continue
			}
			b.WriteRune(c)
			space = false
		}
		if b.Len() > 0 {
			out = append(out, Run{Text: b.String(), Style: r.Style})
		}
	}
	out = trimEnd(out)

	// Line breaks at the very end show nothing.
	for len(out) > 0 && out[len(out)-1].Text == "\n" {
		out = trimEnd(out[:len(out)-1])
	}

	return out
}

// trimEnd drops the space at the end of runs, and a run it leaves empty.
func trimEnd(runs []Run) []Run {
	for len(runs) > 0 {
		last := &runs[len(runs)-1]
		if last.Text == "\n" {
			return runs
		}
		last.Text = strings.TrimRight(last.Text, " ")
		if last.Text != "" {
			return runs
		}
		runs = runs[:len(runs)-1]
	}

	return runs
}

func isSpace(c rune) bool {
	return c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == '\f'
}

func attr(n *html.Node, key string) string {
	for _, a := range n.Attr {
		if a.Key == key {
			return a.Val
		}
	}

	return ""
}

// spanColor reads the colour from a span's style, which the server keeps
// as "color:#rrggbb".
func spanColor(style string) (color.Color, bool) {
	k, v, ok := strings.Cut(style, ":")
	if !ok || strings.TrimSpace(strings.ToLower(k)) != "color" {
		return nil, false
	}
	v = strings.TrimSuffix(strings.TrimSpace(v), ";")
	v = strings.TrimPrefix(strings.TrimSpace(v), "#")
	if len(v) == 3 { //nolint:mnd // #rgb
		v = string([]byte{v[0], v[0], v[1], v[1], v[2], v[2]})
	}
	if len(v) != 6 { //nolint:mnd // rrggbb
		return nil, false
	}
	n, err := strconv.ParseUint(v, 16, 32)
	if err != nil {
		return nil, false
	}

	return color.NRGBA{R: uint8(n >> 16), G: uint8(n >> 8), B: uint8(n), A: 0xff}, true //nolint:gosec,mnd
}
