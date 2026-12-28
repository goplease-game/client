package crawler

import (
	"slices"
	"testing"

	"github.com/ebitenui/ebitenui/event"
	"github.com/ebitenui/ebitenui/widget"
	dungeon "github.com/goplease-game/client/crawler"
	"github.com/goplease-game/game-server/party"
	"github.com/hajimehoshi/ebiten/v2"
)

func TestDieHasItsPips(t *testing.T) {
	for n := 1; n <= 6; n++ {
		seen := map[[2]int]bool{}
		for _, p := range pips(n) {
			seen[p] = true
		}
		if len(seen) != n {
			t.Errorf("the face of %d has %d pips", n, len(seen))
		}
	}
}

func TestHealerAndGamblerOpen(t *testing.T) {
	s := NewScreen([]Hero{{Unit: party.Unit{Name: "Bas", HP: 20, ATK: 2, MP: 3}, Weapon: dungeon.ItemGladius}}, nil,
		func() int64 { return 1 })
	canvas := ebiten.NewImage(1000, 750)
	for name, open := range map[string]func(){"healer": s.heal, "gambler": s.gamble} {
		open()
		if s.menu == nil || !s.paused {
			t.Fatalf("%s: no window", name)
		}
		s.menu.Draw(canvas)
		s.resume()
	}
}

// Having lost, the party may just leave, or swear off dice as well.
func TestLoserHasTwoWaysToLeave(t *testing.T) {
	if leaveGambler(-1) != nextTime || leaveGambler(0) == nextTime || leaveGambler(1) == nextTime {
		t.Fatal("not only the one who lost hopes for the next time")
	}

	end, clicked := (&Screen{}).newParting(farewell{}), ""
	for range 2 { // drawn anew after each game
		end.say(nextTime, func() { clicked = nextTime })
		end.also(neverAgain, func() { clicked = neverAgain })
	}
	var said []string
	for _, c := range end.box.Children() {
		btn, ok := c.(*widget.Button)
		if !ok {
			continue
		}
		btn.Validate()
		said = append(said, btn.Text().Label)
		btn.ClickedEvent.Fire(&widget.ButtonClickedEventArgs{Button: btn})
		event.ExecuteDeferred()
		if clicked != btn.Text().Label {
			t.Errorf("%q does %q", btn.Text().Label, clicked)
		}
	}
	if !slices.Equal(said, []string{nextTime, neverAgain}) {
		t.Fatalf("the party may say %q", said)
	}
}

func TestGamblerFadesAway(t *testing.T) {
	s := NewScreen([]Hero{{Unit: party.Unit{Name: "Bas", HP: 20, ATK: 2, MP: 3}, Weapon: dungeon.ItemGladius}}, nil,
		func() int64 { return 1 })
	v := &s.run.Level.Vaults[0]
	v.Keeper, v.Open = dungeon.KeeperGambler, true
	before := len(s.run.Keepers())
	s.sendGamblerAway()
	if len(s.run.Keepers()) != before-1 || len(s.leaving) != 1 || s.leaving[0].portrait != keepers[dungeon.KeeperGambler].portrait {
		t.Fatalf("%v fade away", s.leaving)
	}
	s.fadeLeaving(leaveTime / 2)
	if len(s.leaving) != 1 {
		t.Fatal("gone at once")
	}
	s.drawLeaving(ebiten.NewImage(1000, 750))
	s.fadeLeaving(leaveTime)
	if len(s.leaving) != 0 {
		t.Fatal("still there")
	}
}

func TestTeacherLeavesAfterTheTalk(t *testing.T) {
	s := NewScreen([]Hero{{Unit: party.Unit{Name: "Bas", HP: 20, ATK: 2, MP: 3}, Weapon: dungeon.ItemGladius}}, nil,
		func() int64 { return 1 })
	v := &s.run.Level.Vaults[0]
	v.Keeper, v.Open = dungeon.KeeperTeacher, true
	s.teach()
	s.resume()
	if len(s.leaving) != 0 || len(s.run.Keepers()) != 1 {
		t.Fatal("the teacher leaves with a lesson to give")
	}
	s.teach()
	s.run.Teach(0, dungeon.StatHP)
	if len(s.run.Keepers()) != 1 {
		t.Fatal("the teacher leaves in the middle of the talk")
	}
	s.resume()
	if len(s.leaving) != 1 || len(s.run.Keepers()) != 0 {
		t.Fatal("the teacher stays")
	}
}
