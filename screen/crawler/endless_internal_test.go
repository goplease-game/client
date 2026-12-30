package crawler

import (
	"encoding/json"
	"maps"
	"strings"
	"testing"

	"github.com/ebitenui/ebitenui/event"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/goplease-game/client/asset"
	dungeon "github.com/goplease-game/client/crawler"
	"github.com/goplease-game/client/ui"
)

// buttons lists the buttons in c, by what is on them.
func buttons(c *widget.Container) map[string]*widget.Button {
	all := map[string]*widget.Button{}
	for _, w := range c.Children() {
		switch w := w.(type) {
		case *widget.Button:
			w.Validate()
			if w.Text() != nil {
				all[w.Text().Label] = w
			}
		case *widget.Container:
			maps.Copy(all, buttons(w))
		}
	}

	return all
}

// stayIn returns the button of the window open that has the party stay, if any.
func stayIn(s *Screen) (label string, b *widget.Button) {
	root, _ := s.menu.Container.(*widget.Container)
	for k, b := range buttons(root) {
		if strings.HasSuffix(k, " stay") {
			return k, b
		}
	}

	return "", nil
}

// won has the party of s be at the way out of the last level, through with it.
func won(t *testing.T, s *Screen) {
	t.Helper()
	var run map[string]any
	data, err := json.Marshal(s.run) //nolint:errchkjson // it writes itself out
	if err == nil {
		err = json.Unmarshal(data, &run)
	}
	if err != nil {
		t.Fatal(err)
	}
	run["Won"], run["Packs"] = true, nil
	level, _ := run["Level"].(map[string]any)
	level["Depth"] = dungeon.MaxDepth
	data, err = json.Marshal(run)
	if err == nil {
		err = json.Unmarshal(data, s.run)
	}
	if err != nil || !s.run.Won() {
		t.Fatalf("not won: %v", err)
	}
	s.finish()
	s.showReport("Victory!")
}

// The report of an adventure won offers to go on; it is saved from then on again.
func TestReportOffersToStay(t *testing.T) {
	for want, heroes := range map[string][]Hero{
		"I would like to stay":  {adventurer("Bas", 0)},
		"We would like to stay": {adventurer("Bas", 0), adventurer("Grit", 1)},
	} {
		var k saver
		s := NewScreen(heroes, nil, fixedSeed)
		k.on(s)
		won(t, s)
		label, b := stayIn(s)
		if label != ui.InlineIcon(asset.IconInfinity)+" "+want || len(b.GetWidget().ToolTips) != 1 {
			t.Fatalf("%d heroes are offered %q", len(heroes), label)
		}

		b.Click()
		event.ExecuteDeferred()
		if s.menu != nil || s.over || !s.run.Endless() || s.run.Depth() != dungeon.MaxDepth+1 {
			t.Fatalf("on level %d, over %t", s.run.Depth(), s.over)
		}
		s.autosave(0)
		if k.data == nil {
			t.Error("it is not saved")
		}
		got, err := LoadScreen(k.data, fixedSeed)
		if err != nil || got.run.Depth() != dungeon.MaxDepth+1 {
			t.Errorf("it does not go on from the save: %v", err)
		}
	}
}

// One that has ended otherwise offers nothing of the kind, nor does it below the last level.
func TestOnlyTheWinnersMayStay(t *testing.T) {
	s := NewScreen([]Hero{adventurer("Bas", 0)}, nil, fixedSeed)
	s.finish()
	s.showReport("The adventure is over")
	if label, _ := stayIn(s); label != "" {
		t.Errorf("one who turned back is offered %q", label)
	}
	s.start()
	won(t, s)
	s.stay()
	s.finish()
	s.showReport("The adventure is over")
	if label, _ := stayIn(s); label != "" {
		t.Errorf("one who has stayed is offered %q", label)
	}
	for _, p := range reportParts(s.run.Tally(), true, s.run.Endless(), dungeon.MaxDepth) {
		for _, r := range p.rows {
			if r.name == "Levels passed" && r.value != "1" {
				t.Errorf("the levels passed are %s", r.value)
			}
		}
	}
}
