package crawler

import (
	"slices"
	"testing"

	"github.com/ebitenui/ebitenui/widget"
	dungeon "github.com/goplease-game/client/crawler"
	"github.com/goplease-game/game-server/party"
)

// said returns what the button that ends a talk says.
func (p *parting) said() string {
	btn, _ := p.box.Children()[1].(*widget.Button)
	btn.Validate()

	return btn.Text().Label
}

func TestFarewellSaysHowTheTalkWent(t *testing.T) {
	all := []farewell{whispererFarewell}
	for k := range keepers {
		if k != dungeon.KeeperGambler {
			all = append(all, farewells[k])
		}
	}
	for i, f := range all {
		if len(f.declined) == 0 || len(f.served) == 0 {
			t.Fatalf("farewell %d has nothing to say", i)
		}
		p := (&Screen{}).newParting(f)
		no := p.said()
		p.show(true)
		yes := p.said()
		p.show(false)
		if !slices.Contains(f.declined, no) || !slices.Contains(f.served, yes) || p.said() != no {
			t.Errorf("the party says %q, once served %q, then %q", no, yes, p.said())
		}
	}
}

func TestSmithIsThankedForWork(t *testing.T) {
	s := NewScreen([]Hero{{Unit: party.Unit{Name: "Bas", HP: 20, ATK: 2, MP: 3}, Weapon: dungeon.ItemGladius}}, nil,
		func() int64 { return 1 })
	v := s.newSmithView()
	v.put(&v.things()[0])
	v.improve() // no coins
	if v.end.said() != v.end.declined {
		t.Fatal("the smith is thanked for nothing")
	}
	s.run.AddCoins(1000)
	v.improve()
	if v.end.said() != v.end.served {
		t.Fatal("the smith is not thanked")
	}
}
