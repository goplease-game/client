package screen

import (
	"image"
	"regexp"
	"slices"
	"testing"

	game "github.com/goplease-game/client"
)

func TestLinkTipStaysOnScreen(t *testing.T) {
	size, screen := image.Pt(300, 32), image.Pt(1280, 720)
	for cursor, want := range map[image.Point]image.Point{
		{X: 100, Y: 100}:  {X: 100, Y: 118},
		{X: 1200, Y: 100}: {X: 980, Y: 118},
		{X: 100, Y: 700}:  {X: 100, Y: 650},
	} {
		if at := linkTipAt(cursor, size, screen); at != want {
			t.Errorf("by %v it is at %v, want %v", cursor, at, want)
		}
	}
}

// The cursor may be on the next link before it is told to have left the last one.
func TestLinkTipIsHiddenByItsOwnLink(t *testing.T) {
	tip := linkTip{id: "golang"}
	tip.hide("discord")
	if tip.id != "golang" {
		t.Fatal("hidden by another link")
	}
	tip.hide("golang")
	if tip.id != "" {
		t.Fatal("not hidden")
	}
}

func TestAboutLinksLeadSomewhere(t *testing.T) {
	links := regexp.MustCompile(`\[link=([^\]]+)\]`)
	n := 0
	for _, r := range slices.Concat(aboutGroups...) {
		for _, line := range r.lines {
			for _, m := range links.FindAllStringSubmatch(line, -1) {
				n++
				if game.LinkURL(m[1]) == "" {
					t.Errorf("no address for %q", m[1])
				}
			}
		}
	}
	if n == 0 {
		t.Fatal("no links")
	}
}
