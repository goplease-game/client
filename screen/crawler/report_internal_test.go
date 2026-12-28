package crawler

import (
	"strings"
	"testing"
	"time"

	dungeon "github.com/goplease-game/client/crawler"
	"github.com/goplease-game/client/ui"
	"github.com/goplease-game/game-server/party"
)

func TestReportFitsTheSmallestScreen(t *testing.T) {
	names := []string{"Bas", "Fletch", "A hero with a name far too long for a card", "Grit"}
	heroes := make([]Hero, len(names))
	for i, name := range names {
		heroes[i] = Hero{Unit: party.Unit{Name: name, HP: 20, ATK: 2, MP: 3}, Weapon: dungeon.ItemGladius}
	}
	s := NewScreen(heroes, nil, func() int64 { return 1 })
	// No level sees more heroes than this: one falls, another joins, and with them
	// the party is full.
	s.tell(Hero{Unit: party.Unit{Name: "Silver"}}, fateFell)
	s.run.CountFight(dungeon.Fight{Taken: 100})
	s.tell(Hero{Unit: party.Unit{Name: "Ash"}}, fateJoined)

	panel := ui.NewPanel("Victory!")
	panel.AddContent(s.Report())
	panel.AddControl(ui.PrimaryButton("New adventure", 16, nil))
	pw, ph := panel.Build().PreferredSize()
	if pw > 1000 || ph > 750 {
		t.Fatalf("the report is %d by %d", pw, ph)
	}

	s.start()
	if len(s.turns) != 0 {
		t.Fatal("a new adventure begins with the fallen of the last")
	}
}

func TestReportTellsHowItEnded(t *testing.T) {
	s := NewScreen([]Hero{{Unit: party.Unit{Name: "Bas", HP: 20}, Weapon: dungeon.ItemGladius}}, nil, func() int64 { return 1 })
	if str := s.reportHeadline(s.run.Tally()); !strings.HasPrefix(str, "You are on level 1, ") {
		t.Errorf("in the middle of it, it says %q", str)
	}
	s.finish()
	if str := s.reportHeadline(s.run.Tally()); !strings.HasPrefix(str, "You turned back on level 1, ") {
		t.Errorf("left, it says %q", str)
	}
	s.pause()
	s.showReport("The adventure is over")
	if s.menu == nil || s.paused {
		t.Error("Esc closes the report")
	}
	for d, want := range map[time.Duration]string{
		42 * time.Second: "42 s", 61 * time.Second: "1 min", 125 * time.Minute: "2 h 5 min",
	} {
		if got := playTime(d); got != want {
			t.Errorf("%v is written %q", d, got)
		}
	}
	for n, want := range map[int]string{0: "0", 999: "999", 14774: "14 774", 1234567: "1 234 567"} {
		if got := thousands(n); got != want {
			t.Errorf("%d is written %q", n, got)
		}
	}
	if !countOf("", 3, 3).full || countOf("", 2, 3).full || countOf("", 0, 0).full {
		t.Error("what is all there was stands out wrongly")
	}
}

// Looked at on the way, the numbers do not tell what there is still to find.
func TestStatsOnTheWay(t *testing.T) {
	s := NewScreen([]Hero{{Unit: party.Unit{Name: "Bas", HP: 20}, Weapon: dungeon.ItemGladius}}, nil, func() int64 { return 1 })
	s.pause()
	s.showStats()
	if s.menu == nil || !s.paused || s.over {
		t.Error("the adventure does not wait for the player")
	}
	for _, over := range []bool{false, true} {
		for _, p := range reportParts(s.run.Tally(), over, false) {
			for _, r := range p.rows {
				switch r.name {
				case "Secret rooms found", "Chests opened", "Enemies slain":
					if strings.Contains(r.value, " of ") != over {
						t.Errorf("over: %v, %s: %s", over, r.name, r.value)
					}
				}
			}
		}
	}
	s.resume()
	if s.menu != nil || s.paused {
		t.Error("there is no way back")
	}
}
