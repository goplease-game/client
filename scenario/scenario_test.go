package scenario_test

import (
	"testing"

	"github.com/goplease-game/client/scenario"
	server "github.com/goplease-game/game-server"
	"github.com/goplease-game/game-server/party"
)

// renamedParty is the default party with every hero renamed, so a test can
// tell the player's heroes from the default ones.
func renamedParty() party.Party {
	p := party.Default()
	for i := range p.Units {
		p.Units[i].Name = "Mine " + p.Units[i].Name
	}

	return p
}

// p1Units returns the player's units in hand and on the board.
func p1Units(sc *scenario.Scenario) (hand, board []*server.Unit) {
	for _, c := range sc.Board.Cells {
		if c.Unit != nil && c.Unit.OwnerID == sc.P1.ID {
			board = append(board, c.Unit)
		}
	}

	return sc.P1.Units, board
}

// Every scenario fields the player's own heroes, each at most once: a placed
// hero is not dealt again. A scenario may leave some heroes out, like You lose.
func TestScenariosFieldPlayerPartyOnce(t *testing.T) {
	p := renamedParty()

	for name := range scenario.Scenarios {
		t.Run(string(name), func(t *testing.T) {
			sc := scenario.Load(name, p)
			hand, board := p1Units(sc)

			if got := len(hand) + len(board); got > party.Size {
				t.Fatalf("player has %d heroes in hand and %d on the board, want %d at most",
					len(hand), len(board), party.Size)
			}

			slots := map[int]bool{}
			for _, u := range append(hand, board...) {
				if slots[u.TemplateID] {
					t.Fatalf("hero in slot %d is dealt twice", u.TemplateID)
				}
				slots[u.TemplateID] = true

				if want := p.Units[u.TemplateID-1].Name; u.Name != want {
					t.Errorf("hero in slot %d is %q, want the player's %q", u.TemplateID, u.Name, want)
				}
			}
		})
	}
}

func TestYouWinStartsWithEveryHeroPlaced(t *testing.T) {
	hand, board := p1Units(scenario.Load(scenario.YouWin, renamedParty()))

	if len(hand) != 0 || len(board) != party.Size {
		t.Fatalf("%d heroes in hand, %d on the board; want all %d on the board", len(hand), len(board), party.Size)
	}
}
