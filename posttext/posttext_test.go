package posttext_test

import (
	"image/color"
	"reflect"
	"testing"

	"github.com/goplease-game/client/posttext"
)

func para(runs ...posttext.Run) posttext.Block {
	return posttext.Block{Kind: posttext.Paragraph, Runs: runs}
}

func item(depth int, marker string, runs ...posttext.Run) posttext.Block {
	return posttext.Block{Kind: posttext.ListItem, Depth: depth, Marker: marker, Runs: runs}
}

func plain(s string) posttext.Run { return posttext.Run{Text: s} }

func TestParse(t *testing.T) {
	red := color.NRGBA{R: 0xff, G: 0x00, B: 0x33, A: 0xff}
	bold := posttext.Style{Bold: true}

	tests := []struct {
		name string
		html string
		want []posttext.Block
	}{
		{"empty", "", nil},
		{"paragraphs", "<p>one</p>\n<p>two</p>\n",
			[]posttext.Block{para(plain("one")), para(plain("two"))}},
		{"spaces collapse", "<p>  a \n  b  </p>",
			[]posttext.Block{para(plain("a b"))}},
		{"line break", "<p>a<br/>\nb</p>",
			[]posttext.Block{para(plain("a"), plain("\n"), plain("b"))}},
		{"trailing break", "<p>a<br/></p>",
			[]posttext.Block{para(plain("a"))}},
		{"headings", "<h1>Big</h1>\n<h3>Small</h3>",
			[]posttext.Block{
				{Kind: posttext.Heading, Level: 1, Runs: []posttext.Run{plain("Big")}},
				{Kind: posttext.Heading, Level: 3, Runs: []posttext.Run{plain("Small")}},
			}},
		{"rule", "<p>a</p>\n<hr/>\n<p>b</p>",
			[]posttext.Block{para(plain("a")), {Kind: posttext.Rule}, para(plain("b"))}},
		{"bold", "<p>a <strong>b</strong> c</p>",
			[]posttext.Block{para(plain("a "), posttext.Run{Text: "b", Style: bold}, plain(" c"))}},
		{"space between inline", "<p><strong>a</strong>\n<strong>b</strong></p>",
			[]posttext.Block{para(posttext.Run{Text: "a", Style: bold}, plain(" "), posttext.Run{Text: "b", Style: bold})}},
		{"colour", `<p><span style="color:#ff0033">red</span></p>`,
			[]posttext.Block{para(posttext.Run{Text: "red", Style: posttext.Style{Color: red}})}},
		{"bad colour", `<p><span style="background:#ff0033">x</span></p>`,
			[]posttext.Block{para(plain("x"))}},
		{"link", `<p>see <a href="https://example.com">here</a></p>`,
			[]posttext.Block{para(plain("see "), posttext.Run{Text: "here", Style: posttext.Style{Link: "https://example.com"}})}},
		{"bold link in colour", `<p><span style="color:#ff0033"><a href="https://x.y"><strong>go</strong></a></span></p>`,
			[]posttext.Block{para(posttext.Run{Text: "go", Style: posttext.Style{Bold: true, Color: red, Link: "https://x.y"}})}},
		{"entities", "<p>a &lt;b&gt; &amp; c</p>",
			[]posttext.Block{para(plain("a <b> & c"))}},
		{"list", "<ul>\n<li>a</li>\n<li>b</li>\n</ul>",
			[]posttext.Block{item(1, "•", plain("a")), item(1, "•", plain("b"))}},
		{"nested list", "<ul><li>a</li><li>b\n<ol><li>c</li><li>d</li></ol>\n</li></ul>",
			[]posttext.Block{
				item(1, "•", plain("a")),
				item(1, "•", plain("b")),
				item(2, "1.", plain("c")),
				item(2, "2.", plain("d")),
			}},
		{"loose list", "<ol>\n<li>\n<p>a</p>\n<p>more</p>\n</li>\n<li>\n<p>b</p>\n</li>\n</ol>",
			[]posttext.Block{
				item(1, "1.", plain("a")),
				item(1, "", plain("more")),
				item(1, "2.", plain("b")),
			}},
		{"item with only a list", "<ul><li><ul><li>x</li></ul></li></ul>",
			[]posttext.Block{item(1, "•"), item(2, "•", plain("x"))}},
		{"text after nested list", "<ul><li>a<ul><li>b</li></ul>c</li></ul>",
			[]posttext.Block{item(1, "•", plain("a")), item(2, "•", plain("b")), item(1, "", plain("c"))}},
		{"bare text", "hello",
			[]posttext.Block{para(plain("hello"))}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := posttext.Parse(tt.html)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Parse(%q)\n got %#v\nwant %#v", tt.html, got, tt.want)
			}
		})
	}
}
